import { CatalogStatus } from "@/components/catalog-status"
import { HomeBoard } from "@/components/home-board"

import { loadCatalog } from "@/lib/projects"

export default async function Explore({
  searchParams,
}: {
  searchParams: Promise<{ q?: string }>
}) {
  const { q } = await searchParams
  const data = await loadCatalog()
  if (!data) return <CatalogStatus />
  return (
    <>
      {data.staleAt && <CatalogStatus at={data.staleAt} />}
      <HomeBoard
        projects={data.projects.filter(
          (p) => p.preset === "parent-v1" || p.preset === "canon-v1"
        )}
        unread={!data.staleAt && data.unread.length > 0}
        initialQuery={typeof q === "string" ? q : ""}
      />
    </>
  )
}
