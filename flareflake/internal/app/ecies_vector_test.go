package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/crypto/ecies"
	"github.com/flare-foundation/fce-go-scaffold/internal/fakenode"
	"github.com/stretchr/testify/require"
)

// browserEphemeral and browserIV are the fixed inputs web/lib/ecies.ts uses
// for the day-1 vector. The ciphertext is what fcc-node's ECIES decrypts.
const (
	browserEphemeral  = "0101010101010101010101010101010101010101010101010101010101010101"
	browserIV         = "02020202020202020202020202020202"
	browserCiphertext = "041b84c5567b126440995d3ed5aaba0565d71e1834604819ff9c17f5e9d5dd078f70beaf8f588b541507fed6a642c5ab42dfdf8120a7f639de5122d47a69a8e8d102020202020202020202020202020202eca6413f4290a5ea7465e176a6f3fb310743ab423b522061efbd7bcf686cc5b9fd564e6641c549aa8f29ef9a86d4a9fa69ec6ba030d771b0f472a9ca24622b004624640d9831a766b059b6e0d3e64797842f60add26a87b8920032e2b3a03995ff9cc7d5d0ab7f28ec958ff337e0d652bd672ab6c74ea5660ab99844a4946366b0ea92507f3a34177e268a28d2a865fe424239de65ab57b26f8b2c125d7c0cda1d68f9f3e37432841d8c354ab0f42c0e306d60398e9b1b9734635bc8c1"
)

func TestBrowserECIESDecrypts(t *testing.T) {
	plain := canonical(1, alice, "Y", "0123456789abcdef0123456789abcdef")
	require.Len(t, plain, flakePlaintextLen)

	eph, err := crypto.HexToECDSA(browserEphemeral)
	require.NoError(t, err)
	iv, err := hex.DecodeString(browserIV)
	require.NoError(t, err)
	ct, err := browserEncrypt(eph, fakenode.PublicKey(), iv, []byte(plain))
	require.NoError(t, err)
	require.Len(t, ct, maxFlakeCiphertext)

	opened, err := ecies.ImportECDSA(fakenodeKey()).Decrypt(ct, nil, nil)
	require.NoError(t, err)
	require.Equal(t, plain, string(opened))

	require.Equal(t, browserCiphertext, hex.EncodeToString(ct))
}

func fakenodeKey() *ecdsa.PrivateKey {
	key, err := crypto.HexToECDSA("4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318")
	if err != nil {
		panic(err)
	}
	return key
}

// browserEncrypt is go-ethereum's ECIES for secp256k1 (AES-128-CTR, HMAC-SHA256)
// with the ephemeral key and IV supplied, which Encrypt draws from its reader.
func browserEncrypt(eph *ecdsa.PrivateKey, pub *ecies.PublicKey, iv, msg []byte) ([]byte, error) {
	r := ecies.ImportECDSA(eph)
	z, err := r.GenerateShared(pub, 16, 16)
	if err != nil {
		return nil, err
	}
	ke, km := browserKeys(z)
	block, err := aes.NewCipher(ke)
	if err != nil {
		return nil, err
	}
	em := make([]byte, len(iv)+len(msg))
	copy(em, iv)
	cipher.NewCTR(block, iv).XORKeyStream(em[len(iv):], msg)

	mac := hmac.New(sha256.New, km)
	mac.Write(em)
	tag := mac.Sum(nil)

	rb := crypto.S256().Marshal(r.X, r.Y)
	out := make([]byte, 0, len(rb)+len(em)+len(tag))
	out = append(out, rb...)
	out = append(out, em...)
	out = append(out, tag...)
	return out, nil
}

func browserKeys(z []byte) (ke, km []byte) {
	k := browserKDF(sha256.New(), z, 32)
	ke = k[:16]
	mac := sha256.New()
	mac.Write(k[16:])
	km = mac.Sum(nil)
	return ke, km
}

func browserKDF(h hash.Hash, z []byte, n int) []byte {
	var counter [4]byte
	k := make([]byte, 0, n)
	for c := uint32(1); len(k) < n; c++ {
		binary.BigEndian.PutUint32(counter[:], c)
		h.Reset()
		h.Write(counter[:])
		h.Write(z)
		k = h.Sum(k)
	}
	return k[:n]
}
