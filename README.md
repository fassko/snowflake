# FlareFlake

Drop a flake on a white Christmas. The stake is public. The yes or no stays encrypted to a Flare Confidential Compute machine until the snow is read.

The market asks whether snow is on the ground in Rīga on Christmas morning 2026. Yes means station `RIGASLU` (Rīga Universitāte) reports `SNOWA` of at least 1 cm at 08:00 Riga time on 25 December 2026. If that row is missing, the machine uses the nearest reading between 06:00 and 10:00, then `HSNOW` for the same hour. Open-Meteo is recorded as a cross-check. LVĢMC decides.

Stakes are faucet USDT0 on Coston2 (`0xC1A5B41512496B80903D1f32d6dEa3a73212E71F`). This is a demonstration. Real-money betting would be regulated gambling.

```
web/            Next.js app: the market, drop a flake, my flakes, the explainer
flareflake/     Go extension and FlareFlake.sol
deploy/gcp/     How a production machine is registered
```

A flake is one bet. The drift is the total public stake. The thaw is settlement. A refunded flake has flaked out.

## What the machine does

`OPEN` records the market. `BET` decrypts a flake, checks that the plaintext names that bettor and that market, and keeps the side in memory. `SETTLE` waits until every numbered flake has arrived, fetches the LVĢMC CSV and Open-Meteo, and signs the depth, the outcome, and a two-bit side for each flake. `submitResult` checks that signature. `claim` pays `stake + stake × (losing pool − fee) / winning pool`, or the stake back when the flake is invalid, nobody bet the winning side, or the refund deadline has passed with no result.

Checked on 3 December 2026: `DATETIME` in the LVĢMC operational file is UTC. The newest stamp was 09:00 while UTC was 09:28 and Europe/Riga was 11:28. `SNOWA` and `HSNOW` are centimetres. 08:00 Riga time on 25 December 2026 is the CSV stamp `2026.12.25 06:00:00`.

The browser ciphertext is go-ethereum ECIES: a 65-byte ephemeral key, AES-128-CTR, and HMAC-SHA256. `web/test/ecies.test.ts` and `TestBrowserECIESDecrypts` share one ciphertext, and the Go test decrypts it with the fakenode key.

## Build

The module path is still `github.com/flare-foundation/fce-go-scaffold`. This tree's `fce-version` is `v0.0.3`.

The scaffold, its examples, and `fce` are the local checkout at `/Users/fassko/Documents/flare/fcc/v2-scaffold`:

```
v2-scaffold/scaffold/examples/direct          sealed bids, the pattern for a flake
v2-scaffold/scaffold/examples/external-api    a long-running fetch, the pattern for the snow reading
v2-scaffold/tooling                           the fce CLI
```

```bash
make -C /Users/fassko/Documents/flare/fcc/v2-scaffold/tooling install
```

```bash
cd flareflake/contracts && forge soldeer install && forge test
go test ./flareflake/...
cd web && npm install && npm test && npm run dev
```

The shared `docs/` directory is the scaffold's. The extension lives in `flareflake/`, not `template/`.

## Coston2

`fce` reads `instructionSender` from `flareflake/deployments/coston2.json`. The deploy script also writes `stakeToken`.

```bash
fce conformance ./flareflake
fce deploy -chain coston2 -account <name> ./flareflake
fce add-version -chain coston2 -account <name> -platform GCP_AMD_SEV,GCP_INTEL_TDX ./flareflake
fce governance -chain coston2 -account <name> -signers 0x… -threshold 1 ./flareflake
```

A short test market can use a test version and `fce run`. Disable that version before anyone uses the public market: a test machine's operator can read the sealed sides.

```bash
fce add-version -chain coston2 -account <name> -test ./flareflake
fce run -chain coston2 -account <name> ./flareflake
fce disable-version -chain coston2 -account <name> -test ./flareflake
```

Open the real market only on a Confidential Space production machine, and do not restart it while the market is open. A restart makes a new key and the sealed flakes cannot be opened. After `refundAfter` (31 December 2026 for the Christmas market), anyone can call `enableRefunds`.

The web app needs the deployed address and the machine's proxy:

```bash
cd web
cp .env.local.example .env.local
# NEXT_PUBLIC_FLAREFLAKE_ADDRESS, NEXT_PUBLIC_TEE_PROXY_URL
npm run dev
```

Faucet C2FLR and USDT0: https://faucet.flare.network/coston2

Production registration is in [deploy/gcp/README.md](deploy/gcp/README.md). The extension's commands and payloads are in [flareflake/README.md](flareflake/README.md).
