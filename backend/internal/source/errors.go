package source

import "errors"

// Typed errors surfaced by every Source implementation. The fan-out layer
// (#11) folds these into the per-source `details` map of a NO_QUOTE
// response; #13's status endpoint surfaces them on the GET path.
var (
	// ErrInsufficientLiquidity: source returned RFQ_INSUFFICIENT_LIQUIDITY.
	ErrInsufficientLiquidity = errors.New("source: insufficient liquidity")

	// ErrUnsupportedMarket: source returned unsupported_pair (or the agg
	// short-circuits because the source doesn't advertise the marketId).
	ErrUnsupportedMarket = errors.New("source: unsupported market")

	// ErrUnauthorized: 401 / 403 from the source. The api key + secret in
	// config/sources.json must be wrong, or the source's clock is skewed.
	ErrUnauthorized = errors.New("source: unauthorized")

	// ErrRateLimited: 429. Caller should back off; the agg-side limiter
	// will pick this up.
	ErrRateLimited = errors.New("source: rate limited")

	// ErrInternal: any 5xx the source emits (NO_RESPONDERS, INTERNAL,
	// TEMPORARILY_UNAVAILABLE).
	ErrInternal = errors.New("source: internal")

	// ErrTimeout: the per-source deadline elapsed before the source
	// answered. Set by the HTTP client when the request context expires.
	ErrTimeout = errors.New("source: timeout")
)
