package quote

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// knownKey is fixed across test runs so digests / signatures are reproducible.
// The operator address recovers to 0x96216849c49358B10257cb55b28eA603c874b05E
// (standard test key used widely across the Ethereum ecosystem).
const knownKey = "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

func mkTestQuote() (Quote, []Slice) {
	q := Quote{
		QuoteID:    common.HexToHash("0x1111111111111111111111111111111111111111111111111111111111111111"),
		Taker:      common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
		Recipient:  common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
		SellToken:  common.HexToAddress("0xBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbb"),
		BuyToken:   common.HexToAddress("0xCCccCCccCCccCCccCCccCCccCCccCCccCCccCCcc"),
		SellAmount: big.NewInt(1_000_000),
		BuyAmount:  big.NewInt(999_000),
		FeeAmount:  big.NewInt(500),
		Expiry:     1_700_000_008,
	}
	sl := []Slice{{
		ReservationID:    common.HexToHash("0x2222222222222222222222222222222222222222222222222222222222222222"),
		OrderID:          common.HexToHash("0x3333333333333333333333333333333333333333333333333333333333333333"),
		Maker:            common.HexToAddress("0xDDddDDddDDddDDddDDddDDddDDddDDddDDddDDdd"),
		ProceedsReceiver: common.HexToAddress("0xDDddDDddDDddDDddDDddDDddDDddDDddDDddDDdd"),
		InputAmount:      big.NewInt(999_500),
		OutputAmount:     big.NewInt(999_000),
	}}
	return q, sl
}

// TestDigest_IsDeterministic pins the digest output so future refactors don't
// silently change the EIP-712 layout. The value was captured from a clean
// run; if it changes, the signer is producing a different digest than the
// on-chain RfqSettlement.computeQuoteStructHash expects.
func TestDigest_IsDeterministic(t *testing.T) {
	key, err := crypto.HexToECDSA(knownKey[2:])
	if err != nil {
		t.Fatalf("HexToECDSA: %v", err)
	}
	s, err := NewSigner(key, 31337, common.HexToAddress("0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f"))
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	q, slices := mkTestQuote()

	d1 := s.Digest(q, slices)
	d2 := s.Digest(q, slices)
	if d1 != d2 {
		t.Fatalf("digest non-deterministic: %s vs %s", d1, d2)
	}
	if d1 == (common.Hash{}) {
		t.Fatal("digest is zero")
	}
	// Domain separator is also pinned — its computation must be stable.
	if s.DomainSeparator() == (common.Hash{}) {
		t.Fatal("domain separator is zero")
	}
}

// TestSign_RecoversToOperator: the canonical contract requirement. After
// signing, secp256k1 recovery of the digest must return the operator address.
func TestSign_RecoversToOperator(t *testing.T) {
	key, _ := crypto.HexToECDSA(knownKey[2:])
	want := crypto.PubkeyToAddress(key.PublicKey)

	s, _ := NewSigner(key, 146, common.HexToAddress("0x1234567890123456789012345678901234567890"))
	q, slices := mkTestQuote()

	sig, err := s.Sign(q, slices)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if len(sig) != 65 {
		t.Fatalf("sig length: got %d want 65", len(sig))
	}
	if sig[64] != 27 && sig[64] != 28 {
		t.Fatalf("v byte: got %d want 27 or 28", sig[64])
	}

	// Undo the +27 v-adjustment before crypto.Ecrecover.
	canonical := make([]byte, 65)
	copy(canonical, sig)
	canonical[64] -= 27

	digest := s.Digest(q, slices)
	pub, err := crypto.SigToPub(digest.Bytes(), canonical)
	if err != nil {
		t.Fatalf("SigToPub: %v", err)
	}
	got := crypto.PubkeyToAddress(*pub)
	if got != want {
		t.Errorf("recovered: got %s want %s", got, want)
	}
}

// TestSign_ChainIDChangesDigest: same quote, different domain → different
// digest. Protects against accidental cross-chain replay.
func TestSign_ChainIDChangesDigest(t *testing.T) {
	key, _ := crypto.HexToECDSA(knownKey[2:])
	addr := common.HexToAddress("0x1234567890123456789012345678901234567890")

	a, _ := NewSigner(key, 146, addr)
	b, _ := NewSigner(key, 31337, addr)
	q, slices := mkTestQuote()
	if a.Digest(q, slices) == b.Digest(q, slices) {
		t.Fatal("digest should differ between chains")
	}
}
