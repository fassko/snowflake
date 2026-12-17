"use client";

import { useState } from "react";
import { encodeFunctionData, formatUnits, hexToBytes, isAddress, keccak256, slice, type Address, type Hex } from "viem";
import { useAccount, usePublicClient, useReadContract } from "wagmi";
import { erc20Abi, flareflakeAbi } from "@/lib/abi";
import { coston2, flareflakeAddress, marketId, opBet, opFlake, teeProxyUrl, usdt0Address } from "@/lib/config";
import { useMarket } from "@/lib/market";
import { encryptFlake, type TeePoint } from "@/lib/ecies";
import { canonical, flakeBytes, randomSalt } from "@/lib/flake";

type Phase = "idle" | "approving" | "dropping" | "dropped";

export function DropForm() {
  const { address, chainId, isConnected } = useAccount();
  const [side, setSide] = useState<"Y" | "N">("Y");
  const [amount, setAmount] = useState("1");
  const [phase, setPhase] = useState<Phase>("idle");
  const [error, setError] = useState("");
  const client = usePublicClient({ chainId: coston2.id });

  const configured = Boolean(flareflakeAddress);
  const units = toUnits(amount);
  const { data: balance } = useReadContract({
    address: usdt0Address,
    abi: erc20Abi,
    functionName: "balanceOf",
    args: address ? [address] : undefined,
    chainId: coston2.id,
    query: { enabled: Boolean(address) },
  });
  const { data: allowance, refetch: refetchAllowance } = useReadContract({
    address: usdt0Address,
    abi: erc20Abi,
    functionName: "allowance",
    args: address && flareflakeAddress ? [address, flareflakeAddress] : undefined,
    query: { enabled: Boolean(address && flareflakeAddress) },
  });
  const { data: fee } = useReadContract({
    address: flareflakeAddress || undefined,
    abi: flareflakeAbi,
    functionName: "quoteFee",
    args: [opFlake, opBet],
    query: { enabled: configured },
  });
  const { data: market } = useMarket();

  async function drop() {
    setError("");
    if (!address || !flareflakeAddress || !isAddress(flareflakeAddress)) return;
    if (chainId !== coston2.id) {
      setError("Switch the wallet to Coston2.");
      return;
    }
    if (units === undefined || units <= 0n) {
      setError("Enter an amount of USDT0.");
      return;
    }
    if (!market || market.status !== 1) {
      setError("This market is not open.");
      return;
    }
    if (fee === undefined) {
      setError("The fee is not in yet.");
      return;
    }
    if (!client) {
      setError("No Coston2 client");
      return;
    }
    const needsApproval = (allowance ?? 0n) < units;
    setPhase(needsApproval ? "approving" : "dropping");
    try {
      // The wallet prompt has to be the first request. Anything awaited before it
      // lets the browser drop the click, and the prompt never opens.
      if (needsApproval) {
        const approved = await sendTransaction(
          address,
          usdt0Address,
          encodeFunctionData({
            abi: erc20Abi,
            functionName: "approve",
            args: [flareflakeAddress, units],
          }),
        );
        await client.waitForTransactionReceipt({ hash: approved });
        await refetchAllowance();
      }
      setPhase("dropping");
      const tee = await teePoint(market.teeId);
      const plaintext = canonical(marketId, address, side, randomSalt());
      if (new TextEncoder().encode(plaintext).length + 113 !== flakeBytes) {
        throw new Error("The flake plaintext is the wrong width");
      }
      const ciphertext = encryptFlake(tee, new TextEncoder().encode(plaintext));
      if (ciphertext.length !== flakeBytes) throw new Error("The ciphertext is the wrong length");
      const dropped = await sendTransaction(
        address,
        flareflakeAddress,
        encodeFunctionData({
          abi: flareflakeAbi,
          functionName: "dropFlake",
          args: [marketId, units, `0x${bytesToHex(ciphertext)}`],
        }),
        fee,
      );
      await client.waitForTransactionReceipt({ hash: dropped });
      setPhase("dropped");
    } catch (err) {
      setPhase("idle");
      setError(explain(err));
    }
  }

  const feeText =
    fee === undefined
      ? "The confidential-compute fee is quoted in C2FLR and paid on top of the stake."
      : `The confidential-compute fee is ${formatUnits(fee, 18)} C2FLR, paid on top of the stake.`;

  return (
    <div className="drop-page">
      <h1 className="question">Drop a flake</h1>
      <p className="lead">The stake is public. The side is encrypted to this market’s TEE before it is sent.</p>
      {!configured ? <p className="notice">Set NEXT_PUBLIC_FLAREFLAKE_ADDRESS after the contract is deployed.</p> : null}
      <form
        className="drop"
        onSubmit={(event) => {
          event.preventDefault();
          void drop();
        }}
      >
        <fieldset>
          <legend>Side</legend>
          <label className={side === "Y" ? "choice on" : "choice"}>
            <input type="radio" name="side" checked={side === "Y"} onChange={() => setSide("Y")} />
            Yes, at least 1 cm
          </label>
          <label className={side === "N" ? "choice on" : "choice"}>
            <input type="radio" name="side" checked={side === "N"} onChange={() => setSide("N")} />
            No
          </label>
        </fieldset>
        <label className="amount">
          Stake, USDT0
          <span className="stake">
            <input inputMode="decimal" value={amount} onChange={(event) => setAmount(event.target.value)} />
            <button type="button" className="quiet" disabled={balance === undefined} onClick={() => setAmount(formatUnits(balance ?? 0n, 6))}>
              Max
            </button>
          </span>
        </label>
        <p className="aside">{feeText}</p>
        {phase === "approving" ? <p className="notice">Confirm the USDT0 approval in your wallet.</p> : null}
        {phase === "dropping" ? <p className="notice">Confirm the flake in your wallet.</p> : null}
        <button type="submit" disabled={!isConnected || !configured || phase === "approving" || phase === "dropping"}>
          {label(phase, isConnected, allowance, units)}
        </button>
        {error ? <p className="error">{error}</p> : null}
        {phase === "dropped" ? <p className="notice">The flake is in. It shows under My flakes once the transaction is in a block.</p> : null}
      </form>
    </div>
  );
}

