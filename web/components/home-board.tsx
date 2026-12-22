"use client"
import { useState } from "react"
import Link from "next/link"
import { type Project, tokens } from "@/lib/projects"
import { parentMints, pairArt } from "@/lib/markets"
import { Cover, Retry } from "./project-row"
import { ChevronRight } from "lucide-react"

function unit(p: Project) {
  return p.quoteSymbol ?? "SOL"
}
// Board figures are rounded for scanning. The market page keeps full precision.
function brief(value?: string | number) {
  const n = Number(value)
  if (value === undefined || !Number.isFinite(n)) return "—"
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
  return [p.name, p.symbol, p.mint, unit(p), p.quoteMint].some((x) =>
    x.toLowerCase().includes(q)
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
  // Preloading every row would repeat the market read on each live update.
  const [near, setNear] = useState(false)
  return (
    <Link
      href={"/projects/" + p.mint}
      className="home-row"
      prefetch={near ? null : false}
      onPointerEnter={() => setNear(true)}
      onFocus={() => setNear(true)}
    >
      <Art p={p} />
      <div className="home-id">
        <p>
          <strong>
            {p.symbol} <small>/ {unit(p)}</small>
          </strong>
        </p>
        <span className="home-pair">{p.name}</span>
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
          <span className="venue">DAMM v2</span>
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
      <span className="home-action">
        {p.status === "awaiting-migration" ? "View" : "Trade"}{" "}
        <ChevronRight size={14} aria-hidden />
      </span>
    </Link>
  )
}

// Finalized burns only, added up by the token that was burned.
function burned(projects: Project[]) {
  const totals = new Map<string, bigint>()
  for (const p of projects)
    for (const b of p.burns ?? [])
      totals.set(
        unit(p),
        (totals.get(unit(p)) ?? BigInt(0)) + BigInt(b.burnedUnits)
      )
  return Object.keys(parentMints).flatMap((symbol) => {
    const total = totals.get(symbol)
    return total ? [{ symbol, total: tokens(String(total), 6) }] : []
  })
}
function Pitch({ projects }: { projects: Project[] }) {
  const totals = burned(projects)
  return (
    <section className="home-pitch">
      <div>
        <h1 className="page-title">Launch a token that burns its pair</h1>
        <p>
          Every Canon token trades against MET, JUP, KMNO or BONK. After
          Meteora’s share, creators earn 80% of trading fees and 10% burns the
          paired token. <Link href="/info">How it works</Link>
        </p>
      </div>
      {totals.length > 0 && (
        <dl aria-label="Burned so far">
          {totals.map(({ symbol, total }) => (
            <div key={symbol}>
              <dt>{symbol} burned</dt>
              <dd>{brief(total)}</dd>
            </div>
          ))}
        </dl>
      )}
    </section>
  )
}

const stages = ["New", "Migrating soon", "Graduated"]

export function HomeBoard({
  projects,
  unread,
  initialQuery = "",
}: {
  projects: Project[]
  unread: boolean
  initialQuery?: string
}) {
  const [ecosystem, choose] = useState("")
  const [stage, setStage] = useState<number>()
  const query = initialQuery.trim()
  const visible = projects.filter(
    (p) => matches(p, query) && (!ecosystem || p.quoteMint === ecosystem)
  )
  const groups: Project[][] = [[], [], []]
  for (const p of visible)
    groups[p.status === "graduated" ? 2 : progress(p) >= 50 ? 1 : 0].push(p)
  const launched = (p: Project) => Number(p.launchSlot ?? 0)
  groups[0].sort((a, b) => launched(b) - launched(a))
  groups[1].sort((a, b) => progress(b) - progress(a))
  groups[2].sort((a, b) => launched(b) - launched(a))
  const active =
    stage !== undefined && groups[stage].length
      ? stage
      : groups.findIndex((g) => g.length)
  return (
    <div className="home-board">
      {!query && <Pitch projects={projects} />}
      <div className="board-tools">
        {query ? (
          <h1 className="section-title">Search results</h1>
        ) : (
          <h2 className="section-title">Markets</h2>
        )}
        <div
          role="group"
          aria-label="Filter by ecosystem"
          className="ecosystems"
        >
          <button aria-pressed={!ecosystem} onClick={() => choose("")}>
            All
          </button>
          {Object.entries(parentMints).map(([name, mint]) => (
            <button
              key={mint}
              aria-pressed={ecosystem === mint}
              onClick={() => choose(ecosystem === mint ? "" : mint)}
            >
              <span
                aria-hidden
                style={{ backgroundImage: "url(" + pairArt[mint] + ")" }}
              />
              {name}
            </button>
          ))}
        </div>
        <Retry />
      </div>
      {!visible.length ? (
        <div className="home-empty">
          <p>{unread ? "Markets unavailable" : "No matching markets"}</p>
          <Link href="/" onClick={() => choose("")}>
            Show all markets
          </Link>
        </div>
      ) : (
        <>
          <div className="mobile-stages" role="group" aria-label="Market stage">
            {stages.map((title, i) => (
              <button
                key={title}
                aria-pressed={active === i}
                disabled={!groups[i].length}
                onClick={() => setStage(i)}
              >
                {title} <small>{groups[i].length}</small>
              </button>
            ))}
          </div>
          <div className="home-columns">
            {groups.map((markets, i) => {
              return (
                <section
                  key={i}
                  className="home-section"
                  data-visible={active === i}
                >
                  <h2>
                    {stages[i]} <small>{markets.length}</small>
                  </h2>
                  {markets.length ? (
                    markets.map((p) => <MarketRow p={p} key={p.mint} />)
                  ) : (
                    <p className="home-empty">
                      {
                        [
                          "No new markets",
                          "No curves at 50% or above",
                          "No graduated markets",
                        ][i]
                      }
                    </p>
                  )}
                </section>
              )
            })}
          </div>
        </>
      )}
      {unread && <p className="home-empty">Some markets are unavailable.</p>}
    </div>
  )
}
