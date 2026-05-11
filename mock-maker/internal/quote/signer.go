package quote

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// EIP712DomainTypehash is keccak256 of the standard domain type signature.
// Bound to the {name, version, chainId, verifyingContract} 4-tuple.
var EIP712DomainTypehash = crypto.Keccak256Hash(
	[]byte("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)"),
)

const (
	domainName    = "RfqSettlement"
	domainVersion = "1"
)

// Signer produces 65-byte (r,s,v) operator signatures over the RfqQuote
// typed-data digest. Stateless across calls — the domain separator is
// precomputed at construction.
type Signer struct {
	key               *ecdsa.PrivateKey
	address           common.Address
	chainID           uint64
	verifyingContract common.Address
	domainSeparator   common.Hash
}

// NewSigner precomputes the domain separator for the (name, version, chainId,
// verifyingContract) quadruple. Reuses go-ethereum's abi codec for
// abi.encode(bytes32, bytes32, bytes32, uint256, address).
func NewSigner(key *ecdsa.PrivateKey, chainID uint64, verifyingContract common.Address) (*Signer, error) {
	if key == nil {
		return nil, fmt.Errorf("signer: nil key")
	}
	nameHash := crypto.Keccak256Hash([]byte(domainName))
	versionHash := crypto.Keccak256Hash([]byte(domainVersion))

	bytes32T, _ := abi.NewType("bytes32", "", nil)
	uint256T, _ := abi.NewType("uint256", "", nil)
	addressT, _ := abi.NewType("address", "", nil)
	args := abi.Arguments{
		{Type: bytes32T}, // EIP712Domain typehash
		{Type: bytes32T}, // name hash
		{Type: bytes32T}, // version hash
		{Type: uint256T}, // chainId
		{Type: addressT}, // verifyingContract
	}
	enc, err := args.Pack(
		[32]byte(EIP712DomainTypehash),
		[32]byte(nameHash),
		[32]byte(versionHash),
		new(big.Int).SetUint64(chainID),
		verifyingContract,
	)
	if err != nil {
		return nil, fmt.Errorf("signer: pack domain: %w", err)
	}
	return &Signer{
		key:               key,
		address:           crypto.PubkeyToAddress(key.PublicKey),
		chainID:           chainID,
		verifyingContract: verifyingContract,
		domainSeparator:   crypto.Keccak256Hash(enc),
	}, nil
}

// Address returns the operator address recovered from the signing key.
func (s *Signer) Address() common.Address { return s.address }

// ChainID returns the chain id baked into the domain separator.
func (s *Signer) ChainID() uint64 { return s.chainID }

// VerifyingContract returns the RfqSettlement address baked into the domain.
func (s *Signer) VerifyingContract() common.Address { return s.verifyingContract }

// DomainSeparator returns the precomputed 32-byte EIP-712 domain separator.
// Exposed for test vectors and parity checks against the on-chain contract.
func (s *Signer) DomainSeparator() common.Hash { return s.domainSeparator }

// StructHash computes keccak256(abi.encode(RFQ_QUOTE_TYPEHASH, … fields …,
// slicesHash)) — the EIP-712 hashStruct of the RfqQuote message. Mirrors
// RfqSettlement.computeQuoteStructHash.
func (s *Signer) StructHash(q Quote, slices []Slice) common.Hash {
	slicesHash := ComputeSlicesHash(slices)
	bytes32T, _ := abi.NewType("bytes32", "", nil)
	addressT, _ := abi.NewType("address", "", nil)
	uint256T, _ := abi.NewType("uint256", "", nil)
	uint64T, _ := abi.NewType("uint64", "", nil)
	args := abi.Arguments{
		{Type: bytes32T}, // RFQ_QUOTE_TYPEHASH
		{Type: bytes32T}, // quoteId
		{Type: addressT}, // taker
		{Type: addressT}, // recipient
		{Type: addressT}, // sellToken
		{Type: addressT}, // buyToken
		{Type: uint256T}, // sellAmount
		{Type: uint256T}, // buyAmount
		{Type: uint256T}, // feeAmount
		{Type: uint64T},  // expiry
		{Type: bytes32T}, // slicesHash
	}
	enc, err := args.Pack(
		[32]byte(RfqQuoteTypehash),
		[32]byte(q.QuoteID),
		q.Taker,
		q.Recipient,
		q.SellToken,
		q.BuyToken,
		bigOrZero(q.SellAmount),
		bigOrZero(q.BuyAmount),
		bigOrZero(q.FeeAmount),
		q.Expiry,
		[32]byte(slicesHash),
	)
	if err != nil {
		panic("StructHash pack: " + err.Error())
	}
	return crypto.Keccak256Hash(enc)
}

// Digest returns the final 32-byte EIP-712 digest:
//
//	keccak256(0x1901 || domainSeparator || structHash)
//
// Equivalent to OpenZeppelin's _hashTypedDataV4.
func (s *Signer) Digest(q Quote, slices []Slice) common.Hash {
	structHash := s.StructHash(q, slices)
	buf := make([]byte, 0, 2+32+32)
	buf = append(buf, 0x19, 0x01)
	buf = append(buf, s.domainSeparator.Bytes()...)
	buf = append(buf, structHash.Bytes()...)
	return crypto.Keccak256Hash(buf)
}

// Sign signs the digest with the operator key and adjusts the recovery byte
// so v ∈ {27, 28} (the form RfqSettlement.verifyQuote / ecrecover expect).
func (s *Signer) Sign(q Quote, slices []Slice) ([]byte, error) {
	digest := s.Digest(q, slices)
	sig, err := crypto.Sign(digest.Bytes(), s.key)
	if err != nil {
		return nil, fmt.Errorf("signer: sign: %w", err)
	}
	sig[64] += 27
	return sig, nil
}
