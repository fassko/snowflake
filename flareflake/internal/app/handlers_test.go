package app

import (
	"context"
	"crypto/rand"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/crypto/ecies"
	"github.com/flare-foundation/fce-go-scaffold/internal/fakenode"
	"github.com/flare-foundation/fce-go-scaffold/pkg/node"
	"github.com/flare-foundation/go-flare-common/pkg/tee/instruction"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	tee   = fakenode.Address()
	alice = common.HexToAddress("0x00000000000000000000000000000000000a11ce")
	bob   = common.HexToAddress("0x0000000000000000000000000000000000000b0b")
)

func signPort(t *testing.T) *node.Client {
	t.Helper()
	return newSignPort(t)
}

func encrypt(t *testing.T, value string) []byte {
	t.Helper()
	ct, err := ecies.Encrypt(rand.Reader, fakenode.PublicKey(), []byte(value), nil, nil)
	require.NoError(t, err)
	return ct
}

func openPayload(t *testing.T) []byte {
	t.Helper()
	b, err := openArgs.Pack(uint64(1), uint64(100), uint64(200))
	require.NoError(t, err)
	return b
}

func betPayload(t *testing.T, market, number uint64, bettor common.Address, ciphertext []byte) []byte {
	t.Helper()
	b, err := betArgs.Pack(market, number, bettor, big.NewInt(100), ciphertext)
	require.NoError(t, err)
	return b
}

func settlePayload(t *testing.T, bets uint64) []byte {
	t.Helper()
	b, err := settleArgs.Pack(uint64(1), bets)
	require.NoError(t, err)
	return b
}

func doOpen(st *state, msg []byte) ([]byte, error) {
	out, _, err := st.open(context.Background(), &instruction.DataFixed{OriginalMessage: msg})
	return out, err
}

func doBet(st *state, msg []byte) ([]byte, error) {
	out, _, err := st.bet(context.Background(), &instruction.DataFixed{OriginalMessage: msg})
	return out, err
}

func doSettle(st *state, msg []byte) ([]byte, error) {
	out, run, err := st.settle(context.Background(), &instruction.DataFixed{OriginalMessage: msg})
	if err != nil || run == nil {
		return out, err
	}
	return run(context.Background(), nil)
}

type fixedSnow struct{ obs Observation }

func (f fixedSnow) Observe(context.Context, uint64) (Observation, error) {
	return f.obs, nil
}

func plainOf(market uint64, bettor common.Address, side string) string {
	return canonical(market, bettor, side, "0123456789abcdef0123456789abcdef")
}

func TestPlaintextWidth(t *testing.T) {
	t.Parallel()
	yes := plainOf(1, alice, "Y")
	no := plainOf(1, alice, "N")
	assert.Len(t, yes, flakePlaintextLen)
	assert.Len(t, no, len(yes))
	assert.Equal(t, 270, maxFlakeCiphertext)
	ct := encrypt(t, yes)
	assert.Len(t, ct, maxFlakeCiphertext)
}

func TestOpenAndBet(t *testing.T) {
	t.Parallel()
	st := newState(signPort(t), fixedSnow{Observation{LVGMCMm: 12, OpenMeteoMm: 8}})
	msg := openPayload(t)
	out, err := doOpen(st, msg)
	require.NoError(t, err)
	assert.Equal(t, msg, out)

	ct := encrypt(t, plainOf(1, alice, "Y"))
	bet := betPayload(t, 1, 1, alice, ct)
	out, err = doBet(st, bet)
	require.NoError(t, err)
	again, err := doBet(st, bet)
	require.NoError(t, err)
	assert.Equal(t, out, again, "the same ciphertext is a no-op")
	assert.Equal(t, sideYes, st.markets[1].bets[1].side)
	assert.True(t, st.markets[1].bets[1].valid)

	_, err = doBet(st, betPayload(t, 1, 1, alice, encrypt(t, plainOf(1, alice, "N"))))
	require.ErrorIs(t, err, errCiphertext)

	_, err = doBet(st, betPayload(t, 1, 2, bob, encrypt(t, plainOf(1, alice, "N"))))
	require.NoError(t, err)
	assert.False(t, st.markets[1].bets[2].valid, "a copy of someone else's flake is invalid")
}

func TestInvalidFlakesStillCount(t *testing.T) {
	t.Parallel()
	st := newState(signPort(t), fixedSnow{Observation{LVGMCMm: 0, OpenMeteoMm: -1}})
	_, err := doOpen(st, openPayload(t))
	require.NoError(t, err)
	_, err = doBet(st, betPayload(t, 1, 1, alice, []byte{1, 2, 3}))
	require.NoError(t, err)
	assert.False(t, st.markets[1].bets[1].valid)

	_, err = doSettle(st, settlePayload(t, 2))
	require.EqualError(t, err, "bet 2 missing")

	out, err := doSettle(st, settlePayload(t, 1))
	require.NoError(t, err)
	got := unpackResult(t, out)
	assert.Equal(t, uint64(1), got.bets)
	assert.Equal(t, int32(0), got.snow)
	assert.Equal(t, int32(-1), got.open)
	assert.Equal(t, outcomeNo, got.outcome)
	assert.Equal(t, []byte{sideInvalid}, got.sides[:1])
}

