import { Gallery, Retry } from "@/components/project-row"
import { loadCatalog } from "@/lib/projects"
export const metadata = { title: "Library" }
export default async function Library() {
  const catalog = await loadCatalog()
  return catalog ? (
    <>
      <Gallery
        projects={catalog.projects.filter((p) => p.preset === "canon-v1")}
        library
      />
      {catalog.unread.length > 0 && (
        <p>
          Some markets are unavailable. <Retry />
        </p>
      )}
    </>
  ) : (
    <p>
      Couldn’t load your projects. <Retry />
    </p>
  )
}
