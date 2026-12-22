import { CatalogStatus } from "@/components/catalog-status"
import { Pair } from "@/components/pair"
import Link from "next/link"
import { loadCatalog } from "@/lib/projects"
import { Retry } from "@/components/project-row"
type Props = { params: Promise<{ mint: string }> }
export async function generateMetadata({ params }: Props) {
  const { mint } = await params
  const p = (await loadCatalog())?.projects.find((p) => p.mint === mint)
  if (!p) return { title: "Market" }
  return {
    title: p.symbol,
    description: `${p.name} (${p.symbol}) trades in ${p.quoteSymbol ?? "SOL"} on Canon.`,
  }
}
export default async function Project({ params }: Props) {
  const { mint } = await params
  const catalog = await loadCatalog(),
    p = catalog?.projects.find((p) => p.mint === mint)
  if (!catalog) return <CatalogStatus />
  if (!p)
    return (
      <div className="space-y-4">
        <Link href="/">Back to Explore</Link>
        <h1 className="text-2xl">
          {!catalog || catalog.unread.some((p) => p.mint === mint)
            ? "Market unavailable"
            : "No Canon project found for this mint"}
        </h1>
        <Retry />
      </div>
    )
  return (
    <>
      {catalog.staleAt && <CatalogStatus at={catalog.staleAt} />}
      <Pair
        key={p.mint}
        p={p}
        markets={catalog?.projects.filter((m) => m.quoteMint === p.mint)}
      />
    </>
  )
}
