import { cache } from "react"
export type Project = {
  stats?: {
    price: string
    estimatedMarketCap: string
    fdv: string
    supply: string
    estimatedFloat: string
    baseReserve: string
    quoteReserve: string
    liquidity: string
    pool: string
    slot: string
  }
  quoteMint: string
  quoteSymbol?: string
  quoteDecimals?: number
  // False for markets opened by link that the site does not list.
  listed?: boolean
  // Finalized treasury claims that burned quote tokens, read from the chain.
  burns?: {
    signature: string
    source: string
    claimedUnits: string
    burnedUnits: string
    slot: string
    at: number
  }[]
  builderUnclaimedUnits?: string
  artistUnclaimedUnits?: string
  quoteReserveUnits?: string
  thresholdUnits?: string
  network: string
  preset: string
  pool: string
  mint: string
  config: string
  builder: string
  artist: string
  leftoverReceiver: string
  name: string
  symbol: string
  uri: string
  mintAccountsSlot: string
  // The slot the pool was created in. Older API responses leave it out.
  launchSlot?: string
  supplyBaseUnits: string
  decimals: number
  quoteReserveLamports: string
  thresholdLamports: string
  builderTradingSharePercent: number
  artistTradingSharePercent: number
  builderLockedPercentConfigured: number
  artistLockedPercentConfigured: number
  builderUnclaimedLamports: string
  artistUnclaimedLamports: string
  protocolUnclaimedLamports: string
  lifetimeDistributableLamports: string
  status: string
  approval: string
  positionLocks: string
}

export type Catalog = {
  staleAt?: number
  network: string
  projects: Project[]
  unread: { mint: string; error: string }[]
}

export function statusLabel(status: string) {
  if (status === "graduated") return "Graduated"
  if (status === "awaiting-migration") return "Awaiting migration"
  if (status === "active") return "Trading on curve"
  return "Status unknown"
}

function wholeAndFraction(raw: string, scale: bigint) {
  const value = BigInt(raw)
  const whole = value / scale
  const fraction = value % scale
  if (fraction === BigInt(0)) return whole.toString()
  const width = scale.toString().length - 1
  const digits = fraction.toString().padStart(width, "0").replace(/0+$/, "")
  return `${whole.toString()}.${digits}`
}

// Group the integer part without rounding token precision.
export function grouped(value: string) {
  const [whole, frac] = value.split(".")
  return BigInt(whole).toLocaleString("en-US") + (frac ? "." + frac : "")
}

export function sol(lamports: string) {
  return wholeAndFraction(lamports, BigInt("1000000000"))
}

export function tokens(baseUnits: string, decimals: number) {
  return wholeAndFraction(baseUnits, BigInt(10) ** BigInt(decimals))
}

export function quoteDecimals(p: Project) {
  return p.quoteDecimals ?? (p.preset === "parent-v1" ? 6 : 9)
}

let snapshot: { data: Catalog; at: number } | undefined
function fallback() {
  if (snapshot && Date.now() - snapshot.at < 300000)
    return { ...snapshot.data, staleAt: snapshot.at }
  return null
}
export const loadCatalog = cache(
  async function loadCatalog(): Promise<Catalog | null> {
    const base = process.env.CANON_API_URL ?? "http://127.0.0.1:8080"
    try {
      const response = await fetch(`${base}/v1/projects`, {
        cache: "no-store",
        signal: AbortSignal.timeout(21000),
      })
      if (!response.ok) return fallback()
      const body = (await response.json()) as Catalog
      if (
        body.network !== "devnet" ||
        !Array.isArray(body.projects) ||
        !Array.isArray(body.unread)
      )
        return null
      if (!body.projects.length && body.unread.length) return fallback()
      if (!body.unread.length) snapshot = { data: body, at: Date.now() }
      else if (snapshot && Date.now() - snapshot.at < 300000) {
        const missing = new Set(body.unread.map((m) => m.mint))
        return {
          ...body,
          projects: [
            ...body.projects,
            ...snapshot.data.projects.filter((p) => missing.has(p.mint)),
          ],
          staleAt: snapshot.at,
        }
      }
      return body
    } catch {
      return fallback()
    }
  }
)

// Any market that pays Canon's treasury opens by its mint, listed or not.
export const loadProject = cache(async function loadProject(
  mint: string
): Promise<Project | "missing" | null> {
  if (!/^[1-9A-HJ-NP-Za-km-z]{32,44}$/.test(mint)) return "missing"
  const base = process.env.CANON_API_URL ?? "http://127.0.0.1:8080"
  try {
    const response = await fetch(`${base}/v1/projects/${mint}`, {
      cache: "no-store",
      signal: AbortSignal.timeout(20000),
    })
    if (response.status === 404) return "missing"
    if (!response.ok) return null
    const project = (await response.json()) as Project
    return project.network === "devnet" && project.mint === mint
      ? project
      : null
  } catch {
    return null
  }
})

// Whole-token text to raw units, or nothing when it is not a usable amount.
export function rawAmount(amount: string, decimals: number) {
  if (!/^([0-9]+([.][0-9]*)?|[.][0-9]+)$/.test(amount)) return ""
  const [whole, frac = ""] = amount.split(".")
  if (frac.length > decimals) return ""
  const n = BigInt(whole + frac.padEnd(decimals, "0"))
  return n > BigInt(0) && n <= BigInt("18446744073709551615") ? String(n) : ""
}
