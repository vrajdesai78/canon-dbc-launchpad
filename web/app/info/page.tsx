import { loadCatalog, tokens, type Project } from "@/lib/projects"
import { Walkthrough } from "./walkthrough"
import "./info.css"

export const metadata = { title: "How Canon works" }

// Finalized burns only, added up by the token that was burned.
function burned(projects: Project[]) {
  const totals: Record<string, bigint> = {}
  for (const p of projects)
    for (const b of p.burns ?? []) {
      const symbol = p.quoteSymbol ?? "SOL"
      totals[symbol] = (totals[symbol] ?? BigInt(0)) + BigInt(b.burnedUnits)
    }
  return Object.fromEntries(
    Object.entries(totals).map(([symbol, n]) => [symbol, tokens(String(n), 6)])
  )
}

export default async function Info({
  searchParams,
}: {
  searchParams: Promise<{ coin?: string }>
}) {
  const [{ coin }, catalog] = await Promise.all([searchParams, loadCatalog()])
  return (
    <Walkthrough initialCoin={coin} burned={burned(catalog?.projects ?? [])} />
  )
}
