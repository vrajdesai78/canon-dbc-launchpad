"use client"
import { Rows } from "./progress"
import Link from "next/link"
import { useTransition, useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { ChevronRight, RefreshCw } from "lucide-react"
import { type Project, statusLabel, tokens } from "@/lib/projects"
import { rpc, verifyDevnet } from "@/lib/chain"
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
        <h1>{creator ? "My launches" : "Holdings"}</h1>
        <div>
          {address && (
            <button
              className="p-2"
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
          {creator && <Link href="/studio">+ Launch token</Link>}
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
  if (!creator && !amounts)
    return amounts === null ? (
      <p role="alert">Couldn’t load balances. Refresh to retry.</p>
    ) : (
      <Rows />
    )
  const rows = projects.filter((p) =>
    creator
      ? p.preset === "parent-v1" && p.builder === address
      : !!amounts?.get(p.mint)
  )
  if (!rows.length)
    return (
      <div className="account-empty">
        <p>
          {creator
            ? "No launches from this wallet."
            : "No tokens from these markets in your wallet."}
        </p>
        <Link className="underline" href={creator ? "/studio" : "/"}>
          {creator ? "Launch a token" : "Explore markets"}
        </Link>
      </div>
    )
  const selected = rows.find((p) => p.mint === chosen) ?? rows[0]
  return (
    <>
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
                <small>Price</small>
                {figure(price)} {unit}
              </div>
              <div>
                <small>{creator ? "Est. cap" : "Est. value"}</small>
                {figure(creator ? p.stats?.estimatedMarketCap : value)} {unit}
              </div>
              {creator ? (
                <button
                  aria-pressed={selected === p}
                  onClick={() => choose(p.mint)}
                >
                  Activity
                </button>
              ) : (
                <Link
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
            <h2 className="text-xl font-semibold">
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
