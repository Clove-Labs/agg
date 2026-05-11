# Architecture

`agg` is an open-source RFQ-style swap aggregator on Sonic mainnet (chain id 146). It exists as a working test bench and reference integration for [Clove's CLOB](https://github.com/Clove-Labs/clob), which exposes an RFQ endpoint that walks its own orderbook and returns operator-signed quotes settleable on-chain via `RfqSettlement.sol`.

This document is the authoritative design. Issues describe the work; this doc describes the result.

## Goals

- A user can swap one ERC-20 for another on Sonic mainnet through a minimal UI. They (a) approve `RfqSettlement` to spend their `sellToken` once, (b) request a quote, (c) submit one tx that calls `settleRfqQuote(...)`.
- Quotes come from one or more **RFQ sources** that conform to `docs/MAKER_SPEC.md`. The CLOB is the canonical source; `mock-maker` is a reference implementation that lets us E2E-test without the full CLOB stack.
- The aggregator layer is deliberately thin — its job is to fan out quote requests, pick the best, and hand the user a ready-to-submit transaction. Settlement, signing, and inventory are owned by the source.

## Non-goals (v1)

- No AMM routing. We don't read Sonic AMM pools.
- No multi-hop. Each quote is one source, one trade, one settlement.
- No cross-chain. Sonic only.
- No relayer / gasless. The on-chain `RfqSettlement` enforces `msg.sender == quote.taker`, so the user submits the tx themselves. (Discussed under "deferred" below.)
- No solver competition / Dutch auctions.
- No on-chain orderbook adapter. The CLOB matches off-chain and emits a single signed quote per request.

## Industry pattern this implements

CLOB-as-RFQ-source. The matching engine (the "operator") walks its own orderbook, reserves N maker orders against the taker's request, and signs an EIP-712 envelope binding the multi-maker fill into one atomic settlement. Closest references in the industry: 0x v4 RFQ-T (operator/maker server returns a signed `RfqOrder`), Hashflow PMM (single signed quote per request), Bebop PMM. We do not implement the Hashflow per-maker model — the CLOB is one logical source from agg's POV, even though it slices internally across many resting maker orders.

Authoritative source for the integration shape is the CLOB itself:

- Wire types: `clob/packages/types/src/types/rfq.ts`
- HTTP route: `clob/apps/api-gateway/src/routes/rfq.routes.ts` + `controllers/rfq.controller.ts`
- Quote builder + signer: `clob/apps/exchange-core/src/rfq/`
- Settlement contract: `clob/contracts/src/v2/RfqSettlement.sol`

## Components

```
                 ┌─────────────┐
                 │  Frontend   │   Next.js, wagmi/viem
                 │  (browser)  │   - pick market + side + size
                 └──────┬──────┘   - approve sellToken once
                        │ HTTPS    - sign + send settleRfqQuote tx
                  ┌─────▼─────┐
                  │  Backend  │   Go, Echo
                  │ aggregator│   - POST /quote   (fan-out RFQ sources)
                  └─┬─────────┘   - GET /quote/:id (lookup)
            HTTPS  │
        ┌──────────┘    (parallel)
   ┌────▼─────┐  ┌──────────┐  ┌──────────┐
   │ CLOB RFQ │  │ Mock-mkr │  │   ...    │   each source implements
   │ /v1/...  │  │ (test)   │  │          │   docs/MAKER_SPEC.md
   └────┬─────┘  └──────────┘  └──────────┘
        │ signs
        ▼
   ┌──────────────────────────────────────┐
   │  RfqSettlement.sol on Sonic mainnet  │
   │  verifies operator sig, pulls taker, │
   │  routes per-slice maker proceeds     │
   └──────────────────────────────────────┘
```

Each box is a separate process / contract / package, deployed independently.

## End-to-end swap flow

1. User picks `marketId` (e.g. `WETH-USDC`), `side` (buy/sell), and `quantity` (in base units) in the frontend.
2. Frontend calls `POST /quote` on the backend with `{marketId, side, quantity, takerWallet, recipient?}`.
3. Backend reads `config/sources.json`, calls each source's `POST /v1/quotes/request` in parallel with a 2s deadline (matching the CLOB's gateway-side NATS RPC budget).
4. Backend picks the response with the best output for the taker. (If `side="sell"`, max `quote.buyAmount`; if `side="buy"`, min `quote.sellAmount`.) Tie-break by source name.
5. Backend caches the chosen `RfqSignedEnvelope` in memory keyed by an internal `id` (UUID), TTL = `min(quote.expiry - now - 1s, 30s)`. Returns to the frontend:
   - `id` (the agg-side handle)
   - `sourceName`
   - The full `RfqSignedEnvelopeWire` returned by the source (quote, slices, signature, eip712Domain) — pass-through, no rewriting.
6. Frontend checks the user's ERC-20 allowance to `RfqSettlement`. If `< quote.sellAmount`, prompts for `approve(rfqSettlement, max)` first (one tx, once per token per wallet).
7. Frontend builds the `settleRfqQuote(quote, slices, signature)` calldata using the envelope and sends the tx via wagmi/viem. The user is the `tx.from`. Wallet handles gas.
8. Frontend polls for the receipt; on `RfqFilled` event, success.

