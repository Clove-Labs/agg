# backend

Go HTTP service (Echo). Exposes `POST /quote` (fan-out RFQ to all configured sources, return best signed envelope) and `GET /quote/:id` (status lookup).

Module: `github.com/clove-labs/agg/backend`.

The backend does NOT submit on-chain transactions. The user's wallet does that — see `../docs/ARCHITECTURE.md` § "End-to-end swap flow" for why.

Skeleton only — implementation is tracked in the open issues.
