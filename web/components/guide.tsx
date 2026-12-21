"use client"

import { useState } from "react"
import Link from "next/link"
import { ArrowLeft, ArrowRight } from "lucide-react"
import { silverKey, tide } from "@/lib/markets"

const steps = [
  [
    "What’s Canon?",
    "Artists publish work here. Builders can turn it into a token with the artist’s permission. Both earn a share of trading fees.",
    "Publish a work",
    "/studio#artist",
  ],
  [
    "Propose a remix",
    "Take Silver Key, a poem. A builder chose it for Silver Tide and asked the artist to approve the project before creating the token.",
    "Remix Silver Key",
    "/studio?original=" + silverKey,
  ],
  [
    "Check the listing",
    "The builder creates the pool. The artist signs off on the exact token mint before it appears here. Buying a token doesn’t transfer copyright.",
    "View Silver Tide",
    "/projects/" + tide,
  ],
  [
    "After graduation",
    "At 0.1 SOL, the curve is ready to migrate. TIDE’s two liquidity positions are permanently locked. You can inspect both on Devnet.",
    "Verify TIDE",
    "/verify?q=" + tide,
  ],
  [
    "Who gets paid?",
    "After protocol fees, the builder earns 80% and the artist earns 20%. TIDE’s first four claims paid 687,728 and 171,932 lamports respectively.",
    "See the receipts",
    "/fees",
  ],
] as const

export function Guide({
  hasTide,
  hasOriginal,
}: {
  hasTide: boolean
  hasOriginal: boolean
}) {
  const [i, set] = useState(0)
  const [title, body, label, path] = steps[i]
  const available = i === 0 || i === 4 || (i === 1 ? hasOriginal : hasTide)
  const move = (dir: number) =>
    set((n) => (n + dir + steps.length) % steps.length)
  return (
    <section
      className="guide"
      aria-label="How Canon works"
      aria-roledescription="carousel"
      onKeyDown={(e) => {
        if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
          e.preventDefault()
          move(e.key === "ArrowRight" ? 1 : -1)
        }
      }}
    >
      <h2>{title}</h2>
      <p aria-live="polite" aria-atomic="true">
        <span className="sr-only">{title} </span>
        {body}{" "}
        <Link href={available ? path : "/studio"}>
          {available ? label : "Open studio"}
        </Link>
      </p>
      <div>
        <button aria-label="Previous step" onClick={() => move(-1)}>
          <ArrowLeft size={17} />
        </button>
        <span>
          {i + 1} / {steps.length}
        </span>
        <button aria-label="Next step" onClick={() => move(1)}>
          <ArrowRight size={17} />
        </button>
      </div>
    </section>
  )
}