There is **no** `/swap` POST endpoint in v1 — the backend doesn't relay. The agg backend's job ends at returning the signed envelope; the user owns the on-chain submission.

(A `GET /quote/:id` endpoint exists for status lookup — it returns the cached envelope, marked `submitted` if the frontend reports it has been sent.)

## Settlement contract

We do **not** deploy our own settlement contract. The CLOB ships `RfqSettlement.sol` and operates the deployment.

- Source: `clob/contracts/src/v2/RfqSettlement.sol`
- Local addresses (anvil): `clob/contracts/deployments/local.json` → `rfqSettlement`, `accountLedger`, `vault`.
- Sonic mainnet addresses: TODO — fill in once CLOB ships. Tracked as an open agg issue.
- EIP-712 domain: `name="RfqSettlement", version="1", chainId=146, verifyingContract=<rfqSettlement>`.
- Entry point: `settleRfqQuote(RfqQuote, QuoteSlice[], bytes operatorSig)`.
- Replay protection: `mapping(bytes32 quoteId => bool) quoteConsumed`.
- Auth: caller must equal `quote.taker` (`RfqSettlement.sol:214`). Signature must be from an account holding `OPERATOR_ROLE`.
- Token flow: `RfqSettlement.transferFrom(taker, self, sellAmount)` → routes per-slice `inputAmount` to `vault.deposit(...)` for each maker's `proceedsReceiver`, plus `feeAmount` to `feeCollector` → calls `accountLedger.settleRfqFill(maker, buyToken, outputAmount, recipient, orderId)` per slice to credit the taker.

The taker holds a standing ERC-20 approval to `RfqSettlement` for each `sellToken` they swap. One approval per token per wallet.

### EIP-712 schema (mirror, do not redefine)

The schema lives in `clob/packages/types/src/types/rfq.ts` and the typehashes live in `RfqSettlement.sol`. agg consumes them as-is. See `docs/MAKER_SPEC.md` for the canonical struct definitions and the `slicesHash` derivation rule.

## Aggregator backend

Go module `github.com/clove-labs/agg/backend`. HTTP server (Echo). Stateless except for an in-memory quote cache (TTL = `quote.expiry`).

### Endpoints

- `POST /quote` — fan-out RFQ to configured sources, return best.
- `GET /quote/:id` — return the cached envelope. Optional `?status=submitted` to mark it as in-flight.
- `GET /healthz`, `GET /readyz`.

Request/response shapes documented in the issues that build them.

### Source registry

