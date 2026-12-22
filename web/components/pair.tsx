"use client"
import { MarketChart } from "./market-chart"
import { TradeSkeleton } from "./progress"
import { useState, useEffect } from "react"
import Image from "next/image"
import Link from "next/link"
import { Select } from "radix-ui"
import { ArrowLeft, Check, ChevronDown, ArrowUpRight } from "lucide-react"
import { useRouter } from "next/navigation"
import { api, receipt, short } from "@/lib/chain"
import {
  reef,
  burnReceipts,
  lockReceipt,
  pairArt,
  migrations,
  covers,
} from "@/lib/markets"
import { type Project, tokens } from "@/lib/projects"
import { Cover, CopyAddress, Save } from "./project-row"
import { TokenInfo, useArtwork, assetPath } from "./artwork"
import { Trade } from "./trade"

type Fill = {
  estimatedMarketCap?: string
  payer: string
  venue: string
  signature: string
  at: number
  side: string
  base: string
  quote: string
  price: string
}
export type History = { complete24h: boolean; asOf: number; fills: Fill[] }
export function figure(n?: string | number) {
  if (n === "Unavailable") return n
  if (n === undefined) return "—"
  return Number(n).toLocaleString(
    "en-US",
    Math.abs(Number(n)) < 1
      ? { maximumSignificantDigits: 6 }
      : { maximumFractionDigits: Math.abs(Number(n)) < 100 ? 5 : 2 }
  )
}
function address(k: string) {
  return "https://explorer.solana.com/address/" + k + "?cluster=devnet"
}

function receiptsFor(p: Project, markets: Project[]) {
  return (p.preset === "parent-v1" ? [p] : markets).flatMap((m) =>
    (burnReceipts[m.mint] ?? []).map((b) => ({
      ...b,
      source: m.symbol,
      asset: m.quoteSymbol,
    }))
  )
}
type BurnRow = {
  signature: string
  amount: number
  label: string
  slot?: number
  gross?: number
  source: string
  asset?: string
}

function BurnReceipts({ burns }: { burns: BurnRow[] }) {
  const assets = [...new Set(burns.map((b) => b.asset).filter(Boolean))]
  const asset = assets.length === 1 ? assets[0] : "the quote token"
  const burned = burns.reduce((sum, b) => sum + b.amount, 0)
  const claimed = burns.every((b) => b.gross !== undefined)
    ? burns.reduce((sum, b) => sum + (b.gross ?? 0), 0)
    : undefined
  const kept = claimed === undefined ? undefined : claimed - burned

  return (
    <div className="burn-receipts">
      <p>
        Canon burns half of each fee claim in the same signed transaction.{" "}
        {assets.length === 1
          ? `Burned ${asset} leaves supply.`
          : "Burned quote tokens leave supply."}{" "}
        Only finalized claims are listed.
      </p>
      <dl className="burn-summary">
        <div className="fact">
          <dt>Burned</dt>
          <dd className="text-fee">
            {tokens(String(burned), 6)} {assets.length === 1 ? asset : ""}
          </dd>
        </div>
        {claimed !== undefined && (
          <div className="fact">
            <dt>Canon claimed</dt>
            <dd>
              {tokens(String(claimed), 6)} {assets.length === 1 ? asset : ""}
            </dd>
          </div>
        )}
        {kept !== undefined && (
          <div className="fact">
            <dt>Canon kept</dt>
            <dd>
              {tokens(String(kept), 6)} {assets.length === 1 ? asset : ""}
            </dd>
          </div>
        )}
      </dl>
      {burns.map((b) => {
        const retained =
          b.gross !== undefined && b.gross >= b.amount
            ? b.gross - b.amount
            : undefined
        const unit = b.asset ?? "quote tokens"
        return (
          <article className="burn-receipt" key={b.signature}>
            <div className="fact">
              <h3>
                {b.source} · {b.label}
              </h3>
              <p className="text-fee">
                {tokens(String(b.amount), 6)} {unit} burned
              </p>
            </div>
            {b.gross !== undefined && retained !== undefined && (
              <p className="burn-split">
                <span>
                  Canon claimed {tokens(String(b.gross), 6)} {unit}
                </span>
                <span>
                  Canon kept {tokens(String(retained), 6)} {unit}
                </span>
              </p>
            )}
            <a
              href={receipt(b.signature)}
              target="_blank"
              rel="noreferrer"
              title={b.signature}
            >
              <span className="burn-tx">
                Open claim transaction
                <ArrowUpRight size={14} aria-hidden />
              </span>
              <span>
                {short(b.signature)}
                {b.slot ? " · Slot " + b.slot : ""}
              </span>
            </a>
          </article>
        )
      })}
    </div>
  )
}

