# Maker Spec (v1)

This document describes the HTTP and EIP-712 contract that an RFQ maker must implement to integrate with `agg`. It is the **public** integration surface — anyone can implement it; the aggregator does not care what runs behind it (a CLOB, a PMM, an AMM-with-quote-server, etc.).

A reference implementation lives in `/mock-maker`.

---

## Overview

A maker is an HTTP server that:

1. Publishes **indicative depth** (non-binding) on `GET /price-levels` so the aggregator can rank it cheaply.
2. Returns a **binding, signed quote** on `POST /rfq`. The signature commits the maker to fill at the quoted rate before `quoteExpiry`.

The maker holds inventory in ERC-20 tokens on Sonic mainnet and grants a standing approval of those tokens to the deployed `Settler` contract. When the taker submits the swap on-chain, `Settler` pulls from the maker via `transferFrom`.

The maker signs using EIP-712 over the `RFQTQuote` struct defined below, with the domain separator of the deployed `Settler`.

---

## HTTP API

Base URL is configured per-maker in `config/makers.json`. All requests/responses are JSON. All addresses are 0x-prefixed checksummed hex strings. All amounts are decimal strings of the integer base-unit value (e.g. `"1000000"` for 1.0 USDC).

### `GET /price-levels`

Indicative, non-binding depth. The aggregator caches the response (default TTL 10s) and uses it to rank makers before issuing RFQ requests.

**Query parameters:**

- `baseToken` (address, required): the token the taker is selling.
- `quoteToken` (address, required): the token the taker is buying.

**Response 200:**

```json
{
  "baseToken": "0x...",
  "quoteToken": "0x...",
  "levels": [
    { "baseAmount": "1000000",     "quoteAmount": "999000" },
    { "baseAmount": "10000000",    "quoteAmount": "9985000" },
    { "baseAmount": "100000000",   "quoteAmount": "99700000" }
  ],
  "timestamp": 1715000000
}
```

`levels` is a list of cumulative tiers ordered by `baseAmount` ascending. For a request of size `S`, the aggregator uses linear interpolation between adjacent tiers (or extrapolates from the last tier) to produce an indicative output.

**Response 404:** maker has no quote for this pair (e.g. token not supported). Body may be empty or `{"error": "unsupported_pair"}`.

**Response 429 / 5xx:** transient — aggregator falls back to its last cached response.

### `POST /rfq`

Binding, signed quote.

**Request body:**

```json
{
  "baseToken": "0x...",
  "quoteToken": "0x...",
  "baseTokenAmount": "1000000",
  "trader": "0x...",
  "effectiveTrader": "0x...",
  "txOrigin": "0x...",
  "chainId": 146
}
```

- `baseTokenAmount`: the exact amount the taker wants to sell. Exact-output requests (`quoteTokenAmount`) are not supported in v1.
- `trader`: the EOA that will sign the Permit2 witness. Used by the maker for risk/quote logic.
- `effectiveTrader`: the address that will receive `quoteToken`. Often equal to `trader`. Bound into the signature.
- `txOrigin`: optional. If set, the `Settler` will require `tx.origin == txOrigin` at fill time. Pass the relayer's signer address (the txmill submitter address) here. Pass `0x000...000` to disable binding.
- `chainId`: must be `146` for Sonic mainnet.

**Response 200:**

```json
{
  "quote": {
    "pool": "0x...",
    "externalAccount": "0x...",
    "trader": "0x...",
    "effectiveTrader": "0x...",
    "baseToken": "0x...",
    "quoteToken": "0x...",
    "effectiveBaseTokenAmount": "1000000",
    "maxBaseTokenAmount": "1000000",
    "maxQuoteTokenAmount": "999000",
    "quoteExpiry": 1715000005,
    "nonce": "12345",
    "txOrigin": "0x..."
  },
  "signature": "0x..."
}
```

- `pool`: maker contract / pool identifier. For a non-pool maker, set to the maker's address.
- `externalAccount`: address that holds inventory (often equal to `pool`). The Settler pulls from this address.
- `effectiveBaseTokenAmount`: the size the taker is committing to fill. Equal to the request's `baseTokenAmount` in v1 (no partial fills yet, but the field is reserved).
- `maxBaseTokenAmount` / `maxQuoteTokenAmount`: the maker's commitment. Settler enforces `effective ≤ max` so partial fills can be added later without a contract change.
- `quoteExpiry`: unix seconds. Recommended 3-10 seconds in the future.
- `nonce`: a 256-bit unsigned integer the maker has not used before. Maker must never reuse a nonce; Settler tracks them in a bitmap.
- `signature`: 65-byte EIP-712 signature over the struct above. See "Signature" below.

**Response 4xx:**

```json
{ "error": "insufficient_inventory" }
```

Reason codes (non-exhaustive): `unsupported_pair`, `amount_too_small`, `amount_too_large`, `insufficient_inventory`, `invalid_chain`, `rate_limited`. The aggregator treats any non-200 as "no quote from this maker" and falls through to the next.

**Response 5xx:** aggregator drops this maker for the current request and counts it against the maker's reliability score.

