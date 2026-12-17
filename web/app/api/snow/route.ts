import { readLiveSnow } from "@/lib/snow";

export const dynamic = "force-dynamic";

export async function GET() {
  try {
    const snow = await readLiveSnow();
    return Response.json(snow);
  } catch (err) {
    const message = err instanceof Error ? err.message : "The snow reading failed";
    return Response.json({ error: message }, { status: 502 });
  }
}
