import path from "node:path";
import { fileURLToPath } from "node:url";
import type { NextConfig } from "next";

const teeProxyUpstream = (process.env.TEE_PROXY_UPSTREAM || "http://127.0.0.1:18080").replace(/\/$/, "");

const nextConfig: NextConfig = {
  reactStrictMode: true,
  outputFileTracingRoot: path.dirname(fileURLToPath(import.meta.url)),
  async rewrites() {
    return [{ source: "/tee-proxy/:path*", destination: `${teeProxyUpstream}/:path*` }];
  },
};

export default nextConfig;
