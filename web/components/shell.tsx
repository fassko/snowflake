"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { CSSProperties, ReactNode } from "react";
import { formatUnits, type Address } from "viem";
import { useAccount, useConnect, useDisconnect, useReadContract, useSwitchChain } from "wagmi";
import { erc20Abi } from "@/lib/abi";
import { coston2, flareflakeAddress, usdt0Address } from "@/lib/config";

const links = [
  ["/", "The market"],
  ["/drop", "Drop a flake"],
  ["/mine", "My flakes"],
  ["/sealed", "How it's sealed"],
];

export function Shell({ children }: { children: ReactNode }) {
  const path = usePathname();
  return (
    <>
      <div className="ledge" />
      <div className="snowfield" aria-hidden="true">
        {Array.from({ length: 40 }, (_, index) => (
          <span key={index} className="falling" style={flakeStyle(index)}>
            ❆
          </span>
        ))}
      </div>
      <div className="sheet">
        <header className="top">
          <div>
            <Link href="/" className="mark">
              <img src="/flareflake-logo.jpg" alt="" width={44} height={44} />
              FlareFlake
            </Link>
            <p className="where">Rīga, Christmas 2026</p>
          </div>
          <Wallet />
        </header>
        <nav className="nav">
          {links.map(([href, label]) => (
            <Link key={href} href={href} aria-current={path === href ? "page" : undefined}>
              {label}
            </Link>
          ))}
        </nav>
        {children}
        <Contract />
      </div>
    </>
  );
}

function flakeStyle(index: number): CSSProperties {
  return {
    left: `${(index * 17) % 96 + 2}%`,
    animationDuration: `${9 + (index % 11) * 0.9}s`,
    animationDelay: `${-((index * 1.7) % 18)}s`,
    fontSize: `${0.55 + (index % 7) * 0.14}rem`,
  };
}

function Contract() {
  return (
    <p className="contract">
      <a href="https://github.com/fassko/flareflake" target="_blank" rel="noreferrer">
        GitHub
      </a>
      {flareflakeAddress ? (
        <>
          {" · "}
          Contract{" "}
          <a
            href={`${coston2.blockExplorers.default.url}/address/${flareflakeAddress}`}
            target="_blank"
            rel="noreferrer"
          >
            {flareflakeAddress}
          </a>
        </>
      ) : null}
    </p>
  );
}

function Usdt0Balance({ account }: { account: Address }) {
  const { data } = useReadContract({
    address: usdt0Address,
    abi: erc20Abi,
    functionName: "balanceOf",
    args: [account],
    chainId: coston2.id,
  });
  if (data === undefined) return null;
  return <span className="balance">{formatUnits(data, 6)} USDT0</span>;
}

function Wallet() {
  const { address, isConnected, chainId } = useAccount();
  const { connect, connectors, isPending } = useConnect();
  const { disconnect } = useDisconnect();
  const { switchChain } = useSwitchChain();
  if (!isConnected) {
    return (
      <button type="button" onClick={() => connect({ connector: connectors[0] })} disabled={isPending}>
        {isPending ? "Connecting" : "Connect wallet"}
      </button>
    );
  }
  return (
    <div className="wallet">
      {address ? <Usdt0Balance account={address} /> : null}
      {chainId !== coston2.id ? (
        <button type="button" onClick={() => switchChain({ chainId: coston2.id })}>
          Switch to Coston2
        </button>
      ) : address ? (
        <span className="who">{address.slice(0, 6)}…{address.slice(-4)}</span>
      ) : null}
      <button type="button" className="quiet" onClick={() => disconnect()}>
        Disconnect
      </button>
    </div>
  );
}
