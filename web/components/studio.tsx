"use client"
import { Spinner } from "./progress"
import { useEffect, useState, type FormEvent } from "react"
import Link from "next/link"
import { RefreshCw } from "lucide-react"
import { Button } from "./ui/button"
import { Connect, useWallet } from "./wallet"
import { api, short } from "@/lib/chain"
import {
  empty,
  type Entry,
  type RecordNote,
  type Note,
  newAccount,
  records,
  serialize,
} from "@/lib/studio"
import Image from "next/image"
import { Artwork, TokenInfo, assetPath, checkArtwork } from "./artwork"
import { Launch } from "./launch"
function deadline() {
  return new Date(Date.now() + 7 * 86400000).toISOString()
}
const tabs = ["New project", "My activity", "Publish original"]
export function Studio() {
  const { address } = useWallet()
  return <Workspace address={address} />
}
const blankDraft = {
  title: "",
  symbol: "",
  details: "",
  image: "",
  description: "",
  website: "",
  twitter: "",
  telegram: "",
}
function Workspace({ address }: { address: string }) {
  const [tab, setTab] = useState(1),
    [items, setItems] = useState<RecordNote[]>([]),
    [selected, select] = useState(""),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false),
    [loading, setLoading] = useState(true)
  const wallet = useWallet()
  const building = tab === 1
  const [draft, setDraft] = useState(blankDraft)
  const [review, setReview] = useState<Note>()
  const [uploading, upload] = useState(false)
  const [notice, notify] = useState("")
  const [owner, setOwner] = useState("")
  const draftKey = "canon.draft." + address
  if (owner !== address) {
    if (owner) {
      setTab(1)
      setError("")
      setDraft(blankDraft)
      setReview(undefined)
      select("")
      notify("")
    }
    setOwner(address)
  }
  function field(name: keyof typeof blankDraft) {
    if (!building) return {}
    return {
      value: draft[name],
      onChange: (
        event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
      ) => {
        setDraft({ ...draft, [name]: event.target.value })
        notify("")
      },
    }
  }
  function saveDraft() {
    try {
      localStorage.setItem(draftKey, JSON.stringify({ ...draft, selected }))
      notify("Draft saved in this browser.")
    } catch {
      setError("Enable site storage to save a draft.")
    }
  }
  function restore() {
    const data = localStorage.getItem(draftKey)
    if (!data) {
      notify("No saved draft for this wallet.")
      return
    }
    const restored = JSON.parse(data)
    select(restored.selected)
    setDraft({ ...blankDraft, ...restored })
    notify("Draft restored.")
  }

  const [now, setNow] = useState(0)
  function refresh() {
    setNow(Date.now())
    setError("")
    setLoading(true)
    api<Entry[]>("studio")
      .then((data) => setItems(records(data)))
      .catch(() => setError("Couldn’t load public records. Retry in a moment."))
      .finally(() => setLoading(false))
  }
  useEffect(() => {
    const t = setTimeout(() => {
      refresh()
      if (location.hash === "#artist") setTab(0)
      const id = new URLSearchParams(location.search).get("original")
      if (id) select(id)
    }, 0)
    return () => clearTimeout(t)
  }, [])
  const originals = items.filter((n) => n.action === "original")
  const original = building
    ? originals.find((n) => n.id === selected && n.wallet !== address)
    : undefined
  const proposals = items.filter(
    (n) =>
      n.action === "proposal" &&
      (n.wallet === address ||
        originals.some((o) => o.id === n.parent && o.wallet === address))
  )
  function change(i: number) {
    setReview(undefined)
    setTab(i)
    notify("")
    setError("")
  }
  async function save(n: Note) {
    setBusy(true)
    setError("")
    try {
      if (n.action === "proposal") {
        upload(true)
        const token = await api<{ uri: string }>("metadata", {
          name: n.title,
          symbol: n.symbol,
          description: draft.description.trim(),
          website: draft.website.trim(),
          twitter: draft.twitter.trim(),
          telegram: draft.telegram.trim(),
          image: draft.image.split(",")[1],
        })
        if (!assetPath(token.uri))
          throw Error("Artwork could not be saved. Try again.")
        n = { ...n, url: token.uri }
        upload(false)
        n.config = await newAccount()
        n.mint = await newAccount()
        n.deadline = deadline()
      }
      if (
        n.action === "approve" ||
        n.action === "bind" ||
        n.action === "proposal"
      )
        await checkArtwork(n.url, n.title, n.symbol)
      const message = serialize(n),
        signature = await wallet.sign(message)
      const data = await api<Entry[]>("studio", { message, signature })
      setItems(records(data))
      if (n.action === "proposal") {
        select("")
        localStorage.removeItem(draftKey)
        setDraft(blankDraft)
        setReview(undefined)
      }
      change(2)
      notify(
        (
          {
            proposal: "Proposal sent. The artist can review it in My activity.",
            original:
              "Original published. Builders can now choose it in New project.",
            approve: "Approved. The builder can launch now.",
            decline: "Proposal declined.",
            bind: "Listing approved.",
          } as Record<string, string>
        )[n.action]
      )
    } catch (e) {
      setError(
        e instanceof Error
          ? e.message
          : "Signing cancelled. Your form is still here."
      )
    } finally {
      upload(false)
      setBusy(false)
    }
  }
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (building && (!original || original.wallet === address)) {
      setError(
        "Choose an original published by a different artist before requesting approval."
      )
      return
    }
    const f = new FormData(e.currentTarget),
      field = (k: string) => String(f.get(k) || "").trim()
    const title = field("title"),
      details = field("details"),
      url = field("url"),
      symbol = field("symbol").toUpperCase()
    if (
      !title ||
      !details ||
      (!building && !url.startsWith("https://")) ||
      new TextEncoder().encode(title).length > (original ? 32 : 120) ||
      new TextEncoder().encode(url).length > 200
    ) {
      setError(
        building
          ? "Enter a name up to 32 UTF-8 bytes and your proposal."
          : "Use a shorter title and an HTTPS source link of up to 200 bytes."
      )
      return
    }
    setError("")
    const note = {
      ...empty,
      action: original ? "proposal" : "original",
      wallet: address,
      parent: original?.id || "",
      title,
      details,
      url,
      symbol,
    }
    if (building) {
      setReview(note)
      window.scrollTo({ top: 0 })
    } else void save(note)
  }
  return (
    <section>
      <h1 className="display-title">Creator studio</h1>
      <div className="studio-tabs">
        {tabs.map((t, index) => {
          const i = [1, 2, 0][index]
          return (
            <Button
              key={i}
              disabled={busy}
              variant={tab === i ? "default" : "outline"}
              className="h-11"
              aria-pressed={tab === i}
              onClick={() => change(i)}
            >
              {t}
            </Button>
          )
        })}
        <Button
          className="ml-auto px-2"
          aria-label="Refresh studio"
          title="Refresh studio"
          variant="ghost"
          disabled={loading || busy}
          onClick={refresh}
        >
          <RefreshCw
            className={loading ? "animate-spin motion-reduce:animate-none" : ""}
          />
          <span className="hidden sm:inline">
            {loading ? <Spinner /> : "Refresh"}
          </span>
        </Button>
      </div>
      {notice && (
        <p role="status" className="mb-4">
          {notice}
        </p>
      )}
      {error && (
        <p role="alert" className="mb-5 break-words text-destructive">
          {error}
        </p>
      )}
      <div className="grid items-start gap-10 lg:grid-cols-[minmax(0,1fr)_21rem]">
        <div className="min-w-0">
          {tab === 2 ? (
            <div className="space-y-6">
              <h2 className="text-xl font-semibold">Requests and launches</h2>
              {!address ? (
                <Connect />
              ) : (
                <>
                  {!proposals.length && (
                    <p className="text-muted-foreground">
                      No remix requests yet. New proposals will appear here.
                    </p>
                  )}
                  {proposals
                    .slice()
                    .reverse()
                    .map((p) => {
                      const o = originals.find((o) => o.id === p.parent)!
                      const decision = items.find((d) => d.parent === p.id)
                      const bound =
                        decision && items.find((b) => b.parent === decision.id)
                      const expired = Date.parse(p.deadline) < now
                      const review = (action: string) =>
                        save({
                          ...p,
                          action,
                          wallet: address,
                          parent: action === "bind" ? decision!.id : p.id,
                        })
                      return (
                        <section
                          className="space-y-4 rounded-xl border p-5 break-words"
                          key={p.id}
                        >
                          <h3 className="font-serif text-3xl">
                            {p.title} · {p.symbol}
                          </h3>
                          <p>
                            Based on {o.title} ·{" "}
                            {bound
                              ? "Artist approved"
                              : expired
                                ? "Approval window closed"
                                : decision?.action === "decline"
                                  ? "Declined"
                                  : decision
                                    ? "Launch authorized"
                                    : "Awaiting artist review"}
                          </p>
                          <p className="whitespace-pre-line">{p.details}</p>
                          <details>
                            <summary>Original terms and addresses</summary>
                            <p className="my-3">{o.details}</p>
                            <p className="break-all">
                              Artist {o.wallet}
                              <br />
                              Builder {p.wallet}
                              <br />
                              Config {p.config}
                              <br />
                              Mint {p.mint}
                            </p>
                          </details>
                          {assetPath(p.url) ? (
                            <>
                              <TokenInfo uri={p.url} showArt />
                              {p.url.startsWith("ipfs://") && (
                                <p className="text-sm text-muted-foreground">
                                  Canon stores this artwork locally. Other
                                  wallets won’t see it until the files are
                                  published to IPFS.
                                </p>
                              )}
                            </>
                          ) : (
                            <a
                              href={p.url}
                              rel="noreferrer"
                              target="_blank"
                              className="block underline"
                            >
                              View token details
                            </a>
                          )}
                          {bound ? (
                            <Link
                              href={"/projects/" + p.mint}
                              className="underline"
                            >
                              View project
                            </Link>
                          ) : (
                            !expired && (
                              <>
                                <p className="text-sm text-muted-foreground">
                                  Approval deadline{" "}
                                  {new Date(p.deadline).toLocaleString()}
                                </p>
                                {!decision && o.wallet === address && (
                                  <div className="flex flex-wrap gap-3">
                                    <Button
                                      disabled={busy}
                                      onClick={() => review("approve")}
                                    >
                                      Approve proposal
                                    </Button>
                                    <Button
                                      variant="outline"
                                      disabled={busy}
                                      onClick={() => review("decline")}
                                    >
                                      Decline
                                    </Button>
                                  </div>
                                )}
                                {decision?.action === "approve" && (
                                  <Launch
                                    key={address}
                                    p={p}
                                    artist={o.wallet}
                                    bind={() => review("bind")}
                                    busy={busy}
                                  />
                                )}
                              </>
                            )
                          )}
                        </section>
                      )
                    })}
                  <h2 className="text-xl font-semibold">Your originals</h2>
                  {!originals.some((o) => o.wallet === address) && (
                    <Button onClick={() => change(0)}>
                      Publish an original
                    </Button>
                  )}
                  {originals
                    .filter((o) => o.wallet === address)
                    .map((o) => (
                      <Original key={o.id} o={o} />
                    ))}
                </>
              )}
            </div>
          ) : review ? (
            <section className="space-y-5">
              <h2 className="text-xl font-semibold">Review project</h2>
              <div className="flex items-center gap-4">
                <Image
                  unoptimized
                  src={draft.image}
                  alt="Token artwork"
                  className="rounded-lg"
                  width={96}
                  height={96}
                />
                <div className="min-w-0 break-words">
                  <h3 className="text-2xl font-bold">{review.title}</h3>
                  <p>{review.symbol}</p>
                </div>
              </div>
              {draft.description && (
                <p className="break-words">{draft.description}</p>
              )}
              {[draft.website, draft.twitter, draft.telegram]
                .filter(Boolean)
                .map((url, i) => (
                  <p
                    key={i}
                    className="text-sm break-all text-muted-foreground"
                  >
                    {url}
                  </p>
                ))}
              <div className="space-y-2 border-y py-4">
                <h3 className="font-semibold">
                  Proposal for {original?.title}
                </h3>
                <p className="break-words whitespace-pre-wrap">
                  {review.details}
                </p>
              </div>
              <p className="text-sm text-muted-foreground">
                Canon saves your artwork before you sign. The artist reviews
                this version. The token image and details are fixed at launch.
              </p>
              <div className="flex gap-3">
                <Button
                  disabled={busy}
                  variant="outline"
                  onClick={() => {
                    setReview(undefined)
                    setError("")
                  }}
                >
                  Edit
                </Button>
                <Button
                  disabled={busy || !original}
                  onClick={() => void save(review)}
                >
                  {uploading
                    ? "Saving artwork…"
                    : busy
                      ? "Awaiting signature…"
                      : "Sign and request approval"}
                </Button>
              </div>
            </section>
          ) : (
            <form key={tab} className="launch-form space-y-5" onSubmit={submit}>
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 className="text-xl font-semibold">
                  {building ? "Token details" : "Share your original"}
                </h2>
                {building && address && (
                  <div className="flex gap-2">
                    <Button type="button" variant="ghost" onClick={restore}>
                      Restore draft
                    </Button>
                    <Button type="button" variant="outline" onClick={saveDraft}>
                      Save draft
                    </Button>
                  </div>
                )}
              </div>
              {building && (
                <Artwork
                  src={draft.image}
                  onChange={(image) => setDraft((d) => ({ ...d, image }))}
                />
              )}
              <div
                className={
                  building ? "grid gap-4 sm:grid-cols-[1fr_11rem]" : ""
                }
              >
                <label className="block">
                  {building ? "Token name" : "Work title"}
                  <input
                    className="field"
                    name="title"
                    {...field("title")}
                    required
                    maxLength={building ? 32 : 120}
                    placeholder={
                      building ? "Name your project" : "Give your work a name"
                    }
                  />
                </label>
                {building && (
                  <label className="block">
                    Ticker
                    <input
                      className="field uppercase placeholder:normal-case"
                      required
                      name="symbol"
                      {...field("symbol")}
                      pattern="[A-Za-z0-9]{1,10}"
                      maxLength={10}
                      placeholder="e.g. INK"
                    />
                  </label>
                )}
              </div>
              {building ? (
                <>
                  <label className="block">
                    Description{" "}
                    <span className="text-sm text-muted-foreground">
                      (optional)
                    </span>
                    <textarea
                      className="field"
                      rows={3}
                      maxLength={600}
                      {...field("description")}
                      placeholder="What is your token for?"
                    />
                  </label>
                  <details>
                    <summary>
                      Add social links{" "}
                      <span className="text-sm text-muted-foreground">
                        (optional)
                      </span>
                    </summary>
                    {(["website", "twitter", "telegram"] as const).map((k) => (
                      <label className="mt-3 block" key={k}>
                        {k === "twitter"
                          ? "X"
                          : k === "website"
                            ? "Website"
                            : "Telegram"}
                        <input
                          type="url"
                          className="field"
                          pattern="https://.+"
                          maxLength={300}
                          placeholder="https://"
                          {...field(k)}
                        />
                      </label>
                    ))}
                  </details>
                </>
              ) : (
                <label className="block">
                  Public link to the original
                  <input
                    className="field"
                    type="url"
                    required
                    name="url"
                    maxLength={200}
                    placeholder="https://"
                    pattern="https://.+"
                  />
                </label>
              )}
              <label className="block">
                {building ? "Remix proposal" : "Description and permissions"}
                <textarea
                  className="field"
                  required
                  rows={4}
                  name="details"
                  {...field("details")}
                  maxLength={600}
                  placeholder={
                    building
                      ? "What will you build? Include attribution, scope and duration."
                      : "Describe the work, allowed uses, limits, required credit and duration."
                  }
                />
              </label>
              {building && (
                <>
                  <label className="block">
                    Original work
                    <select
                      className="field"
                      value={selected}
                      onChange={(e) => select(e.target.value)}
                      required
                    >
                      <option value="">Choose a work by another artist</option>
                      {originals
                        .filter((o) => o.wallet !== address)
                        .map((o) => (
                          <option key={o.id} value={o.id}>
                            {o.title} · {short(o.wallet)}
                          </option>
                        ))}
                    </select>
                  </label>
                  {original && <Original o={original} />}
                  {!loading && !originals.some((o) => o.wallet !== address) && (
                    <p className="text-sm text-muted-foreground">
                      No originals available yet. Ask your artist to use{" "}
                      <button
                        type="button"
                        className="underline"
                        onClick={() => change(0)}
                      >
                        Publish original
                      </button>{" "}
                      on this Canon instance. Then refresh this list.
                    </p>
                  )}
                </>
              )}
              <label className="flex items-start gap-3 text-sm">
                <input
                  key={selected + address}
                  className="mt-1 size-4 shrink-0"
                  type="checkbox"
                  required
                />
                {building
                  ? "I accept the original terms and the 80/20 fee split."
                  : "I have permission to offer this work for remixing."}
              </label>
              <p className="text-sm text-muted-foreground">
                {building &&
                  "You have seven days to complete the launch and final artist review. "}
                Your signed message and wallet address will be public. No SOL is
                spent.
              </p>
              {address ? (
                <Button
                  className="h-12 w-full"
                  disabled={busy || (building && (!original || !draft.image))}
                >
                  {busy
                    ? "Awaiting signature…"
                    : building
                      ? "Review project"
                      : "Sign and publish original"}
                </Button>
              ) : (
                <Connect />
              )}
            </form>
          )}
        </div>
        <aside className="space-y-5 border-t pt-5 text-sm leading-relaxed text-muted-foreground lg:sticky lg:top-5">
          {building && !review && (
            <div className="border-b pb-5">
              <div className="flex items-center gap-4">
                {draft.image ? (
                  <Image
                    unoptimized
                    alt="Token preview"
                    src={draft.image}
                    width={72}
                    height={72}
                    className="rounded-lg"
                  />
                ) : (
                  <span className="grid size-14 shrink-0 place-items-center rounded-md bg-[#c9c8a8] font-serif text-4xl text-[#333d27] italic">
                    {draft.title.trim().slice(0, 1) || "C"}
                  </span>
                )}
                <div className="min-w-0">
                  <h2 className="font-serif text-2xl break-words text-foreground">
                    {draft.title || "Project preview"}
                  </h2>
                  <p>{draft.symbol.toUpperCase() || "Token symbol"}</p>
                </div>
              </div>
              {original && (
                <p className="mt-3 break-words">
                  Based on {original.title} by {short(original.wallet)}
                </p>
              )}
            </div>
          )}
          <div className="space-y-2">
            <h2 className="text-lg font-semibold text-foreground">
              Trading fees
            </h2>
            <p className="text-fee">Builder 80% · Artist 20%</p>
            <p>
              After protocol fees. The artist also receives any leftover tokens.
            </p>
          </div>
          <dl className="space-y-2 border-y py-4">
            {[
              ["Supply", "100,000 tokens"],
              ["Curve fee", "1%"],
              ["Graduation", "0.1 SOL"],
              ["Lock preset", "Permanent 80/20"],
            ].map(([label, value]) => (
              <div className="flex justify-between gap-2" key={label}>
                <dt>{label}</dt>
                <dd className="text-foreground">{value}</dd>
              </div>
            ))}
          </dl>
          <div className="space-y-3">
            <h2 className="font-semibold text-foreground">Before you launch</h2>
            <p>
              Artists review proposals in My activity. Once approved, the
              builder signs two Devnet transactions to create the configuration
              and pool. Keep this browser’s site data until launch.
            </p>
            <p>
              The artist must sign the mint before it appears in Explore. If
              they decline or the request expires, the pool stays on-chain and
              launch costs are final.
            </p>
          </div>
        </aside>
      </div>
    </section>
  )
}
function Original({ o }: { o: RecordNote }) {
  return (
    <div className="space-y-2 border-b pb-4 break-words">
      <h3 className="font-serif text-2xl">{o.title}</h3>
      <p className="whitespace-pre-line">{o.details}</p>
      <p className="text-sm text-muted-foreground">
        {short(o.wallet)} ·{" "}
        <a className="underline" target="_blank" rel="noreferrer" href={o.url}>
          View original
        </a>
      </p>
    </div>
  )
}
