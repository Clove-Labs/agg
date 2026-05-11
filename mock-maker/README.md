# mock-maker

Reference implementation of `docs/MAKER_SPEC.md`. Mimics the CLOB's gateway: serves `POST /v1/quotes/request` with operator-signed `RfqSignedEnvelope` responses against a synthetic constant-product curve. Holds a hot operator key + per-quote nonce state.

Module: `github.com/clove-labs/agg/mock-maker`.

Used to E2E-test the full aggregator stack without spinning up the full CLOB (NATS + Redis + PG + matching engine).

## Status

Skeleton ([#5](https://github.com/Clove-Labs/agg/issues/5)) — boots Echo on `MOCK_MAKER_HTTP_ADDR`, exposes `/healthz` + `/readyz`, decodes the operator key on startup, structured JSON logs via `log/slog`, graceful shutdown on SIGTERM.

The quote engine ([#6](https://github.com/Clove-Labs/agg/issues/6)), `POST /v1/quotes/request` ([#7](https://github.com/Clove-Labs/agg/issues/7)), and quote-state lookup ([#8](https://github.com/Clove-Labs/agg/issues/8)) are added on top of this skeleton.

## Run

From the repo root:

```bash
make run-mock-maker
```

Required env vars:

| var | default | notes |
| --- | --- | --- |
| `MOCK_MAKER_HTTP_ADDR` | `:8081` | Echo listen address. |
| `MOCK_MAKER_OPERATOR_PRIVATE_KEY` | — | 0x-prefixed secp256k1 hex; must hold `OPERATOR_ROLE` on the configured `RfqSettlement`. |
| `MOCK_MAKER_RFQ_SETTLEMENT_ADDR` | — | Deployed `RfqSettlement.sol` address. |
| `MOCK_MAKER_CHAIN_ID` | — | EIP-712 domain `chainId`. Use `146` for Sonic, `31337` for local anvil. |
| `MOCK_MAKER_CURVES_FILE` | — | JSON file with the synthetic curve definitions (#6 parses it). |
| `MOCK_MAKER_API_KEY` | — | Static API key the aggregator presents in `X-CLOVE-KEY`. |
| `MOCK_MAKER_API_SECRET` | — | HMAC secret for `X-CLOVE-SIG` verification. |
| `MOCK_MAKER_STATE_FILE` | `./mock-maker-state.json` | Persisted quote store (#8). |

The process refuses to start if any required var is missing or unparsable; the error message lists every problem at once.

## Test

```bash
make test-mock-maker
```
