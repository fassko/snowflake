"use client";

import Link from "next/link";
import { formatUnits } from "viem";
import { flareflakeAddress, stationLat, stationLon, stationMap } from "@/lib/config";
import { useMarket } from "@/lib/market";
import type { LiveSnow } from "@/lib/snow";

const statusName = ["Not opened", "Open", "Settled", "Refunds open", "Cancelled"];

export function MarketView({ snow, snowError }: { snow?: LiveSnow; snowError?: string }) {
  const ready = Boolean(flareflakeAddress);
  const { data: market } = useMarket();

  const drift = market ? formatUnits(market.totalStaked, 6) : undefined;
  const status = market ? statusName[Number(market.status)] ?? "Unknown" : undefined;

  return (
    <>
      <h1 className="question">Will there be snow on the ground in Rīga on Christmas morning?</h1>
      <p className="lead">
        A flake is a stake of faucet USDT0 on Coston2. The amount is public. The yes or no stays sealed until the thaw.
      </p>
      <p className="play">
        <span className="play-mark" aria-hidden="true">
          ❆
        </span>
        <span>
          Rīga claims the{" "}
          <a
            href="https://en.wikipedia.org/wiki/Christmas_tree#Possible_predecessors"
            target="_blank"
            rel="noreferrer"
          >
            first Christmas tree
          </a>. In 1510 the Brotherhood of Blackheads raised one in Town Hall Square, danced around it, and burned it.
        </span>
      </p>
      <div className="board">
        <p className="pot">
          <span className="flake-mark" aria-hidden="true">
            ❆
          </span>
          <span className="flake-body">
            <strong className="flake-amount">
              {drift === undefined ? (ready ? "Reading the contract" : "The contract address is not set") : `${trim(drift)} USDT0`}
            </strong>
            <span className="flake-no">staked</span>
          </span>
          {status ? <span className={`stamp ${statusKind(status)}`}>{status}</span> : null}
        </p>
        <ul className="chips">
          <li>
            <span className="flake-no">Flakes</span>
            <strong>{market ? flakes(market.betCount) : ready ? "Reading" : "Not set"}</strong>
          </li>
          <li>
            <span className="flake-no">Window</span>
            <strong>{market && market.closesAt > 0n ? riga(market.closesAt) : "23 Dec 2026, 23:59"}</strong>
          </li>
          <li>
            <span className="flake-no">Live snow</span>
            <strong>{snow ? `${snow.centimetres} cm` : "Waiting"}</strong>
            <span className="aside">{snow ? snow.observedAtRiga : snowError ?? "The operational file is not in yet"}</span>
          </li>
          <li>
            <span className="flake-no">Station</span>
            <a href={stationMap} target="_blank" rel="noreferrer">
              {stationLat}° N, {stationLon}° E
            </a>
          </li>
        </ul>
        <p className="observe">
          08:00 Riga time on 25 Dec, at Rīga Universitāte. Yes if the snow is at least 1 cm.
          {snow ? <span className="aside">{snow.note}</span> : null}
          {market && market.status === 2 ? settledLine(market.outcome, market.snowMm, market.refundAll) : null}
        </p>
      </div>
      <p className="actions">
        <Link className="button" href="/drop">
          Drop a flake
        </Link>
      </p>
    </>
  );
}

function statusKind(status: string): string {
  if (status === "Open") return "sealed";
  if (status === "Settled") return "paid";
  return "lost";
}

function settledLine(outcome: number, snowMm: number, refundAll: boolean) {
  if (refundAll) return <span className="aside">Nobody held the winning side, so every flake is paid back.</span>;
  const depth = (snowMm / 10).toFixed(1);
  return (
    <span className="aside">
      {outcome === 1 ? "Yes" : "No"}. The station read {depth} cm.
    </span>
  );
}

function riga(seconds: bigint): string {
  return new Intl.DateTimeFormat("en-GB", {
    timeZone: "Europe/Riga",
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(Number(seconds) * 1000));
}

function flakes(count: bigint): string {
  if (count === 1n) return "1 flake";
  return `${count.toString()} flakes`;
}

function trim(value: string): string {
  return value.replace(/\.0+$/, "").replace(/(\.\d*?)0+$/, "$1");
}
