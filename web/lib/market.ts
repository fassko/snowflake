"use client";

import type { Address, Hex } from "viem";
import { useReadContract } from "wagmi";
import { flareflakeAbi } from "@/lib/abi";
import { flareflakeAddress, marketId } from "@/lib/config";

export type Market = {
  teeId: Address;
  closesAt: bigint;
  resolveAt: bigint;
  refundAfter: bigint;
  betCount: bigint;
  status: number;
  snowMm: number;
  openMeteoMm: number;
  outcome: number;
  feeBps: number;
  poolsReady: boolean;
  refundAll: boolean;
  yesPool: bigint;
  noPool: bigint;
  invalidStake: bigint;
  feeOnLosing: bigint;
  totalStaked: bigint;
  sides: Hex;
};

type RawMarket = readonly [
  Address,
  number | bigint,
  number | bigint,
  number | bigint,
  number | bigint,
  number,
  number,
  number,
  number,
  number,
  boolean,
  boolean,
  bigint,
  bigint,
  bigint,
  bigint,
  bigint,
  Hex,
];

function asBigint(value: number | bigint): bigint {
  return typeof value === "bigint" ? value : BigInt(value);
}

// The public getter returns one value per field. viem gives that back as a list.
export function toMarket(row: RawMarket): Market {
  return {
    teeId: row[0],
    closesAt: asBigint(row[1]),
    resolveAt: asBigint(row[2]),
    refundAfter: asBigint(row[3]),
    betCount: asBigint(row[4]),
    status: row[5],
    snowMm: row[6],
    openMeteoMm: row[7],
    outcome: row[8],
    feeBps: row[9],
    poolsReady: row[10],
    refundAll: row[11],
    yesPool: row[12],
    noPool: row[13],
    invalidStake: row[14],
    feeOnLosing: row[15],
    totalStaked: row[16],
    sides: row[17],
  };
}

export function useMarket() {
  const ready = Boolean(flareflakeAddress);
  const query = useReadContract({
    address: flareflakeAddress || undefined,
    abi: flareflakeAbi,
    functionName: "markets",
    args: [marketId],
    query: { enabled: ready },
  });
  return { ...query, data: query.data ? toMarket(query.data) : undefined };
}
