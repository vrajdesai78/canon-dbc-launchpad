"use client"
import { useEffect, useState } from "react"
import { ImagePlus } from "lucide-react"
import Image from "next/image"

export function assetPath(uri: string) {
  const id =
    /^(?:ipfs:\/\/|https:\/\/[^?#]+\/api\/assets\/)(bafkrei[a-z2-7]{52})$/.exec(
      uri
    )?.[1]
  if (id) return "/api/assets/" + id
  // Permanent catalog metadata stays on this origin, including local previews.
  const hosted =
    /^(?:https:\/\/canon\.vrajdesai\.dev)?(\/ecosystems\/[A-Z0-9]{1,10}\.(?:json|png|jpg|svg))$/.exec(
      uri
    )?.[1]
  return hosted ?? ""
}
type Document = {
  name: string
  symbol: string
  description: string
  image: string
  extensions?: Record<string, string>
}
// Previously signed external metadata is reviewed at its original link.
export async function checkArtwork(uri: string, name: string, symbol: string) {
  const path = assetPath(uri)
  if (!path) return
  const message = "Couldn’t verify this token’s artwork. Refresh and try again."
  const res = await fetch(path, { cache: "no-store" })
  if (
    !res.ok ||
    !res.headers.get("content-type")?.startsWith("application/json")
  )
    throw Error(message)
  const doc: Document = await res.json()
  if (doc.name !== name || doc.symbol !== symbol || !assetPath(doc.image))
    throw Error(message)
  const image = await fetch(assetPath(doc.image), { cache: "no-store" })
  if (!image.ok || image.headers.get("content-type") !== "image/jpeg")
    throw Error(message)
}
export function useArtwork(uri: string) {
  const path = assetPath(uri)
  const [result, set] = useState<{ path: string; doc: Document }>()
  useEffect(() => {
    if (!path) return
    const c = new AbortController()
    fetch(path, { signal: c.signal })
      .then(async (r) => {
        if (!r.ok) return
        const doc: Document = await r.json()
        if (assetPath(doc.image) && !c.signal.aborted) set({ path, doc })
      })
      .catch(() => {})
    return () => c.abort()
  }, [path])
  return result?.path === path ? result.doc : null
}
export function TokenInfo({
  uri,
  showArt = false,
}: {
  uri: string
  showArt?: boolean
}) {
  const doc = useArtwork(uri)
  if (!doc) return null
  return (
    <div className="space-y-3 break-words">
      {showArt && (
        <Image
          unoptimized
          src={assetPath(doc.image)}
          alt={doc.name + " artwork"}
          width={112}
          height={112}
          className="rounded-lg"
        />
      )}
      {doc.description && (
        <p className="whitespace-pre-wrap">{doc.description}</p>
      )}
      {doc.extensions && (
        <div className="flex flex-wrap gap-4 text-sm">
          {Object.entries(doc.extensions).map(
            ([k, v]) =>
              /^https:\/\//.test(v) && (
                <a
                  key={k}
                  className="underline underline-offset-4"
                  href={v}
                  rel="noreferrer"
                  target="_blank"
                >
                  {k === "twitter"
                    ? "X"
                    : k === "telegram"
                      ? "Telegram"
                      : "Website"}
                </a>
              )
          )}
        </div>
      )}
    </div>
  )
}
export function Artwork({
  src,
  onChange,
}: {
  src: string
  onChange: (data: string) => void
}) {
  const [message, set] = useState("")
  const [working, work] = useState(false)
  async function choose(file?: File) {
    if (!file || working) return
    if (
      !["image/jpeg", "image/png", "image/webp"].includes(file.type) ||
      file.size > 5 * 1024 * 1024
    ) {
      set("Choose a PNG, JPG or WebP up to 5 MB.")
      return
    }
    work(true)
    try {
      const bitmap = await createImageBitmap(file)
      try {
        const size = Math.min(bitmap.width, bitmap.height)
        const canvas = document.createElement("canvas")
        canvas.width = canvas.height = Math.min(size, 768)
        const ctx = canvas.getContext("2d")!
        ctx.fillStyle = "#181a1c"
        ctx.fillRect(0, 0, canvas.width, canvas.height)
        ctx.drawImage(
          bitmap,
          (bitmap.width - size) / 2,
          (bitmap.height - size) / 2,
          size,
          size,
          0,
          0,
          canvas.width,
          canvas.height
        )
        onChange(canvas.toDataURL("image/jpeg", 0.94))
        set("")
      } finally {
        bitmap.close()
      }
    } catch {
      set("This image couldn’t be opened. Try another file.")
    } finally {
      work(false)
    }
  }
  return (
    <div>
      <label
        className="flex cursor-pointer items-center gap-5 rounded-lg border border-dashed border-[var(--control)] p-4 focus-within:outline-2 hover:border-foreground"
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault()
          void choose(e.dataTransfer.files[0])
        }}
      >
        <input
          aria-label="Token image"
          type="file"
          accept="image/jpeg,image/png,image/webp"
          className="sr-only"
          disabled={working}
          onChange={(e) => {
            void choose(e.target.files?.[0])
            e.target.value = ""
          }}
        />
        {src ? (
          <Image
            unoptimized
            src={src}
            alt="Cropped token"
            width={80}
            height={80}
            className="rounded-md"
          />
        ) : (
          <span className="grid size-16 shrink-0 place-items-center rounded-md bg-card">
            <ImagePlus size={26} />
          </span>
        )}
        <span>
          <strong className="block">
            {working
              ? "Preparing image…"
              : src
                ? "Change image"
                : "Upload token image"}
          </strong>
          <span className="text-sm text-muted-foreground">
            {src
              ? "Square preview"
              : "PNG, JPG or WebP, 5 MB max"}
          </span>
        </span>
      </label>
      {message && (
        <p role="alert" className="mt-2 text-sm text-destructive">
          {message}
        </p>
      )}
    </div>
  )
}
