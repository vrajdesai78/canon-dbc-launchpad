import { CatalogStatus } from "@/components/catalog-status"
import { MarketBoard } from "@/components/market-board"

import { loadCatalog } from "@/lib/projects"

export default async function Explore() {
  const data = await loadCatalog()
  if (!data) return <CatalogStatus />
  return (
    <>
      {data.staleAt && <CatalogStatus at={data.staleAt} />}
      <MarketBoard
        projects={data.projects.filter((p) => p.preset === "parent-v1")}
        unread={!data.staleAt && data.unread.length > 0}
      />
    </>
  )
}
