# agg

Open-source RFQ swap aggregator on Sonic mainnet (chain id 146). Built as a reference integration for [Clove's CLOB](https://github.com/Clove-Labs/clob).

## What this is

`agg` is a minimal, end-to-end aggregator stack:

- A Go backend that fans out quote requests to one or more RFQ sources in parallel and returns the best signed envelope to the frontend.
- A Next.js frontend that lets the user approve, sign, and submit the on-chain swap themselves (the on-chain `RfqSettlement` requires `msg.sender == quote.taker` — no relayer in v1).
- A reference mock source (`mock-maker`) so the whole stack runs end-to-end without the full CLOB attached.

The on-chain settlement contract is the CLOB's `RfqSettlement.sol` — agg does not deploy its own. The integration surface every source must implement lives in `docs/MAKER_SPEC.md`.

## Layout

```
agg/
  backend/       Go. /quote and /quote/:id endpoints. Module: github.com/clove-labs/agg/backend
  frontend/      Next.js + wagmi/viem. Single-page swap UI.
  mock-maker/    Go. Reference impl of MAKER_SPEC. Module: github.com/clove-labs/agg/mock-maker
  docs/          ARCHITECTURE.md, MAKER_SPEC.md
  config/        tokens.json, sources.json, contracts.json
```

(No `contracts/` directory — agg consumes the CLOB's deployed `RfqSettlement` instead of shipping its own.)

## Quickstart

Not implemented yet — track progress in the issues. Once landed, `make e2e` from the repo root runs the full stack against a local Sonic fork.

## Status

Planning phase. The open issues describe the work in dependency order. Other agents pick them up.

## License

MIT.