Driven by `config/sources.json`. Each entry: `{name, baseUrl, marketIds[], apiKeyEnv, apiSecretEnv}`. The agg authenticates to each source using API-key + HMAC (matching the CLOB's `apiKey` auth model — see `clob/apps/api-gateway/src/middleware/auth.middleware.ts`). Secrets are read from env vars named in the entry, never hardcoded.

### Source interface

Go interface a source integration implements:

```go
type Source interface {
    Name() string
    SupportedMarkets() []string
    RequestQuote(ctx context.Context, req QuoteRequest) (*RfqSignedEnvelope, error)
    GetQuote(ctx context.Context, quoteId string) (*RfqQuoteStatus, error)
}
```

Default implementation calls the CLOB's gateway over HTTP (`POST /v1/quotes/request`, `GET /v1/quotes/:id`). Long-term, this will use the Go SDK at `clob/sdk-go/clove/` once it grows RFQ wrappers (tracked as an upstream issue in the CLOB repo).

### No submitter

v1 has no on-chain submission path in the backend. The user submits. Consequently:

- No txmill integration in v1.
- No relayer signer pool / treasury / gas top-up.
- The backend never holds a private key.

A future v2 can add gasless via either (a) a CLOB-side contract change to relax the `taker == msg.sender` check for operator-signed envelopes, or (b) ERC-4337 smart accounts on the user side. Both are out of scope.

## Mock source (formerly "mock-maker")

Go module `github.com/clove-labs/agg/mock-maker`. Implements the same wire surface as the CLOB's gateway (a strict subset of `MAKER_SPEC.md`):

- `POST /v1/quotes/request` — accepts a `RfqQuoteRequestWire`, returns a `RfqSignedEnvelopeWire`.
- `GET /v1/quotes/:id` — returns the cached envelope + status.
- API-key auth via static config.

Internally the mock builds a `RfqQuote + QuoteSlice[]` from a synthetic constant-product curve, signs with a hot operator key from env, and persists nonce + quoteId state to a JSON file so restarts don't reuse them.

The mock-maker is the integration test fixture. It is **not** a market maker — no hedging, no price discovery, infinite synthetic depth. It exists so the rest of the stack works without the CLOB.

## Frontend

Next.js + wagmi/viem. Single page. State machine:

```
idle → quoting → quote-shown → checking-allowance → approving? → submitting → polling → done | error
```

Token list comes from `config/tokens.json` (build-time import). Market list is implicit in the source registry — the frontend asks the backend for `GET /markets` (which collates `SupportedMarkets()` across all sources). Sonic chain config hardcoded (chain id 146, RPC URL from env).

Gas is paid by the user's wallet. The frontend does NOT need to know about `RfqSettlement`'s ABI in detail — the backend returns the envelope, the frontend uses viem's `encodeFunctionData` over the vendored ABI to build the calldata.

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

Consumed by frontend (token select, decimals) and backend (logging, validation). Empty in v1; user provides addresses.

### `config/sources.json`

```json
[
  {
    "name": "clob-beta",
    "baseUrl": "https://system-us-east-2.apisrv.beta.api.clove.trade",
    "marketIds": ["WETH-USDC"],
    "apiKeyEnv": "CLOB_API_KEY",
    "apiSecretEnv": "CLOB_API_SECRET",
    "healthCheckPath": "/health"
  },
  {
    "name": "mock",
    "baseUrl": "http://localhost:8081",
    "marketIds": ["MOCK-USDC"],
    "apiKeyEnv": "MOCK_API_KEY",
    "apiSecretEnv": "MOCK_API_SECRET"
  }
]
```

`clob-beta` is the canonical RFQ source — the production CLOB gateway documented in the CLOVE RFQ market maker guide. `mock` is a local-dev fixture (the `mock-maker` binary in this repo). Both speak the same wire shape; the only differences are the health-probe path (CLOB exposes `/health`, mock uses the legacy `/healthz` default) and the supported markets each advertises. New markets the CLOB ships need to be added to the `marketIds` array here; agg short-circuits any market not advertised.

### `config/contracts.json`

```json
{
  "146": {
    "rfqSettlement": "0x...",
    "accountLedger": "0x...",
    "vault": "0x..."
  },
  "31337": {
    "rfqSettlement": "0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f",
    "accountLedger": "0xDd3cfb316fB130DbC09A0f2091983A4C2d204dD8",
    "vault": "0xD449B330ABDCF705F568560Baa838c4cae399C9d"
  }
}
```

Indexed by chain id. Sonic mainnet (146) addresses TBD; local-anvil (31337) addresses copied from `clob/contracts/deployments/local.json`.

## Security notes

- **No funds custody.** The agg backend holds nothing — no private keys, no token balances. Failure modes are limited to "wrong quote returned" or "stale quote returned"; the on-chain `RfqSettlement` rejects expired or already-consumed quotes.
- **API-key handling.** Source API keys live in env vars. The backend never logs them. The frontend never sees them.
- **Quote staleness.** The backend's cache TTL is bounded by `quote.expiry - 1s`. The frontend gets a countdown; if the user takes too long, the quote expires and they re-request.
- **Replay.** `RfqSettlement` enforces per-`quoteId` consumption. The CLOB also tracks this off-chain. The agg can replay-submit a quote (it'll fail), but it can't double-fill.
- **Operator key compromise.** Out of agg's threat model — that's the CLOB's problem. agg trusts whatever the CLOB signs.

## Sonic-specific

- Chain ID: `146`.
- Native asset: `S`.
- RPC: `https://rpc.soniclabs.com` (or any maintained alt).
- Explorer: `https://sonicscan.org`.
- `RfqSettlement` mainnet address: TBD (open agg issue tracks it).

## Out-of-scope (deferred, with rationale)

- **Multi-hop routing.** Adds complexity to settlement. Not needed for the demo.
- **Permit2.** The CLOB's `RfqSettlement` doesn't use Permit2. Adding a Permit2 wrapper on top is possible but provides no UX win without also relaxing `taker == msg.sender`.
- **Gasless / relayer.** Blocked on a CLOB contract change. File a CLOB-side issue if/when it becomes a priority.
- **Solver competition / batch auctions.** Different settlement shape entirely.
- **AMM fallback.** Out of scope by design — this project tests the RFQ path.
- **Multi-source aggregation in production.** v1 ships with the multi-source code path but only one real source (CLOB) plus the mock. Adding more sources is config-only.

## Glossary

- **RFQ:** request for quote. agg asks a source for a binding, signed price.
- **Source:** an entity that signs quotes. The CLOB is one; the mock-maker is another. (We avoid "maker" as the noun for the source because the CLOB is *not* a maker — it operates a book of N makers and signs as the operator on their behalf.)
- **Operator:** the account that holds `OPERATOR_ROLE` on `RfqSettlement` and signs `RfqQuote` envelopes. For the CLOB, this is the matching engine's signing key.
- **Maker (in QuoteSlice):** an actual liquidity provider whose resting order was sliced into the fill. Their address appears in `slice.maker`. agg never talks to makers directly.
- **Taker:** the user requesting the swap. Bound into `quote.taker`; must equal `msg.sender` at settlement.
- **Slice:** one piece of a multi-maker fill. A `QuoteSlice[]` of length N means the taker's `sellAmount` was satisfied by N resting orders inside the source.
