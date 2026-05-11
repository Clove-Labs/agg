# RFQ Source Spec (v1)

This document describes the HTTP and EIP-712 contract that an **RFQ source** must implement to integrate with `agg`. It is the public integration surface — anyone can implement it; the aggregator does not care what runs behind it (a CLOB matching engine, a PMM, an AMM-with-quote-server, etc.).

The shape mirrors the [Clove CLOB](https://github.com/Clove-Labs/clob) verbatim. The CLOB is the canonical implementation; the wire types are owned by `clob/packages/types/src/types/rfq.ts` and the on-chain settlement contract is `clob/contracts/src/v2/RfqSettlement.sol`. agg consumes both as-is. **If this spec drifts from those two files, the CLOB is right and this doc is wrong.** A reference implementation in Go lives in `/mock-maker`.

## Overview

A source is an HTTP server that:

1. Accepts a quote request: `(marketId, side, quantity, takerWallet, recipient)`.
2. Walks its own liquidity (orderbook, pool, etc.) to compute a fill.
3. Returns a single `RfqSignedEnvelope` containing:
   - The `RfqQuote` (totals: who, what tokens, how much in/out, fee, expiry).
   - The `QuoteSlice[]` (per-maker breakdown: which resting order, which maker, what they contribute).
   - An EIP-712 signature from an account holding `OPERATOR_ROLE` on the on-chain `RfqSettlement` contract.
   - The EIP-712 domain to use on-chain (so the taker can verify before submitting).

The taker (or anyone calling on their behalf, but `RfqSettlement` enforces `msg.sender == quote.taker` so in practice the taker themselves) submits `settleRfqQuote(quote, slices, signature)` on-chain. The contract verifies the operator signature, rejects expired or already-consumed quotes, pulls `sellAmount` from the taker via standard ERC-20 `transferFrom`, deposits per-slice `inputAmount` into the vault for each maker's `proceedsReceiver`, and credits each slice's `outputAmount` to the `recipient` via the AccountLedger.

The taker holds a standing ERC-20 approval to `RfqSettlement` for each `sellToken`. One approval per token per wallet.

---

## HTTP API

Base URL is configured per-source in `config/sources.json`. All requests/responses are JSON. All addresses are 0x-prefixed checksummed hex. **All `uint256`/`uint64` amounts are decimal strings of the integer base-unit value** — JSON cannot natively encode `bigint`, so the wire shape mirrors `RfqSignedEnvelopeWire` in `clob/packages/types/src/types/rfq.ts`.

### `POST /v1/rfq/quotes/request`

Binding signed quote.

**Auth:** API-key + HMAC. The CLOB's wire scheme is documented in the CLOVE RFQ market maker guide. Sources MUST implement the same headers:

- `X-API-Key` — public key id
- `X-Timestamp` — milliseconds since the unix epoch
- `X-Signature` — `hex(hmac_sha256(secretHash, payload))` where
  - `secretHash = sha256(plaintextSecret)`
  - `payload    = timestamp + METHOD + path + body`

Path is the URL path without the query string (e.g. `/v1/rfq/quotes/request`). Body is the raw request body string; empty for GET. Servers MUST reject requests whose timestamp drifts more than ±60s from server clock. agg's HTTP source client (#10) emits these headers; the mock-maker's HMAC middleware verifies them.

**Request body** (`RfqQuoteRequestWire`):

```json
{
  "marketId": "WETH-USDC",
  "side": "buy",
  "quantity": "1000000000000000000",
  "takerWallet": "0xAbC...",
  "recipient": "0xAbC...",
  "apiKey": "..."
}
```

- `marketId`: string id of the market. Format is source-defined; the CLOB uses `BASE-QUOTE` (e.g. `WETH-USDC`).
- `side`: `"buy"` (taker wants base, gives quote) or `"sell"` (taker gives base, wants quote).
- `quantity`: decimal string of the **base-asset** amount, in atomic units. Always base, regardless of `side`.
- `takerWallet`: the EOA that will submit the on-chain tx. Bound into `quote.taker`.
- `recipient`: where the proceeds (`buyToken` for sells, `sellToken`... no, see schema) go. Defaults to `takerWallet`. Bound into `quote.recipient`.
- `apiKey`: forwarded for source-side tier/permission/rate-limit checks. Most sources will validate this against the bearer/HMAC auth at the same time.

**Response 200** (`RfqSignedEnvelopeWire`):

```json
{
  "quote": {
    "quoteId": "0x...",
    "taker": "0xAbC...",
    "recipient": "0xAbC...",
    "sellToken": "0x...",
    "buyToken": "0x...",
    "sellAmount": "1000000",
    "buyAmount": "999000",
    "feeAmount": "1000",
    "expiry": "1715000005"
  },
  "slices": [
    {
      "reservationId": "0x...",
      "orderId": "0x...",
      "maker": "0x...",
      "proceedsReceiver": "0x...",
      "inputAmount": "999000",
      "outputAmount": "999000"
    }
  ],
  "signature": "0x...",
  "eip712Domain": {
    "name": "RfqSettlement",
    "version": "1",
    "chainId": 146,
    "verifyingContract": "0x..."
  }
}
```

Field semantics:

- `quote.quoteId`: 32-byte unique id chosen by the source. Used by `RfqSettlement` as the replay key (`mapping(bytes32 => bool) quoteConsumed`).
- `quote.taker`: must equal `request.takerWallet`. Enforced on-chain via `msg.sender == taker`.
- `quote.recipient`: must equal `request.recipient`.
- `quote.sellToken`/`buyToken`: derived from `marketId` + `side` by the source. (`buy` → sellToken=quoteToken, buyToken=baseToken; `sell` → sellToken=baseToken, buyToken=quoteToken.)
- `quote.sellAmount`: total the taker will pay. Includes `feeAmount`. (`sum(slice.inputAmount) + feeAmount == sellAmount` is enforced on-chain.)
- `quote.buyAmount`: total the taker will receive. (`sum(slice.outputAmount) == buyAmount` is enforced on-chain.)
- `quote.feeAmount`: source's fee, paid to `feeCollector` configured on `RfqSettlement`.
- `quote.expiry`: unix seconds. `RfqSettlement` reverts when `block.timestamp > expiry`. Recommended: 5–10 seconds in the future.
- `slices[]`: per-maker breakdown. Each slice represents one resting order from the source's book that contributed to the fill. The `RfqSettlement` contract iterates these to deposit per-maker proceeds and credit per-maker fills via `accountLedger.settleRfqFill`.
- `slices[i].reservationId`: source-internal reservation handle (so the source can release the reservation if the quote expires unfilled).
- `slices[i].orderId`: 32-byte identifier of the maker's resting order. Source-defined (the CLOB uses `keccak256(orderUuid)`).
- `slices[i].maker`: maker EOA — used by `accountLedger.settleRfqFill` for accounting.
- `slices[i].proceedsReceiver`: where the maker's share of `sellToken` goes. Often equal to `maker`.
- `slices[i].inputAmount`/`outputAmount`: the slice's contribution to `sellAmount`/`buyAmount` (excluding fee, which comes off the top).
- `signature`: 65-byte EIP-712 signature by an `OPERATOR_ROLE` holder. See "EIP-712" below.
- `eip712Domain`: the domain separator the operator signed against. Lets the taker recompute the digest and verify before submitting.

**Response 4xx**:

```json
{
  "success": false,
  "error": { "code": "RFQ_INSUFFICIENT_LIQUIDITY", "message": "...", "details": {...} },
  "timestamp": 1715000000000
}
```

Error codes used by the CLOB (sources MUST use the same codes for the same conditions):

- `RFQ_INSUFFICIENT_LIQUIDITY` (HTTP 422) — book doesn't have enough depth at acceptable price.
- `NO_RESPONDERS` (HTTP 503) — internal: source's quote engine isn't reachable (NATS down for the CLOB).
- `TEMPORARILY_UNAVAILABLE` (HTTP 503) — explicit pause / degraded mode.
- `INTERNAL` (HTTP 500) — anything else.
- `UNAUTHORIZED` (HTTP 401), `FORBIDDEN` (HTTP 403), `RATE_LIMITED` (HTTP 429) — auth failures.

agg treats any non-200 as "no quote from this source" and falls through to the next source. It does NOT retry on 5xx within a single quote request — the user can retry by re-requesting.

**Latency budget:** agg's hard deadline per source is 2s (matching the CLOB gateway's own NATS RPC budget). Late responses are dropped.

