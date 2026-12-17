// Package app is FlareFlake: sealed YES/NO flakes on Rīga snow, settled from
// LVĢMC inside the TEE.
package app

import (
	"context"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/flare-foundation/fce-go-scaffold/pkg/extension"
	"github.com/flare-foundation/go-flare-common/pkg/tee/op"
)

// The extension's op pairs. Each pair belongs to one channel. FLAKE is not an
// F_ system type, and OPEN, BET and SETTLE are not reserved command names.
const (
	// OPTypeFlake names the extension.
	OPTypeFlake op.Type = "FLAKE"
	// OPCommandOpen arrives as an instruction: the owner opens a market.
	OPCommandOpen op.Command = "OPEN"
	// OPCommandBet arrives as an instruction: a bettor drops a flake.
	OPCommandBet op.Command = "BET"
	// OPCommandSettle arrives as an instruction: anyone asks for the signed outcome.
	OPCommandSettle op.Command = "SETTLE"
)

// Register registers the extension's handlers on s. key decrypts flakes and
// signs results. snow reads LVĢMC and Open-Meteo; the URLs are part of the image.
func Register(s *extension.Server, key TEEKey, snow Snow) {
	st := newState(key, snow)
	s.RegisterInstructionHandler(OPTypeFlake, OPCommandOpen, st.open)
	s.RegisterInstructionHandler(OPTypeFlake, OPCommandBet, st.bet)
	s.RegisterInstructionHandler(OPTypeFlake, OPCommandSettle, st.settle)
}

// TEEKey decrypts and signs with the TEE key, as *node.Client does through the
// sign port.
type TEEKey interface {
	Decrypt(ctx context.Context, ciphertext []byte) ([]byte, error)
	SignTEE(ctx context.Context, msg []byte) ([]byte, error)
}

// state lives in memory. A reboot wipes it and gives the TEE a new key, so
// flakes encrypted to the old key cannot be opened. The contract refunds them
// after the market's deadline.
type state struct {
	key  TEEKey
	snow Snow

	// fcc-node runs instructions concurrently
	mu      sync.Mutex
	markets map[uint64]*market
}

func newState(key TEEKey, snow Snow) *state {
	return &state{key: key, snow: snow, markets: map[uint64]*market{}}
}

// market is what the TEE keeps. Sides stay here until SETTLE signs them.
type market struct {
	opened    bool
	closesAt  uint64
	resolveAt uint64
	next      uint64 // the lowest bet number not seen yet, from 1
	ahead     map[uint64]struct{}
	bets      map[uint64]*flake
	settling  bool
	settledN  uint64
	result    []byte
}

type flake struct {
	hash  common.Hash
	valid bool
	side  uint8
}

func (m *market) seen(n uint64) bool {
	_, ok := m.ahead[n]
	return n < m.next || ok
}

func (m *market) see(n uint64) {
	if n < m.next {
		return
	}
	m.ahead[n] = struct{}{}
	for {
		if _, ok := m.ahead[m.next]; !ok {
			return
		}
		delete(m.ahead, m.next)
		m.next++
	}
}

// market returns market n, opening its record. A bet may arrive before OPEN.
// st.mu must be held.
func (st *state) market(n uint64) *market {
	m := st.markets[n]
	if m == nil {
		m = &market{next: 1, ahead: map[uint64]struct{}{}, bets: map[uint64]*flake{}}
		st.markets[n] = m
	}
	return m
}
