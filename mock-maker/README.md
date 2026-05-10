# mock-maker

Reference implementation of `docs/MAKER_SPEC.md`. Mimics the CLOB's gateway: serves `POST /v1/quotes/request` with operator-signed `RfqSignedEnvelope` responses against a synthetic constant-product curve. Holds a hot operator key + per-quote nonce state.

Module: `github.com/clove-labs/agg/mock-maker`.

Used to E2E-test the full aggregator stack without spinning up the full CLOB (NATS + Redis + PG + matching engine).

Skeleton only — implementation is tracked in the open issues.