function label(phase: Phase, connected: boolean, allowance: bigint | undefined, units: bigint | undefined): string {
  if (!connected) return "Connect a wallet first";
  if (phase === "approving") return "Confirm in your wallet";
  if (phase === "dropping") return "Confirm the flake";
  if (phase === "dropped") return "Drop another";
  if (units !== undefined && (allowance ?? 0n) < units) return "Approve and drop";
  return "Drop the flake";
}

type WalletProvider = {
  request: (args: { method: string; params?: unknown[] }) => Promise<unknown>;
};

function wallet(): WalletProvider {
  const provider = (window as unknown as { ethereum?: WalletProvider }).ethereum;
  if (!provider) throw new Error("No wallet found");
  return provider;
}

function sendTransaction(from: Address, to: Address, data: Hex, value = 0n): Promise<Hex> {
  const tx: { from: Address; to: Address; data: Hex; value?: Hex } = { from, to, data };
  if (value > 0n) tx.value = `0x${value.toString(16)}`;
  return wallet().request({ method: "eth_sendTransaction", params: [tx] }) as Promise<Hex>;
}

function explain(err: unknown): string {
  if (err && typeof err === "object" && "code" in err && err.code === 4001) return "The wallet rejected the request.";
  if (err && typeof err === "object" && "shortMessage" in err && typeof err.shortMessage === "string") return err.shortMessage;
  if (err instanceof Error) return err.message;
  return "The flake was not dropped";
}

function toUnits(amount: string): bigint | undefined {
  if (!/^\d+(\.\d{1,6})?$/.test(amount)) return undefined;
  const [whole, frac = ""] = amount.split(".");
  return BigInt(whole) * 1_000_000n + BigInt(frac.padEnd(6, "0"));
}

async function teePoint(expected: Address): Promise<TeePoint> {
  if (!teeProxyUrl) throw new Error("Set NEXT_PUBLIC_TEE_PROXY_URL to the market machine");
  const response = await fetch(`${teeProxyUrl}/info`);
  if (!response.ok) throw new Error(`The TEE proxy returned ${response.status}`);
  const body = (await response.json()) as { machineData?: { publicKey?: { x?: string; y?: string } } };
  const x = body.machineData?.publicKey?.x;
  const y = body.machineData?.publicKey?.y;
  if (!x || !y) throw new Error("The TEE proxy did not return a public key");
  const xb = hexToBytes(normalize(x));
  const yb = hexToBytes(normalize(y));
  const id = slice(keccak256(concatHex(xb, yb)), 12);
  if (id.toLowerCase() !== expected.toLowerCase()) {
    throw new Error("This proxy is not the market’s TEE");
  }
  return { x: xb, y: yb };
}

function normalize(value: string): Hex {
  const hex = value.startsWith("0x") ? value : `0x${value}`;
  return hex as Hex;
}

function concatHex(x: Uint8Array, y: Uint8Array): Hex {
  return `0x${bytesToHex(x)}${bytesToHex(y)}`;
}

function bytesToHex(bytes: Uint8Array): string {
  return [...bytes].map((b) => b.toString(16).padStart(2, "0")).join("");
}
