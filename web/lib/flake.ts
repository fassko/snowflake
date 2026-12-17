import { getAddress, type Address } from "viem";

export const flakeBytes = 270;

// canonical is the only plaintext the TEE accepts. Market is 20 digits, the
// address is checksummed, and Y and N are the same length.
export function canonical(market: bigint, bettor: Address, side: "Y" | "N", salt: string): string {
  if (!/^[0-9a-f]{32}$/.test(salt)) throw new Error("Salt must be 32 lowercase hex characters");
  return `{"tag":"FLAKE_V1","market":"${market.toString().padStart(20, "0")}","bettor":"${getAddress(bettor)}","side":"${side}","salt":"${salt}"}`;
}

export function randomSalt(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  return [...bytes].map((b) => b.toString(16).padStart(2, "0")).join("");
}
