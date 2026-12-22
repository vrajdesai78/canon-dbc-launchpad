"use client"
import { ReviewMismatch } from "@/lib/wallet-review"
import { Spinner } from "./progress"
import { useState, useEffect, useId } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { onLive } from "./live"
import { useWallet, Connect, WalletWait } from "./wallet"
import {
  api,
  bytes,
  receipt,
  rpc,
  checkSigners,
  tokenBalance,
  type Tx,
} from "@/lib/chain"
import {
  type Project,
  grouped,
  quoteDecimals,
  rawAmount,
  sol,
  tokens,
} from "@/lib/projects"
import { Button } from "./ui/button"
import { migrations } from "@/lib/markets"
import { labels, reconcile, readPending, clearLegacy } from "@/lib/pending"
import { Choice } from "./choice"
type Quote = {
  pool: string
  mode: string
  requestedAmount: string
  priceImpactBps?: number
  maximumAmountIn?: string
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
type Order = {
  quotedAt: string
  quoteId?: string
  expiresAt: string
  quote: Quote
}
type Built = Tx & { quote: Quote }
// A replacement quote may be signed only if every reviewed term still holds.
function noWorse(next: Quote, shown: Quote) {
  const cost = (q: Quote) =>
    BigInt(q.networkFeeLamports) + BigInt(q.ataRentLamports)
  return (
    BigInt(next.amountIn) <= BigInt(shown.amountIn) &&
    BigInt(next.minimumAmountOut ?? 0) >= BigInt(shown.minimumAmountOut ?? 0) &&
    BigInt(next.maximumAmountIn ?? 0) <= BigInt(shown.maximumAmountIn ?? 0) &&
    cost(next) <= cost(shown)
  )
}
export function Trade({ project: p }: { project: Project }) {
  return <MarketOrder key={p.mint + p.status} p={p} />
}
function MarketOrder({ p }: { p: Project }) {
  const { address } = useWallet()
  const amount = useState("")
  const mode = useState("exactIn")
  const budget = useState("")
  const side = useState("buy")
  const [, open] = side
  useEffect(() => {
    if (location.hash !== "#claim") return
    const id = setTimeout(() => open("claim"), 0)
    return () => clearTimeout(id)
  }, [open])
  const fields = { amount, mode, budget, side }

  return (
    <aside className="trade-panel min-w-0 space-y-5 rounded-lg border bg-card p-5 lg:col-start-2 lg:row-span-2 lg:row-start-1">
      <Panel key={address} p={p} fields={fields} />
    </aside>
  )
}
type Field = [string, (v: string) => void]
function Panel({
  p,
  fields,
}: {
  p: Project
  fields: Record<"side" | "amount" | "mode" | "budget", Field>
}) {
  const wallet = useWallet(),
    router = useRouter()
  const [selectedSide, setSide] = fields.side,
    [amount, setAmount] = fields.amount,
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false),
    [signing, setSigning] = useState(false)
  const [built, setBuilt] = useState<Built>(),
    [sig, setSig] = useState(""),
    [status, setStatus] = useState("")
  // Curve fees can outlast graduation, so offer those first.
  const [source, setSource] = useState(
    p.status === "graduated" && !Number(p.builderUnclaimedUnits ?? 0)
      ? "damm"
      : "dbc"
  )
  // The API finds the migration for any pair not listed here.
  const migration = migrations[p.mint] ?? ""
  const parent = p.preset === "parent-v1"
  const currency = p.quoteSymbol ?? "SOL"
  const money = quoteDecimals(p)
  const format = (v: string) => grouped(tokens(v, money))
  const role =
    wallet.address === p.builder
      ? "builder"
      : wallet.address === p.treasury
        ? "treasury"
        : ""
  const side = selectedSide === "claim" && !role ? "buy" : selectedSide
  const [mode, setMode] = fields.mode,
    [budget, setBudget] = fields.budget
  const exact = mode === "exactOut",
    partial = mode === "partialFill"
  const buy = side === "buy",
    claim = side === "claim",
    inputDecimals = buy ? money : p.decimals,
    decimals = exact ? (buy ? p.decimals : money) : inputDecimals,
    unit = buy ? currency : p.symbol
  const venue = claim ? source : p.status === "graduated" ? "damm" : "dbc"
  const [slippage, setSlippage] = useState(50)
  const [funds, setFunds] = useState<{
    mint: string
    raw: string
  }>()
  const payMint = buy ? p.quoteMint : p.mint
  useEffect(() => {
    if (!wallet.address || (!parent && buy) || claim) return
    let active = true
    tokenBalance(wallet.address, payMint)
      .then((raw) => {
        if (active) setFunds({ mint: payMint, raw })
      })
      .catch(() => {
        if (active) setFunds(undefined)
      })
    return () => {
      active = false
    }
  }, [wallet.address, payMint, buy, parent, claim, sig])
  const amountId = useId()
  const paysSol = buy && !parent
  const held = !wallet.address
    ? undefined
    : paysSol
      ? wallet.balance.endsWith(" SOL")
        ? rawAmount(wallet.balance.slice(0, -4), 9) || "0"
        : undefined
      : funds?.mint === payMint
        ? funds.raw
        : undefined
  // Paying in SOL also covers network fees and account rent.
  const spare = BigInt(held || 0) - BigInt(paysSol ? 10_000_000 : 0)
  const spendable = spare > BigInt(0) ? String(spare) : ""
  const q = built?.quote
  const raw = rawAmount(amount, decimals)
  const outputUnit = buy ? p.symbol : currency
  const needsBudget = exact && venue === "damm",
    maxBudget = rawAmount(budget, inputDecimals)
  // Exact output and partial fills spend what the quote says, so those are
  // checked against the quote. An exact input is known before quoting.
  const typed = !exact && !partial && !!raw && held !== undefined
  const offline = typed && BigInt(raw) > BigInt(held) && venue === "dbc"
  const request =
    (!needsBudget || maxBudget || !wallet.address) &&
    raw &&
    !claim &&
    !sig &&
    !built &&
    p.status !== "awaiting-migration"
      ? JSON.stringify({
          // Without the funds, only a public estimate can succeed.
          wallet: (!offline && wallet.address) || undefined,
          mode,
          budget: needsBudget ? maxBudget : undefined,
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
  const [now, setNow] = useState(0),
    [refreshing, setRefreshing] = useState(false)
  const live = current?.order
  // A quote holds while the pool is unchanged. checked is the last time it was.
  const [checked, setChecked] = useState(0)
  const expired = !!live && now - checked > 20000
  useEffect(() => {
    if (!request || busy) return
    const controller = new AbortController()
    let running = false,
      pool = venue === "dbc" ? p.pool : "",
      seen = "",
      quoted = 0
    const load = async () => {
      if (document.hidden || running || controller.signal.aborted) return
      running = true
      setRefreshing(true)
      // Read the pool first, so a change during the quote triggers another.
      const before = await poolState(pool)
      try {
        const order = await fetchOrder(
          request,
          p.quoteMint,
          venue,
          controller.signal
        )
        if (!controller.signal.aborted) {
          setPreview({ request, order })
          setChecked(Date.now())
          pool = order.quote.pool
          seen = before
          quoted = Date.now()
        }
      } catch (e) {
        if (!controller.signal.aborted)
          setPreview((old) => ({
            request,
            order: old?.request === request ? old.order : undefined,
            problem: e instanceof Error ? e.message : "Quote unavailable.",
          }))
      } finally {
        running = false
        if (!controller.signal.aborted) {
          setNow(Date.now())
          setRefreshing(false)
        }
      }
    }
    // The visitor's own RPC allowance watches the pool. Our server only quotes
    // when it moves, when it cannot be read, or once a minute.
    const watch = async () => {
      if (document.hidden || running || controller.signal.aborted) return
      if (!seen || Date.now() - quoted > 60000) return load()
      running = true
      const state = await poolState(pool)
      running = false
      if (controller.signal.aborted) return
      if (state && state === seen) setChecked(Date.now())
      else await load()
    }
    const timer = setTimeout(load, 400)
    const tick = setInterval(() => {
      if (!document.hidden) setNow(Date.now())
    }, 1000)
    const poll =
      venue === "damm" && !wallet.address ? undefined : setInterval(watch, 5000)
    const quiet = onLive((e) => {
      if (e.mint === p.mint || e.type === "resume") void watch()
    })
    document.addEventListener("visibilitychange", watch)
    return () => {
      quiet()
      clearInterval(poll)
      clearInterval(tick)
      clearTimeout(timer)
      controller.abort()
      document.removeEventListener("visibilitychange", watch)
    }
  }, [
    revision,
    request,
    busy,
    p.pool,
    p.mint,
    p.quoteMint,
    venue,
    wallet.address,
  ])
  // The curve takes its remaining target plus the 1% trading fee.
  const reserve = p.quoteReserveUnits ?? p.quoteReserveLamports
  const target = p.thresholdUnits ?? p.thresholdLamports
  const left =
    venue === "dbc" && reserve && target && BigInt(target) > BigInt(reserve)
      ? ((BigInt(target) - BigInt(reserve)) * BigInt(100)) / BigInt(99)
      : BigInt(0)
  const overfills =
    buy && mode === "exactIn" && !!raw && left > BigInt(0) && BigInt(raw) > left
  const completes =
    buy &&
    venue === "dbc" &&
    mode === "partialFill" &&
    !!live &&
    BigInt(live.quote.amountIn) < BigInt(live.quote.requestedAmount)
  const output = live?.quote.amountOut
  const cost = typed ? raw : live?.quote.maximumAmountIn || live?.quote.amountIn
  const short =
    !claim && held !== undefined && !!cost && BigInt(cost) > BigInt(held)
  // Compares the average price paid with the price before the trade.
  const impact = live?.quote.priceImpactBps ?? 0
  const [accepted, accept] = useState({ request: "", impact: 0 })
  const agreed = accepted.request === request && impact <= accepted.impact
  const mustAgree = !claim && !!live && !short && impact > 1500 && !agreed
  const difference =
    "about " + Math.round(impact / 100) + "% " + (buy ? "more" : "less")
  const [notice, setNotice] = useState<{
    id: string
    state: keyof typeof labels
  }>()
  const { refreshBalance } = wallet
  const key = "canon.pending." + wallet.address + p.mint
  useEffect(() => {
    if (!wallet.address) return
    const stored = localStorage.getItem(key)
    if (!stored) return
    const record = readPending(stored)
    let stopped = false
    async function poll() {
      if (stopped) return
      setSig(record.signature)
      const state = await reconcile(record)
      if (stopped || localStorage.getItem(key) !== stored) return
      if (state === "failed" || state === "expired" || state === "finalized") {
        localStorage.removeItem(key)
        setNotice({ id: record.signature, state })
        setAmount("")
        setSig("")
        setStatus("")
        setError("")
        if (state === "finalized") {
          refreshBalance()
          router.refresh()
        }
        return
      }
      setStatus(labels[state])
      timer = setTimeout(poll, 3000)
    }
    let timer = setTimeout(poll, 0)
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [key, wallet.address, sig, router, refreshBalance, setAmount])
  function reset() {
    setPreview(undefined)
    refreshQuote((v) => v + 1)
    setBuilt(undefined)
    setError("")
  }
  async function check(result: Built) {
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
    if (
      result.signers.length !== 1 ||
      result.signers[0] !== wallet.address ||
      !/^\d+$/.test(result.lastValidBlockHeight)
    )
      throw Error("Invalid transaction.")
    checkSigners(bytes(result), [wallet.address])
    await (
      await import("@/lib/verify-instructions")
    ).verifyTrade(bytes(result), p, q, role)
  }
  async function build(order: Order) {
    if (!order.quoteId || Date.parse(order.expiresAt) <= Date.now())
      throw Error("Quote expired.")
    const result = await api<Built>(side, {
      wallet: wallet.address,
      quoteId: order.quoteId,
    })
    if (JSON.stringify(result.quote) !== JSON.stringify(order.quote))
      throw Error("Quote changed. Try again.")
    return result
  }
  // One click signs the quote on screen. If it lapsed, a fresh quote is used
  // only when it is no worse. Otherwise the new terms are shown first.
  async function trade() {
    const shown = live
    setBusy(true)
    setError("")
    try {
      if (!request || !shown) throw Error("Enter a valid amount.")
      if (!wallet.address || localStorage.getItem(key))
        throw Error("Check your pending transaction.")
      let result: Built
      try {
        result = await build(shown)
      } catch {
        const fresh = await fetchOrder(request, p.quoteMint, venue)
        setPreview({ request, order: fresh })
        setChecked(Date.now())
        setNow(Date.now())
        if (!noWorse(fresh.quote, shown.quote))
          throw Error("Price moved. Check the updated amounts and try again.")
        result = await build(fresh)
      }
      await check(result)
      await submit(result)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Trade unavailable. Try again.")
    } finally {
      setBusy(false)
    }
  }
  async function reviewClaim() {
    setBusy(true)
    setError("")
    try {
      const result = await api<Built>("fees/claim", {
        wallet: wallet.address,
        mint: p.mint,
        migration: venue === "damm" ? migration : "",
        role,
        source,
      })
      await check(result)
      setBuilt(result)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Review failed. Try again.")
    } finally {
      setBusy(false)
    }
  }
  async function confirmClaim() {
    if (!built) return
    setBusy(true)
    setError("")
    await submit(built)
    setBusy(false)
    setBuilt(undefined)
  }
  async function submit(built: Built) {
    try {
      if (
        BigInt(
          await rpc<number>("getBlockHeight", [{ commitment: "confirmed" }])
        ) >= BigInt(built.lastValidBlockHeight)
      )
        throw Error("Quote expired. Try again.")
      if (localStorage.getItem(key))
        throw Error("Check your pending transaction.")
      setSigning(true)
      await wallet.send(
        bytes(built),
        undefined,
        built.quote.networkFeeLamports,
        (id) => {
          if (localStorage.getItem(key))
            throw Error("Check your pending transaction.")
          localStorage.setItem(
            key,
            JSON.stringify({
              version: 1,
              signature: id,
              lastValidBlockHeight: built.lastValidBlockHeight,
            })
          )
          setNotice(undefined)
          setSig(id)
          setStatus(labels.pending)
        }
      )
    } catch (e) {
      setError(
        e instanceof ReviewMismatch
          ? e.message
          : (e instanceof Error ? e.message : "Signature unavailable").replace(
              /[.\s]*$/,
              "."
            ) + " Check your wallet activity before retrying."
      )
    } finally {
      setSigning(false)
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
          <span
            className={
              notice && notice.state !== "finalized" ? "text-destructive" : ""
            }
          >
            {sig ? status || labels.pending : labels[notice!.state]}
          </span>
          <a
            className="ml-auto inline-flex items-center gap-1 underline"
            href={receipt(sig || notice!.id)}
            target="_blank"
            rel="noreferrer"
          >
            View
          </a>
          {sig && status === labels.legacy && (
            <button
              className="underline"
              onClick={() => {
                if (clearLegacy()) {
                  localStorage.removeItem(key)
                  setNotice({ id: sig, state: "legacy" })
                  setStatus("")
                  setSig("")
                }
              }}
            >
              Clear pending
            </button>
          )}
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
                setBudget("")
                setSide(item)
              }}
              aria-pressed={side === item}
            >
              {item}
              {item !== "claim" ? " " + p.symbol : ""}
            </Button>
          ))}
        </div>
        {!claim && (
          <div className="flex items-center justify-between text-sm text-muted-foreground">
            <span>Order</span>
            <Choice
              label="Order"
              value={mode}
              onChange={(value) => {
                reset()
                setAmount("")
                setBudget("")
                setMode(value)
              }}
              options={[
                {
                  value: "exactIn",
                  label: buy ? "Spend this much" : "Sell this much",
                },
                { value: "exactOut", label: "Receive this much" },
                { value: "partialFill", label: "Fill what I can" },
              ]}
            />
          </div>
        )}
        {claim ? (
          <>
            <p>
              {role === "builder"
                ? "Your share of the trading fees."
                : "Canon’s share of the trading fees."}
            </p>
            <label className="block">
              Fee source
              <Choice
                wide
                label="Fee source"
                value={source}
                onChange={(value) => {
                  reset()
                  setSource(value)
                }}
                options={[
                  { value: "dbc", label: "Bonding curve" },
                  ...(p.status === "graduated"
                    ? [{ value: "damm", label: "Liquidity pool" }]
                    : []),
                ]}
              />
            </label>
            {source === "dbc" && !q && (
              <p>
                {format(
                  parent
                    ? role === "treasury"
                      ? p.treasuryUnclaimedUnits!
                      : p.builderUnclaimedUnits!
                    : role === "treasury"
                      ? p.treasuryUnclaimedLamports
                      : p.builderUnclaimedLamports
                )}{" "}
                {currency} available
              </p>
            )}
          </>
        ) : (
          <div>
            <div className="pay-label">
              <label htmlFor={amountId}>
                {exact
                  ? "Receive " + outputUnit
                  : partial
                    ? "Spend up to"
                    : buy
                      ? "Pay " + currency
                      : "Sell " + p.symbol}
              </label>
              {held === undefined ? (
                wallet.balance === "Balance unavailable" &&
                !parent &&
                buy && <span>{wallet.balance}</span>
              ) : exact || !spendable ? (
                <span>
                  Balance {grouped(tokens(held, inputDecimals))} {unit}
                </span>
              ) : (
                <button
                  type="button"
                  className="use-max"
                  title={
                    paysSol ? "Use max, keeping 0.01 SOL for fees" : "Use max"
                  }
                  onClick={() => {
                    reset()
                    setAmount(tokens(spendable, inputDecimals))
                  }}
                >
                  Balance{" "}
                  <b>
                    {grouped(tokens(held, inputDecimals))} {unit}
                  </b>
                </button>
              )}
            </div>
            <span className="amount-entry">
              <input
                id={amountId}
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
              <strong>{exact ? outputUnit : unit}</strong>
            </span>
          </div>
        )}
        {!claim && needsBudget && (
          <label className="block">
            Maximum input budget ({unit})
            <input
              className="field"
              inputMode="decimal"
              value={budget}
              maxLength={32}
              onChange={(e) => {
                reset()
                setBudget(e.target.value)
              }}
            />
          </label>
        )}
        {!claim && !q && (
          <>
            <div className="flex items-center justify-between text-sm">
              <span className="text-muted-foreground">
                {exact ? "Estimated input" : "You receive"}
              </span>
              <strong>
                {output && live ? (
                  exact ? (
                    grouped(tokens(live.quote.amountIn, inputDecimals))
                  ) : (
                    grouped(tokens(output, buy ? p.decimals : money))
                  )
                ) : request && !current ? (
                  <Spinner />
                ) : (
                  "0"
                )}{" "}
                {exact ? unit : outputUnit}
              </strong>
            </div>
            {live && (
              <>
                {!wallet.address && (
                  <p className="text-xs text-muted-foreground">
                    Market estimate. Connect your wallet to see network costs.
                  </p>
                )}
                <div className="text-xs text-muted-foreground" aria-live="off">
                  {expired ? (
                    <button
                      className="underline"
                      onClick={() => refreshQuote((v) => v + 1)}
                    >
                      Quote expired. Refresh
                    </button>
                  ) : refreshing ? (
                    "Refreshing quote…"
                  ) : (
                    "Price checked " +
                    Math.max(0, Math.floor((now - checked) / 1000)) +
                    "s ago"
                  )}
                </div>
              </>
            )}
          </>
        )}
        {!claim && live && (
          <TradeDetails
            q={live.quote}
            p={p}
            currency={currency}
            unit={unit}
            inputDecimals={inputDecimals}
            outputUnit={outputUnit}
          />
        )}
        {completes && (
          <p className="text-sm text-muted-foreground">
            This fills the curve for about {format(live.quote.amountIn)}{" "}
            {currency}. If others sell first, you could pay up to{" "}
            {format(live.quote.requestedAmount)} {currency}. Once the curve is
            full, trading pauses until {p.symbol} migrates.
          </p>
        )}
        {short && (
          <p role="status" className="text-sm text-destructive">
            Not enough {unit}. You have{" "}
            {grouped(tokens(held ?? "0", inputDecimals))} {unit}.
          </p>
        )}
        {!claim && live && !short && impact > 500 && (
          <div role="status" className="space-y-1 text-sm text-destructive">
            <p>
              This order is large for the pool. You’d {buy ? "pay" : "receive"}{" "}
              {difference} than the current price.
            </p>
            {impact > 1500 && (
              <label className="flex min-h-11 items-center gap-3 text-foreground">
                <input
                  type="checkbox"
                  className="size-5 accent-white"
                  checked={agreed}
                  onChange={(e) =>
                    accept({
                      request: e.target.checked ? request : "",
                      // Small moves in a refreshed quote keep the answer.
                      impact: impact + 100,
                    })
                  }
                />
                {buy ? "Buy" : "Sell"} at this price anyway
              </label>
            )}
          </div>
        )}
        {short ? null : overfills && current?.problem && !error ? (
          <div role="status" className="space-y-3 text-sm">
            <p>
              Only about {format(String(left))} {currency} is left before{" "}
              {p.symbol} migrates.
            </p>
            <Button
              type="button"
              variant="outline"
              className="h-11 w-full"
              onClick={() => {
                reset()
                setMode("partialFill")
              }}
            >
              Buy what’s left
            </Button>
          </div>
        ) : !claim && !error && !wallet.address && raw && venue === "damm" ? (
          <p className="text-sm text-muted-foreground">
            Connect for an exact DAMM quote
          </p>
        ) : (
          !claim &&
          !error &&
          (current?.problem || (amount && !raw)) && (
            <p role="status" className="text-sm text-destructive">
              {current?.problem ||
                "Enter a positive amount with up to " +
                  decimals +
                  " decimal places."}
            </p>
          )
        )}
        {buy && !exact && !q && (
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
        {parent && p.listed !== false && buy && !q && (
          <Link
            prefetch={false}
            className="inline-flex items-center gap-1 text-sm underline underline-offset-4"
            href={"/projects/" + p.quoteMint}
          >
            Buy {currency} with SOL
          </Link>
        )}
        {!claim && (
          <div className="flex items-center justify-between text-sm text-muted-foreground">
            <span>Slippage</span>
            <Choice
              label="Slippage"
              value={String(slippage)}
              onChange={(value) => {
                reset()
                setSlippage(Number(value))
              }}
              options={[10, 50, 100, 200].map((v) => ({
                value: String(v),
                label: v / 100 + "%",
              }))}
            />
          </div>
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
            {q.burnUnits && (
              <div>
                <span>Burn</span>
                <strong>
                  {format(q.burnUnits)} {currency}
                </strong>
              </div>
            )}
            <NetworkCosts q={q} />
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
        {error && !sig && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        {p.status === "awaiting-migration" && !claim ? (
          <p className="text-sm text-muted-foreground">
            The curve is full.{" "}
            {p.listed === false
              ? "Trading resumes once someone migrates " +
                p.symbol +
                " to its permanent pool."
              : "Trading resumes when " +
                p.symbol +
                " moves to its permanent pool, usually within a few minutes. This page updates by itself."}
          </p>
        ) : !wallet.address ? (
          <div className="wide-wallet">
            <Connect />
          </div>
        ) : (
          <Button
            className="h-12 w-full"
            aria-busy={busy}
            disabled={
              busy ||
              (!claim &&
                (!request || !live?.quoteId || expired || short || mustAgree))
            }
            onClick={claim ? (built ? confirmClaim : reviewClaim) : trade}
          >
            {busy ? (
              <>
                <Spinner />
                {signing ? "Confirm in wallet" : "Preparing"}
              </>
            ) : claim ? (
              built ? (
                "Confirm in wallet"
              ) : (
                "Review claim"
              )
            ) : (
              "Confirm " + side
            )}
          </Button>
        )}
      </fieldset>
      <WalletWait />
    </>
  )
}

// Raw pool bytes, or nothing when the read fails.
async function poolState(pool: string) {
  if (!pool) return ""
  try {
    const { value } = await rpc<{ value: { data: [string, string] } | null }>(
      "getAccountInfo",
      [pool, { encoding: "base64", commitment: "confirmed" }]
    )
    return value?.data[0] ?? ""
  } catch {
    return ""
  }
}

async function fetchOrder(
  request: string,
  quoteMint: string,
  venue: string,
  signal?: AbortSignal
) {
  const args = JSON.parse(request)
  const order = await api<Order>(
    args.wallet ? "quote" : "quote/preview",
    args,
    signal
  )
  const q = order.quote
  const valid =
    q.quoteMint === quoteMint &&
    q.venue === venue &&
    BigInt(q.amountIn) > BigInt(0) &&
    BigInt(q.amountOut) > BigInt(0) &&
    q.network === "devnet" &&
    q.mint === args.mint &&
    q.wallet === args.wallet &&
    q.side === args.side &&
    q.mode === args.mode &&
    q.requestedAmount === args.amount &&
    (args.mode === "exactOut"
      ? q.amountOut === args.amount &&
        !!q.maximumAmountIn &&
        !q.minimumAmountOut &&
        BigInt(q.maximumAmountIn) >= BigInt(q.amountIn) &&
        (!args.budget || BigInt(q.maximumAmountIn) <= BigInt(args.budget))
      : !!q.minimumAmountOut &&
        !q.maximumAmountIn &&
        BigInt(q.minimumAmountOut) > BigInt(0) &&
        BigInt(q.minimumAmountOut) <= BigInt(q.amountOut) &&
        (args.mode === "partialFill"
          ? BigInt(q.amountIn) <= BigInt(args.amount)
          : q.amountIn === args.amount))
  if (
    !valid ||
    !Number.isFinite(Date.parse(order.quotedAt)) ||
    !Number.isFinite(Date.parse(order.expiresAt)) ||
    !!args.wallet !== !!order.quoteId
  )
    throw Error("Unexpected quote.")
  return order
}
function TradeDetails({
  q,
  p,
  currency,
  unit,
  inputDecimals,
  outputUnit,
}: {
  q: Quote
  p: Project
  currency: string
  unit: string
  inputDecimals: number
  outputUnit: string
}) {
  const parent = p.preset === "parent-v1"
  const fee = (v: string) =>
    grouped(tokens(v, quoteDecimals(p))) + " " + currency
  const input = (v: string) => grouped(tokens(v, inputDecimals)) + " " + unit
  return (
    <div className="trade-review text-sm">
      {q.mode === "partialFill" && (
        <>
          <div>
            <span>Offered input</span>
            <strong>{input(q.requestedAmount)}</strong>
          </div>
          <div>
            <span>Estimated fill</span>
            <strong>{input(q.amountIn)}</strong>
          </div>
        </>
      )}
      {q.maximumAmountIn && (
        <>
          <div>
            <span>Maximum input</span>
            <strong>{input(q.maximumAmountIn)}</strong>
          </div>
        </>
      )}
      {q.minimumAmountOut && (
        <div>
          <span>Minimum received</span>
          <strong>
            {grouped(
              tokens(
                q.minimumAmountOut,
                q.side === "buy" ? p.decimals : quoteDecimals(p)
              )
            )}{" "}
            {outputUnit}
          </strong>
        </div>
      )}
      <div>
        <span>Price impact</span>
        <strong
          className={
            (q.priceImpactBps ?? 0) > 500 ? "text-destructive" : undefined
          }
        >
          {q.priceImpactBps == null
            ? "Unavailable"
            : q.priceImpactBps / 100 + "%"}
        </strong>
      </div>
      <details>
        <summary>
          <span>Trading fees (included)</span>
          <strong>
            {fee(
              String(
                BigInt(q.protocolFeeUnits ?? q.protocolFeeLamports) +
                  BigInt(q.distributableFeeUnits ?? q.distributableFeeLamports)
              )
            )}
          </strong>
        </summary>
        <div>
          <span>Protocol fee</span>
          <strong>{fee(q.protocolFeeUnits ?? q.protocolFeeLamports)}</strong>
        </div>
        <div>
          <span>Creator and Canon share</span>
          <strong>
            {fee(q.distributableFeeUnits ?? q.distributableFeeLamports)}
          </strong>
        </div>
        <div className="text-fee">
          {parent
            ? "80% creator, 10% burn, 10% Canon"
            : p.builderTradingSharePercent +
              "% creator, " +
              p.treasuryTradingSharePercent +
              "% Canon"}
        </div>
      </details>
      {q.wallet && <NetworkCosts q={q} />}
    </div>
  )
}
function NetworkCosts({ q }: { q: Quote }) {
  const network = BigInt(q.networkFeeLamports),
    rent = BigInt(q.ataRentLamports)
  if (!rent)
    return (
      <div>
        <span>Network fee</span>
        <strong>{sol(q.networkFeeLamports)} SOL</strong>
      </div>
    )
  return (
    <details>
      <summary>
        <span>Network fee and rent</span>
        <strong>{sol(String(network + rent))} SOL</strong>
      </summary>
      <div>
        <span>Network fee</span>
        <strong>{sol(q.networkFeeLamports)} SOL</strong>
      </div>
      <div>
        <span>Token account rent</span>
        <strong>{sol(q.ataRentLamports)} SOL</strong>
      </div>
    </details>
  )
}
