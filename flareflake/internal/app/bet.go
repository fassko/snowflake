package app

import (
	"context"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/fce-go-scaffold/pkg/extension"
	"github.com/flare-foundation/fce-go-scaffold/pkg/payload"
	"github.com/flare-foundation/go-flare-common/pkg/tee/instruction"
)

var errCiphertext = extension.PublicError("ciphertext mismatch", nil)

// open records a market. Bets don't wait for it: instructions arrive in the
// order their votes finalize. It answers the payload.
func (st *state) open(_ context.Context, i *instruction.DataFixed) ([]byte, extension.Run, error) {
	var p struct {
		Market    uint64
		ClosesAt  uint64
		ResolveAt uint64
	}
	if err := payload.DecodeABI(openArgs, i.OriginalMessage, &p); err != nil {
		return nil, nil, extension.PublicError("invalid payload", err)
	}
	if p.Market == 0 || p.ClosesAt == 0 || p.ResolveAt <= p.ClosesAt {
		return nil, nil, extension.PublicError("invalid payload", errors.New("market times"))
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	m := st.market(p.Market)
	if m.opened && (m.closesAt != p.ClosesAt || m.resolveAt != p.ResolveAt) {
		return nil, nil, extension.PublicError("market already open", nil)
	}
	m.opened = true
	m.closesAt = p.ClosesAt
	m.resolveAt = p.ResolveAt
	return i.OriginalMessage, nil, nil
}

// bet counts a flake. Every flake the contract numbers counts as seen, valid
// or not, so a bad ciphertext cannot keep the market from settling. The answer
// is abi.encode(market, number, valid) and never the side.
func (st *state) bet(ctx context.Context, i *instruction.DataFixed) ([]byte, extension.Run, error) {
	var p struct {
		Market     uint64
		Number     uint64
		Bettor     common.Address
		Amount     *big.Int
		Ciphertext []byte
	}
	if err := payload.DecodeABI(betArgs, i.OriginalMessage, &p); err != nil {
		return nil, nil, extension.PublicError("invalid payload", err)
	}
	if p.Market == 0 || p.Number == 0 || len(p.Ciphertext) > maxFlakeCiphertext || p.Amount == nil {
		return nil, nil, extension.PublicError("invalid payload", errors.New("out of range"))
	}
	sum := crypto.Keccak256Hash(p.Ciphertext)

	if out, done, err := st.replay(p.Market, p.Number, sum); done || err != nil {
		return out, nil, err
	}

	side, valid, err := openFlake(ctx, st.key, p.Ciphertext, p.Market, p.Bettor)
	if err != nil {
		return nil, nil, err
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	m := st.market(p.Market)
	if m.result != nil && !m.seen(p.Number) {
		return nil, nil, extension.PublicError("market settled", nil)
	}
	if prev := m.bets[p.Number]; prev != nil {
		if prev.hash != sum {
			return nil, nil, errCiphertext
		}
		out, err := betResult(p.Market, p.Number, prev.valid)
		return out, nil, err
	}
	if !valid {
		side = sideInvalid
	}
	m.bets[p.Number] = &flake{hash: sum, valid: valid, side: side}
	m.see(p.Number)
	out, err := betResult(p.Market, p.Number, valid)
	return out, nil, err
}

// replay answers a bet number the TEE already stored. done is false when the
// number is new. The hash is the keccak256 of the ciphertext.
func (st *state) replay(market, number uint64, sum common.Hash) ([]byte, bool, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	m := st.market(market)
	if m.result != nil && !m.seen(number) {
		return nil, true, extension.PublicError("market settled", nil)
	}
	prev := m.bets[number]
	if prev == nil {
		return nil, false, nil
	}
	if prev.hash != sum {
		return nil, true, errCiphertext
	}
	out, err := betResult(market, number, prev.valid)
	return out, true, err
}

func betResult(market, number uint64, valid bool) ([]byte, error) {
	out, err := betResultArgs.Pack(market, number, valid)
	if err != nil {
		return nil, extension.PublicError("encoding the result", err)
	}
	return out, nil
}
