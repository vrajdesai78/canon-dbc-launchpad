"use client"
import { Spinner } from "./progress"
import { useState, useEffect, useRef } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import { Connect, useWallet, WalletWait } from "./wallet"
import { checkArtwork } from "@/lib/public-metadata"
import { Artwork, useArtwork, assetPath } from "./artwork"
import { Button } from "./ui/button"
import {
  newAccount,
  empty,
  market,
  prepareLaunch,
  type Note,
} from "@/lib/launch"
import { api, rpc, receipt, tokenBalance } from "@/lib/chain"
import Link from "next/link"
import { curves, parentMints } from "@/lib/markets"
import { grouped, rawAmount, sol, tokens } from "@/lib/projects"
import { Choice } from "./choice"

import { reconcile, labels, clearLegacy } from "@/lib/pending"
type Draft = {
  metadataLocalOnly?: boolean
  lastValidBlockHeight?: string
  receipt?: string
  expired?: boolean
  parent?: string
  note: Note
  signature?: string
  // Raw units of the paired token spent on a first buy, fee included.
  spend?: string
  step: "pool" | "list"
}
type Listed = { mint: string; name: string; symbol: string }
export function ParentLaunch({ listed }: { listed: Listed[] }) {
  const { address } = useWallet()
  const [choice, choose] = useState("MET")
  const [target, setTarget] = useState("")
  const [image, setImage] = useState(""),
    [title, setTitle] = useState(""),
    [symbol, setSymbol] = useState(""),
    [description, setDescription] = useState(""),
    [first, setFirst] = useState("")
  const [links, setLinks] = useState({ website: "", twitter: "", telegram: "" })
  return (
    <Form
      key={address}
      address={address}
      fields={{
        choice,
        choose,
        image,
        setImage,
        title,
        setTitle,
        symbol,
        setSymbol,
        description,
        setDescription,
        links,
        setLinks,
        target,
        setTarget,
        listed,
        first,
        setFirst,
      }}
    />
  )
}
type Fields = {
  choice: string
  choose: (v: string) => void
  image: string
  setImage: (v: string) => void
  title: string
  setTitle: (v: string) => void
  symbol: string
  setSymbol: (v: string) => void
  description: string
  setDescription: (v: string) => void
  links: { website: string; twitter: string; telegram: string }
  setLinks: (v: Fields["links"]) => void
  target: string
  setTarget: (v: string) => void
  listed: Listed[]
  first: string
  setFirst: (v: string) => void
}
function Form({ address, fields }: { address: string; fields: Fields }) {
  const {
    choice,
    choose,
    image,
    setImage,
    title,
    setTitle,
    symbol,
    setSymbol,
    description,
    setDescription,
    links,
    setLinks,
    target,
    setTarget,
    listed,
    first,
    setFirst,
  } = fields
  const wallet = useWallet(),
    router = useRouter()
  const key = "canon.parent." + address
  const [draft, setDraft] = useState<Draft>(),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("")
  const [ready, setReady] =
    useState<Awaited<ReturnType<typeof prepareLaunch>>>()
  useEffect(() => {
    const saved = localStorage.getItem(key)
    if (saved) {
      const id = setTimeout(() => setDraft(JSON.parse(saved)), 0)
      return () => clearTimeout(id)
    }
  }, [key])
  const parent =
    draft?.parent && parentMints[draft.parent] ? draft.parent : choice
  const quoteMint = parentMints[parent]
  const same = (a: string, b: string) =>
    !!a.trim() && a.trim().toLowerCase() === b.trim().toLowerCase()
  const taken = listed.find(
    (p) => same(symbol, p.symbol) || same(title, p.name)
  )
  // Every paired token on the list has six decimals.
  const spend = first.trim() ? rawAmount(first.trim(), 6) : ""
  const options = curves[quoteMint] ?? []
  // A saved launch keeps the curve it was started on.
  const curve =
    options.find((c) =>
      draft ? c.config === draft.note.config : c.target === target
    ) ?? options[0]
  const cap = curve?.target
  // A curve sells 75,000 tokens and moves 25,000 to the pool, so the price
  // rises nine times from launch to graduation.
  const endPrice = Number(cap) / 1e6 / 25000
  const [held, setHeld] = useState<{ key: string; units: string }>()
  const heldKey = address + quoteMint
  useEffect(() => {
    if (!address || !quoteMint) return
    let active = true
    tokenBalance(address, quoteMint)
      .then((units) => {
        if (active) setHeld({ key: heldKey, units })
      })
      .catch(() => undefined)
    return () => {
      active = false
    }
  }, [address, quoteMint, heldKey])
  const funds = held?.key === heldKey ? held.units : undefined
  const firstProblem = !first.trim()
    ? ""
    : !spend
      ? "Enter a positive amount with up to 6 decimal places."
      : funds !== undefined && BigInt(spend) > BigInt(funds)
        ? "Not enough " +
          parent +
          ". You have " +
          grouped(tokens(funds, 6)) +
          " " +
          parent +
          "."
        : cap && BigInt(spend) > BigInt(cap) / BigInt(2)
          ? "Use " +
            grouped(tokens(String(BigInt(cap) / BigInt(2)), 6)) +
            " " +
            parent +
            " or less, so others can still buy."
          : ""
  const review = useRef<HTMLHeadingElement>(null)
  useEffect(() => {
    if (ready) review.current?.focus()
  }, [ready])
  const uploaded = useArtwork(draft?.note.url ?? "")
  const picture = draft ? (uploaded ? assetPath(uploaded.image) : "") : image
  function save(next: Draft) {
    localStorage.setItem(key, JSON.stringify(next))
    setDraft(next)
    setReady(undefined)
  }
  const [progress, setProgress] = useState("")
  useEffect(() => {
    if (!draft?.signature) return
    const signature = draft.signature
    let stopped = false,
      timer: ReturnType<typeof setTimeout>
    async function poll() {
      const state = await reconcile({
        version: 1,
        signature,
        lastValidBlockHeight: draft!.lastValidBlockHeight,
      })
      if (stopped) return
      const stored = localStorage.getItem(key)
      if (!stored || JSON.parse(stored).signature !== signature) return
      setProgress(labels[state])
      if (state === "finalized" || state === "expired" || state === "failed") {
        const next: Draft = {
          ...draft!,
          signature: undefined,
          lastValidBlockHeight: undefined,
          receipt: signature,
          expired: state === "expired",
          step: state === "finalized" ? "list" : draft!.step,
        }
        localStorage.setItem(key, JSON.stringify(next))
        setDraft(next)
        setReady(undefined)
        setError(
          state === "finalized"
            ? ""
            : state === "expired"
              ? "Not confirmed before expiry. Check Explorer before reviewing a replacement"
              : labels[state]
        )
        return
      }
      timer = setTimeout(poll, 3000)
    }
    void poll()
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [draft, key])
  // Listing a finalized mint never requires a wallet signature.
  const [retryListing, setRetryListing] = useState(0)
  useEffect(() => {
    if (
      !draft ||
      draft.signature ||
      draft.step !== "list" ||
      draft.note.wallet !== address
    )
      return
    const p = draft.note
    let stopped = false
    async function list() {
      const accounts = await launchAccounts(p)
      if (stopped) return
      if (!accounts.value[1])
        throw Error("Waiting for the finalized mint. Check again.")
      const body = { ...market(p), quoteMint }
      const observed = await api<{
        name: string
        symbol: string
        uri: string
      }>("launch/inspect", body)
      if (
        observed.name !== p.title ||
        observed.symbol !== p.symbol ||
        observed.uri !== p.url
      )
        throw Error("Token details changed.")
      if (stopped) return
      await api("launch/list", body)

      if (stopped) return
      localStorage.removeItem(key)
      router.replace("/projects/" + p.mint)
      router.refresh()
    }
    void list().catch((e) => {
      if (!stopped)
        setError(e instanceof Error ? e.message : "Listing unavailable.")
    })
    return () => {
      stopped = true
    }
  }, [draft, key, address, router, quoteMint, retryListing])
  async function run(form: FormData) {
    setBusy(true)
    setError("")
    try {
      if (!quoteMint) throw Error("Select a market.")
      if (!draft && localStorage.getItem(key))
        throw Error("Resume your saved launch.")
      if (draft?.step === "list") {
        setRetryListing((v) => v + 1)
        return
      }
      let d = draft
      if (!d) {
        if (!image) throw Error("Choose an image first.")
        if (firstProblem) throw Error(firstProblem)
        const name = String(form.get("name")).trim(),
          symbol = String(form.get("symbol")).toUpperCase().trim()
        const {
          uri,
          localOnly,
          image: publicImage,
        } = await api<{
          uri: string
          image: string
          localOnly: boolean
        }>("metadata", {
          name,
          symbol,
          description: form.get("description"),
          ...links,
          image: image.split(",")[1],
        })
        if (localOnly !== false || !publicImage)
          throw Error("Public artwork hosting is unavailable. Try again later.")
        await checkArtwork(uri, name, symbol, publicImage)
        d = {
          step: "pool",
          parent,
          spend: spend || undefined,
          note: {
            ...empty,
            title: name,
            symbol,
            wallet: address,
            url: uri,
            config: curve.config,
            mint: await newAccount(),
          },
        }
        save(d)
      }
      let p = d.note
      if (address !== p.wallet) throw Error("Reconnect the creator wallet.")
      if (ready && !d.signature && d.step !== "list") {
        await checkArtwork(p.url, p.title, p.symbol)
        if (
          BigInt(
            await rpc<number>("getBlockHeight", [{ commitment: "confirmed" }])
          ) >= BigInt(ready.height)
        )
          throw Error("Quote expired. Review again.")
        const current = d
        if (
          JSON.stringify(current) !==
          JSON.stringify(JSON.parse(localStorage.getItem(key) ?? "null"))
        )
          throw Error("Draft changed. Reload to resume.")
        await wallet.send(ready.raw, ready.signer, undefined, (signature) => {
          if (
            JSON.stringify(current) !==
            JSON.stringify(JSON.parse(localStorage.getItem(key) ?? "null"))
          )
            throw Error("Draft changed. Reload to resume.")
          setProgress(labels.pending)
          save({
            ...current,
            signature,
            lastValidBlockHeight: ready.height,
            expired: false,
          })
        })
        return
      }
      if (d.signature) return
      const accounts = await launchAccounts(p)
      if (accounts.value[1]) {
        save({ ...d, step: "list" })
        return
      }
      if (d.metadataLocalOnly)
        throw Error(
          "This draft uses local artwork. Start over and upload the image again."
        )
      if (draft) await checkArtwork(p.url, p.title, p.symbol)
      p = { ...p, config: curve.config }
      save({ ...d, note: p, parent, step: "pool", expired: false })
      setReady(await prepareLaunch(p, quoteMint, d.spend))
    } catch (e) {
      setReady(undefined)
      setError(e instanceof Error ? e.message : "Check your wallet and retry.")
    } finally {
      setBusy(false)
    }
  }
  return (
    <section className="creator">
      <h1 className="page-title mb-6">
        {draft ? draft.note.title + " / " + parent : "Launch a token"}
      </h1>
      <form
        onSubmit={(e) => {
          e.preventDefault()
          void run(new FormData(e.currentTarget))
        }}
      >
        <fieldset disabled={busy} className="creator-grid">
          <div className="creator-fields space-y-5">
            <h2 ref={review} tabIndex={-1} className="section-title">
              {draft ? "Review launch" : "Token details"}
            </h2>
            <div role="status" className="sr-only">
              {ready &&
                "Ready to launch, estimated cost " +
                  sol(ready.debit) +
                  " SOL" +
                  (draft?.spend
                    ? " and " + tokens(draft.spend, 6) + " " + parent
                    : "")}
            </div>
            {!draft && (
              <>
                <Artwork src={image} onChange={setImage} />
                <label className="block">
                  Trading pair
                  <Choice
                    wide
                    label="Trading pair"
                    value={choice}
                    onChange={choose}
                    options={Object.keys(parentMints).map((name) => ({
                      value: name,
                      label: (symbol || "Token") + " / " + name,
                    }))}
                  />
                </label>
                {options.length > 1 && (
                  <div>
                    <label className="block">
                      Graduates at
                      <Choice
                        wide
                        label="Graduates at"
                        value={cap}
                        onChange={setTarget}
                        options={options.map((c) => ({
                          value: c.target,
                          label: grouped(tokens(c.target, 6)) + " " + parent,
                        }))}
                      />
                    </label>
                    <p className="mt-2 text-sm text-muted-foreground">
                      A higher target takes longer to fill, but leaves more
                      liquidity to trade with afterwards.
                    </p>
                  </div>
                )}
                <div className="grid grid-cols-[minmax(0,2fr)_minmax(0,1fr)] gap-4">
                  <label>
                    Name
                    <input
                      required
                      name="name"
                      value={title}
                      onChange={(e) => setTitle(e.target.value)}
                      maxLength={32}
                      className="field"
                    />
                  </label>
                  <label>
                    Symbol
                    <input
                      required
                      name="symbol"
                      value={symbol}
                      onChange={(e) => setSymbol(e.target.value.toUpperCase())}
                      pattern="[a-zA-Z0-9]{1,10}"
                      maxLength={10}
                      className="field uppercase"
                    />
                  </label>
                </div>
                {taken && (
                  <p role="status" className="text-sm text-destructive">
                    {taken.name} ({taken.symbol}) already uses this{" "}
                    {same(symbol, taken.symbol) ? "symbol" : "name"}. Buyers may
                    confuse the two.{" "}
                    <Link
                      className="underline underline-offset-4"
                      href={"/projects/" + taken.mint}
                      target="_blank"
                    >
                      See that market
                    </Link>
                  </p>
                )}
                <div>
                  <div className="pay-label">
                    <label htmlFor="first-buy">
                      Buy first with {parent}{" "}
                      <span className="text-muted-foreground">(optional)</span>
                    </label>
                    {funds !== undefined && (
                      <span className="text-muted-foreground">
                        Balance {grouped(tokens(funds, 6))} {parent}
                      </span>
                    )}
                  </div>
                  <input
                    id="first-buy"
                    className="field"
                    inputMode="decimal"
                    placeholder="0.00"
                    value={first}
                    maxLength={32}
                    aria-describedby="first-buy-note"
                    onChange={(e) => setFirst(e.target.value)}
                  />
                  <p
                    id="first-buy-note"
                    className={
                      "mt-2 text-sm " +
                      (firstProblem
                        ? "text-destructive"
                        : "text-muted-foreground")
                    }
                  >
                    {firstProblem ||
                      "Your purchase goes through with the launch, before anyone else can trade."}
                  </p>
                </div>
                <label className="block">
                  Description{" "}
                  <span className="text-muted-foreground">(optional)</span>
                  <textarea
                    className="field resize-none"
                    rows={3}
                    name="description"
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    maxLength={600}
                  />
                </label>
                <details>
                  <summary className="cursor-pointer py-2 text-sm">
                    Optional links
                  </summary>
                  {(["website", "twitter", "telegram"] as const).map(
                    (field) => (
                      <label
                        className="mt-3 block text-sm capitalize"
                        key={field}
                      >
                        {field === "twitter" ? "X" : field}
                        <input
                          type="url"
                          placeholder="https://"
                          className="field"
                          value={links[field]}
                          onChange={(e) =>
                            setLinks({ ...links, [field]: e.target.value })
                          }
                        />
                      </label>
                    )
                  )}
                </details>
              </>
            )}
            {draft && (
              <p className="text-sm break-all text-muted-foreground">
                Mint {draft.note.mint}
              </p>
            )}
          </div>
          <aside className="creator-preview">
            <h2 className="section-title">Market preview</h2>
            <div className="preview-line">
              <div className="preview-icon">
                {picture ? (
                  <Image fill unoptimized src={picture} alt="" />
                ) : (
                  (symbol || "?").slice(0, 2)
                )}
              </div>
              <strong>
                {draft?.note.symbol || symbol || "Ticker"} / {parent}
              </strong>
            </div>
            <h3 className="text-lg break-words">
              {draft?.note.title || title || "Token name"}
            </h3>
            <p className="mb-4 line-clamp-3 text-sm break-words text-muted-foreground">
              {draft ? uploaded?.description : description}
            </p>
            <dl className="space-y-3 border-y py-5 text-sm">
              <div className="flex justify-between">
                <dt>Paired with</dt>
                <dd>{parent}</dd>
              </div>
              <div className="flex justify-between">
                <dt>Graduates at</dt>
                <dd>
                  {grouped(tokens(cap, 6))} {parent}
                </dd>
              </div>
              <div className="flex flex-wrap justify-between gap-2">
                <dt>Price at launch</dt>
                <dd>
                  {price(endPrice / 9)} {parent}
                </dd>
              </div>
              <div className="flex flex-wrap justify-between gap-2">
                <dt>Price at graduation</dt>
                <dd>
                  {price(endPrice)} {parent}
                </dd>
              </div>
              <div className="flex flex-wrap justify-between gap-2">
                <dt>After protocol fees</dt>
                <dd className="text-fee">80% creator, 10% burn, 10% Canon</dd>
              </div>
              {(draft ? draft.spend : spend && !firstProblem && spend) && (
                <div className="flex flex-wrap justify-between gap-2">
                  <dt>First buy</dt>
                  <dd>
                    {grouped(tokens((draft ? draft.spend : spend)!, 6))}{" "}
                    {parent}
                  </dd>
                </div>
              )}
              {ready?.receive && (
                <div className="flex flex-wrap justify-between gap-2">
                  <dt>You receive</dt>
                  <dd>
                    {grouped(tokens(ready.receive, 6))} {draft?.note.symbol}
                  </dd>
                </div>
              )}
              {ready && (
                <div className="flex justify-between">
                  <dt>Estimated cost</dt>
                  <dd>{sol(ready.debit)} SOL</dd>
                </div>
              )}
            </dl>
          </aside>
          <div className="creator-submit space-y-3">
            {draft?.signature && (
              <p role="status">{progress || labels.pending}</p>
            )}
            {draft?.signature &&
              !draft.lastValidBlockHeight &&
              progress === labels.legacy && (
                <button
                  type="button"
                  className="min-h-11 underline"
                  onClick={() => {
                    if (clearLegacy())
                      save({
                        ...draft,
                        signature: undefined,
                        receipt: draft.signature,
                        expired: true,
                      })
                  }}
                >
                  Clear pending
                </button>
              )}
            {(draft?.signature || draft?.receipt) && (
              <a
                className="underline"
                target="_blank"
                rel="noreferrer"
                href={receipt(draft.signature || draft.receipt!)}
              >
                View transaction
              </a>
            )}
            {error && (
              <p role="alert" className="text-destructive">
                {error}
              </p>
            )}
            {address ? (
              <Button
                type="submit"
                disabled={!!draft?.signature || busy}
                className="h-12 w-full"
              >
                {busy ? (
                  <Spinner />
                ) : draft?.signature ? (
                  "Awaiting confirmation"
                ) : ready ? (
                  "Launch token"
                ) : draft ? (
                  draft.expired ? (
                    "Review replacement"
                  ) : draft.step === "list" ? (
                    "List token"
                  ) : (
                    "Resume launch"
                  )
                ) : (
                  "Review launch"
                )}
              </Button>
            ) : (
              <div className="wide-wallet">
                <Connect />
              </div>
            )}
            {draft && draft.step !== "list" && !draft.signature && (
              <button
                type="button"
                className="min-h-11 text-sm underline"
                onClick={() => {
                  localStorage.removeItem(key)
                  setDraft(undefined)
                  setReady(undefined)
                  setError("")
                }}
              >
                Start over
              </button>
            )}
          </div>
        </fieldset>
        <div className="mt-5">
          <WalletWait />
        </div>
      </form>
    </section>
  )
}

const price = (n: number) =>
  n.toLocaleString("en-US", { maximumSignificantDigits: 3 })
function launchAccounts(p: Note) {
  return rpc<{ value: unknown[] }>("getMultipleAccounts", [
    [p.config, p.mint],
    {
      commitment: "finalized",
      encoding: "base64",
      dataSlice: { offset: 0, length: 0 },
    },
  ])
}
