"use client"
import { useRouter } from "next/navigation"
import { useEffect } from "react"
import { RefreshCw } from "lucide-react"
import { Retry } from "./project-row"
export function CatalogStatus({
  at,
  title = "Markets",
}: {
  at?: number
  title?: string
}) {
  const router = useRouter()
  useEffect(() => {
    const id = setInterval(() => {
      if (!document.hidden) router.refresh()
    }, 15000)
    return () => clearInterval(id)
  }, [router])
  if (at)
    return (
      <div
        role="status"
        className="mb-5 flex flex-wrap items-center justify-between gap-3 border-b pb-3 text-sm text-muted-foreground"
      >
        Last available prices · {new Date(at).toISOString().slice(11, 19)} UTC{" "}
        <Retry />
      </div>
    )
  return (
    <section>
      <h1 className="mb-7 text-3xl font-bold">{title}</h1>
      <div
        className="flex min-h-72 flex-col items-center justify-center gap-4 rounded-2xl border bg-card px-6 text-center"
        role="status"
      >
        <RefreshCw className="text-muted-foreground" size={24} />
        <div>
          <h2 className="text-lg font-semibold">Can’t reach the market feed</h2>
          <p className="mt-1 text-sm text-muted-foreground">
            Retrying every 15 seconds.
          </p>
        </div>
        <Retry />
      </div>
    </section>
  )
}
