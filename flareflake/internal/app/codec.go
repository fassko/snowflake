package app

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// resultTag opens every result the TEE signs, the contract's RESULT_TAG.
var resultTag = func() (h common.Hash) {
	copy(h[:], "FLAKE_RESULT_V1")
	return h
}()

// flakePlaintextLen is the canonical plaintext. YES and NO are the same length.
// maxFlakeCiphertext is the contract's MAX_FLAKE_SIZE.
const (
	flakePlaintextLen  = 157
	eciesOverhead      = 65 + 16 + 32
	maxFlakeCiphertext = flakePlaintextLen + eciesOverhead
)

const (
	sideInvalid uint8 = 0
	sideYes     uint8 = 1
	sideNo      uint8 = 2
	outcomeYes  uint8 = 1
	outcomeNo   uint8 = 2
)

// snowYesMm is 1 cm, the contract's resolution rule, in millimetres.
const snowYesMm int32 = 10

var (
	openArgs = abi.Arguments{
		{Name: "market", Type: abiType("uint64")},
		{Name: "closesAt", Type: abiType("uint64")},
		{Name: "resolveAt", Type: abiType("uint64")},
	}
	betArgs = abi.Arguments{
		{Name: "market", Type: abiType("uint64")},
		{Name: "number", Type: abiType("uint64")},
		{Name: "bettor", Type: abiType("address")},
		{Name: "amount", Type: abiType("uint256")},
		{Name: "ciphertext", Type: abiType("bytes")},
	}
	betResultArgs = abi.Arguments{
		{Name: "market", Type: abiType("uint64")},
		{Name: "number", Type: abiType("uint64")},
		{Name: "valid", Type: abiType("bool")},
	}
	settleArgs = abi.Arguments{
		{Name: "market", Type: abiType("uint64")},
		{Name: "bets", Type: abiType("uint64")},
	}
	// outcomeArgs is what the signed digest commits to.
	outcomeArgs = abi.Arguments{
		{Name: "bets", Type: abiType("uint64")},
		{Name: "snowMm", Type: abiType("int32")},
		{Name: "openMeteoMm", Type: abiType("int32")},
		{Name: "outcome", Type: abiType("uint8")},
		{Name: "sides", Type: abiType("bytes")},
	}
	resultArgs = abi.Arguments{
		{Name: "market", Type: abiType("uint64")},
		{Name: "bets", Type: abiType("uint64")},
		{Name: "snowMm", Type: abiType("int32")},
		{Name: "openMeteoMm", Type: abiType("int32")},
		{Name: "outcome", Type: abiType("uint8")},
		{Name: "sides", Type: abiType("bytes")},
		{Name: "signature", Type: abiType("bytes")},
	}
	messageArgs = abi.Arguments{
		{Name: "tag", Type: abiType("bytes32")},
		{Name: "market", Type: abiType("uint64")},
		{Name: "outcomeHash", Type: abiType("bytes32")},
	}
)

func abiType(t string) abi.Type {
	typ, err := abi.NewType(t, "", nil)
	if err != nil {
		panic(err)
	}
	return typ
}

// resultMessage is what the TEE signs:
// abi.encode(RESULT_TAG, market, keccak256(abi.encode(bets, snowMm, openMeteoMm, outcome, sides))).
func resultMessage(market, bets uint64, snowMm, openMeteoMm int32, outcome uint8, sides []byte) ([]byte, error) {
	b, err := outcomeArgs.Pack(bets, snowMm, openMeteoMm, outcome, sides)
	if err != nil {
		return nil, err
	}
	return messageArgs.Pack(resultTag, market, crypto.Keccak256Hash(b))
}
