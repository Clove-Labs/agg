"use client";

import { useEffect, useMemo, useState } from "react";
import {
  useAccount,
  useReadContract,
  useWaitForTransactionReceipt,
  useWriteContract,
} from "wagmi";
import { parseUnits, formatUnits, type Hex } from "viem";
import { rfqSettlementAbi } from "@/contracts/rfqSettlement";
import { rfqSettlementAddress } from "@/lib/contracts";
import { MARKETS, findMarket } from "@/lib/markets";
import {
  requestQuote,
  notifySubmitted,
  getQuote,
  type QuoteResponse,
  type QuoteStatusResponse,
  type BackendError,
} from "@/lib/api";
import { ConnectButton } from "./ConnectButton";
import { Countdown } from "./Countdown";
import { ErrorBanner } from "./ErrorBanner";

// Minimum ERC-20 ABI subset the panel needs.
const ERC20_ABI = [
  {
    type: "function",
    name: "allowance",
    stateMutability: "view",
    inputs: [
      { name: "owner", type: "address" },
      { name: "spender", type: "address" },
    ],
    outputs: [{ name: "", type: "uint256" }],
  },
  {
    type: "function",
    name: "approve",
    stateMutability: "nonpayable",
    inputs: [
      { name: "spender", type: "address" },
      { name: "value", type: "uint256" },
    ],
    outputs: [{ name: "", type: "bool" }],
  },
] as const;

type Side = "buy" | "sell";

// QuoteRequestKey isolates the inputs that cause a re-quote; useful for
// debouncing without depending on object identity.
function reqKey(marketId: string, side: Side, qty: string, taker?: string) {
  return [marketId, side, qty, taker ?? ""].join("|");
}

export function SwapPanel() {
  const { address } = useAccount();
  const [marketId, setMarketId] = useState<string>(MARKETS[0]?.id ?? "");
  const [side, setSide] = useState<Side>("sell");
  const [qtyInput, setQtyInput] = useState<string>("1");

  const market = useMemo(() => findMarket(marketId), [marketId]);

  const [error, setError] = useState<BackendError["error"] | null>(null);
  const [quote, setQuote] = useState<QuoteResponse | null>(null);
  const [isQuoting, setIsQuoting] = useState(false);

  // Debounced quote request. Re-runs whenever the (market, side, qty, taker)
  // key changes; if the user keeps typing inside the debounce window the
  // previous timer is cleared.
  useEffect(() => {
    if (!address || !market) {
      setQuote(null);
      return;
    }
    let qty: bigint;
    try {
      qty = parseUnits(qtyInput || "0", market.baseDecimals);
    } catch {
      setQuote(null);
      setError({ code: "BAD_INPUT", message: "Invalid quantity" });
      return;
    }
    if (qty <= 0n) {
      setQuote(null);
      return;
    }

    setError(null);
    const cancelKey = reqKey(marketId, side, qtyInput, address);
    const handle = setTimeout(async () => {
      setIsQuoting(true);
      try {
        const res = await requestQuote({
          marketId,
          side,
          quantity: qty.toString(),
          takerWallet: address,
          recipient: address,
        });
        // Stale-guard: if a later edit raced us to the debounce, drop the
        // late response.
        if (reqKey(marketId, side, qtyInput, address) === cancelKey) {
          setQuote(res);
        }
      } catch (e) {
        if (isBackendError(e)) setError(e.error);
        else setError({ code: "INTERNAL", message: String(e) });
        setQuote(null);
      } finally {
        setIsQuoting(false);
      }
    }, 300);
    return () => clearTimeout(handle);
  }, [marketId, side, qtyInput, address, market]);

  return (
    <div className="container">
      <h2>agg</h2>
      <p className="muted">
        Reference RFQ swap UI · {market?.baseSymbol ?? "?"}/
        {market?.quoteSymbol ?? "?"}
      </p>

      <div className="panel">
        <ConnectButton />
      </div>

      <div className="panel">
        <label className="label">Market</label>
        <select value={marketId} onChange={(e) => setMarketId(e.target.value)}>
          {MARKETS.map((m) => (
            <option key={m.id} value={m.id}>
              {m.baseSymbol} / {m.quoteSymbol}
            </option>
          ))}
        </select>

        <div className="row" style={{ marginTop: 12, justifyContent: "space-between" }}>
          <label className="label" style={{ marginBottom: 0 }}>
            Side
          </label>
          <div className="side-toggle">
            <button
              className={side === "buy" ? "active" : ""}
              onClick={() => setSide("buy")}
            >
              Buy {market?.baseSymbol}
            </button>
            <button
              className={side === "sell" ? "active" : ""}
              onClick={() => setSide("sell")}
            >
              Sell {market?.baseSymbol}
            </button>
          </div>
        </div>

        <label className="label" style={{ marginTop: 12 }}>
          Quantity ({market?.baseSymbol ?? "base"})
        </label>
        <input
          type="text"
          inputMode="decimal"
          value={qtyInput}
          placeholder="0.0"
          onChange={(e) => setQtyInput(e.target.value)}
        />
      </div>

      {error && <ErrorBanner code={error.code} message={error.message} details={error.details} />}

      {isQuoting && !quote && (
        <div className="panel muted">Requesting quote…</div>
      )}

      {quote && market && address && (
        <SettlementFlow
          quote={quote}
          market={market}
          taker={address}
          onError={(code, message) => setError({ code, message })}
          onExpire={() => {
            setQuote(null);
            setError({ code: "QUOTE_EXPIRED" });
          }}
        />
      )}
    </div>
  );
}