**Latency budget:** aggregator imposes a 500ms hard deadline. Late responses are dropped.

---

## EIP-712

### Domain

```
EIP712Domain {
  string  name              = "CloveSettler";
  string  version           = "1";
  uint256 chainId           = 146;
  address verifyingContract = <deployed Settler address>;
}
```

### Type

```solidity
struct RFQTQuote {
  address pool;
  address externalAccount;
  address trader;
  address effectiveTrader;
  address baseToken;
  address quoteToken;
  uint256 effectiveBaseTokenAmount;
  uint256 maxBaseTokenAmount;
  uint256 maxQuoteTokenAmount;
  uint256 quoteExpiry;
  uint256 nonce;
  address txOrigin;
}
```

EIP-712 typehash:

```
keccak256("RFQTQuote(address pool,address externalAccount,address trader,address effectiveTrader,address baseToken,address quoteToken,uint256 effectiveBaseTokenAmount,uint256 maxBaseTokenAmount,uint256 maxQuoteTokenAmount,uint256 quoteExpiry,uint256 nonce,address txOrigin)")
```

### Signature

The maker signs `keccak256(0x1901 || domainSeparator || hashStruct(quote))` with `secp256k1` and returns the 65-byte `(r, s, v)` packed signature.

Settler recovers the signer with `ecrecover` and requires it equals the maker address registered for `pool`. (Maker registry lives in the Settler in v1; can be moved off-chain later.)

### Reference signing snippet (Go)

```go
import "github.com/ethereum/go-ethereum/signer/core/apitypes"

td := apitypes.TypedData{
    Types: apitypes.Types{
        "EIP712Domain": []apitypes.Type{
            {Name: "name", Type: "string"},
            {Name: "version", Type: "string"},
            {Name: "chainId", Type: "uint256"},
            {Name: "verifyingContract", Type: "address"},
        },
        "RFQTQuote": []apitypes.Type{
            {Name: "pool", Type: "address"},
            {Name: "externalAccount", Type: "address"},
            // ... full field list
        },
    },
    PrimaryType: "RFQTQuote",
    Domain: apitypes.TypedDataDomain{
        Name:              "CloveSettler",
        Version:           "1",
        ChainId:           math.NewHexOrDecimal256(146),
        VerifyingContract: settlerAddr,
    },
    Message: apitypes.TypedDataMessage{ /* ... */ },
}
digest, _ := td.HashStruct(td.PrimaryType, td.Message)
// sign digest with maker key
```

### Reference verification snippet (Solidity)

```solidity
bytes32 hashStruct = keccak256(abi.encode(
    RFQT_QUOTE_TYPEHASH,
    quote.pool,
    quote.externalAccount,
    quote.trader,
    quote.effectiveTrader,
    quote.baseToken,
    quote.quoteToken,
    quote.effectiveBaseTokenAmount,
    quote.maxBaseTokenAmount,
    quote.maxQuoteTokenAmount,
    quote.quoteExpiry,
    quote.nonce,
    quote.txOrigin
));
bytes32 digest = keccak256(abi.encodePacked("\x19\x01", DOMAIN_SEPARATOR, hashStruct));
address signer = ECDSA.recover(digest, signature);
require(signer == makerOf(quote.pool), "bad-sig");
```

---

## Operational expectations

### Inventory

- The maker MUST hold sufficient `quoteToken` at `externalAccount` to honor `maxQuoteTokenAmount`.
- The maker MUST grant ERC-20 `approve(Settler, type(uint256).max)` on every token it quotes. The aggregator does not retry on insufficient allowance — it treats the failure as a maker fault.

### Nonces

- Each `nonce` MUST be unique per-maker, forever. Sequential is fine; random 64-bit is fine; UUIDs cast to uint256 are fine. Reuse causes the on-chain fill to revert.
- Settler stores used nonces in a `mapping(address => mapping(uint256 => uint256))` bitmap (one slot per 256 nonces, indexed by `nonce >> 8`).

### Expiry

- Recommended 3-10 seconds. Shorter is safer for the maker (less stale-quote risk); longer gives the taker more time to sign.
- The aggregator includes the maker's `quoteExpiry` in its own response timeout. If `quoteExpiry < now + 1s` when the taker calls `/swap`, the aggregator rejects with `quote_expired`.

### Rate limits

- Makers MAY rate-limit by `trader` address. Return `429` with a `Retry-After` header.
- Aggregator enforces an in-process rate limit per maker (default 100 RPS) to protect the maker.

### Authentication

- v1: none. Makers identify the aggregator by source IP / shared secret in a header (configurable via `makers.json` extension fields, not part of v1 spec).
- v2: mTLS or a signed request from a registered aggregator key. Out of scope here.

### Versioning

- This spec is v1. Breaking changes will bump the EIP-712 domain `version` (and the doc filename).

---

## Test vectors

To be added by the contract test suite (issue: `Settler test suite`). Expected: a minimum of 5 (quote, signature, expected-digest) triples a maker can use to validate its signing implementation.

---

## Reference implementation

`/mock-maker` is a complete reference. New makers can fork it as a starting point.
