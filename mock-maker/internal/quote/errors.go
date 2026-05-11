package quote

import "errors"

// Typed errors surfaced by the builder. The HTTP layer (#7) maps these to the
// MAKER_SPEC error codes — see docs/MAKER_SPEC.md § "Response 4xx".
var (
	// ErrUnsupportedMarket: marketId is not in the loaded curves config.
	// HTTP layer renders as 422 `unsupported_pair`.
	ErrUnsupportedMarket = errors.New("unsupported market")

	// ErrInsufficientLiquidity: the requested quantity would push the
	// post-fill mid more than MaxSlippageBps away from the pre-fill mid.
	// HTTP layer renders as 422 `RFQ_INSUFFICIENT_LIQUIDITY`.
	ErrInsufficientLiquidity = errors.New("insufficient liquidity")

	// ErrInvalidRequest: quantity <= 0, missing side, etc.
	// HTTP layer renders as 400.
	ErrInvalidRequest = errors.New("invalid request")
)
