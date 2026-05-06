# Contributing

## Workflow

Work is tracked as GitHub issues. Each issue is independently shippable. One PR closes one issue. Don't bundle.

1. Pick an unblocked issue (no open `blocked by` deps).
2. Comment on the issue to claim it.
3. Branch: `feat/<issue-number>-short-slug` or `fix/...`.
4. Open a PR that closes the issue (`Closes #N` in the body).
5. Acceptance criteria in the issue must all pass before merge.

## Source of truth

- `docs/ARCHITECTURE.md` — overall design.
- `docs/MAKER_SPEC.md` — the public maker integration contract. Don't change without a design discussion.
- The issues — the work.

If a doc and an issue disagree, fix the doc in the same PR.

## Code style

- Go: standard `gofmt` + `golangci-lint`. Module paths under `github.com/clove-labs/agg/...`.
- Solidity: Foundry default (`forge fmt`).
- TypeScript: project config; prefer `viem` over `ethers`.

Don't introduce unrelated refactors. Don't add abstractions for hypothetical future work. Trust your reviewer to ask if more is wanted.

## Commits

Conventional commits not required, but keep messages descriptive. One logical change per commit where reasonable.
