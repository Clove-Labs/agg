# frontend

Next.js + wagmi/viem. Single-page swap UI:

1. Pick market + side + size.
2. Get a signed quote envelope from the backend.
3. Approve the `RfqSettlement` contract to spend `sellToken` (one tx, once per token per wallet).
4. Submit `settleRfqQuote(quote, slices, signature)` (one tx per swap).
5. Poll for the receipt.

Token list comes from `../config/tokens.json`. `RfqSettlement` address comes from `../config/contracts.json`. Backend URL from env.

Skeleton only — implementation is tracked in the open issues.
