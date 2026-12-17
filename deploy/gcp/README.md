# Production machine

FlareFlake's public market runs on a Google Cloud Confidential Space VM. A test machine is not enough: its operator can read the sealed sides.

`fce` deploys the contract, allows the image, and sets governance. It does not create the VM. Follow the current guide, then the checks below:

https://dev.flare.network/fcc/guides/deploy-on-gcp

The scaffold notes in [docs/production.md](../docs/production.md) describe the same shape: tee-proxy, Redis, and an indexer outside the VM, tee-node inside it with `MODE=0`. There is no Terraform module in this repo. Do not copy a proxy address or a keystore out of another project.

## 1. Allow the image

From this repo, with `fce` installed from `/Users/fassko/Documents/flare/fcc/v2-scaffold/tooling` and an account that owns the extension:

```bash
make image
fce add-version -chain coston2 -account <name> -platform GCP_AMD_SEV,GCP_INTEL_TDX ./flareflake
fce governance -chain coston2 -account <name> -signers 0x… -threshold 1 ./flareflake
```

`make image` prints `fce/flareflake` and its config digest. That digest is what `add-version` allows. Push the image somewhere the VM can pull it, and give Confidential Space that digest, not a moving tag.

Disable the test version before the market opens:

```bash
fce disable-version -chain coston2 -account <name> -test ./flareflake
```

## 2. Launch and register

Use the production Confidential Space image, not the debug image. AMD SEV on N2D or Intel TDX on C3. Set `tee-restart-policy` to `Never`. A restart is a new machine, with a new key and empty memory, and every flake sealed to the old key becomes unreadable.

The image's launch policy expects the usual tee-node variables: `PROXY_URL`, `INITIAL_OWNER`, `EXTENSION_ID`, `CHAIN_ID`, and the governance signers. FlareFlake adds none of its own.

Register the machine with the extension. `openMarket` then picks it with `_randomTee`. Point the web app's `NEXT_PUBLIC_TEE_PROXY_URL` at that machine's public proxy, and check `GET /info`:

- `codeHash` is the digest `fce add-version` allowed, not tee-node's test hash.
- `machineData.publicKey` is the key bettors encrypt to. Its address is the market's `teeId`.

## 3. Keep it up

Leave the VM running from launch through 25 December. Betting closes 23 December 2026 at 23:59 Riga time. Call `settle`, then `submitResult`, once the 08:00 reading is in the operational file. Settle within about two days, while that file still holds the row. The 365-day archive is the fallback.

If there is still no result on 31 December 2026, `enableRefunds` pays every flake back at its stake.
