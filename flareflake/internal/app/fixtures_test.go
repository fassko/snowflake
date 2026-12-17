package app

import (
	"bytes"
	"flag"
	"math/big"
	"testing"

	"github.com/flare-foundation/fce-go-scaffold/conformance"
	"github.com/flare-foundation/fce-go-scaffold/internal/golden"
	"github.com/flare-foundation/fcc-node/pkg/types"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite the conformance fixtures")

const fixturesDir = "../../conformance"

func fixtures(t *testing.T) []conformance.Fixture {
	t.Helper()
	opens := mustPack(t, openArgs, uint64(1), uint64(1_700_000_000), uint64(1_700_000_100))
	badOpen := mustPack(t, openArgs, uint64(0), uint64(1), uint64(2))
	badBet := append(bytes.Clone(mustPack(t, betArgs, uint64(1), uint64(1), alice, big.NewInt(1), []byte{0x01})), 0)
	emptyBet := mustPack(t, betArgs, uint64(1), uint64(1), alice, big.NewInt(1_000_000), []byte{})
	otherBet := mustPack(t, betArgs, uint64(1), uint64(1), alice, big.NewInt(1_000_000), []byte{0x02})
	missing := mustPack(t, settleArgs, uint64(1), uint64(2))
	early := mustPack(t, settleArgs, uint64(1), uint64(0))
	invalidBet, err := betResultArgs.Pack(uint64(1), uint64(1), false)
	require.NoError(t, err)

	return []conformance.Fixture{
		{
			Name: "01-settle-before-open", Description: "refuses settlement before OPEN",
			Channel: types.Instruction, OPType: OPTypeFlake, OPCommand: OPCommandSettle,
			Message: early, Result: conformance.Expected{Status: 0, Log: "error: market not open"},
		},
		{
			Name: "02-open", Description: "records the market and echoes the payload",
			Channel: types.Instruction, OPType: OPTypeFlake, OPCommand: OPCommandOpen,
			Message: opens, Result: conformance.Expected{Status: 1, Log: "ok", Data: opens},
		},
		{
			Name: "03-open-market-zero", Description: "refuses market 0",
			Channel: types.Instruction, OPType: OPTypeFlake, OPCommand: OPCommandOpen,
			Message: badOpen, Result: conformance.Expected{Status: 0, Log: "error: invalid payload"},
		},
		{
			Name: "04-bet-not-canonical", Description: "refuses a payload with a trailing byte",
			Channel: types.Instruction, OPType: OPTypeFlake, OPCommand: OPCommandBet,
			Message: badBet, Result: conformance.Expected{Status: 0, Log: "error: invalid payload"},
		},
		{
			Name: "05-bet-undecryptable", Description: "counts a ciphertext the TEE cannot open as an invalid flake",
			Channel: types.Instruction, OPType: OPTypeFlake, OPCommand: OPCommandBet,
			Message: emptyBet, Result: conformance.Expected{Status: 1, Log: "ok", Data: invalidBet},
		},
		{
			Name: "06-bet-ciphertext-mismatch", Description: "refuses a different ciphertext under a bet number already stored",
			Channel: types.Instruction, OPType: OPTypeFlake, OPCommand: OPCommandBet,
			Message: otherBet, Result: conformance.Expected{Status: 0, Log: "error: ciphertext mismatch"},
		},
		{
			Name: "07-settle-bet-missing", Description: "names the first bet the TEE has not seen, and does not fetch weather",
			Channel: types.Instruction, OPType: OPTypeFlake, OPCommand: OPCommandSettle,
			Message: missing, Result: conformance.Expected{Status: 0, Log: "error: bet 2 missing"},
		},
	}
}

func mustPack(t *testing.T, args interface{ Pack(...any) ([]byte, error) }, values ...any) []byte {
	t.Helper()
	b, err := args.Pack(values...)
	require.NoError(t, err)
	return b
}

func TestFixtures(t *testing.T) {
	t.Parallel()
	require.NoError(t, golden.Check(fixturesDir, fixtures(t), *update))
}
