"use client"
import { Rows } from "./progress"
import Link from "next/link"
import { useTransition, useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { ChevronRight, RefreshCw } from "lucide-react"
import {
  type Project,
  grouped,
  quoteDecimals,
  statusLabel,
  tokens,
} from "@/lib/projects"
import { api, rpc, verifyDevnet } from "@/lib/chain"
import { useWallet, Connect } from "./wallet"
import { Cover } from "./project-row"
import { figure, MarketActivity } from "./pair"

type Balance = {
  account: {
    data: {
      parsed: { info: { mint: string; tokenAmount: { amount: string } } }
    }
  }
}
async function balances(address: string) {
  await verifyDevnet()
  const { value } = await rpc<{ value: Balance[] }>("getTokenAccountsByOwner", [
    address,
    { programId: "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" },
    { encoding: "jsonParsed", commitment: "confirmed" },
  ])
  const result = new Map<string, bigint>()
  for (const row of value) {
    const { mint, tokenAmount } = row.account.data.parsed.info
    result.set(
      mint,
      (result.get(mint) ?? BigInt(0)) + BigInt(tokenAmount.amount)
    )
  }
  return result
}
export function AccountView({
  projects,
  creator,
}: {
  projects: Project[]
  creator: boolean
}) {
  const { address } = useWallet()
  const [pending, start] = useTransition()
  const [revision, refresh] = useState(0)
  const router = useRouter()
  return (
    <>
      <div className="board-head">
        <h1 className="page-title">{creator ? "My launches" : "Holdings"}</h1>
        <div>
          {address && (
            <button
              className="copy"
              aria-label="Refresh"
              disabled={pending}
              aria-busy={pending}
              onClick={() => {
                refresh(revision + 1)
                start(() => router.refresh())
              }}
            >
              <RefreshCw
                className={pending ? "motion-safe:animate-spin" : ""}
                size={16}
              />
            </button>
          )}
        </div>
      </div>
      {!address ? (
        <section className="account-empty">
          <p>
            {creator
              ? "Connect your creator wallet to see launches and trades."
              : "Connect your wallet to see your tokens."}
          </p>
          <Connect />
        </section>
      ) : (
        <Positions
          key={address + revision}
          address={address}
          creator={creator}
          projects={projects}
        />
      )}
    </>
  )
}
// Curve fees are in the market list. Pool fees after migration are only known
// by preparing a claim, which is read here and never signed.
function useEarnings(rows: Project[], address: string, creator: boolean) {
  const [pools, set] = useState<Record<string, string | null>>({})
  const graduated = creator
    ? rows
        .filter((p) => p.status === "graduated")
        .map((p) => p.mint)
        .join()
    : ""
  useEffect(() => {
    if (!graduated) return
    let active = true
    async function read() {
      for (const mint of graduated.split(",")) {
        const units = await api<{ quote: { amountOut: string } }>(
          "fees/claim",
          {
            wallet: address,
            mint,
            migration: "",
            role: "builder",
            source: "damm",
          }
        )
          .then((r) => r.quote.amountOut)
          .catch((e) =>
            e instanceof Error && /no fees/i.test(e.message) ? "0" : null
          )
        if (!active) return
        set((old) => ({ ...old, [mint]: units }))
      }
    }
    void read()
    return () => {
      active = false
    }
  }, [graduated, address])
  return (p: Project) => {
    const pool = p.status === "graduated" ? pools[p.mint] : "0"
    return {
      loading: pool === undefined,
      partial: pool === null,
      units: BigInt(p.builderUnclaimedUnits ?? 0) + BigInt(pool ?? 0),
    }
  }
}
function Earnings({
  rows,
  earned,
}: {
  rows: Project[]
  earned: ReturnType<typeof useEarnings>
}) {
  const totals = new Map<string, bigint>()
  for (const p of rows) {
    const text = p.quoteSymbol ?? "SOL"
    totals.set(text, (totals.get(text) ?? BigInt(0)) + earned(p).units)
  }
  const some = [...totals].filter(([, n]) => n > BigInt(0))
  const decimals = (symbol: string) =>
    quoteDecimals(rows.find((p) => (p.quoteSymbol ?? "SOL") === symbol)!)
  return (
    <section className="mb-6">
      <h2 className="section-title">Ready to claim</h2>
      <p className="mt-2 text-fee" role="status">
        {some.length
          ? some
              .map(
                ([symbol, n]) =>
                  grouped(tokens(String(n), decimals(symbol))) + " " + symbol
              )
              .join(", ")
          : rows.some((p) => earned(p).loading)
            ? "Checking fees…"
            : "No fees yet. You earn 80% of trading fees after the protocol’s share."}
      </p>
      {rows.some((p) => earned(p).partial) && (
        <p className="mt-1 text-sm text-muted-foreground">
          Some pool fees could not be read. Refresh to try again.
        </p>
      )}
    </section>
  )
}
function Positions({
  address,
  creator,
  projects,
}: {
  address: string
  creator: boolean
  projects: Project[]
}) {
  const [amounts, set] = useState<Map<string, bigint> | null>()
  const [chosen, choose] = useState("")
  useEffect(() => {
    if (creator) return
    let active = true
    balances(address)
      .then((v) => {
        if (active) set(v)
      })
      .catch(() => {
        if (active) set(null)
      })
    return () => {
      active = false
    }
  }, [address, creator])
  const rows = projects.filter((p) =>
    creator
      ? p.preset === "parent-v1" && p.builder === address
      : !!amounts?.get(p.mint)
  )
  const earned = useEarnings(rows, address, creator)
  if (!creator && !amounts)
    return amounts === null ? (
      <p role="alert">Couldn’t load balances. Refresh to retry.</p>
    ) : (
      <Rows />
    )
  if (!rows.length)
    return (
      <div className="account-empty">
        <p>
          {creator
            ? "No launches from this wallet."
            : "No Canon tokens in this wallet."}
        </p>
        <Link className="underline" href={creator ? "/launch" : "/"}>
          {creator ? "Launch a token" : "Explore markets"}
        </Link>
      </div>
    )
  const selected = rows.find((p) => p.mint === chosen) ?? rows[0]
  return (
    <>
      {creator && <Earnings rows={rows} earned={earned} />}
      <section className="positions">
        {rows.map((p) => {
          const unit = p.quoteSymbol ?? "SOL"
          const amount = tokens(String(amounts?.get(p.mint) ?? 0), p.decimals)
          const price = p.stats?.price
          const value = price
            ? tokens(
                String(
                  BigInt(price.replace(".", "")) *
                    (amounts?.get(p.mint) ?? BigInt(0))
                ),
                p.decimals + (price.split(".")[1]?.length ?? 0)
              )
            : undefined
          return (
            <div className="position" key={p.mint}>
              <Link
                prefetch={false}
                href={"/projects/" + p.mint}
                className="flex items-center gap-3"
              >
                <Cover p={p} />
                <strong>
                  {p.symbol} / {unit}
                </strong>
              </Link>
              <div>
                <small>{creator ? "Stage" : "Balance"}</small>
                <span title={creator ? undefined : amount}>
                  {creator
                    ? statusLabel(p.status)
                    : figure(amount) + " " + p.symbol}
                </span>
              </div>
              <div>
                <small>{creator ? "Unclaimed" : "Price"}</small>
                {creator
                  ? earned(p).loading
                    ? "…"
                    : figure(tokens(String(earned(p).units), quoteDecimals(p)))
                  : figure(price)}{" "}
                {unit}
              </div>
              <div>
                <small>{creator ? "Est. cap" : "Est. value"}</small>
                {figure(creator ? p.stats?.estimatedMarketCap : value)} {unit}
              </div>
              {creator ? (
                <div className="flex gap-2">
                  {earned(p).units > BigInt(0) && (
                    <Link
                      prefetch={false}
                      className="market-action"
                      aria-label={"Claim " + p.symbol + " fees"}
                      href={"/projects/" + p.mint + "#claim"}
                    >
                      Claim
                    </Link>
                  )}
                  <button
                    className="market-action"
                    aria-pressed={selected === p}
                    onClick={() => choose(p.mint)}
                  >
                    Activity
                  </button>
                </div>
              ) : (
                <Link
                  prefetch={false}
                  className="market-action"
                  aria-label={"Trade " + p.symbol}
                  href={"/projects/" + p.mint}
                >
                  Trade <ChevronRight size={15} aria-hidden />
                </Link>
              )}
            </div>
          )
        })}
      </section>
      {creator && (
        <>
          <div className="mt-8 flex items-center justify-between">
            <h2 className="section-title">
              {selected.symbol} / {selected.quoteSymbol}
            </h2>
            <Link className="market-action" href={"/projects/" + selected.mint}>
              Open market <ChevronRight size={15} aria-hidden />
            </Link>
          </div>
          <MarketActivity key={selected.mint} p={selected} />
        </>
      )}
    </>
  )
}
