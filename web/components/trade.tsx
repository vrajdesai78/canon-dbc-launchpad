"use client"
import { ReviewMismatch } from "@/lib/wallet-review"
import { Spinner } from "./progress"
import { useState, useEffect } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { useWallet, Connect } from "./wallet"
import { api, bytes, receipt, rpc, checkSigners, type Tx } from "@/lib/chain"
import { type Project, sol, tokens } from "@/lib/projects"
import { Button } from "./ui/button"
import { migrations } from "@/lib/markets"
type Quote = {
  quoteMint: string
  burnUnits?: string
  distributableFeeUnits?: string
  protocolFeeUnits?: string
  amountIn: string
  amountOut: string
  minimumAmountOut?: string
  networkFeeLamports: string
  ataRentLamports: string
  distributableFeeLamports: string
  protocolFeeLamports: string
  network: string
  side: string
  mint: string
  wallet: string
  venue: string
}
type Order = { quoteId: string; expiresAt: string; quote: Quote }
function rawAmount(amount: string, decimals: number) {
  if (!/^([0-9]+([.][0-9]*)?|[.][0-9]+)$/.test(amount)) return ""
  const [whole, frac = ""] = amount.split(".")
  if (frac.length > decimals) return ""
  const n = BigInt(whole + frac.padEnd(decimals, "0"))
  return n > BigInt(0) && n <= BigInt("18446744073709551615") ? String(n) : ""
}
type Built = Tx & { quote: Quote }
export function Trade({ project: p }: { project: Project }) {
  const { address } = useWallet()
  return (
    <aside className="trade-panel min-w-0 space-y-5 rounded-lg border bg-card p-5 lg:col-start-2 lg:row-span-2 lg:row-start-1">
      <Panel key={address + p.mint + p.status} p={p} />
    </aside>
  )
}
function Panel({ p }: { p: Project }) {
  const wallet = useWallet(),
    router = useRouter()
  const [side, setSide] = useState("buy"),
    [amount, setAmount] = useState(""),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false)
  const [built, setBuilt] = useState<Built>(),
    [sig, setSig] = useState(""),
    [status, setStatus] = useState("")
  const [source, setSource] = useState(
    p.status === "graduated" ? "damm" : "dbc"
  )
  const [migration, setMigration] = useState(migrations[p.mint] ?? "")
  const parent = p.preset === "parent-v1"
  const currency = p.quoteSymbol ?? "SOL"
  const format = (v: string) => (parent ? tokens(v, 6) : sol(v))
  const role =
    wallet.address === p.builder
      ? "builder"
      : wallet.address === p.artist
        ? parent
          ? "treasury"
          : "artist"
        : ""
  const buy = side === "buy",
    claim = side === "claim",
    decimals = buy && !parent ? 9 : p.decimals,
    unit = buy ? currency : p.symbol
  const venue = claim ? source : p.status === "graduated" ? "damm" : "dbc"
  const [slippage, setSlippage] = useState(50)
  const [funds, setFunds] = useState<{ mint: string; value: string }>()
  const payMint = buy ? p.quoteMint : p.mint
  useEffect(() => {
    if (!wallet.address || (!parent && buy) || claim) return
    let active = true
    rpc<{
      value: {
        account: {
          data: { parsed: { info: { tokenAmount: { amount: string } } } }
        }
      }[]
    }>("getTokenAccountsByOwner", [
      wallet.address,
      { mint: payMint },
      { encoding: "jsonParsed", commitment: "confirmed" },
    ])
      .then((result) => {
        if (active)
          setFunds({
            mint: payMint,
            value: tokens(
              String(
                result.value.reduce(
                  (n, row) =>
                    n + BigInt(row.account.data.parsed.info.tokenAmount.amount),
                  BigInt(0)
                )
              ),
              decimals
            ),
          })
      })
      .catch(() => {
        if (active) setFunds(undefined)
      })
    return () => {
      active = false
    }
  }, [wallet.address, payMint, buy, parent, claim, decimals, sig])
  const q = built?.quote
  const raw = rawAmount(amount, decimals)
  const request =
    wallet.address &&
    raw &&
    !claim &&
    !sig &&
    !built &&
    p.status !== "awaiting-migration" &&
    (venue !== "damm" || migration)
      ? JSON.stringify({
          wallet: wallet.address,
          mint: p.mint,
          migration: venue === "damm" ? migration : "",
          side,
          amount: raw,
          slippageBps: slippage,
        })
      : ""
  const [revision, refreshQuote] = useState(0)
  const [preview, setPreview] = useState<{
    request: string
    order?: Order
    problem?: string
  }>()
  const current = request && preview?.request === request ? preview : undefined
  useEffect(() => {
    if (!request) return
    const controller = new AbortController()
    const timer = setTimeout(async () => {
      try {
        const order = await api<Order>(
          "quote",
          JSON.parse(request),
          controller.signal
        )
        const quote = order.quote
        if (
          quote.network !== "devnet" ||
          quote.mint !== p.mint ||
          quote.quoteMint !== p.quoteMint ||
          quote.wallet !== wallet.address ||
          quote.side !== side ||
          quote.venue !== venue ||
          quote.amountIn !== raw
        )
          throw Error("Unexpected quote.")
        if (!controller.signal.aborted) setPreview({ request, order })
      } catch (e) {
        if (!controller.signal.aborted)
          setPreview({
            request,
            problem: e instanceof Error ? e.message : "Quote unavailable.",
          })
      }
    }, 400)
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [revision, request, p.mint, p.quoteMint, wallet.address, side, venue, raw])
  const output = current?.order?.quote.amountOut
  const [notice, setNotice] = useState<{ id: string; failed: boolean }>()
  const { refreshBalance } = wallet
  const key = "canon.pending." + wallet.address + p.mint
  useEffect(() => {
    if (!wallet.address) return
    const id = localStorage.getItem(key)
    if (!id) return
    let stopped = false
    async function poll() {
      setSig(id!)
      setStatus((prev) => prev || "Confirming transaction")
      try {
        const res = await rpc<{
          value: ({ err: unknown; confirmationStatus: string } | null)[]
        }>("getSignatureStatuses", [[id], { searchTransactionHistory: true }])
        if (stopped) return
        const state = res.value[0]
        if (state?.err || state?.confirmationStatus === "finalized") {
          localStorage.removeItem(key)
          setNotice({ id: id!, failed: !!state.err })
          setAmount("")
          setSig("")
          setStatus("")
          refreshBalance()
          router.refresh()
          return
        }
        setStatus(
          state?.confirmationStatus === "confirmed"
            ? "Confirmed · Awaiting finality"
            : "Submitted · Checking transaction"
        )
      } catch {
        if (!stopped)
          setStatus("Confirmation pending. Check Explorer before retrying.")
      }
      if (!stopped) timer = setTimeout(poll, 5000)
    }
    let timer = setTimeout(poll, 0)
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [key, wallet.address, sig, router, refreshBalance])
  function reset() {
    setPreview(undefined)
    refreshQuote((v) => v + 1)
    setBuilt(undefined)
    setError("")
  }
  async function review() {
    setBusy(true)
    setError("")
    try {
      const identity = {
        wallet: wallet.address,
        mint: p.mint,
        migration: venue === "damm" ? migration : "",
      }
      let result: Built
      if (claim)
        result = await api<Built>("fees/claim", { ...identity, role, source })
      else {
        if (!request)
          throw Error("Enter a valid amount and complete the market details.")
        const order =
          current?.order &&
          Date.parse(current.order.expiresAt) > Date.now() + 1000
            ? current.order
            : await api<Order>("quote", JSON.parse(request))
        result = await api<Built>(side, {
          wallet: wallet.address,
          quoteId: order.quoteId,
        })
        if (JSON.stringify(result.quote) !== JSON.stringify(order.quote))
          throw Error("Quote changed. Try again.")
      }
      const q = result.quote
      if (
        q.wallet !== wallet.address ||
        q.mint !== p.mint ||
        q.quoteMint !== p.quoteMint ||
        q.network !== "devnet" ||
        q.side !== side ||
        q.venue !== venue
      )
        throw Error("Unexpected market. Refresh the page.")
      checkSigners(bytes(result), [wallet.address])
      setPreview(undefined)
      refreshQuote((v) => v + 1)
      setBuilt(result)
    } catch (e) {
      setPreview(undefined)
      refreshQuote((v) => v + 1)
      setError(
        e instanceof Error ? e.message : "Review failed. Please try again."
      )
    } finally {
      setBusy(false)
    }
  }
  async function submit() {
    if (!built) return
    setBusy(true)
    setError("")
    try {
      if (
        BigInt(
          await rpc<number>("getBlockHeight", [{ commitment: "confirmed" }])
        ) >= BigInt(built.lastValidBlockHeight)
      )
        throw Error("Quote expired. Review a new quote.")
      const id = await wallet.send(
        bytes(built),
        undefined,
        built.quote.networkFeeLamports
      )
      setNotice(undefined)
      localStorage.setItem(key, id)
      setSig(id)
    } catch (e) {
      setError(
        e instanceof ReviewMismatch
          ? e.message
          : (e instanceof Error ? e.message : "Signature unavailable.") +
              " Check your wallet activity before retrying."
      )
    } finally {
      setBusy(false)
      setBuilt(undefined)
    }
  }
  return (
    <>
      {(sig || notice) && (
        <div
          role="status"
          className="flex flex-wrap items-center gap-2 rounded-lg border px-3 py-2 text-sm"
        >
          {sig && <Spinner />}
          <span className={notice?.failed ? "text-destructive" : ""}>
            {sig
              ? status || "Confirming transaction"
              : notice?.failed
                ? "Transaction failed"
                : "Transaction complete"}
          </span>
          <a
            className="ml-auto underline"
            href={receipt(sig || notice!.id)}
            target="_blank"
            rel="noreferrer"
          >
            View ↗
          </a>
          {!sig && (
            <button
              aria-label="Dismiss receipt"
              className="px-2 text-lg"
              onClick={() => setNotice(undefined)}
            >
              ×
            </button>
          )}
        </div>
      )}
      <fieldset disabled={busy || !!sig} className="min-w-0 space-y-5">
        <div className="flex gap-2">
          {["buy", "sell", ...(role ? ["claim"] : [])].map((item) => (
            <Button
              key={item}
              className="h-11 flex-1 capitalize"
              variant={side === item ? "default" : "outline"}
              onClick={() => {
                reset()
                setAmount("")
                setSide(item)
              }}
              aria-pressed={side === item}
            >
              {item}
              {item !== "claim" ? " " + p.symbol : ""}
            </Button>
          ))}
        </div>
        {claim ? (
          <>
            <p>Claim as {role}</p>
            <label>
              Fee source
              <select
                className="field"
                value={source}
                onChange={(e) => {
                  reset()
                  setSource(e.target.value)
                }}
              >
                <option value="dbc">Bonding curve</option>
                {p.status === "graduated" && (
                  <option value="damm">DAMM v2</option>
                )}
              </select>
            </label>
            {source === "dbc" && !q && (
              <p>
                {format(
                  parent
                    ? role === "treasury"
                      ? p.artistUnclaimedUnits!
                      : p.builderUnclaimedUnits!
                    : role === "artist"
                      ? p.artistUnclaimedLamports
                      : p.builderUnclaimedLamports
                )}{" "}
                {currency} available
              </p>
            )}
          </>
        ) : (
          <label className="block">
            <span className="pay-label">
              {buy ? "Pay " + currency : "Sell " + p.symbol}{" "}
              {!parent && buy && wallet.address && wallet.balance && (
                <span>
                  {wallet.balance === "Balance unavailable"
                    ? wallet.balance
                    : "Balance " + wallet.balance}
                </span>
              )}
              {funds?.mint === payMint && (
                <span>
                  Balance {funds.value} {unit}
                </span>
              )}
            </span>
            <span className="amount-entry">
              <input
                className="field"
                inputMode="decimal"
                placeholder="0.00"
                value={amount}
                maxLength={32}
                onChange={(e) => {
                  reset()
                  setAmount(e.target.value)
                }}
              />
              <strong>{unit}</strong>
            </span>
          </label>
        )}
        {!claim && !q && (
          <div className="flex items-center justify-between text-sm">
            <span className="text-muted-foreground">You receive</span>
            <strong aria-live="polite">
              {output ? (
                buy ? (
                  tokens(output, p.decimals)
                ) : (
                  format(output)
                )
              ) : request && !current ? (
                <Spinner />
              ) : (
                "—"
              )}{" "}
              {buy ? p.symbol : currency}
            </strong>
          </div>
        )}
        {!claim && !error && (current?.problem || (amount && !raw)) && (
          <p role="status" className="text-sm text-destructive">
            {current?.problem ||
              "Enter a positive amount with up to " +
                decimals +
                " decimal places."}
          </p>
        )}
        {buy && (
          <div className="grid grid-cols-4 gap-2">
            {(parent
              ? ["1", "5", "10", "50"]
              : ["0.001", "0.01", "0.05", "0.1"]
            ).map((n) => (
              <Button
                key={n}
                type="button"
                variant="outline"
                onClick={() => {
                  reset()
                  setAmount(n)
                }}
              >
                {n}
              </Button>
            ))}
          </div>
        )}
        {parent && buy && !q && (
          <Link
            prefetch={false}
            className="block text-sm underline underline-offset-4"
            href={"/projects/" + p.quoteMint}
          >
            Buy {currency} with SOL ↗
          </Link>
        )}
        {venue === "damm" && !migrations[p.mint] && (
          <label className="block">
            Migration signature
            <input
              className="field"
              value={migration}
              onChange={(e) => {
                reset()
                setMigration(e.target.value)
              }}
            />
          </label>
        )}
        {!claim && (
          <label className="flex items-center justify-between text-sm text-muted-foreground">
            Slippage
            <select
              className="slippage"
              value={slippage}
              onChange={(e) => {
                reset()
                setSlippage(Number(e.target.value))
              }}
            >
              {[10, 50, 100, 200].map((v) => (
                <option key={v} value={v}>
                  {v / 100}%
                </option>
              ))}
            </select>
          </label>
        )}
        {q && (
          <div className="trade-review" role="status">
            <div className="review-output">
              <span>You receive</span>
              <strong>
                {grouped(
                  buy
                    ? tokens(q.amountOut, p.decimals)
                    : format(
                        String(BigInt(q.amountOut) - BigInt(q.burnUnits ?? 0))
                      )
                )}{" "}
                <small>{buy ? p.symbol : currency}</small>
              </strong>
            </div>
            {q.minimumAmountOut && (
              <div>
                <span>Minimum received</span>
                <strong>
                  {grouped(
                    buy
                      ? tokens(q.minimumAmountOut, p.decimals)
                      : format(q.minimumAmountOut)
                  )}{" "}
                  {buy ? p.symbol : currency}
                </strong>
              </div>
            )}
            {!claim && (
              <div>
                <span>Trading fee · included</span>
                <strong>
                  {format(
                    String(
                      BigInt(
                        q.distributableFeeUnits ?? q.distributableFeeLamports
                      ) + BigInt(q.protocolFeeUnits ?? q.protocolFeeLamports)
                    )
                  )}{" "}
                  {currency}
                </strong>
              </div>
            )}
            {q.burnUnits && (
              <div>
                <span>Burn</span>
                <strong>
                  {format(q.burnUnits)} {currency}
                </strong>
              </div>
            )}
            {q.ataRentLamports === "0" ? (
              <div>
                <span>Network fee</span>
                <strong>{sol(q.networkFeeLamports)} SOL</strong>
              </div>
            ) : (
              <details>
                <summary>
                  <span>Network &amp; rent</span>
                  <strong>
                    {sol(
                      String(
                        BigInt(q.networkFeeLamports) + BigInt(q.ataRentLamports)
                      )
                    )}{" "}
                    SOL
                  </strong>
                </summary>
                <div>
                  <span>Network fee</span>
                  <strong>{sol(q.networkFeeLamports)} SOL</strong>
                </div>
                <div>
                  <span>Account rent</span>
                  <strong>{sol(q.ataRentLamports)} SOL</strong>
                </div>
              </details>
            )}
            {claim &&
              !parent &&
              BigInt(q.amountOut) <=
                BigInt(q.networkFeeLamports) + BigInt(q.ataRentLamports) && (
                <p className="text-destructive">
                  Costs exceed this payout. Consider waiting to claim.
                </p>
              )}
          </div>
        )}
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        {p.status === "awaiting-migration" && !claim ? (
          <p>Trading paused until migration completes.</p>
        ) : !wallet.address ? (
          <div className="wide-wallet">
            <Connect />
          </div>
        ) : (
          <Button
            className="h-12 w-full"
            aria-busy={busy}
            disabled={busy || (!claim && !built && (!request || !current))}
            onClick={built ? submit : review}
          >
            {busy ? (
              <Spinner />
            ) : built ? (
              "Confirm in wallet"
            ) : (
              "Review " + side + (claim ? "" : " · " + p.symbol)
            )}
          </Button>
        )}
      </fieldset>
    </>
  )
}

// Group the integer part without rounding token precision.
function grouped(value: string) {
  const [whole, frac] = value.split(".")
  return BigInt(whole).toLocaleString("en-US") + (frac ? "." + frac : "")
}
