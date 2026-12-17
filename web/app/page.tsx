import { MarketView } from "@/components/market-view";
import { readLiveSnow } from "@/lib/snow";

export const dynamic = "force-dynamic";

export default async function Home() {
  let snow;
  let snowError: string | undefined;
  try {
    snow = await readLiveSnow();
  } catch (err) {
    snowError = err instanceof Error ? err.message : "The snow reading failed";
  }
  return <MarketView snow={snow} snowError={snowError} />;
}
