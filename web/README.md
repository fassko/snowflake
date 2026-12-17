# FlareFlake

Drop a flake on a white Christmas.
The stake is public.
The yes or no stays encrypted until the snow is read.

The market asks whether snow is on the ground in Rīga on Christmas morning 2026.
Yes means station RIGASLU (Rīga Universitāte) reports at least 1 cm at 08:00 Riga time on 25 December 2026.
The live site is [flareflake.vercel.app](https://flareflake.vercel.app).

Stakes are faucet USDT0 on Coston2 (`0xC1A5B41512496B80903D1f32d6dEa3a73212E71F`).
This is a demonstration.
Real-money betting would be regulated gambling.

## The market

A flake is one stake.
The amount sits in the contract.
The side is encrypted to the Flare Confidential Compute machine that will read the snow.
A copied ciphertext fails, because the plaintext names the bettor and the market.
The page shows the drift, the total stake.

Betting closes at 23:59 Riga time on 23 December 2026.
On Christmas morning the machine reads the Latvian Environment, Geology and Meteorology Centre file for RIGASLU, records Open-Meteo as a cross-check, and signs the depth and every side.
LVĢMC decides.
Winners are paid from the losing pool.
If the machine restarts before then, its key is gone and the sealed sides cannot be opened.
After 31 December, with no result, anyone can open refunds and each flake is paid back at its stake.

Faucet C2FLR and USDT0: https://faucet.flare.network/coston2

## Run it

Node.js 20 or newer.

```bash
cp .env.local.example .env.local
npm install
npm test
npm run dev
```

Leave `NEXT_PUBLIC_FLAREFLAKE_ADDRESS` empty to browse without a wallet.
Set it to the deployed FlareFlake contract to drop a flake.
`NEXT_PUBLIC_TEE_PROXY_URL` is `/tee-proxy`.
`next.config.ts` forwards that path to `TEE_PROXY_UPSTREAM`, because the proxy sends no CORS headers.

The home page also reads the public operational snow file from data.gov.lv.
That reading is the latest public depth.
The sealed Christmas result is the 08:00 reading on 25 December.
