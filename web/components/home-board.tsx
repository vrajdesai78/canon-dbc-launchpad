"use client"
import { useMemo } from "react"
import Link from "next/link"
import { type Project } from "@/lib/projects"
import { pairArt } from "@/lib/markets"
import { Cover, Retry } from "./project-row"
import { figure } from "./pair"

function unit(p: Project) {
  return p.quoteSymbol ?? "SOL"
}
// Board figures are rounded for scanning. The market page keeps full precision.
function brief(value?: string | number) {
  const n = Number(value)
  if (value === undefined || !Number.isFinite(n)) return figure(value)
  if (Math.abs(n) >= 1000)
    return n.toLocaleString("en-US", {
      notation: "compact",
      maximumFractionDigits: 2,
    })
  return n.toLocaleString("en-US", { maximumSignificantDigits: 4 })
}
function valuation(p: Project) {
  const zero = Number(p.stats?.estimatedFloat) === 0
  return {
    label: zero ? "FDV" : "Est. cap",
    value: brief(zero ? p.stats?.fdv : p.stats?.estimatedMarketCap),
  }
}
function progress(p: Project) {
  const reserve = Number(p.quoteReserveUnits ?? p.quoteReserveLamports)
  const threshold = Number(p.thresholdUnits ?? p.thresholdLamports)
  if (!threshold) return 0
  return Math.min(100, (100 * reserve) / threshold)
}
function shortMint(mint: string) {
  return mint.slice(0, 4) + "…" + mint.slice(-4)
}
function matches(p: Project, query: string) {
  const q = query.trim().toLowerCase()
  if (!q) return true
  return [p.name, p.symbol, p.mint, p.quoteSymbol ?? "", p.quoteMint].some(
    (x) => x.toLowerCase().includes(q)
  )
}

function Art({ p }: { p: Project }) {
  const quote = pairArt[p.quoteMint]
  return (
    <div className="home-art">
      <Cover p={p} />
      {quote && (
        <span
          aria-hidden
          className="home-badge"
          style={{ backgroundImage: "url(" + quote + ")" }}
        />
      )}
    </div>
  )
}

function MarketRow({ p }: { p: Project }) {
  const open = p.status !== "graduated"
  const pct = progress(p)
  const cap = valuation(p)
  return (
    <Link href={"/projects/" + p.mint} className="home-row">
      <Art p={p} />
      <div className="home-id">
        <p>
          <strong>{p.symbol}</strong> <span>{p.name}</span>
        </p>
        <span className="home-pair">Pairs with {unit(p)}</span>
        {open ? (
          <span className="home-progress">
            <progress
              aria-label={p.symbol + " graduation progress"}
              value={pct}
              max={100}
            />
            {pct.toFixed(1)}%
          </span>
        ) : (
          <span>Migrated</span>
        )}
      </div>
      <div className="home-chips">
        <span>
          <small>Price</small> {brief(p.stats?.price)} {unit(p)}
        </span>
        <span>
          <small>{cap.label}</small> {cap.value} {unit(p)}
        </span>
      </div>
      <span className="home-mint">{shortMint(p.mint)}</span>
      <span className="home-action">{open ? "Trade" : "Open"}</span>
    </Link>
  )
}

function Stage({
  title,
  markets,
  empty,
}: {
  title: string
  markets: Project[]
  empty: string
}) {
  return (
    <section className="home-section">
      <h2>{title}</h2>
      {markets.length ? (
        markets.map((p) => <MarketRow key={p.mint} p={p} />)
      ) : (
        <p className="home-empty">{empty}</p>
      )}
    </section>
  )
}

export function HomeBoard({
  projects,
  unread,
  initialQuery = "",
}: {
  projects: Project[]
  unread: boolean
  initialQuery?: string
}) {
  const query = initialQuery.trim()
  const visible = useMemo(
    () =>
      projects.filter(
        // Quote tokens are reached from the trade panel, not listed here.
        (p) => p.quoteSymbol && matches(p, query)
      ),
    [projects, query]
  )
  const migrating = visible.filter((p) => p.status !== "graduated")
  const migrated = visible.filter((p) => p.status === "graduated")
  return (
    <div className="home-board">
      <h1>Markets</h1>
      {!visible.length ? (
        <div className="surface space-y-4">
          <p>{unread ? "Markets unavailable." : "No matching markets."}</p>
          {query && (
            <Link className="underline" href="/">
              Show all markets
            </Link>
          )}
        </div>
      ) : (
        <div className="home-columns">
          <Stage
            title="Migrating Soon"
            markets={migrating}
            empty="No curve markets in this view."
          />
          <Stage
            title="Migrated"
            markets={migrated}
            empty={
              query
                ? "No migrated markets in this view."
                : "No migrated markets yet."
            }
          />
        </div>
      )}
      {unread && (
        <div className="mt-5 flex items-center gap-3">
          Some markets unavailable <Retry />
        </div>
      )}
    </div>
  )
}
