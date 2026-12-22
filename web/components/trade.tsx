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
import { ArrowUpRight } from "lucide-react"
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
function rawAmount(amount: string, decimals: number) {
  if (!/^([0-9]+([.][0-9]*)?|[.][0-9]+)$/.test(amount)) return ""
  const [whole, frac = ""] = amount.split(".")
  if (frac.length > decimals) return ""
  const n = BigInt(whole + frac.padEnd(decimals, "0"))
  return n > BigInt(0) && n <= BigInt("18446744073709551615") ? String(n) : ""
}
type Built = Tx & { quote: Quote }
export function Trade({ project: p }: { project: Project }) {
  return <MarketOrder key={p.mint + p.status} p={p} />
}
function MarketOrder({ p }: { p: Project }) {
  const { address } = useWallet()
  const amount = useState("")
  const mode = useState("exactIn")
  const budget = useState("")
  const side = useState("buy")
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
  const side = selectedSide === "claim" && !role ? "buy" : selectedSide
  const [mode, setMode] = fields.mode,
    [budget, setBudget] = fields.budget
  const exact = mode === "exactOut",
    partial = mode === "partialFill"
  const buy = side === "buy",
    claim = side === "claim",
    inputDecimals = buy && !parent ? 9 : p.decimals,
    decimals = exact ? (!buy && !parent ? 9 : p.decimals) : inputDecimals,
    unit = buy ? currency : p.symbol
  const venue = claim ? source : p.status === "graduated" ? "damm" : "dbc"
  const [slippage, setSlippage] = useState(50)
  const [funds, setFunds] = useState<{
    mint: string
    value: string
    raw: string
  }>()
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
        if (active) {
          const raw = String(
            result.value.reduce(
              (n, row) =>
                n + BigInt(row.account.data.parsed.info.tokenAmount.amount),
              BigInt(0)
            )
          )
          setFunds({
            mint: payMint,
            value: tokens(raw, inputDecimals),
            raw,
          })
        }
      })
      .catch(() => {
        if (active) setFunds(undefined)
      })
    return () => {
      active = false
    }
  }, [wallet.address, payMint, buy, parent, claim, inputDecimals, sig])
  const q = built?.quote
  const raw = rawAmount(amount, decimals)
  const outputUnit = buy ? p.symbol : currency
  const needsBudget = exact && venue === "damm",
    maxBudget = rawAmount(budget, inputDecimals)
  const request =
    (!needsBudget || maxBudget || !wallet.address) &&
    raw &&
    !claim &&
    !sig &&
    !built &&
    p.status !== "awaiting-migration" &&
    (venue !== "damm" || migration || !wallet.address)
      ? JSON.stringify({
          wallet: wallet.address || undefined,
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
  const expired = !!live && Date.parse(live.expiresAt) <= now
  useEffect(() => {
    if (!request || busy) return
    const controller = new AbortController()
    let running = false
    const load = async () => {
      if (document.hidden || running || controller.signal.aborted) return
      running = true
      setRefreshing(true)
      try {
        const order = await fetchOrder(
          request,
          p.quoteMint,
          venue,
          controller.signal
        )
        if (!controller.signal.aborted) setPreview({ request, order })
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
    const timer = setTimeout(load, 400)
    const tick = setInterval(() => {
      if (!document.hidden) setNow(Date.now())
    }, 1000)
    const poll =
      venue === "damm" && !wallet.address ? undefined : setInterval(load, 5000)
    document.addEventListener("visibilitychange", load)
    return () => {
      clearInterval(poll)
      clearInterval(tick)
      clearTimeout(timer)
      controller.abort()
      document.removeEventListener("visibilitychange", load)
    }
  }, [revision, request, busy, p.quoteMint, venue, wallet.address])
  const output = live?.quote.amountOut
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
        if (!wallet.address || localStorage.getItem(key))
          throw Error("Check your pending transaction.")
        const order = await fetchOrder(request, p.quoteMint, venue)
        if (!order.quoteId || Date.parse(order.expiresAt) <= Date.now())
          throw Error("Quote expired.")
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
      if (
        result.signers.length !== 1 ||
        result.signers[0] !== wallet.address ||
        !/^\d+$/.test(result.lastValidBlockHeight)
      )
        throw Error("Invalid review.")
      checkSigners(bytes(result), [wallet.address])
      await (
        await import("@/lib/verify-instructions")
      ).verifyTrade(bytes(result), p, q, role)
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
      if (localStorage.getItem(key))
        throw Error("Check your pending transaction.")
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
            <ArrowUpRight size={14} aria-hidden />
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
                { value: "exactIn", label: "Exact input" },
                { value: "exactOut", label: "Exact output" },
                { value: "partialFill", label: "Partial fill" },
              ]}
            />
          </div>
        )}
        {claim ? (
          <>
            <p>Claim as {role}</p>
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
                    ? [{ value: "damm", label: "DAMM v2" }]
                    : []),
                ]}
              />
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
              {exact
                ? "Receive " + outputUnit
                : partial
                  ? "Maximum offered"
                  : buy
                    ? "Pay " + currency
                    : "Sell " + p.symbol}{" "}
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
              <strong>{exact ? outputUnit : unit}</strong>
            </span>
          </label>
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
                    tokens(live.quote.amountIn, inputDecimals)
                  ) : (
                    tokens(output, buy ? p.decimals : parent ? 6 : 9)
                  )
                ) : request && !current ? (
                  <Spinner />
                ) : (
                  "—"
                )}{" "}
                {exact ? unit : outputUnit}
              </strong>
            </div>
            {live && (
              <>
                {!wallet.address && (
                  <p className="text-xs text-muted-foreground">
                    Market estimate · Connect for wallet costs and review
                  </p>
                )}
                <div className="text-xs text-muted-foreground" aria-live="off">
                  {expired ? (
                    <button
                      className="underline"
                      onClick={() => refreshQuote((v) => v + 1)}
                    >
                      Quote expired · Refresh
                    </button>
                  ) : refreshing ? (
                    "Refreshing quote…"
                  ) : (
                    "Quote updated " +
                    Math.max(
                      0,
                      Math.floor((now - Date.parse(live.quotedAt)) / 1000)
                    ) +
                    "s ago · Expires in " +
                    Math.max(
                      0,
                      Math.ceil((Date.parse(live.expiresAt) - now) / 1000)
                    ) +
                    "s"
                  )}
                </div>
              </>
            )}
          </>
        )}
        {!claim && (q || live) && (
          <TradeDetails
            q={q ?? live!.quote}
            p={p}
            currency={currency}
            unit={unit}
            inputDecimals={inputDecimals}
            outputUnit={outputUnit}
            review={!!q}
          />
        )}
        {!claim && !error && !wallet.address && raw && venue === "damm" ? (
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
        {!buy && !exact && !claim && wallet.address && (
          <Button
            type="button"
            variant="outline"
            className="h-11 w-full"
            disabled={!funds || funds.mint !== payMint || funds.raw === "0"}
            title={
              !funds || funds.mint !== payMint
                ? "Balance unavailable"
                : funds.raw === "0"
                  ? "No " + p.symbol + " to sell"
                  : "Sell all " + funds.value + " " + p.symbol
            }
            onClick={() => {
              if (!funds || funds.mint !== payMint || funds.raw === "0") return
              reset()
              setAmount(funds.value)
            }}
          >
            Max
          </Button>
        )}
        {parent && buy && !q && (
          <Link
            prefetch={false}
            className="inline-flex items-center gap-1 text-sm underline underline-offset-4"
            href={"/projects/" + p.quoteMint}
          >
            Buy {currency} with SOL
            <ArrowUpRight size={14} aria-hidden />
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
        {error && !sig && (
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
            disabled={
              busy || (!claim && !built && (!request || !live || expired))
            }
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
  review,
}: {
  q: Quote
  p: Project
  currency: string
  unit: string
  inputDecimals: number
  outputUnit: string
  review: boolean
}) {
  const parent = p.preset === "parent-v1"
  const fee = (v: string) => tokens(v, parent ? 6 : 9) + " " + currency
  const input = (v: string) => tokens(v, inputDecimals) + " " + unit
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
          {review && (
            <div>
              <span>Estimated input</span>
              <strong>{input(q.amountIn)}</strong>
            </div>
          )}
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
            {tokens(
              q.minimumAmountOut,
              q.side === "buy" ? p.decimals : parent ? 6 : 9
            )}{" "}
            {outputUnit}
          </strong>
        </div>
      )}
      <div>
        <span>Price impact</span>
        <strong>
          {q.priceImpactBps == null
            ? "Unavailable"
            : q.priceImpactBps / 100 + "%"}
        </strong>
      </div>
      <details open={review}>
        <summary>Trading fees · included</summary>
        <div>
          <span>Protocol fee</span>
          <strong>{fee(q.protocolFeeUnits ?? q.protocolFeeLamports)}</strong>
        </div>
        <div>
          <span>Distributable fee</span>
          <strong>
            {fee(q.distributableFeeUnits ?? q.distributableFeeLamports)}
          </strong>
        </div>
        <div className="text-fee">
          {parent
            ? "80% creator · 10% burn · 10% Canon"
            : p.builderTradingSharePercent +
              "% builder · " +
              p.artistTradingSharePercent +
              "% artist"}
        </div>
      </details>
    </div>
  )
}
