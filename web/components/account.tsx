import { CatalogStatus } from "@/components/catalog-status"
import { loadCatalog } from "@/lib/projects"
import { AccountView } from "./account-view"
import { Retry } from "./project-row"
export async function Account({ creator = false }: { creator?: boolean }) {
  const catalog = await loadCatalog()
  if (!catalog)
    return <CatalogStatus title={creator ? "My launches" : "Holdings"} />
  return (
    <>
      {catalog.staleAt && <CatalogStatus at={catalog.staleAt} />}
      <AccountView projects={catalog.projects} creator={creator} />
      {!catalog.staleAt && !!catalog.unread.length && (
        <p className="mt-6">
          Some markets unavailable <Retry />
        </p>
      )}
    </>
  )
}
