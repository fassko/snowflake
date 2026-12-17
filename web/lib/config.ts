import { defineChain, pad, stringToHex, type Address } from "viem";

export const coston2 = defineChain({
  id: 114,
  name: "Coston2",
  nativeCurrency: { name: "Coston2 FLR", symbol: "C2FLR", decimals: 18 },
  rpcUrls: { default: { http: ["https://coston2-api.flare.network/ext/C/rpc"] } },
  blockExplorers: { default: { name: "Coston2 explorer", url: "https://coston2-explorer.flare.network" } },
});

const faucetUsdt0 = "0xC1A5B41512496B80903D1f32d6dEa3a73212E71F";

export const usdt0Address = (process.env.NEXT_PUBLIC_USDT0_ADDRESS || faucetUsdt0) as Address;

export const flareflakeAddress = (process.env.NEXT_PUBLIC_FLAREFLAKE_ADDRESS || "") as Address | "";

export const teeProxyUrl = (process.env.NEXT_PUBLIC_TEE_PROXY_URL || "").replace(/\/$/, "");

export const marketId = BigInt(process.env.NEXT_PUBLIC_MARKET_ID || "1");

export const opFlake = pad(stringToHex("FLAKE"), { size: 32, dir: "right" });
export const opBet = pad(stringToHex("BET"), { size: 32, dir: "right" });

export const closesLabel = "23 Dec 2026, 23:59 Riga time";
export const observationLabel = "25 Dec 2026, 08:00 at Rīga Universitāte";

// RIGASLU, the same point the machine sends to Open-Meteo.
export const stationLat = "56.9548";
export const stationLon = "24.1047";
export const stationMap = `https://www.openstreetmap.org/?mlat=${stationLat}&mlon=${stationLon}#map=17/${stationLat}/${stationLon}`;
