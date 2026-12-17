package app

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/flare-foundation/fce-go-scaffold/pkg/extension"
	"github.com/flare-foundation/fce-go-scaffold/pkg/payload"
	"github.com/flare-foundation/go-flare-common/pkg/tee/instruction"
)

var (
	errNotOpen    = extension.PublicError("market not open", nil)
	errSettled    = extension.PublicError("market settled", nil)
	errInProgress = extension.PublicError("settlement in progress", nil)
)

// settle fetches the snow reading and signs the sides. It answers only once
// OPEN has been seen and every bet the contract numbered is stored. A missing
// bet is a refusal, never a result that omits it. The fetch runs in the
// background: the files are larger than the handler budget.
func (st *state) settle(_ context.Context, i *instruction.DataFixed) ([]byte, extension.Run, error) {
	var p struct {
		Market uint64
		Bets   uint64
	}
	if err := payload.DecodeABI(settleArgs, i.OriginalMessage, &p); err != nil {
		return nil, nil, extension.PublicError("invalid payload", err)
	}
	if p.Market == 0 {
		return nil, nil, extension.PublicError("invalid payload", fmt.Errorf("market 0"))
	}

	st.mu.Lock()
	m := st.markets[p.Market]
	switch {
	case m == nil || !m.opened:
		st.mu.Unlock()
		return nil, nil, errNotOpen
	case m.result != nil && p.Bets == m.settledN:
		out := m.result
		st.mu.Unlock()
		return out, nil, nil
	case m.result != nil:
		st.mu.Unlock()
		return nil, nil, errSettled
	case m.settling:
		st.mu.Unlock()
		return nil, nil, errInProgress
	case m.next <= p.Bets:
		missing := m.next
		st.mu.Unlock()
		return nil, nil, extension.PublicError(fmt.Sprintf("bet %d missing", missing), nil)
	}
	resolveAt := m.resolveAt
	sides := encodeSides(m, p.Bets)
	m.settling = true
	st.mu.Unlock()

	return nil, func(ctx context.Context, _ *extension.Progress) ([]byte, error) {
		return st.finish(ctx, p.Market, p.Bets, resolveAt, sides)
	}, nil
}

func (st *state) finish(ctx context.Context, market, bets, resolveAt uint64, sides []byte) ([]byte, error) {
	clearSettling := func() {
		st.mu.Lock()
		if m := st.markets[market]; m != nil {
			m.settling = false
		}
		st.mu.Unlock()
	}

	obs, err := st.snow.Observe(ctx, resolveAt)
	if err != nil {
		clearSettling()
		return nil, extension.PublicError("weather source failed", err)
	}
	outcome := outcomeNo
	if obs.LVGMCMm >= snowYesMm {
		outcome = outcomeYes
	}
	msg, err := resultMessage(market, bets, obs.LVGMCMm, obs.OpenMeteoMm, outcome, sides)
	if err != nil {
		clearSettling()
		return nil, extension.PublicError("encoding the result", err)
	}
	sig, err := st.key.SignTEE(ctx, msg)
	if err != nil {
		clearSettling()
		return nil, extension.PublicError("signing the result", err)
	}
	sig[crypto.RecoveryIDOffset] += 27
	out, err := resultArgs.Pack(market, bets, obs.LVGMCMm, obs.OpenMeteoMm, outcome, sides, sig)
	if err != nil {
		clearSettling()
		return nil, extension.PublicError("encoding the result", err)
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	m := st.markets[market]
	m.settling = false
	if m.result == nil {
		m.settledN = bets
		m.result = out
	}
	return m.result, nil
}

// encodeSides packs two bits per bet number, from 1. 0 invalid, 1 YES, 2 NO.
// Four bets fit in a byte. st.mu must be held.
func encodeSides(m *market, n uint64) []byte {
	buf := make([]byte, (n+3)/4)
	for i := uint64(1); i <= n; i++ {
		side := sideInvalid
		if f := m.bets[i]; f != nil && f.valid {
			side = f.side
		}
		shift := ((i - 1) % 4) * 2
		buf[(i-1)/4] |= side << shift
	}
	return buf
}
