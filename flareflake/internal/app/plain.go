package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/ethereum/go-ethereum/common"
	"github.com/flare-foundation/fce-go-scaffold/pkg/extension"
	"github.com/flare-foundation/fce-go-scaffold/pkg/node"
	"github.com/flare-foundation/fce-go-scaffold/pkg/payload"
)

// flakeTag opens every flake's plaintext, so no other ciphertext to this TEE
// counts as a flake.
const flakeTag = "FLAKE_V1"

// salt is 16 bytes of hex, so the plaintext width does not depend on the side.
var saltRE = regexp.MustCompile(`^[0-9a-f]{32}$`)

type flakePlain struct {
	Tag    string         `json:"tag"`
	Market string         `json:"market"`
	Bettor common.Address `json:"bettor"`
	Side   string         `json:"side"`
	Salt   string         `json:"salt"`
}

// canonical is the only plaintext the TEE accepts. Field order, padding and
// the checksummed address are fixed, so a YES and a NO are the same length.
func canonical(market uint64, bettor common.Address, side, salt string) string {
	return fmt.Sprintf(
		`{"tag":"FLAKE_V1","market":"%020d","bettor":"%s","side":"%s","salt":"%s"}`,
		market, bettor.Hex(), side, salt,
	)
}

// openFlake returns the side, or invalid when the ciphertext is not a flake by
// this bettor for this market. A sign-port failure is an error: counting the
// flake invalid would drop a valid one unnoticed. Refusals never carry the
// plaintext.
func openFlake(ctx context.Context, key TEEKey, ciphertext []byte, market uint64, bettor common.Address) (uint8, bool, error) {
	plain, err := key.Decrypt(ctx, ciphertext)
	if errors.Is(err, node.ErrBadRequest) {
		return sideInvalid, false, nil
	}
	if err != nil {
		return 0, false, extension.PublicError("decrypting the flake", err)
	}
	var f flakePlain
	if err := payload.DecodeJSON(plain, &f); err != nil {
		return sideInvalid, false, nil
	}
	if !saltRE.MatchString(f.Salt) || (f.Side != "Y" && f.Side != "N") || f.Tag != flakeTag {
		return sideInvalid, false, nil
	}
	if string(plain) != canonical(market, bettor, f.Side, f.Salt) {
		return sideInvalid, false, nil
	}
	if f.Side == "Y" {
		return sideYes, true, nil
	}
	return sideNo, true, nil
}