### `GET /v1/rfq/quotes/:quoteId`

Lookup the persisted state of a previously-issued quote. Same `X-API-Key` / `X-Timestamp` / `X-Signature` auth as the POST.

**Path params:** `quoteId` — the bytes32 hex string from the original envelope.

**Response 200:**

```json
{
  "success": true,
  "data": {
    "quoteId": "0x...",
    "marketId": "WETH-USDC",
    "status": "pending | consumed | expired",
    "takerWallet": "0x...",
    "recipient": "0x...",
    "sellToken": "0x...",
    "buyToken": "0x...",
    "sellAmount": "1000000",
    "buyAmount": "999000",
    "feeAmount": "1000",
    "expiry": "1715000005",
    "slicesHash": "0x...",
    "signedPayload": { /* full envelope */ },
    "operatorSig": "0x...",
    "txHash": "0x..." | null,
    "createdAt": "...",
    "consumedAt": "..." | null,
    "slices": [ ... ]
  }
}
```

agg uses this for status polling after the user submits the on-chain tx. Sources MUST return 404 for unknown ids.

### Indicative depth (orderbook reads)

Out of scope for this spec. agg does NOT read source orderbooks for indicative pricing in v1 — it just calls `/v1/rfq/quotes/request` directly and uses the returned `buyAmount` as the live price. Sources can additionally expose an orderbook REST/WS (the CLOB does, at `GET /v1/orderbook/:marketId`), but agg is not required to consume it.

