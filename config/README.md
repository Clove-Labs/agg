# config

- `tokens.json` — token list (symbol, address, decimals). Consumed by both backend and frontend at boot.
- `sources.json` — RFQ source registry. Consumed by the backend.
- `contracts.json` — deployed `RfqSettlement` / `AccountLedger` / `Vault` addresses keyed by chain id. Consumed by frontend (for the on-chain swap tx) and by backend (for sanity checks).

All files are JSON. Schemas documented in `../docs/ARCHITECTURE.md` § Configuration.

The `*.example.json` siblings show realistic fully-populated examples — copy-and-edit when wiring a new environment.

## Source credentials

`sources.json` ships with two entries:

- **`clob-beta`** — the canonical RFQ source at `https://system-us-east-2.apisrv.beta.api.clove.trade`. Requires `CLOB_API_KEY` + `CLOB_API_SECRET` to be set; without them the backend refuses to boot.
- **`mock`** — the local-dev fixture at `http://localhost:8081`. Requires `MOCK_API_KEY` + `MOCK_API_SECRET` (any non-empty values — the mock-maker verifies them but the values are not validated against an external registry).

For a CLOB-only deployment, remove the `mock` entry. For a mock-only local dev run, remove the `clob-beta` entry. The backend probes each source's `healthCheckPath` on `/readyz`; the CLOB uses `/health` while the mock uses the default `/healthz`.

## Contracts

`contracts.json` is hand-edited for now. The CLOB also exposes the deployed addresses at `GET /v1/contracts` (auth required) — populate `contracts.json["146"].rfqSettlement` with the address that endpoint returns before pointing the frontend at Sonic mainnet, otherwise `settleRfqQuote` calls revert at the zero address.
