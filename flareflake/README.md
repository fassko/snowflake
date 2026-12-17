# flareflake

The extension directory. `fce`, installed from `/Users/fassko/Documents/flare/fcc/v2-scaffold/tooling`, builds `flareflake/Dockerfile`, deploys `flareflake/contracts`, and runs the image from `flareflake/cmd/extension`.

The sealed-bid pattern is `v2-scaffold/scaffold/examples/direct`. The weather fetch follows `v2-scaffold/scaffold/examples/external-api`. Those examples stay in the scaffold checkout.

There is no extension environment variable. The LVĢMC and Open-Meteo URLs are constants in the attested image.

## Commands

`op.Type` is `FLAKE`. The command is `OPEN`, `BET`, or `SETTLE`.

| Command | Payload | Result |
|---|---|---|
| `OPEN` | `(uint64 market, uint64 closesAt, uint64 resolveAt)` | the same payload |
| `BET` | `(uint64 market, uint64 number, address bettor, uint256 amount, bytes ciphertext)` | `(uint64 market, uint64 number, bool valid)` |
| `SETTLE` | `(uint64 market, uint64 bets)` | `(uint64 market, uint64 bets, int32 snowMm, int32 openMeteoMm, uint8 outcome, bytes sides, bytes signature)` |

`BET` never returns the side. `valid` is false when the ciphertext cannot be decrypted, or the plaintext is not the canonical flake for that bettor and market. The flake is still counted, and the contract refunds it.

The plaintext is 157 bytes:

```text
{"tag":"FLAKE_V1","market":"00000000000000000001","bettor":"0x…checksum…","side":"Y","salt":"<32 lowercase hex>"}
```

`side` is `Y` or `N`. The ciphertext on chain is exactly 270 bytes.

`sides` packs two bits per bet number, from 1: 0 invalid, 1 yes, 2 no. Bet 1 is the low bits of the first byte.

`SETTLE` is long-running. It refuses with `error: bet N missing` until bets `1..N` are all present. The same ciphertext for an existing number is a no-op. A different ciphertext for that number is refused.

The signed digest is

```text
keccak256(abi.encode("FLAKE_RESULT_V1", market, keccak256(abi.encode(bets, snowMm, openMeteoMm, outcome, sides))))
```

`outcome` is 1 for yes and 2 for no. `openMeteoMm` is -1 when that source is missing. LVĢMC decides either way. The threshold is 10 mm.

The observation is 08:00 Europe/Riga on the calendar date of `resolveAt`. `DATETIME` in the CSV is UTC, so that row is `06:00:00` UTC in December.

## Contract

`openMarket(closesAt, resolveAt, refundAfter)` picks one production TEE. `dropFlake` escrows USDT0 and sends `BET`. `settle` sends `SETTLE` after betting has closed and `resolveAt` has passed. `submitResult` stores the signed outcome and the pool totals. `claim` pays one flake. `enableRefunds` opens after `refundAfter` if there is still no result. `cancelMarket` refunds an open market.

The fee is 0 to 200 bps of the losing pool, snapshotted at settlement. The default is 0. Stake bounds default to 1 and 1000 USDT0 (6 decimals). A market holds at most 128 flakes.

`forge test` in `contracts/` covers the payout dust, the fee, refunds, the signature, and the shared `OPEN` fixture.
