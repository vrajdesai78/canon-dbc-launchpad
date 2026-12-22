import { CatalogStatus } from "@/components/catalog-status"
import { Pair } from "@/components/pair"
import Link from "next/link"
import { loadCatalog, loadProject } from "@/lib/projects"
import { Retry } from "@/components/project-row"
type Props = { params: Promise<{ mint: string }> }
async function find(mint: string) {
  const catalog = await loadCatalog()
  const listed = catalog?.projects.find((p) => p.mint === mint)
  if (listed) return { catalog, p: listed }
  const p = await loadProject(mint)
  return { catalog, p: p === "missing" ? null : p, missing: p === "missing" }
}
export async function generateMetadata({ params }: Props) {
  const { p } = await find((await params).mint)
  if (!p) return { title: "Market" }
  return {
    title: p.symbol,
    description: `${p.name} (${p.symbol}) trades in ${p.quoteSymbol ?? "SOL"} on Canon.`,
    robots: p.listed === false ? { index: false } : undefined,
  }
}
export default async function Project({ params }: Props) {
  const { catalog, p, missing } = await find((await params).mint)
  if (!p && !catalog) return <CatalogStatus />
  if (!p)
    return (
      <div className="space-y-4">
        <Link href="/">Back to Explore</Link>
        <h1 className="text-2xl">
          {missing
            ? "No Canon project found for this mint"
            : "Market unavailable"}
        </h1>
        <Retry />
      </div>
    )
  return (
    <>
      {catalog?.staleAt && <CatalogStatus at={catalog.staleAt} />}
      {p.listed === false && (
        <p role="note" className="surface mb-5 text-sm">
          Unlisted market. Names and symbols can be copied, so check both
          addresses before trading. It trades in {p.quoteSymbol ?? "SOL"},{" "}
          <a
            className="break-all underline underline-offset-4"
            target="_blank"
            rel="noreferrer"
            href={`https://explorer.solana.com/address/${p.quoteMint}?cluster=devnet`}
          >
            {p.quoteMint}
          </a>
          .
        </p>
      )}
      <Pair
        key={p.mint}
        p={p}
        markets={catalog?.projects.filter((m) => m.quoteMint === p.mint) ?? []}
      />
    </>
  )
}
