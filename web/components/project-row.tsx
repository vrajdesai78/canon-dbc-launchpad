"use client"
import Link from "next/link"
import {
  useState,
  useEffect,
  useSyncExternalStore,
  useRef,
  useTransition,
} from "react"
import { useRouter } from "next/navigation"
import {
  ArrowUpRight,
  Search,
  Bookmark,
  Copy,
  Check,
  RefreshCw,
  X,
} from "lucide-react"
import { sol, type Project } from "@/lib/projects"
import { short } from "@/lib/chain"
import { assetPath, useArtwork } from "./artwork"
import { Guide } from "./guide"
import { covers, silverKey, tide, pairArt } from "@/lib/markets"
import { type RecordNote } from "@/lib/studio"
import { Button } from "./ui/button"
import { useWallet } from "./wallet"
function listen(callback: () => void) {
  window.addEventListener("storage", callback)
  return () => window.removeEventListener("storage", callback)
}
export function useSaved() {
  const saved = useSyncExternalStore(
    listen,
    () => localStorage.getItem("canon.saved"),
    () => null
  )
  return (saved || "").split(",").filter(Boolean)
}
export function Save({ mint }: { mint: string }) {
  const list = useSaved(),
    saved = list.includes(mint)
  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className="size-11 border-0 bg-transparent shadow-none"
      aria-label={saved ? "Remove from Library" : "Save to Library"}
      title={saved ? "Remove from Library" : "Save to Library"}
      aria-pressed={saved}
      onClick={() => {
        localStorage.setItem(
          "canon.saved",
          (saved ? list.filter((s) => s !== mint) : [...list, mint]).join(",")
        )
        window.dispatchEvent(new Event("storage"))
      }}
    >
      <Bookmark fill={saved ? "currentColor" : "none"} />
    </Button>
  )
}

