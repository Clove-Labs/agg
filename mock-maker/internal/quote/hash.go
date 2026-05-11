package quote

import (
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// QuoteSliceTypehash is keccak256 of the QuoteSlice EIP-712 type signature.
// Authoritative source: clob/contracts/src/v2/RfqSettlement.sol.
var QuoteSliceTypehash = crypto.Keccak256Hash(
	[]byte("QuoteSlice(bytes32 reservationId,bytes32 orderId,address maker,address proceedsReceiver,uint256 inputAmount,uint256 outputAmount)"),
)

// RfqQuoteTypehash is keccak256 of the RfqQuote EIP-712 type signature
// (10-member, with slicesHash). Authoritative source: same RfqSettlement.sol.
var RfqQuoteTypehash = crypto.Keccak256Hash(
	[]byte("RfqQuote(bytes32 quoteId,address taker,address recipient,address sellToken,address buyToken,uint256 sellAmount,uint256 buyAmount,uint256 feeAmount,uint64 expiry,bytes32 slicesHash)"),
)

// ComputeSliceHash returns the keccak256 of the ABI-encoded slice tuple.
//
//	sliceHash = keccak256(abi.encode(
//	  QUOTE_SLICE_TYPEHASH, reservationId, orderId, maker,
//	  proceedsReceiver, inputAmount, outputAmount))
func ComputeSliceHash(s Slice) common.Hash {
	enc := encodeSlice(s)
	return crypto.Keccak256Hash(enc)
}

// ComputeSlicesHash returns keccak256(packed(sliceHashes[i])) — the
// concatenation of every slice's ComputeSliceHash. Used both in the EIP-712
// digest (#7) and in the GET /v1/quotes/:id response (#8).
func ComputeSlicesHash(slices []Slice) common.Hash {
	packed := make([]byte, 0, len(slices)*32)
	for _, s := range slices {
		h := ComputeSliceHash(s)
		packed = append(packed, h.Bytes()...)
	}
	return crypto.Keccak256Hash(packed)
}

// encodeSlice does abi.encode(typehash, fields…) for a single slice tuple,
// matching what RfqSettlement.computeQuoteStructHash hashes on-chain.
func encodeSlice(s Slice) []byte {
	bytes32, _ := abi.NewType("bytes32", "", nil)
	address, _ := abi.NewType("address", "", nil)
	uint256, _ := abi.NewType("uint256", "", nil)
	args := abi.Arguments{
		{Type: bytes32}, // typehash
		{Type: bytes32}, // reservationId
		{Type: bytes32}, // orderId
		{Type: address},
		{Type: address},
		{Type: uint256},
		{Type: uint256},
	}
	enc, err := args.Pack(
		[32]byte(QuoteSliceTypehash),
		[32]byte(s.ReservationID),
		[32]byte(s.OrderID),
		s.Maker,
		s.ProceedsReceiver,
		bigOrZero(s.InputAmount),
		bigOrZero(s.OutputAmount),
	)
	if err != nil {
		// Cannot fail given the arg types; pack only errors on dynamic-type
		// size mismatches. Panic loudly if it ever does — this is signing
		// math, silent zeros are worse than a crash.
		panic("encodeSlice: " + err.Error())
	}
	return enc
}

func bigOrZero(v *big.Int) *big.Int {
	if v == nil {
		return new(big.Int)
	}
	return v
}
