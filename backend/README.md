# backend

Go HTTP service (Echo). Exposes `POST /quote` (fan-out RFQ to all configured sources, return best signed envelope) and `GET /quote/:id` (status lookup).

Module: `github.com/clove-labs/agg/backend`.

The backend does NOT submit on-chain transactions. The user's wallet does that — see `../docs/ARCHITECTURE.md` § "End-to-end swap flow" for why.

## Status

Skeleton ([#9](https://github.com/Clove-Labs/agg/issues/9)) — boots Echo on `BACKEND_HTTP_ADDR`, loads `tokens.json` / `sources.json` / `contracts.json` from `BACKEND_CONFIG_DIR`, resolves each source's API key + secret from the env-var names declared in `sources.json`, and exposes `/healthz` + `/readyz`. `/readyz` probes every configured source's `/healthz` — a single sick source flips the whole service to `503`.

The Source interface and HTTP client ([#10](https://github.com/Clove-Labs/agg/issues/10)), `POST /quote` ([#11](https://github.com/Clove-Labs/agg/issues/11)), and `GET /quote/:id` + `POST /quote/:id/submitted` ([#13](https://github.com/Clove-Labs/agg/issues/13)) layer on top of this skeleton.

## Run

From the repo root:

```bash
make run-backend
```

Env vars:

| var | default | notes |
| --- | --- | --- |
| `BACKEND_HTTP_ADDR` | `:8080` | Echo listen address. |
| `BACKEND_CONFIG_DIR` | `./config` | Directory containing `tokens.json`, `sources.json`, `contracts.json`. |
| `BACKEND_CHAIN_ID` | `146` | Active chain id; matched against `contracts.json` keys. |

The backend additionally requires every env var declared in `sources.json` (`apiKeyEnv`, `apiSecretEnv` for each entry). Missing or empty secrets fail Load — the process refuses to boot.

## Test

```bash
make test-backend
```