---

## EIP-712

### Domain

```
EIP712Domain {
  string  name              = "RfqSettlement";
  string  version           = "1";
  uint256 chainId           = 146;
  address verifyingContract = <deployed RfqSettlement address>;
}
```

The deployed mainnet `RfqSettlement` address goes into `agg/config/contracts.json`. Local-anvil dev addresses live at `clob/contracts/deployments/local.json`.

### Types

The TypeScript definitions in `clob/packages/types/src/types/rfq.ts` are authoritative. Reproduced here for convenience:

```solidity
struct QuoteSlice {
  bytes32 reservationId;
  bytes32 orderId;
  address maker;
  address proceedsReceiver;
  uint256 inputAmount;
  uint256 outputAmount;
}

struct RfqQuote {
  bytes32 quoteId;
  address taker;
  address recipient;
  address sellToken;
  address buyToken;
  uint256 sellAmount;
  uint256 buyAmount;
  uint256 feeAmount;
  uint64  expiry;
}
```

### Typehashes

```
QUOTE_SLICE_TYPEHASH = keccak256(
  "QuoteSlice(bytes32 reservationId,bytes32 orderId,address maker,address proceedsReceiver,uint256 inputAmount,uint256 outputAmount)"
)

RFQ_QUOTE_TYPEHASH = keccak256(
  "RfqQuote(bytes32 quoteId,address taker,address recipient,address sellToken,address buyToken,uint256 sellAmount,uint256 buyAmount,uint256 feeAmount,uint64 expiry,bytes32 slicesHash)"
)
```

**Note the `slicesHash` field.** It is part of the EIP-712 typehash but is NOT a field on the `RfqQuote` Solidity struct — it's computed at sign time as:

```
sliceHashes[i] = keccak256(abi.encode(QUOTE_SLICE_TYPEHASH, slice.reservationId, slice.orderId, slice.maker, slice.proceedsReceiver, slice.inputAmount, slice.outputAmount))
slicesHash    = keccak256(abi.encodePacked(sliceHashes))     // concatenation of the bytes32 hashes
```

Then the typed-data message is the `RfqQuote` fields plus `slicesHash` as the 10th member. See `clob/packages/types/src/types/rfq.ts:144-213` for the reference TypeScript implementation (`computeSliceHash`, `computeSlicesHash`, `buildRfqTypedMessage`) and `clob/contracts/src/v2/RfqSettlement.sol:140-165` for the Solidity equivalent (`computeQuoteStructHash`).

### Signature

The operator signs `keccak256(0x1901 || domainSeparator || hashStruct(message))` with secp256k1 and returns the 65-byte `(r, s, v)` packed signature. `RfqSettlement.verifyQuote` recovers the signer and requires it holds `OPERATOR_ROLE`.

### Reference signing snippet (Go, for the mock source)