function isBackendError(e: unknown): e is BackendError {
  return (
    typeof e === "object" &&
    e !== null &&
    "error" in e &&
    typeof (e as BackendError).error?.code === "string"
  );
}

// SettlementFlow renders the price card, allowance/approve, settle button,
// and polling loop. Kept separate so the parent SwapPanel stays focused on
// inputs + debounce.
function SettlementFlow({
  quote,
  market,
  taker,
  onError,
  onExpire,
}: {
  quote: QuoteResponse;
  market: { baseSymbol: string; baseDecimals: number; quoteSymbol: string; quoteDecimals: number };
  taker: `0x${string}`;
  onError: (code: string, message?: string) => void;
  onExpire: () => void;
}) {
  const expiry = useMemo(() => Number(quote.envelope.quote.expiry), [quote]);

  // Allowance for the sellToken. The settle call pulls sellAmount via
  // transferFrom, so we need allowance ≥ sellAmount.
  const allowance = useReadContract({
    abi: ERC20_ABI,
    address: quote.envelope.quote.sellToken,
    functionName: "allowance",
    args: [taker, rfqSettlementAddress],
  });
  const needsApproval = useMemo(() => {
    if (allowance.data === undefined) return undefined;
    return allowance.data < BigInt(quote.envelope.quote.sellAmount);
  }, [allowance.data, quote.envelope.quote.sellAmount]);

  // Approve flow.
  const approve = useWriteContract();
  const approveReceipt = useWaitForTransactionReceipt({ hash: approve.data });
  useEffect(() => {
    if (approveReceipt.isSuccess) allowance.refetch();
  }, [approveReceipt.isSuccess, allowance]);

  // Settle flow.
  const settle = useWriteContract();
  const settleReceipt = useWaitForTransactionReceipt({ hash: settle.data });
  const [pollStatus, setPollStatus] = useState<QuoteStatusResponse | null>(null);
  const [pollErr, setPollErr] = useState<string | null>(null);

  // Push the txHash to the backend the moment the tx is broadcast, then
  // start polling /quote/:id until consumed/expired or the receipt arrives.
  useEffect(() => {
    if (!settle.data) return;
    let cancelled = false;
    notifySubmitted(quote.id, settle.data).catch((e) => {
      if (!cancelled) setPollErr(`backend ack failed: ${describeErr(e)}`);
    });
    const interval = setInterval(async () => {
      try {
        const status = await getQuote(quote.id);
        if (cancelled) return;
        setPollStatus(status);
        if (status.status === "consumed" || status.status === "expired") {
          clearInterval(interval);
        }
      } catch (e) {
        if (cancelled) return;
        setPollErr(describeErr(e));
        clearInterval(interval);
      }
    }, 1000);
    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, [settle.data, quote.id]);

  useEffect(() => {
    if (settle.error) onError("TX_FAILED", settle.error.message);
  }, [settle.error, onError]);
  useEffect(() => {
    if (approve.error) onError("APPROVE_FAILED", approve.error.message);
  }, [approve.error, onError]);

  const onApprove = () => {
    onError("", undefined); // clear stale
    approve.writeContract({
      abi: ERC20_ABI,
      address: quote.envelope.quote.sellToken,
      functionName: "approve",
      args: [
        rfqSettlementAddress,
        // Approve max so subsequent swaps on the same sellToken don't
        // need another approval. Standard ERC-20 UX, accepted across
        // the ecosystem.
        BigInt(
          "0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
        ),
      ],
    });
  };

  const onSettle = () => {
    onError("", undefined);
    const q = quote.envelope.quote;
    const settleQuote = {
      quoteId: q.quoteId,
      taker: q.taker,
      recipient: q.recipient,
      sellToken: q.sellToken,
      buyToken: q.buyToken,
      sellAmount: BigInt(q.sellAmount),
      buyAmount: BigInt(q.buyAmount),
      feeAmount: BigInt(q.feeAmount),
      expiry: BigInt(q.expiry),
    };
    const slices = quote.envelope.slices.map((s) => ({
      reservationId: s.reservationId,
      orderId: s.orderId,
      maker: s.maker,
      proceedsReceiver: s.proceedsReceiver,
      inputAmount: BigInt(s.inputAmount),
      outputAmount: BigInt(s.outputAmount),
    }));
    settle.writeContract({
      abi: rfqSettlementAbi,
      address: rfqSettlementAddress,
      functionName: "settleRfqQuote",
      args: [settleQuote, slices, quote.envelope.signature as Hex],
    });
  };

  const sellAmtFmt = formatAmount(
    quote.envelope.quote.sellAmount,
    quote.envelope.quote.sellToken,
    market,
  );
  const buyAmtFmt = formatAmount(
    quote.envelope.quote.buyAmount,
    quote.envelope.quote.buyToken,
    market,
  );
  const feeAmtFmt = formatAmount(
    quote.envelope.quote.feeAmount,
    quote.envelope.quote.sellToken,
    market,
  );

  return (
    <div className="panel">
      <div className="row" style={{ justifyContent: "space-between" }}>
        <div>
          <div className="muted">You send</div>
          <div style={{ fontSize: 18 }}>{sellAmtFmt}</div>
        </div>
        <div style={{ textAlign: "right" }}>
          <div className="muted">You receive</div>
          <div style={{ fontSize: 18 }}>{buyAmtFmt}</div>
        </div>
      </div>
      <hr style={{ borderColor: "var(--border)", margin: "16px 0" }} />
      <div className="row" style={{ justifyContent: "space-between" }}>
        <span className="muted">Source</span>
        <span>{quote.source}</span>
      </div>
      <div className="row" style={{ justifyContent: "space-between" }}>
        <span className="muted">Fee</span>
        <span>{feeAmtFmt}</span>
      </div>
      <div className="row" style={{ justifyContent: "space-between" }}>
        <span className="muted">Expires in</span>
        <Countdown unixSeconds={expiry} onExpire={onExpire} />
      </div>

      <div style={{ marginTop: 16 }}>
        {needsApproval === undefined && (
          <div className="muted">Checking allowance…</div>
        )}
        {needsApproval === true && (
          <button onClick={onApprove} disabled={approve.isPending || approveReceipt.isLoading}>
            {approve.isPending
              ? "Confirm approve in wallet…"
              : approveReceipt.isLoading
                ? "Approving on-chain…"
                : `Approve ${shortToken(quote.envelope.quote.sellToken, market)}`}
          </button>
        )}
        {needsApproval === false && !settle.data && (
          <button onClick={onSettle} disabled={settle.isPending}>
            {settle.isPending ? "Confirm swap in wallet…" : "Swap"}
          </button>
        )}
        {settle.data && (
          <SettlementStatus
            txHash={settle.data}
            receiptStatus={settleReceipt.status}
            backendStatus={pollStatus}
            pollErr={pollErr}
          />
        )}
      </div>
    </div>
  );
}

function SettlementStatus({
  txHash,
  receiptStatus,
  backendStatus,
  pollErr,
}: {
  txHash: Hex;
  receiptStatus: "pending" | "success" | "error" | "idle";
  backendStatus: QuoteStatusResponse | null;
  pollErr: string | null;
}) {
  const explorer = `https://sonicscan.org/tx/${txHash}`;
  return (
    <div>
      <div className="muted" style={{ marginBottom: 8 }}>
        Tx:{" "}
        <a href={explorer} target="_blank" rel="noreferrer">
          {txHash.slice(0, 10)}…{txHash.slice(-6)}
        </a>
      </div>
      <div>
        Receipt:{" "}
        {receiptStatus === "pending" || receiptStatus === "idle" ? (
          <span className="warn">pending</span>
        ) : receiptStatus === "success" ? (
          <span className="success">success</span>
        ) : (
          <span className="error">reverted</span>
        )}
      </div>
      {backendStatus && (
        <div>
          Backend: <span>{backendStatus.status}</span>
        </div>
      )}
      {pollErr && <div className="error">{pollErr}</div>}
    </div>
  );
}

function shortToken(
  addr: `0x${string}`,
  market: { baseSymbol: string; quoteSymbol: string; baseDecimals: number; quoteDecimals: number },
) {
  // We don't carry a symbol map for non-market tokens; identify by which
  // side of the configured market the address points at.
  return `${addr.slice(0, 6)}…`;
}

// formatAmount picks the right decimals for an address by matching against
// the active market's known tokens. Falls back to 18 for unknown tokens —
// rare but easier than crashing the panel.
function formatAmount(
  raw: string,
  token: `0x${string}`,
  market: { baseSymbol: string; quoteSymbol: string; baseDecimals: number; quoteDecimals: number; baseAddress?: `0x${string}`; quoteAddress?: `0x${string}` },
) {
  // SwapPanel passes Market objects which do carry baseAddress/quoteAddress.
  const isQuote =
    (market as { quoteAddress?: `0x${string}` }).quoteAddress?.toLowerCase() ===
    token.toLowerCase();
  const decimals = isQuote ? market.quoteDecimals : market.baseDecimals;
  const symbol = isQuote ? market.quoteSymbol : market.baseSymbol;
  try {
    return `${formatUnits(BigInt(raw), decimals)} ${symbol}`;
  } catch {
    return raw;
  }
}

function describeErr(e: unknown): string {
  if (typeof e === "object" && e !== null && "error" in e) {
    const be = e as BackendError;
    return `${be.error.code}${be.error.message ? `: ${be.error.message}` : ""}`;
  }
  return String(e);
}