export function Cover({ p }: { p: Project }) {
  const doc = useArtwork(p.uri)
  const image =
    p.mint === "E8p2wdtoyErv6io1G1GqH6nQ2rJ3ShJgReEcJqFbLjhm"
      ? "/reef.svg"
      : pairArt[p.mint] || (doc && assetPath(doc.image))
  if (image)
    return (
      <div
        aria-hidden
        className="cover"
        style={{
          backgroundImage: "url(" + image + ")",
          backgroundSize: "cover",
        }}
      />
    )
  return (
    <div
      aria-hidden
      className="cover"
      style={
        covers[p.mint]
          ? { backgroundPosition: covers[p.mint] }
          : { backgroundImage: "none" }
      }
    >
      {!covers[p.mint] && p.symbol.slice(0, 2)}
    </div>
  )
}
export function Retry() {
  const router = useRouter(),
    [pending, start] = useTransition()
  return (
    <Button
      disabled={pending}
      variant="outline"
      onClick={() => start(() => router.refresh())}
    >
      <RefreshCw className={pending ? "animate-spin" : ""} />
      Refresh
    </Button>
  )
}
export function CopyAddress({ address }: { address: string }) {
  const [state, set] = useState("")
  return (
    <button
      className="copy"
      title={address}
      aria-label={"Copy " + address}
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(address)
          set("Copied")
        } catch {
          set("Select address to copy")
        }
        setTimeout(() => set(""), 1800)
      }}
    >
      {state === "Copied" ? <Check size={14} /> : <Copy size={14} />}
      {state && <span role="status">{state}</span>}
    </button>
  )
}
function Row({ p }: { p: Project }) {
  const href = "/projects/" + p.mint,
    progress =
      (100 * Number(p.quoteReserveLamports)) / Number(p.thresholdLamports)
  return (
    <article className="coin-row">
      <Link aria-label={"Open " + p.name} href={href}>
        <Cover p={p} />
      </Link>
      <div className="min-w-0">
        <div className="flex items-center gap-1">
          <Link
            className="truncate font-extrabold hover:underline"
            title={p.name}
            href={href}
          >
            {p.symbol}
          </Link>
          <CopyAddress address={p.mint} />
          {p.status !== "graduated" && p.approval === "approved" && (
            <span className="text-xs text-muted-foreground">Approved</span>
          )}
        </div>
        <Link
          href={href}
          className="block truncate text-sm text-muted-foreground hover:underline"
        >
          {p.name}
        </Link>
      </div>
      <div className="market-data">
        {p.status === "active" ? (
          <div className="flex items-center gap-2 text-xs tabular-nums">
            <progress
              aria-label="Graduation progress"
              className="h-1.5 w-16"
              value={progress}
              max={100}
            />
            {progress.toFixed(1)}%
          </div>
        ) : (
          <span className="text-sm text-muted-foreground">
            {p.approval === "approved"
              ? "Artist approved"
              : "Approval unverified"}
          </span>
        )}
      </div>
      <div className="row-actions">
        <Save mint={p.mint} />
        <Link href={href} className="trade-link">
          {p.status === "awaiting-migration" ? "View" : "Trade"}{" "}
          <ArrowUpRight size={15} />
        </Link>
      </div>
    </article>
  )
}
export function Gallery({
  projects,
  works = [],
  library = false,
}: {
  projects: Project[]
  works?: RecordNote[] | null
  library?: boolean
}) {
  const [term, search] = useState(""),
    [filter, set] = useState("All")
  const saved = useSaved(),
    { address } = useWallet(),
    input = useRef<HTMLInputElement>(null)
  useEffect(() => {
    function shortcut(e: KeyboardEvent) {
      if (
        e.key === "/" &&
        !e.ctrlKey &&
        !e.metaKey &&
        document.activeElement === document.body
      ) {
        e.preventDefault()
        input.current?.focus()
      }
    }
    window.addEventListener("keydown", shortcut)
    return () => window.removeEventListener("keydown", shortcut)
  }, [])
  const q = term.trim().toLowerCase()
  const match = (...v: string[]) => v.some((x) => x.toLowerCase().includes(q))
  const list = projects
    .filter(
      (p) =>
        match(p.name, p.symbol) ||
        [p.mint, p.pool, p.artist, p.builder].includes(term.trim())
    )
    .filter((p) =>
      library
        ? filter === "All"
          ? saved.includes(p.mint)
          : address === p.builder || address === p.artist
        : filter === "All" || p.approval === "approved"
    )
    .reverse()
  const originals =
    works?.filter((o) => match(o.title) || o.wallet === term.trim()) ?? []
  const empty =
    !list.length && (library || filter !== "All" || !originals.length)
  return (
    <>
      <div className="board-bar">
        <h1 className="display-title">{library ? "Saved" : "Explore"}</h1>
        <label className="finder">
          <Search size={17} />
          <input
            ref={input}
            aria-label="Search projects"
            value={term}
            placeholder="Search name, ticker or address"
            onChange={(e) => search(e.target.value)}
          />
          {term ? (
            <button aria-label="Clear search" onClick={() => search("")}>
              <X size={17} />
            </button>
          ) : (
            <kbd>/</kbd>
          )}
        </label>
        <div className="segments">
          {(library ? ["All", "My projects"] : ["All", "Artist approved"]).map(
            (v) => (
              <button
                key={v}
                aria-pressed={v === filter}
                onClick={() => set(v)}
              >
                {library && v === "All" ? "Saved" : v}
              </button>
            )
          )}
        </div>
      </div>
      {!library && !q && filter === "All" && (
        <Guide
          hasTide={projects.some((p) => p.mint === tide)}
          hasOriginal={originals.some((o) => o.id === silverKey)}
        />
      )}
      {empty ? (
        <section className="surface space-y-4">
          <h2 className="text-lg font-bold">
            {library && !q
              ? filter === "All"
                ? "Save a project to find it here."
                : address
                  ? "No projects for this wallet."
                  : "Connect your wallet to see your projects."
              : "No matching projects"}
          </h2>
          {library && !q ? (
            <Link href="/" className="underline">
              Explore projects
            </Link>
          ) : (
            <Button
              onClick={() => {
                set("All")
                search("")
              }}
            >
              Clear filters
            </Button>
          )}
        </section>
      ) : (
        <div className="board">
          {!library && filter === "All" && (!q || originals.length > 0) && (
            <section className="market originals">
              <h2>Originals</h2>
              {works === null ? (
                <p>
                  Studio unavailable. <Retry />
                </p>
              ) : originals.length === 0 ? (
                <Link className="underline" href="/studio#artist">
                  Publish the first original
                </Link>
              ) : (
                originals.map((o) => (
                  <div className="work" key={o.id}>
                    {o.id === silverKey && (
                      <div className="work-art" aria-hidden />
                    )}
                    <div className="flex items-center justify-between gap-3">
                      <div className="min-w-0">
                        <h3 className="truncate font-serif text-3xl">
                          {o.title}
                        </h3>
                        <div className="flex items-center gap-2 text-sm text-muted-foreground">
                          <a
                            href={o.url}
                            target="_blank"
                            rel="noreferrer"
                            className="inline-flex items-center gap-1 hover:underline"
                          >
                            {short(o.wallet)} <ArrowUpRight size={14} />
                          </a>
                          <CopyAddress address={o.wallet} />
                        </div>
                      </div>
                      <Link
                        className="pill-action"
                        href={"/studio?original=" + o.id}
                      >
                        Remix
                      </Link>
                    </div>
                    {o.id === silverKey ? (
                      <blockquote>
                        “At low tide, the moon leaves a silver key on the sand.”
                      </blockquote>
                    ) : (
                      <p className="line-clamp-3 break-words">{o.details}</p>
                    )}
                  </div>
                ))
              )}
            </section>
          )}
          <div className="listings">
            {[false, true].map((graduated) => {
              const entries = list.filter(
                (p) => (p.status === "graduated") === graduated
              )
              if ((q || library || filter !== "All") && !entries.length)
                return null
              return (
                <section key={String(graduated)} className="market">
                  <h2>
                    {graduated ? "Graduated" : "Bonding curve"}
                    <span>
                      {graduated
                        ? "DAMM v2"
                        : entries.length
                          ? sol(entries[0].thresholdLamports) + " SOL target"
                          : ""}
                    </span>
                  </h2>
                  {entries.map((p) => (
                    <Row key={p.mint} p={p} />
                  ))}
                  {!entries.length && (
                    <p className="p-5 text-muted-foreground">
                      No projects at this stage.
                    </p>
                  )}
                </section>
              )
            })}
          </div>
        </div>
      )}
    </>
  )
}
