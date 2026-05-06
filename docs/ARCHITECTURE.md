# Architecture

`agg` is an open-source RFQ-style swap aggregator on Sonic mainnet (chain id 146). It exists as a working test bench and reference integration for Clove's RFQ-compatible CLOB.

This document is the authoritative design. Issues describe the work; this doc describes the result.

## Goals

- A user can swap one ERC-20 for another on Sonic mainnet through a minimal UI, gaslessly. They sign one EIP-712 message; the backend submits the on-chain tx.
- Quotes come from one or more **RFQ makers** that implement a public spec ([MAKER_SPEC.md](./MAKER_SPEC.md)). The Clove CLOB drops in as one such maker.
- The whole stack runs end-to-end against a reference `mock-maker` so contributors can develop without a real CLOB.

## Non-goals (v1)

- No AMM routing. We don't read Sonic AMM pools. If no maker has a quote, the UI shows "no quote available."
- No multi-hop. Each quote is one maker, one trade, one settlement.
- No cross-chain. Sonic only.
- No on-chain orderbook. Resting limit orders are not a thing here. Makers run their own orderbook off-chain and respond to RFQ requests.
- No solver competition / Dutch auctions. Pure RFQ — best response wins on price, end of story.

## Industry pattern this implements

Hashflow-style RFQ-T, modernized with Permit2 and a backend-submitted (gasless) settlement path. References:

