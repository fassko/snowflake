"use client";

import { useEffect, useState } from "react";
import { formatUnits, type Address } from "viem";
import { useAccount, usePublicClient, useWriteContract } from "wagmi";
import { flareflakeAbi } from "@/lib/abi";
import { coston2, flareflakeAddress, marketId } from "@/lib/config";
import { toMarket } from "@/lib/market";

type Row = {
  number: bigint;
  amount: bigint;
  payout?: bigint;
  claimed: boolean;
  ready: boolean;
};

export function MyFlakes() {
  const { address, isConnected } = useAccount();
  const client = usePublicClient({ chainId: coston2.id });
  const write = useWriteContract();
  const [rows, setRows] = useState<Row[]>([]);
  const [note, setNote] = useState("");
  const [refunds, setRefunds] = useState(false);
  const [loaded, setLoaded] = useState(false);

  const contract = configuredContract();

  useEffect(() => {
    if (!address || !contract || !client) return;
    let gone = false;
    const leave = (event: MouseEvent) => {
      const target = event.target;
      if (!(target instanceof Element)) return;
      const link = target.closest("a[href]");
      if (!(link instanceof HTMLAnchorElement) || link.target === "_blank") return;
      const url = new URL(link.href, location.href);
      if (url.origin === location.origin && url.pathname !== location.pathname) gone = true;
    };
    document.addEventListener("click", leave, true);
    void load(client, contract, address, () => gone)
      .then((found) => {
        if (gone) return;
        setRows(found.rows);
        setNote(found.note);
        setRefunds(found.refunds);
        setLoaded(true);
      })
      .catch(() => {
        if (gone) return;
        setNote("Your flakes could not be read.");
        setLoaded(true);
      });
    return () => {
      gone = true;
      document.removeEventListener("click", leave, true);
    };
  }, [address, client, contract]);

  if (!contract) {
    return (
      <>
        <h1 className="question">My flakes</h1>
        <p className="notice">Set NEXT_PUBLIC_FLAREFLAKE_ADDRESS to read flakes.</p>
      </>
    );
  }
  if (!isConnected) {
    return (
      <>
        <h1 className="question">My flakes</h1>
        <p className="notice">Connect a wallet to see your flakes.</p>
      </>
    );
  }

  return (
    <>
      <h1 className="question">My flakes</h1>
      {note ? <p className="aside">{note}</p> : null}
      {!loaded ? <p>Reading your flakes.</p> : null}
      {loaded && rows.length === 0 ? <p>No flakes from this wallet yet.</p> : null}
      <ul className="flakes">
        {rows.map((row) => {
          const stamp = stampOf(row);
          return (
            <li key={row.number.toString()}>
              <span className="flake-mark" aria-hidden="true">
                ❆
              </span>
              <span className="flake-body">
                <span className="flake-no">Flake {row.number.toString()}</span>
                <strong className="flake-amount">{formatUnits(row.amount, 6)} USDT0</strong>
                {stamp.detail ? <span className="flake-detail">{stamp.detail}</span> : null}
              </span>
              <span className={`stamp ${stamp.kind}`}>{stamp.label}</span>
              {row.ready && !row.claimed ? (
                <button
                  type="button"
                  onClick={() =>
                    write.writeContract({
                      address: contract,
                      abi: flareflakeAbi,
                      functionName: "claim",
                      args: [marketId, row.number],
                    })
                  }
                >
                  Claim
                </button>
              ) : null}
            </li>
          );
        })}
      </ul>
      {refunds ? (
        <button
          type="button"
          onClick={() =>
            write.writeContract({
              address: contract,
              abi: flareflakeAbi,
              functionName: "enableRefunds",
              args: [marketId],
            })
          }
        >
          Open refunds
        </button>
      ) : null}
      {write.error ? <p className="error">{write.error.message}</p> : null}
    </>
  );
}

function stampOf(row: Row): { label: string; kind: string; detail?: string } {
  if (row.claimed) return { label: "claimed", kind: "paid" };
  if (!row.ready || row.payout === undefined) return { label: "sealed", kind: "sealed" };
  if (row.payout === 0n) return { label: "lost", kind: "lost" };
  if (row.payout === row.amount) return { label: "back", kind: "paid", detail: "Stake returned" };
  return { label: "thaw", kind: "paid", detail: `Pays ${formatUnits(row.payout, 6)} USDT0` };
}

function configuredContract(): Address | undefined {
  if (flareflakeAddress === "") return undefined;
  return flareflakeAddress;
}

async function load(
  client: NonNullable<ReturnType<typeof usePublicClient>>,
  contract: Address,
  bettor: Address,
  cancelled: () => boolean,
): Promise<{ rows: Row[]; note: string; refunds: boolean }> {
  const market = toMarket(
    await client.readContract({
      address: contract,
      abi: flareflakeAbi,
      functionName: "markets",
      args: [marketId],
    }),
  );
  if (cancelled()) return { rows: [], note: "", refunds: false };
  const now = BigInt(Math.floor(Date.now() / 1000));
  const refunds = market.status === 1 && now > market.refundAfter;
  const rows: Row[] = [];
  for (let number = 1n; number <= market.betCount; number++) {
    if (cancelled()) return { rows: [], note: "", refunds: false };
    const bet = await client.readContract({
      address: contract,
      abi: flareflakeAbi,
      functionName: "bets",
      args: [marketId, number],
    });
    if (bet[0].toLowerCase() !== bettor.toLowerCase()) continue;
    let payout: bigint | undefined;
    let ready = false;
    try {
      payout = await client.readContract({
        address: contract,
        abi: flareflakeAbi,
        functionName: "previewPayout",
        args: [marketId, number],
      });
      ready = true;
    } catch {
      ready = false;
    }
    rows.push({ number, amount: bet[1], payout, claimed: bet[3], ready });
  }
  return { rows, note: "", refunds };
}
