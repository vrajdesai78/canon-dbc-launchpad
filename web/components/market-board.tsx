"use client"
import { useState } from "react"

import { Search, Star, X } from "lucide-react"

import { type Project } from "@/lib/projects"
import { Cover, Retry, useSaved } from "./project-row"
import { Pair, figure } from "./pair"

const filters = ["All markets", "Bonding curve", "Graduated", "Saved"]
export function MarketBoard({
  projects,
  unread,
}: {
  projects: Project[]
  unread: boolean
}) {
  const [query, search] = useState(""),
    [filter, setFilter] = useState(0),
    [picked, pick] = useState("")
  const saved = useSaved()
  const list = projects.filter(
    (p) =>
      [
        true,
        p.status !== "graduated",
        p.status === "graduated",
        saved.includes(p.mint),
      ][filter] &&
      [p.name, p.symbol, p.mint, p.quoteSymbol ?? "", p.quoteMint].some((x) =>
        x.toLowerCase().includes(query.trim().toLowerCase())
      )
  )
  const selected = list.find((p) => p.mint === picked) ?? list[0]
  return (
    <>
      <div className="board-head">
        <div>
          <h1>Markets</h1>
        </div>
        <label className="market-search">
          <Search size={18} />
          <input
            aria-label="Search name or mint"
            placeholder="Search name or mint"
            value={query}
            onChange={(e) => search(e.target.value)}
          />
          {query && (
            <button onClick={() => search("")} aria-label="Clear search">
              <X size={16} />
            </button>
          )}
        </label>
      </div>
      <div className="market-filters">
        {filters.map((label, i) => (
          <button
            key={label}
            aria-pressed={filter === i}
            onClick={() => setFilter(i)}
          >
            {i === 3 && <Star size={15} />}
            {label}
          </button>
        ))}
      </div>
      {list.length > 0 && (
        <div className="market-list">
          {list.map((p) => (
            <button
              key={p.mint}
              aria-pressed={selected === p}
              onClick={() => pick(p.mint)}
            >
              <Cover p={p} />
              <strong>
                {p.symbol} / {p.quoteSymbol}
              </strong>
              <span className="list-unit-price">
                Price {figure(p.stats?.price)} {p.quoteSymbol}
              </span>
              <span>
                {Number(p.stats?.estimatedFloat) === 0 ? "FDV" : "Est. cap"}{" "}
                {figure(
                  Number(p.stats?.estimatedFloat) === 0
                    ? p.stats?.fdv
                    : p.stats?.estimatedMarketCap
                )}{" "}
                {p.quoteSymbol}
              </span>
            </button>
          ))}
        </div>
      )}
      {selected ? (
        <Pair key={selected.mint} p={selected} inline />
      ) : (
        <div className="surface space-y-4">
          <p>
            {filter === 3 && !saved.length
              ? "No saved markets yet."
              : unread
                ? "Markets unavailable."
                : "No matching markets."}
          </p>
          {(filter !== 0 || query) && (
            <button
              className="underline"
              onClick={() => {
                search("")
                setFilter(0)
              }}
            >
              Show all markets
            </button>
          )}
        </div>
      )}
      {unread && (
        <div className="mt-5 flex items-center gap-3">
          Some markets unavailable <Retry />
        </div>
      )}
    </>
  )
}
