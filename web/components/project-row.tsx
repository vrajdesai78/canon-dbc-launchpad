"use client"
import { useState, useTransition } from "react"
import { useRouter } from "next/navigation"
import { Check, Copy, Link2, RefreshCw } from "lucide-react"
import { type Project } from "@/lib/projects"
import { assetPath, useArtwork } from "./artwork"
import { pairArt } from "@/lib/markets"
import { Button } from "./ui/button"

export function Cover({ p }: { p: Project }) {
  // Catalog art ships with the app. Only unknown mints need their metadata.
  const known = pairArt[p.mint]
  const doc = useArtwork(known ? "" : p.uri)
  const image = known || (doc && assetPath(doc.image))
  if (image)
    return (
      <div
        aria-hidden
        className="cover"
        style={{
          backgroundImage: "url(" + image + ")",
          backgroundSize: "cover",
        }}
      />
    )
  return (
    <div aria-hidden className="cover" style={{ backgroundImage: "none" }}>
      {p.symbol.slice(0, 2)}
    </div>
  )
}
export function Retry() {
  const router = useRouter(),
    [pending, start] = useTransition()
  return (
    <Button
      disabled={pending}
      variant="outline"
      className="h-11"
      onClick={() => start(() => router.refresh())}
    >
      <RefreshCw
        className={pending ? "animate-spin motion-reduce:animate-none" : ""}
      />
      Refresh
    </Button>
  )
}
// Opens the phone's share sheet where there is one, otherwise copies the link.
export function ShareMarket({ p }: { p: Project }) {
  const [state, set] = useState("")
  return (
    <button
      type="button"
      className="copy"
      title="Share market"
      aria-label={"Share " + p.symbol}
      onClick={async () => {
        const url = location.origin + "/projects/" + p.mint
        try {
          if (matchMedia("(pointer: coarse)").matches && navigator.share)
            return await navigator.share({
              title: p.symbol + " / " + (p.quoteSymbol ?? "SOL"),
              url,
            })
          await navigator.clipboard.writeText(url)
          set("Link copied")
        } catch (e) {
          if (e instanceof Error && e.name === "AbortError") return
          set("Copy the address bar link")
        }
        setTimeout(() => set(""), 1800)
      }}
    >
      {state === "Link copied" ? <Check size={14} /> : <Link2 size={14} />}
      {state && <span role="status">{state}</span>}
    </button>
  )
}
export function CopyAddress({ address }: { address: string }) {
  const [state, set] = useState("")
  return (
    <button
      className="copy"
      title={address}
      aria-label={"Copy " + address}
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(address)
          set("Copied")
        } catch {
          set("Select address to copy")
        }
        setTimeout(() => set(""), 1800)
      }}
    >
      {state === "Copied" ? <Check size={14} /> : <Copy size={14} />}
      {state && <span role="status">{state}</span>}
    </button>
  )
}