```go
import (
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/signer/core/apitypes"
)

td := apitypes.TypedData{
    Types: apitypes.Types{
        "EIP712Domain": []apitypes.Type{
            {Name: "name", Type: "string"},
            {Name: "version", Type: "string"},
            {Name: "chainId", Type: "uint256"},
            {Name: "verifyingContract", Type: "address"},
        },
        "RfqQuote": []apitypes.Type{
            {Name: "quoteId", Type: "bytes32"},
            {Name: "taker", Type: "address"},
            {Name: "recipient", Type: "address"},
            {Name: "sellToken", Type: "address"},
            {Name: "buyToken", Type: "address"},
            {Name: "sellAmount", Type: "uint256"},
            {Name: "buyAmount", Type: "uint256"},
            {Name: "feeAmount", Type: "uint256"},
            {Name: "expiry", Type: "uint64"},
            {Name: "slicesHash", Type: "bytes32"},
        },
    },
    PrimaryType: "RfqQuote",
    Domain: apitypes.TypedDataDomain{
        Name:              "RfqSettlement",
        Version:           "1",
        ChainId:           math.NewHexOrDecimal256(146),
        VerifyingContract: rfqSettlementAddr,
    },
    Message: apitypes.TypedDataMessage{
        "quoteId":    quoteId.Hex(),
        "taker":      quote.Taker.Hex(),
        "recipient":  quote.Recipient.Hex(),
        "sellToken":  quote.SellToken.Hex(),
        "buyToken":   quote.BuyToken.Hex(),
        "sellAmount": quote.SellAmount.String(),
        "buyAmount":  quote.BuyAmount.String(),
        "feeAmount":  quote.FeeAmount.String(),
        "expiry":     fmt.Sprintf("%d", quote.Expiry),
        "slicesHash": slicesHash.Hex(),
    },
}
domainSep, _ := td.HashStruct("EIP712Domain", td.Domain.Map())
msgHash, _   := td.HashStruct("RfqQuote", td.Message)
digest := crypto.Keccak256(append([]byte{0x19, 0x01}, append(domainSep, msgHash...)...))
sig, _ := crypto.Sign(digest, operatorPrivKey)
sig[64] += 27 // v adjustment
```

### Reference verification (on-chain)

```solidity
function verifyQuote(RfqQuote calldata quote, QuoteSlice[] calldata slices, bytes calldata operatorSig)
    external view returns (bool)
{
    bytes32 digest = _hashTypedDataV4(computeQuoteStructHash(quote, slices));
    return hasRole(OPERATOR_ROLE, _recoverSigner(digest, operatorSig));
}
```

---

## Operational expectations

### Reservations

Sources are expected to **reserve** the maker liquidity referenced in `slices[]` for the duration of `quote.expiry`, so the same depth isn't double-quoted to two takers at the same time. If the quote expires unfilled, the source releases the reservation (the CLOB's `expiry-sweeper` does this). agg does not need to do anything to release reservations — they're owned by the source.

### Replay

The `RfqSettlement` contract's `quoteConsumed[quoteId]` enforces single-fill. Sources SHOULD additionally track consumption off-chain (the CLOB persists `rfq_quote.status` in PG and watches `RfqFilled` events via `chain-bridge/src/indexer/rfq-watcher.ts`) so they can refuse to issue a duplicate `quoteId`.

### Expiry

5–10 seconds is the recommended window. Shorter is safer for the source (less stale-quote risk); longer gives the user more time to sign + broadcast. The CLOB defaults to 8s — check `clob/apps/exchange-core/src/rfq/quote-builder.ts` for the current value.

### Rate limits

Sources SHOULD rate-limit per `apiKey`. Return `RATE_LIMITED` (HTTP 429) with a `Retry-After` header. agg enforces an in-process per-source rate limit (default 100 RPS) to protect the source.

### Authentication

API key + HMAC. See the `POST /v1/rfq/quotes/request` section for the full scheme — three headers (`X-API-Key`, `X-Timestamp`, `X-Signature`) plus the canonical payload (`ts + METHOD + path + body`) signed with `sha256(plaintextSecret)` as the HMAC key. agg's HTTP client emits these; sources verify them. New sources MUST adopt the same scheme.

### Versioning

This spec is v1, tracking the CLOB's `RfqSettlement` v1. Breaking changes will bump the EIP-712 domain `version` (and this doc's filename).

---

## Reference implementations

- **Production**: the CLOB at `clob/apps/api-gateway` + `clob/apps/exchange-core/src/rfq/`.
- **Test fixture**: `agg/mock-maker` (Go; tracks the same wire shape with synthetic depth).

If you're implementing a new source, fork `mock-maker` as a starting point and replace the synthetic-curve quote builder with your own pricing logic.
