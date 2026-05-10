# config

- `tokens.json` — token list (symbol, address, decimals). Consumed by both backend and frontend at boot.
- `sources.json` — RFQ source registry. Consumed by the backend.
- `contracts.json` — deployed `RfqSettlement` / `AccountLedger` / `Vault` addresses keyed by chain id. Consumed by frontend (for the on-chain swap tx) and by backend (for sanity checks).

All files are JSON. Schemas documented in `../docs/ARCHITECTURE.md` § Configuration.

The `*.example.json` siblings show realistic fully-populated examples — copy-and-edit when wiring a new environment.