function Activity({
  markets = [],
  retryHistory,
  p,
  h,
  unit,
}: {
  p: Project
  markets?: Project[]
  retryHistory: () => void
  h: History | null | undefined
  unit: string
}) {
  const [tab, set] = useState("Trades")
  const [filter, filterBy] = useState("all")
  const [sort, sortBy] = useState("latest")
  const fills = (h?.fills ?? []).filter(
    (f) => filter === "all" || f.side === filter
  )
  if (sort === "largest")
    fills.sort((a, b) => Number(b.quote) - Number(a.quote))

  const parent = p.preset === "parent-v1"
  const burns = receiptsFor(p, markets)
  const stats = p.stats
  const tabs = [
    "Trades",
    "Token details",
    ...(burns.length ? ["Burn receipts"] : []),
  ]
  return (
    <section className="market-activity">
      <div className="data-tabs">
        {tabs.map((t) => (
          <button key={t} aria-pressed={tab === t} onClick={() => set(t)}>
            {t}
          </button>
        ))}
      </div>
      {tab === "Trades" &&
        (!h ? (
          h === null ? (
            <div
              role="status"
              className="flex items-center justify-between py-5 text-sm text-muted-foreground"
            >
              Couldn’t load trades
              <button
                className="rounded-md border px-4 py-2 text-foreground hover:bg-muted"
                onClick={retryHistory}
              >
                Retry
              </button>
            </div>
          ) : (
            <TradeSkeleton />
          )
        ) : (
          <>
            {!h.complete24h && <p>Partial history · 24h volume unavailable</p>}
            {h.fills.length === 0 ? (
              <p>No recent trades found.</p>
            ) : (
              <>
                <div className="tape-tools">
                  <div
                    className="choice-strip"
                    role="group"
                    aria-label="Filter trades"
                  >
                    {["all", "buy", "sell"].map((k) => (
                      <button
                        key={k}
                        onClick={() => filterBy(k)}
                        aria-pressed={filter === k}
                      >
                        {k === "all" ? "All" : k === "buy" ? "Buys" : "Sells"}{" "}
                        <span>
                          {
                            h.fills.filter((f) => k === "all" || f.side === k)
                              .length
                          }
                        </span>
                      </button>
                    ))}
                  </div>
                  <Select.Root value={sort} onValueChange={sortBy}>
                    <Select.Trigger
                      className="trade-sort"
                      aria-label="Sort trades"
                    >
                      <Select.Value />
                      <Select.Icon>
                        <ChevronDown size={15} />
                      </Select.Icon>
                    </Select.Trigger>
                    <Select.Portal>
                      <Select.Content
                        className="sort-options"
                        position="popper"
                        align="end"
                        sideOffset={6}
                        collisionPadding={12}
                      >
                        <Select.Viewport>
                          {["latest", "largest"].map((value) => (
                            <Select.Item key={value} value={value}>
                              <Select.ItemText>
                                {value === "latest" ? "Latest" : "Largest"}
                              </Select.ItemText>
                              <Select.ItemIndicator>
                                <Check size={15} />
                              </Select.ItemIndicator>
                            </Select.Item>
                          ))}
                        </Select.Viewport>
                      </Select.Content>
                    </Select.Portal>
                  </Select.Root>
                </div>
                {!fills.length ? (
                  <p className="py-6">No matching trades.</p>
                ) : (
                  <div className="activity-scroll">
                    <table>
                      <thead>
                        <tr>
                          <th>Time (UTC)</th>
                          <th>Side</th>
                          <th>Price ({unit})</th>
                          <th>{p.symbol}</th>
                          <th>Total ({unit})</th>
                          <th>Venue</th>
                          <th>Fee payer</th>
                          <th>Tx</th>
                        </tr>
                      </thead>
                      <tbody>
                        {fills.map((f) => (
                          <tr key={f.signature}>
                            <td>
                              {new Date(f.at * 1000)
                                .toISOString()
                                .slice(5, 19)
                                .replace("T", " ")}
                            </td>
                            <td className={"side-" + f.side}>
                              {f.side === "buy" ? "Buy" : "Sell"}
                            </td>
                            <td data-label={"Price · " + unit} title={f.price}>
                              {figure(f.price)}
                            </td>
                            <td data-label={p.symbol} title={f.base}>
                              {figure(f.base)}
                            </td>
                            <td data-label={"Total · " + unit} title={f.quote}>
                              {figure(f.quote)}
                            </td>
                            <td data-label="Venue">
                              {f.venue === "dbc" ? "Curve" : "DAMM v2"}
                            </td>
                            <td data-label="Fee payer">
                              {f.payer ? (
                                <a
                                  href={address(f.payer)}
                                  target="_blank"
                                  rel="noreferrer"
                                >
                                  {short(f.payer)}
                                </a>
                              ) : (
                                "—"
                              )}
                            </td>
                            <td data-label="Transaction">
                              <a
                                href={receipt(f.signature)}
                                target="_blank"
                                rel="noreferrer"
                              >
                                <span className="sr-only">
                                  Open transaction {f.signature}
                                </span>
                                <ArrowUpRight size={16} />
                              </a>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </>
            )}
          </>
        ))}
      {tab === "Burn receipts" && (
        <BurnReceipts burns={burns} />
      )}
      {tab === "Token details" && (
        <>
          <TokenInfo uri={p.uri} />
          <dl className="token-facts">
            {[
              ["Price", figure(stats?.price) + " " + unit],
              [
                "Estimated market cap",
                figure(stats?.estimatedMarketCap) + " " + unit,
              ],
              ["Supply", figure(stats?.supply) + " " + p.symbol],
              [
                "Estimated float",
                figure(stats?.estimatedFloat) + " " + p.symbol,
              ],
              ["Fully diluted value", figure(stats?.fdv) + " " + unit],
              ["Base reserve", figure(stats?.baseReserve) + " " + p.symbol],
              ["Quote reserve", figure(stats?.quoteReserve) + " " + unit],
              ["Trading fee", p.status === "graduated" ? "0.25%" : "1%"],
              [
                "After protocol fees",
                parent
                  ? "80% creator · 10% burn · 10% Canon"
                  : "80% builder · 20% artist",
              ],
              ["Snapshot slot", stats?.slot ?? "—"],
            ].map(([k, v]) => (
              <div key={k} className="fact">
                <dt>{k}</dt>
                <dd>{v}</dd>
              </div>
            ))}
            {Object.entries({
              ...(parent ? { Creator: p.builder } : {}),
              ...(parent ? { Canon: p.artist } : {}),
              Pool: stats?.pool,
              Mint: p.mint,
            }).map(
              ([k, v]) =>
                v && (
                  <div className="fact" key={k}>
                    <dt>{k}</dt>
                    <dd>
                      <a
                        href={address(v)}
                        className="inline-flex items-center gap-1"
                      >
                        {short(v)}
                        <ArrowUpRight size={14} aria-hidden />
                      </a>
                    </dd>
                  </div>
                )
            )}
          </dl>
          {migrations[p.mint] && (
            <a
              className="fact"
              href={receipt(migrations[p.mint])}
              target="_blank"
              rel="noreferrer"
              title={migrations[p.mint]}
            >
              <span>
                Graduation receipt
                <small className="block text-muted-foreground">
                  DAMM v2 migration
                </small>
              </span>
              <span className="inline-flex items-center gap-1">
                {short(migrations[p.mint])}
                <ArrowUpRight size={14} aria-hidden />
              </span>
            </a>
          )}
          {p.mint === reef && (
            <a
              className="fact"
              href={receipt(lockReceipt)}
              target="_blank"
              rel="noreferrer"
              title={lockReceipt}
            >
              <span>
                Final lock transaction
                <small className="block text-muted-foreground">
                  Permanent liquidity lock after graduation
                </small>
              </span>
              <span className="inline-flex items-center gap-1">
                {short(lockReceipt)}
                <ArrowUpRight size={14} aria-hidden />
              </span>
            </a>
          )}
          <p>
            Market cap uses the pool price and estimated float. Float excludes
            unsold curve tokens and includes pool inventory after graduation.
          </p>
        </>
      )}
    </section>
  )
}
export function Pair({
  p,
  inline = false,
  markets = [],
}: {
  p: Project
  inline?: boolean
  markets?: Project[]
}) {
  const [priceMode, showPrice] = useState(false)
  const { history, retryHistory, busy, failed } = useHistory(p.mint)
  const art = useArtwork(p.uri)
  const parent = p.preset === "parent-v1",
    unit = p.quoteSymbol ?? "SOL"
  const burns = receiptsFor(p, markets)
  const stats = p.stats
  const banner =
    p.mint === reef
      ? "/reef-banner.png"
      : pairArt[p.mint] || (art && assetPath(art.image))
  const day = history?.fills.filter((t) => t.at >= history.asOf - 86400) ?? []
  const volume = history?.complete24h
    ? tokens(
        String(
          day.reduce((n, v) => n + BigInt(v.quote.replace(".", "")), BigInt(0))
        ),
        parent ? 6 : 9
      )
    : undefined
  return (
    <>
      {!inline && (
        <Link href="/" className="market-back">
          <ArrowLeft size={16} aria-hidden />
          Markets
        </Link>
      )}
      <article className="market-stage">
        <section className="market-identity">
          <div className="market-art">
            {banner ? (
              <Image
                src={banner}
                alt=""
                fill
                priority
                unoptimized={p.mint !== reef}
                sizes="(max-width: 850px) 92vw, 780px"
                className="object-cover"
              />
            ) : covers[p.mint] ? (
              <div
                className="work-art"
                style={{ backgroundPosition: covers[p.mint] }}
              />
            ) : (
              <span>{p.symbol}</span>
            )}
          </div>
          <div className="identity-line">
            <Cover p={p} />
            <Save mint={p.mint} />
          </div>
          <div className="pair-title">
            <h2>
              <Link href={"/projects/" + p.mint}>
                {p.symbol} {parent && <span>/ {unit}</span>}
              </Link>
            </h2>
            {parent && <span>{p.name}</span>}
          </div>
          <div className="market-address">
            <a href={address(p.mint)}>{p.mint}</a>
            <CopyAddress address={p.mint} />
          </div>
        </section>
        <Trade project={p} />
        <section className="market-data">
          <div className="valuation">
            <div
              className="choice-strip"
              role="group"
              aria-label="Market value"
            >
              <button
                aria-pressed={!priceMode}
                onClick={() => showPrice(false)}
              >
                Market cap
              </button>
              <button aria-pressed={priceMode} onClick={() => showPrice(true)}>
                Price in {unit}
              </button>
            </div>
            <strong
              aria-live="polite"
              title={
                priceMode
                  ? "Price per token"
                  : "Estimated circulating market cap"
              }
            >
              {figure(priceMode ? stats?.price : stats?.estimatedMarketCap)}{" "}
              <small>{unit}</small>
            </strong>
          </div>
          <MarketChart
            history={history}
            unit={unit}
            price={priceMode}
            refresh={retryHistory}
            busy={busy}
            failed={failed}
          />
          <dl className="market-numbers">
            {[
              ...(parent
                ? [["FDV", stats?.fdv]]
                : [
                    priceMode
                      ? ["Market cap", stats?.estimatedMarketCap]
                      : ["Price per " + p.symbol, stats?.price],
                  ]),
              ["Circulating (est.)", stats?.estimatedFloat],
              ["Liquidity", stats?.liquidity],

              [
                "24h volume",
                volume ?? (history === undefined ? undefined : "Unavailable"),
              ],
            ].map(([k, v]) => (
              <div key={k}>
                <dt>{k}</dt>
                <dd
                  title={
                    v === undefined
                      ? "Unavailable"
                      : String(v) +
                        " " +
                        (k === "Circulating (est.)" ? p.symbol : unit)
                  }
                >
                  {k === "24h volume" && history === undefined ? (
                    <span
                      aria-label="Fetching volume"
                      role="status"
                      className="placeholder h-5 w-20"
                    />
                  ) : (
                    figure(v)
                  )}{" "}
                  {v !== undefined && v !== "Unavailable" && (
                    <small>
                      {k === "Circulating (est.)" ? p.symbol : unit}
                    </small>
                  )}
                </dd>
              </div>
            ))}
          </dl>
          <div className="market-foot">
            <span>
              {p.status === "graduated"
                ? "DAMM v2"
                : p.status === "active"
                  ? "Bonding curve"
                  : "Migrating"}
            </span>
            {burns.length > 0 && (
              <span className="text-fee">
                {tokens(String(burns.reduce((a, x) => a + x.amount, 0)), 6)}{" "}
                {burns[0]?.asset ?? (parent ? unit : p.symbol)} burned
              </span>
            )}
            {p.status === "graduated" && migrations[p.mint] && (
              <Link prefetch={false} href={"/verify?q=" + p.mint}>
                Liquidity locks <ArrowUpRight size={15} />
              </Link>
            )}
            {p.status !== "graduated" && (
              <span>
                {figure(stats?.quoteReserve)} /{" "}
                {parent
                  ? p.thresholdUnits
                    ? tokens(p.thresholdUnits, 6)
                    : "—"
                  : tokens(p.thresholdLamports, 9)}{" "}
                {unit}
              </span>
            )}
          </div>
        </section>
      </article>
      <Activity
        retryHistory={retryHistory}
        markets={markets}
        p={p}
        h={history}
        unit={unit}
      />
    </>
  )
}

const recent = new Map<string, History>()
function useHistory(mint: string) {
  const router = useRouter()
  const [attempt, refresh] = useState(0)
  const [history, setHistory] = useState<History | null>()
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    const controller = new AbortController()
    let running = false
    let misses = 0
    async function read(manual = false) {
      if (running || document.hidden) return
      running = true
      const cached = recent.get(mint)
      if (cached) setHistory(cached)
      if (!manual && cached && Date.now() - cached.asOf * 1000 < 10000) {
        running = false
        return
      }
      setBusy(true)
      try {
        const data = await api<History>(
          "history/" + mint + (manual ? "?refresh=1" : ""),
          undefined,
          controller.signal
        )
        if (controller.signal.aborted) return
        if (recent.size >= 64) recent.delete(recent.keys().next().value!)
        recent.set(mint, data)
        setHistory(data)
        setFailed(false)
        misses = 0
      } catch {
        if (!controller.signal.aborted) {
          setFailed(true)
          if (!cached && ++misses >= 2) setHistory(null)
        }
      } finally {
        running = false
        if (!controller.signal.aborted) setBusy(false)
      }
    }
    const resume = () => void read()
    const first = setTimeout(() => void read(attempt > 0), 0)
    const id = setInterval(resume, 12000)
    const catalog = setInterval(() => {
      if (!document.hidden) router.refresh()
    }, 30000)
    document.addEventListener("visibilitychange", resume)
    return () => {
      controller.abort()
      clearTimeout(first)
      clearInterval(id)
      clearInterval(catalog)
      document.removeEventListener("visibilitychange", resume)
    }
  }, [mint, router, attempt])
  return {
    history,
    busy,
    failed,
    retryHistory: () => {
      if (!history) setHistory(undefined)
      refresh((v) => v + 1)
      router.refresh()
    },
  }
}
export function MarketActivity({ p }: { p: Project }) {
  const { history, retryHistory } = useHistory(p.mint)
  return (
    <Activity
      retryHistory={retryHistory}
      p={p}
      h={history}
      unit={p.quoteSymbol ?? "SOL"}
    />
  )
}
