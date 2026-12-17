import { createConfig, http } from "wagmi";
import { injected } from "@wagmi/core";
import { coston2 } from "./config";

export const wagmiConfig = createConfig({
  chains: [coston2],
  connectors: [injected()],
  transports: { [coston2.id]: http() },
  ssr: true,
});
