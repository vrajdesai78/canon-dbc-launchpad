import Link from "next/link"
import { loadCatalog, statusLabel, type Project } from "@/lib/projects"
import { migrations } from "@/lib/markets"
import { short } from "@/lib/chain"
import { ShieldCheck } from "lucide-react"
export const metadata = {
  title: "Liquidity locks",
  description:
    "Check whether a migrated market's liquidity positions are permanently locked.",
}
type Position = {
  owner: string
  position: string
  permanent: string
  unlocked: string
  vested: string
}
type Proof = {
  totalLiquidity: string
  builder: Position
  artist: Position
  slot: string
  pool: string
}
async function locks({
  mint,
  config,
  builder,
  artist,
  quoteMint,
  preset,
}: Project) {
  try {
    const response = await fetch(
      (process.env.CANON_API_URL ?? "http://127.0.0.1:8080") +
        "/v1/launch/locks",
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          mint,
          config,
          builder,
          artist,
          quoteMint: preset === "parent-v1" ? quoteMint : undefined,
          migration: migrations[mint],
        }),
        cache: "no-store",
        signal: AbortSignal.timeout(20000),
      }
    )
    if (!response.ok) return null
    const proof: Proof = await response.json()
    if (
      !proof.slot ||
      !proof.pool ||
      proof.builder.owner !== builder ||
      proof.artist.owner !== artist ||
      [proof.builder, proof.artist].some(
        (p) =>
          !p.position ||
          p.unlocked !== "0" ||
          p.vested !== "0" ||
          BigInt(p.permanent) <= BigInt(0)
      ) ||
      BigInt(proof.builder.permanent) + BigInt(proof.artist.permanent) !==
        BigInt(proof.totalLiquidity) ||
      BigInt(proof.artist.permanent) !==
        BigInt(proof.totalLiquidity) / BigInt(5)
    )
      return null
    return proof
  } catch {
    return null
  }
}
function Account({ address }: { address: string }) {
  return (
    <a
      className="underline underline-offset-4"
      title={address}
      target="_blank"
      rel="noreferrer"
      href={
        "https://explorer.solana.com/address/" + address + "?cluster=devnet"
      }
    >
      {short(address)}
    </a>
  )
}
export default async function VerifyPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string }>
}) {
  const { q } = await searchParams,
    query = typeof q === "string" ? q.trim() : ""
  const catalog = query ? await loadCatalog() : null
  const p = catalog?.projects.find((p) => p.mint === query || p.pool === query)
  const proof =
    p?.status === "graduated" && migrations[p.mint] ? await locks(p) : null
  return (
    <div className="mx-auto max-w-3xl space-y-6 pt-6 text-center sm:pt-12">
      <h1 className="display-title">Liquidity locks</h1>
      {query && (
        <section className="surface space-y-4 text-left">
          {p ? (
            <>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 className="text-xl font-bold">
                  {p.symbol} / {p.quoteSymbol ?? "SOL"}
                </h2>
                <Link href={"/projects/" + p.mint} className="pill-action">
                  Open market
                </Link>
              </div>
              <p>{statusLabel(p.status)}</p>
              {proof ? (
                <>
                  <h3 className="flex items-center gap-2 border-t pt-5 font-semibold text-[var(--up)]">
                    <ShieldCheck />
                    Both positions permanently locked
                  </h3>
                  <p className="text-sm text-muted-foreground">
                    DAMM v2 <Account address={proof.pool} />, finalized slot{" "}
                    {proof.slot}
                  </p>
                  {(["builder", "artist"] as const).map((role) => (
                    <div key={role} className="space-y-1">
                      <strong className="capitalize">
                        {role === "artist" && p.preset === "parent-v1"
                          ? "Canon"
                          : role}{" "}
                        {role === "builder" ? 80 : 20}%
                      </strong>
                      <p className="text-sm">
                        Owner <Account address={proof[role].owner} />, position{" "}
                        <Account address={proof[role].position} />
                      </p>
                      <p className="text-sm break-words text-muted-foreground">
                        {proof[role].permanent} raw liquidity locked, 0
                        unlocked, 0 vested
                      </p>
                    </div>
                  ))}
                </>
              ) : (
                <p>
                  {p.status === "graduated"
                    ? "Permanent locks could not be verified. Check the migration receipt and try again."
                    : "Position locks can be checked after graduation."}
                </p>
              )}
            </>
          ) : (
            <p>
              {!catalog || catalog.unread.some((u) => u.mint === query)
                ? "Market data unavailable. Try again."
                : "No matching project in the available Canon catalog."}
            </p>
          )}
        </section>
      )}
    </div>
  )
}
