"use client"
import { Spinner } from "./progress"
import { useState, useEffect, useRef } from "react"
import { useRouter } from "next/navigation"
import Image from "next/image"
import { Connect, useWallet } from "./wallet"
import { Artwork, checkArtwork, useArtwork, assetPath } from "./artwork"
import { Button } from "./ui/button"
import {
  newAccount,
  empty,
  market,
  prepareLaunch,
  type Note,
} from "@/lib/studio"
import { api, rpc, receipt } from "@/lib/chain"
import { parentMints, treasury } from "@/lib/markets"

type Draft = {
  parent?: string
  note: Note
  signature?: string
  step: "config" | "pool" | "list"
}
export function ParentLaunch() {
  const { address } = useWallet()
  const [choice, choose] = useState("TIDE")
  const [image, setImage] = useState(""),
    [title, setTitle] = useState(""),
    [symbol, setSymbol] = useState(""),
    [description, setDescription] = useState("")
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
  const parent = draft ? (draft.parent ?? "TIDE") : choice
  const quoteMint = parentMints[parent]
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
  async function run(form: FormData) {
    setBusy(true)
    setError("")
    try {
      if (!quoteMint) throw Error("Select a market.")
      let d = draft
      if (!d) {
        if (!image) throw Error("Choose an image first.")
        const name = String(form.get("name")).trim(),
          symbol = String(form.get("symbol")).toUpperCase().trim()
        const { uri } = await api<{ uri: string }>("metadata", {
          name,
          symbol,
          description: form.get("description"),
          ...links,
          image: image.split(",")[1],
        })
        await checkArtwork(uri, name, symbol)
        d = {
          step: "config",
          parent,
          note: {
            ...empty,
            title: name,
            symbol,
            wallet: address,
            url: uri,
            config: await newAccount(),
            mint: await newAccount(),
          },
        }
        save(d)
      }
      const p = d.note
      if (address !== p.wallet) throw Error("Reconnect the creator wallet.")
      if (ready && !d.signature && d.step !== "list") {
        if (
          BigInt(
            await rpc<number>("getBlockHeight", [{ commitment: "confirmed" }])
          ) >= BigInt(ready.height)
        )
          throw Error("Quote expired. Review again.")
        const signature = await wallet.send(ready.raw, ready.signer)
        d = { ...d, signature }
        save(d)
      }
      if (d.signature) {
        for (let i = 0; i < 15; i++) {
          const state = await rpc<{
            value: ({ err: unknown; confirmationStatus: string } | null)[]
          }>("getSignatureStatuses", [
            [d.signature],
            { searchTransactionHistory: true },
          ])
          const status = state.value[0]
          if (status?.err) {
            save({ ...d, signature: undefined })
            throw Error("Transaction failed. Review again.")
          }
          if (
            status &&
            ["confirmed", "finalized"].includes(status.confirmationStatus)
          )
            break
          if (i === 14)
            throw Error("Confirmation pending. Check again shortly.")
          await new Promise((resolve) => setTimeout(resolve, 1200))
        }
        d = { note: p, parent, step: d.step === "config" ? "pool" : "list" }
        save(d)
      }
      const accounts = await rpc<{ value: unknown[] }>("getMultipleAccounts", [
        [p.config, p.mint],
        {
          commitment: "confirmed",
          encoding: "base64",
          dataSlice: { offset: 0, length: 0 },
        },
      ])
      if (accounts.value[1]) {
        const body = { ...market(p, treasury), quoteMint }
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
        await api("launch/list", body)
        localStorage.removeItem(key)
        router.push("/projects/" + p.mint)
        router.refresh()
        return
      }
      if (d.step === "list" || (!accounts.value[0] && d.step === "pool"))
        throw Error("Waiting for confirmation. Check again.")
      const step = accounts.value[0] ? "pool" : "config"
      save({ note: p, parent, step })
      setReady(await prepareLaunch(p, treasury, step, quoteMint))
    } catch (e) {
      setReady(undefined)
      setError(e instanceof Error ? e.message : "Check your wallet and retry.")
    } finally {
      setBusy(false)
    }
  }
  return (
    <section className="creator">
      <h1 className="mb-7">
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
            <h2 ref={review} tabIndex={-1}>
              {draft ? "Review launch" : "Token details"}
            </h2>
            <div role="status" className="sr-only">
              {ready &&
                (draft?.step === "config"
                  ? "Step one, configuration"
                  : "Step two, launch") +
                  ", estimated cost " +
                  ready.debit +
                  " lamports"}
            </div>
            {!draft && (
              <>
                <Artwork src={image} onChange={setImage} />
                <label className="block">
                  Trading pair
                  <select
                    className="field"
                    value={choice}
                    onChange={(e) => choose(e.target.value)}
                  >
                    {Object.keys(parentMints).map((name) => (
                      <option key={name} value={name}>
                        {symbol || "Token"} / {name}
                      </option>
                    ))}
                  </select>
                </label>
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
                Mint · {draft.note.mint}
              </p>
            )}
          </div>
          <aside className="creator-preview">
            <h2>Market preview</h2>
            <div className="preview-picture">
              {picture ? (
                <Image
                  fill
                  unoptimized
                  src={picture}
                  alt=""
                  className="object-cover"
                />
              ) : (
                <span className="text-muted-foreground">
                  {(symbol || "").slice(0, 4)}
                </span>
              )}
            </div>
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
                <dt>Graduation</dt>
                <dd>1,000 {parent}</dd>
              </div>
              <div className="flex flex-wrap justify-between gap-2">
                <dt>After protocol fees</dt>
                <dd className="text-fee">80% creator · 10% burn · 10% Canon</dd>
              </div>
              {ready && (
                <div className="flex justify-between">
                  <dt>Estimated cost</dt>
                  <dd>{ready.debit} lamports</dd>
                </div>
              )}
            </dl>
          </aside>
          <div className="creator-submit space-y-3">
            {draft?.signature && (
              <a
                className="underline"
                target="_blank"
                rel="noreferrer"
                href={receipt(draft.signature)}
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
              <Button type="submit" className="h-12 w-full">
                {busy ? (
                  <Spinner />
                ) : draft?.signature ? (
                  "Check transaction"
                ) : ready ? (
                  draft?.step === "config" ? (
                    "1 of 2 · Create configuration"
                  ) : (
                    "2 of 2 · Launch token"
                  )
                ) : draft ? (
                  "Resume launch"
                ) : (
                  "Review launch"
                )}
              </Button>
            ) : (
              <div className="wide-wallet">
                <Connect />
              </div>
            )}
            {draft?.step === "config" && !draft.signature && (
              <button
                type="button"
                className="text-sm underline"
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
      </form>
    </section>
  )
}