func TestSettleSidesAndSignature(t *testing.T) {
	t.Parallel()
	st := newState(signPort(t), fixedSnow{Observation{LVGMCMm: 12, OpenMeteoMm: 5}})
	_, err := doOpen(st, openPayload(t))
	require.NoError(t, err)
	require.NoError(t, drop(t, st, 1, 1, alice, "Y"))
	require.NoError(t, drop(t, st, 1, 2, bob, "N"))

	_, err = doSettle(st, settlePayload(t, 2))
	require.NoError(t, err)
	// bets may arrive before OPEN is required at settle, and a second settle is the same
	again, err := doSettle(st, settlePayload(t, 2))
	require.NoError(t, err)

	got := unpackResult(t, again)
	assert.Equal(t, outcomeYes, got.outcome)
	assert.Equal(t, int32(12), got.snow)
	assert.Equal(t, int32(5), got.open)
	assert.Equal(t, sideYes|(sideNo<<2), got.sides[0])
}

func TestBetsBeforeOpen(t *testing.T) {
	t.Parallel()
	st := newState(signPort(t), fixedSnow{Observation{LVGMCMm: 10, OpenMeteoMm: -1}})
	_, err := doSettle(st, settlePayload(t, 0))
	require.ErrorIs(t, err, errNotOpen)
	require.NoError(t, drop(t, st, 1, 1, alice, "Y"))
	_, err = doSettle(st, settlePayload(t, 1))
	require.ErrorIs(t, err, errNotOpen)
	_, err = doOpen(st, openPayload(t))
	require.NoError(t, err)
	out, err := doSettle(st, settlePayload(t, 1))
	require.NoError(t, err)
	assert.Equal(t, outcomeYes, unpackResult(t, out).outcome)
}

func TestResultVector(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "0x464c414b455f524553554c545f56310000000000000000000000000000000000", resultTag.Hex())
	msg, err := resultMessage(1, 2, 12, -1, outcomeYes, []byte{0x09})
	require.NoError(t, err)
	// FlareFlake.t.sol asserts this same digest.
	assert.Equal(t, "893f9cf1fa88a4da88c7cf10fec8ad70996d3e967c36afabca3d6262d718d483", common.Bytes2Hex(crypto.Keccak256(msg)))
}

func TestWindowIsRigaMorning(t *testing.T) {
	t.Parallel()
	// 2026-12-25 06:00 UTC is 08:00 in Riga (EET, UTC+2).
	resolve := time.Date(2026, 12, 25, 6, 0, 0, 0, time.UTC)
	target, from, to := window(uint64(resolve.Unix()))
	assert.True(t, target.Equal(time.Date(2026, 12, 25, 8, 0, 0, 0, riga)))
	assert.True(t, from.Equal(time.Date(2026, 12, 25, 6, 0, 0, 0, riga)))
	assert.True(t, to.Equal(time.Date(2026, 12, 25, 10, 0, 0, 0, riga)))
}

func drop(t *testing.T, st *state, market, number uint64, bettor common.Address, side string) error {
	t.Helper()
	_, err := doBet(st, betPayload(t, market, number, bettor, encrypt(t, plainOf(market, bettor, side))))
	return err
}

type decoded struct {
	bets    uint64
	snow    int32
	open    int32
	outcome uint8
	sides   []byte
}

func unpackResult(t *testing.T, out []byte) decoded {
	t.Helper()
	v, err := resultArgs.Unpack(out)
	require.NoError(t, err)
	d := decoded{
		bets:    unpack[uint64](t, v[1]),
		snow:    unpack[int32](t, v[2]),
		open:    unpack[int32](t, v[3]),
		outcome: unpack[uint8](t, v[4]),
		sides:   unpack[[]byte](t, v[5]),
	}
	sig := unpack[[]byte](t, v[6])
	msg, err := resultMessage(unpack[uint64](t, v[0]), d.bets, d.snow, d.open, d.outcome, d.sides)
	require.NoError(t, err)
	require.Len(t, sig, crypto.SignatureLength)
	sig[crypto.RecoveryIDOffset] -= 27
	pub, err := crypto.SigToPub(accounts.TextHash(crypto.Keccak256(msg)), sig)
	require.NoError(t, err)
	assert.Equal(t, tee, crypto.PubkeyToAddress(*pub))
	return d
}

func unpack[T any](t *testing.T, v any) T {
	t.Helper()
	got, ok := v.(T)
	require.True(t, ok)
	return got
}
