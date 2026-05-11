# frontend

Next.js + wagmi/viem. Single-page swap UI:

1. Pick market + side + size.
2. Get a signed quote envelope from the backend.
3. Approve the `RfqSettlement` contract to spend `sellToken` (one tx, once per token per wallet).
4. Submit `settleRfqQuote(quote, slices, signature)` (one tx per swap).
5. Poll for the receipt.

Token list comes from `../config/tokens.json`. `RfqSettlement` address comes from `../config/contracts.json`. Backend URL from env.

## Run

```bash
cd frontend
bun install
bun run dev   # http://localhost:3000
```

The dev server expects the agg backend at `NEXT_PUBLIC_BACKEND_URL` (default `http://localhost:8080`) and an RPC at `NEXT_PUBLIC_SONIC_RPC` (default `https://rpc.soniclabs.com`). Setting `NEXT_PUBLIC_CHAIN_ID=31337` switches the UI to a local-anvil profile.

Env vars (all `NEXT_PUBLIC_*` so Next.js inlines them at build time):

| var | default | notes |
| --- | --- | --- |
| `NEXT_PUBLIC_BACKEND_URL` | `http://localhost:8080` | Aggregator backend (POST `/quote`, GET `/quote/:id`, POST `/quote/:id/submitted`). |
| `NEXT_PUBLIC_SONIC_RPC` | `https://rpc.soniclabs.com` | Public RPC used by viem for reads + tx broadcast. |
| `NEXT_PUBLIC_CHAIN_ID` | `146` | `31337` for the local anvil profile; anything else falls back to Sonic mainnet. |

## State machine

The single-page UI walks the user through:

```
idle → quoting → quote-shown → checking-allowance → approving? → ready-to-settle → submitting → polling → done | error
```

- `quoting` is debounced (300ms) on the market / side / quantity / taker inputs. Stale responses for inputs that have since changed are dropped.
- `checking-allowance` reads `allowance(taker, RfqSettlement)` for the quote's `sellToken`. If `< sellAmount` the panel surfaces an `Approve` button (max approval).
- `submitting` builds calldata for `RfqSettlement.settleRfqQuote(quote, slices, signature)` using viem's `encodeFunctionData` over the vendored ABI subset (`src/contracts/rfqSettlement.ts`). The user's wallet sends the tx; agg never holds a key.
- `polling` posts the tx hash to `POST /quote/:id/submitted` and then polls `GET /quote/:id` every 1s until the cache flips to `consumed` / `expired` or the on-chain receipt arrives.

Error banners map the documented backend codes to user-facing copy: `NO_QUOTE`, `NO_SOURCE`, `QUOTE_EXPIRED`, `UNKNOWN_QUOTE`, `UNAUTHORIZED`, plus wallet-side `USER_REJECTED` / `TX_REVERTED`.

## Type-check / build

```bash
bun run type-check
bun run build
```
