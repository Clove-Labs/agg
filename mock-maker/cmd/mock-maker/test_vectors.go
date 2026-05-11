package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// testVectorsKey is a deterministic operator key shared by every emitted
// vector. Anyone re-deriving the digest + signature against this key and the
// printed inputs must land on the same values we print.
const testVectorsKey = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

type testVector struct {
	Index             int    `json:"index"`
	ChainID           uint64 `json:"chainId"`
	VerifyingContract string `json:"verifyingContract"`
	Operator          string `json:"operator"`

	Quote      quote.Quote `json:"quote"`
	Slices     []quote.Slice `json:"slices"`
	SlicesHash string     `json:"slicesHash"`
	StructHash string     `json:"structHash"`
	Digest     string     `json:"digest"`
	Signature  string     `json:"signature"`
}

// emitTestVectors prints n known-key signed envelopes to stdout as a JSON
// array. The same key, taker, and recipient are reused for every vector; the
// quoteId and slice ids are deterministic byte-fillers so external verifiers
// can recompute the digest from scratch.
func emitTestVectors(n int) error {
	key, err := crypto.HexToECDSA(testVectorsKey)
	if err != nil {
		return fmt.Errorf("decode test key: %w", err)
	}
	chainID := uint64(31337)
	verifying := common.HexToAddress("0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f")
	signer, err := quote.NewSigner(key, chainID, verifying)
	if err != nil {
		return err
	}

	vectors := make([]testVector, 0, n)
	for i := 0; i < n; i++ {
		q, slices := fixtureQuote(i)
		sig, err := signer.Sign(q, slices)
		if err != nil {
			return err
		}
		vectors = append(vectors, testVector{
			Index:             i,
			ChainID:           chainID,
			VerifyingContract: verifying.Hex(),
			Operator:          signer.Address().Hex(),
			Quote:             q,
			Slices:            slices,
			SlicesHash:        quote.ComputeSlicesHash(slices).Hex(),
			StructHash:        signer.StructHash(q, slices).Hex(),
			Digest:            signer.Digest(q, slices).Hex(),
			Signature:         hexutil.Encode(sig),
		})
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(vectors)
}

// fixtureQuote derives a deterministic Quote/Slice pair indexed by i so each
// emitted vector is unique but reproducible.
func fixtureQuote(i int) (quote.Quote, []quote.Slice) {
	tag := byte(i + 1)
	qid := common.Hash{}
	rid := common.Hash{}
	oid := common.Hash{}
	for j := 0; j < 32; j++ {
		qid[j] = tag
		rid[j] = tag + 0x10
		oid[j] = tag + 0x20
	}

	taker := common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa")
	q := quote.Quote{
		QuoteID:    qid,
		Taker:      taker,
		Recipient:  taker,
		SellToken:  common.HexToAddress("0xBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbb"),
		BuyToken:   common.HexToAddress("0xCCccCCccCCccCCccCCccCCccCCccCCccCCccCCcc"),
		SellAmount: big.NewInt(int64(1_000_000 + i*1_000)),
		BuyAmount:  big.NewInt(int64(999_000 + i*999)),
		FeeAmount:  big.NewInt(int64(500 + i)),
		Expiry:     uint64(1_700_000_000 + i*8),
	}
	slices := []quote.Slice{{
		ReservationID:    rid,
		OrderID:          oid,
		Maker:            common.HexToAddress("0xDDddDDddDDddDDddDDddDDddDDddDDddDDddDDdd"),
		ProceedsReceiver: common.HexToAddress("0xDDddDDddDDddDDddDDddDDddDDddDDddDDddDDdd"),
		InputAmount:      big.NewInt(int64(999_500 + i*999)),
		OutputAmount:     big.NewInt(int64(999_000 + i*999)),
	}}
	return q, slices
}
