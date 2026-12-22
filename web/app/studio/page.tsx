import { ParentLaunch } from "@/components/parent-launch"
import { parentMints } from "@/lib/markets"
import { loadCatalog } from "@/lib/projects"
export const metadata = {
  title: "Launch",
  description:
    "Add an image, name and ticker, then choose the token your market trades in.",
}
async function loadThresholds() {
  const base = process.env.CANON_API_URL ?? "http://127.0.0.1:8080"
  const thresholds: Record<string, string> = {}
  for (const [symbol, mint] of Object.entries(parentMints)) {
    try {
      const response = await fetch(`${base}/v1/launch/target`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ quoteMint: mint }),
        cache: "no-store",
        signal: AbortSignal.timeout(21000),
      })
      if (!response.ok) continue
      const body = (await response.json()) as {
        network?: string
        quoteSymbol?: string
        thresholdUnits?: string
      }
      if (
        body.network === "devnet" &&
        body.quoteSymbol === symbol &&
        body.thresholdUnits
      )
        thresholds[symbol] = body.thresholdUnits
    } catch {
      continue
    }
  }
  return thresholds
}
export default async function StudioPage() {
  const [thresholds, catalog] = await Promise.all([
    loadThresholds(),
    loadCatalog(),
  ])
  const listed = (catalog?.projects ?? []).map(({ mint, name, symbol }) => ({
    mint,
    name,
    symbol,
  }))
  return <ParentLaunch thresholds={thresholds} listed={listed} />
}