- Hashflow market-maker API v3 (https://docs.hashflow.com/hashflow/market-making/getting-started-api-v3) — closest reference for the `GET /price-levels` + `POST /rfq` shape and the EIP-712 quote schema.
- 0x Settler (https://github.com/0xProject/0x-settler) — the Permit2-witness settlement pattern.
- KyberSwap aggregator API (https://docs.kyberswap.com/developer-guide/aggregator-api) — the two-phase split between cheap indicative pricing and firm signed quotes.

We are deliberately conservative on the contract surface and copy known-good shapes verbatim where possible.

## Components

```
                 ┌─────────────┐
                 │  Frontend   │   Next.js, wagmi/viem
                 │  (browser)  │   - pick tokens, enter amount
                 └──────┬──────┘   - sign Permit2 typed-data
                        │ HTTPS
                  ┌─────▼─────┐
                  │  Backend  │   Go, Echo
                  │ aggregator│   - GET /quote   (RFQ fan-out)
                  └─┬───┬─────┘   - POST /swap   (verify + relay)
            HTTPS  │   │  HTTPS+bearer
        ┌──────────┘   └────────────┐
   ┌────▼────┐                 ┌────▼─────┐
   │ Maker A │  ...  N makers  │  txmill  │  signer pool, submits the tx
   └────┬────┘                 └────┬─────┘
        │                           │ JSON-RPC
        │                       ┌───▼─────────┐
        │                       │   Sonic     │  chain id 146
        │                       │  mainnet    │
        │                       └───┬─────────┘
        │                           │
        │                      ┌────▼────┐
        └─────── (signs) ─────►│ Settler │   verifies maker sig + Permit2 witness,
                               │  .sol   │   pulls taker, pulls maker, atomic swap
                               └─────────┘
```

Each box is a separate process / contract / package, deployed independently.

## End-to-end swap flow

1. User picks `tokenIn`, `tokenOut`, and `amountIn` in the frontend.
2. Frontend calls `POST /quote` on the backend with `{baseToken, quoteToken, baseTokenAmount, trader, effectiveTrader}`.
3. Backend reads `config/makers.json`, fans out:
   - For each maker, the backend has cached indicative depth from `GET /price-levels` (refreshed in the background, e.g. every 10s).
   - Backend ranks makers by indicative output for `amountIn`, picks top K (default K=3).
   - Calls `POST /rfq` on each of those K in parallel with a hard 500ms deadline. Drops late responders.
4. Backend picks the maker with the best `effectiveQuoteTokenAmount`. Returns to the frontend:
   - The maker's signed quote.
   - The EIP-712 typed-data the user must sign (a Permit2 `PermitTransferFrom` whose witness is the quote).
   - `quoteId` (server-side handle).
5. User signs once in the wallet (one `eth_signTypedData_v4` call).
6. Frontend calls `POST /swap` with `{quoteId, userSignature}`.
7. Backend:
   - Looks up the quote by `quoteId`.
   - Verifies the user's Permit2 witness signature off-chain (sanity check).
   - Builds calldata for `Settler.fillRFQT(quote, makerSig, userPermit, userSig)`.
   - Submits via [txmill](https://github.com/Clove-Labs/txmill) (one of txmill's signer pool addresses pays gas).
   - Returns `{txHash}`.
8. Frontend polls `GET /swap/:txHash` until included.
9. On-chain, `Settler`:
   - Verifies the maker EIP-712 signature against the quote.
   - Verifies quote not expired (`block.timestamp < quoteExpiry`).
   - Verifies `txOrigin` matches `tx.origin` (anti front-run binding).
   - Verifies maker nonce not used (Permit2-style unordered nonce bitmap).
   - Calls `Permit2.permitWitnessTransferFrom`, pulling `effectiveBaseTokenAmount` of `baseToken` from `trader` to itself.
   - Pulls `effectiveQuoteTokenAmount` of `quoteToken` from `maker` (maker has standing approval to Settler).
   - Sends `effectiveBaseTokenAmount` to `maker`, `effectiveQuoteTokenAmount` to `effectiveTrader`.
   - Marks maker nonce used.
   - Emits `Trade(...)`.

## Settlement contract

One contract: `Settler.sol`. Deployed once on Sonic mainnet.

- **Permit2:** uses canonical Permit2 at `0x000000000022D473030F116dDEE9F6B43aC78BA3`. Verify deployment on Sonic before mainnet deploy (issue tracks it).
- **Maker auth:** maker grants a one-time approval of `quoteToken` to the Settler. Settler pulls via `transferFrom`. (Can be upgraded to maker-side Permit2 in v2.)
- **Taker auth:** Permit2 `permitWitnessTransferFrom`. Witness is the maker quote struct. The user's signature commits to the exact quote — no allowance drift.
- **Anti-replay:** unordered nonce bitmap, indexed by `(maker, nonce)`. One slot per 256 nonces. Same model as Permit2 itself.
- **Expiry:** `block.timestamp < quoteExpiry` checked in `Settler`.
- **txOrigin binding:** if quote.txOrigin != address(0), require `tx.origin == quote.txOrigin`. Prevents an MEV bot from copying a quote out of mempool.
- **Pause:** owner can pause new fills (existing pending quotes will simply expire). Owner cannot drain funds; nothing is custodied.

The settlement contract holds no funds between blocks. Atomicity is the only invariant.

### EIP-712 schema

See [MAKER_SPEC.md](./MAKER_SPEC.md) for the canonical struct. Domain:

```
EIP712Domain {
  name: "CloveSettler",
  version: "1",
  chainId: 146,
  verifyingContract: <Settler address>
}
```

## Aggregator backend

Go module `github.com/clove-labs/agg/backend`. HTTP server (Echo). Stateless except for in-memory quote cache (TTL = `quoteExpiry`).

### Endpoints

- `POST /quote` — fan-out RFQ, return best.
- `POST /swap` — verify + submit.
- `GET /swap/:txHash` — status (pending / included / reverted).
- `GET /healthz`, `GET /readyz`.

Request/response shapes are documented in the issues that build them.

### Maker registry

Driven by `config/makers.json`. Each entry: `{name, baseUrl, makerAddress, weight}`. Hot-reloadable (SIGHUP) in v2.

### Provider interface

Go interface a maker integration implements:

```go
type Provider interface {
    Name() string
    PriceLevels(ctx context.Context, base, quote common.Address) (*Levels, error)
    RFQ(ctx context.Context, req RFQRequest) (*SignedQuote, error)
}
```

Default impl is HTTP, talking to a server that implements `MAKER_SPEC.md`. Other transports (gRPC, in-process) can be added later.

### Submission

Backend calls **txmill** for tx submission. `Submitter` interface so the inline-ethclient impl can be swapped in for tests, but production is txmill. txmill handles:

- Pool of pre-funded signer addresses (parallelism around per-account nonces).
- Gas top-up from a treasury.
- Confirmation tracking.

The backend treats txmill as a black-box "submit this calldata, get a tx hash" service.

## Mock maker

Go module `github.com/clove-labs/agg/mock-maker`. Implements `MAKER_SPEC.md` end-to-end.

- Synthetic depth on `GET /price-levels` from a configured curve (constant-product or piecewise-linear; v1 uses constant-product against a configured `(baseReserve, quoteReserve)` pair).
- Holds a hot signing key in env. Signs EIP-712 quotes.
- Tracks ERC-20 inventory on Sonic (cached + refreshed) and refuses to quote more than it holds.
- Manages its own nonce bitmap. Increments per quote issued.

The mock-maker is the integration test fixture. It is **not** a market maker — it does not hedge, does not price-discover, and assumes infinite-depth at the configured curve. It exists so the rest of the stack works without a CLOB.

## Frontend

Next.js + wagmi/viem. Single page. State machine:

```
idle → quoting → ready-to-sign → signing → submitting → polling → done | error
```

Token list from `config/tokens.json` (build-time import). Backend URL from `NEXT_PUBLIC_BACKEND_URL`. Sonic chain config hardcoded (chain id 146, RPC URL from env).

## Configuration

### `config/tokens.json`

```json
[
  {
    "symbol": "USDC",
    "address": "0x...",
    "decimals": 6,
    "logoUri": "https://..."
  }
]
```

Consumed by the frontend (token select) and the backend (decimals + symbol for logging). Empty in v1; user provides addresses.

### `config/makers.json`

```json
[
  {
    "name": "mock",
    "baseUrl": "http://localhost:8081",
    "makerAddress": "0x...",
    "weight": 1
  }
]
```

`weight` is reserved for future use; v1 ignores it and queries all entries.

## Security notes

- **One hot key on the maker side.** Mock-maker's signing key is a hot key in env. Real makers can use the same model or wire up a remote signer. The Settler verifies signatures on-chain regardless.
- **txOrigin binding** is the simplest defense against quote theft. Use it on every quote unless the maker explicitly opts out.
- **No funds custody.** Settler holds nothing between blocks. Backend holds nothing. txmill signers hold gas only (no quote tokens).
- **Permit2 expiry** — taker's Permit2 signature embeds its own deadline, separate from the quote expiry. Backend should set both to the same value.
- **Reorgs.** Sonic finality is sub-second; we treat 1 block as final. Frontend polls until `block.number > tx.blockNumber`.

## Sonic-specific

- Chain ID: `146`.
- Native asset: `S`.
- RPC: `https://rpc.soniclabs.com` (or any maintained alt).
- Explorer: `https://sonicscan.org`.
- Permit2: `0x000000000022D473030F116dDEE9F6B43aC78BA3` (canonical CREATE2 deployment, **needs verification on Sonic** — issue 7 covers this).

## Out-of-scope (deferred, with rationale)

- **Multi-hop routing.** Adds significant complexity to settlement. Not needed for the demo.
- **Maker `permitWitnessTransferFrom`.** v1 uses standing maker approval to the Settler. Switching to Permit2 on the maker side is mechanical but optional.
- **Solver competition / batch auctions.** Requires a different settlement contract shape (UniswapX/JAM-style). Out of v1 scope; revisit if the CLOB integration suggests it.
- **AMM fallback.** Out of scope by design — this project tests the RFQ path.

## Glossary

- **RFQ:** request for quote. Aggregator asks a maker for a binding, signed price.
- **Maker:** an entity that signs quotes. Here, typically Clove's CLOB or a mock.
- **Taker:** the user requesting the swap.
- **Permit2:** Uniswap's universal-allowance contract. One approval to Permit2, then any contract can pull via signed messages.
- **Witness:** arbitrary data attached to a Permit2 signature; here, the maker quote struct.
