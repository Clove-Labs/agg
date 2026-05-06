# agg

Open-source RFQ swap aggregator on Sonic mainnet (chain id 146). Built as a reference integration for Clove's RFQ-compatible CLOB.

## What this is

`agg` is a minimal, end-to-end aggregator stack:

- A settlement contract that fills EIP-712 maker quotes against Permit2-authorized takers.
- A Go backend that fans out RFQ requests to one or more makers in parallel and submits the winning trade on-chain via [txmill](https://github.com/Clove-Labs/txmill).
- A Next.js frontend with a single swap UI.
- A reference mock maker so the whole stack runs end-to-end without a real CLOB attached.

The maker interface (`docs/MAKER_SPEC.md`) is the integration seam: any RFQ-compatible CLOB or PMM that implements two HTTP endpoints can plug in.

## Layout

```
agg/
  contracts/     Foundry. Settler.sol + tests + deploy scripts.
  backend/       Go. /quote and /swap endpoints. Module: github.com/clove-labs/agg/backend
  frontend/      Next.js + wagmi/viem. Single-page swap UI.
  mock-maker/    Go. Reference impl of MAKER_SPEC. Module: github.com/clove-labs/agg/mock-maker
  docs/          ARCHITECTURE.md, MAKER_SPEC.md, RUNBOOK.md
  config/        tokens.json, makers.json
```

## Quickstart

Not implemented yet — track progress in the issues. Once landed, `make e2e` from the repo root runs the full stack against a local Sonic fork.

## Status

Planning phase. The 18 open issues describe the work in dependency order. Other agents pick them up.

## License

MIT.
