"use client"
import { checkArtwork } from "./artwork"
import { useState } from "react"
import { market, prepareLaunch, type Note } from "@/lib/studio"
import { useWallet } from "./wallet"
import { api, rpc, receipt } from "@/lib/chain"
import { type Project, sol } from "@/lib/projects"
import { Button } from "./ui/button"

export function Launch({
  p,
  artist,
  bind,
  busy,
}: {
  p: Note
  artist: string
  bind: () => Promise<void>
  busy: boolean
}) {
  const wallet = useWallet()
  const [step, setStep] = useState<"check" | "config" | "pool" | "review">(
    "check"
  )
  const [pending, setPending] = useState(false),
    [error, setError] = useState("")
  const [built, setBuilt] =
    useState<Awaited<ReturnType<typeof prepareLaunch>>>()
  const [pool, setPool] = useState("")
  const key = "canon.launch." + p.mint
  const [sig, setSig] = useState(() => localStorage.getItem(key) || "")
  async function run(fn: () => Promise<void>) {
    setPending(true)
    setError("")
    try {
      await fn()
    } catch (e) {
      setError(
        e instanceof Error
          ? e.message
          : "Wallet cancelled. Check the transaction before retrying."
      )
    } finally {
      setPending(false)
    }
  }
  async function check() {
    setBuilt(undefined)
    setStep("check")
    await checkArtwork(p.url, p.title, p.symbol)
    const res = await rpc<{ value: unknown[] }>("getMultipleAccounts", [
      [p.config, p.mint],
      {
        encoding: "base64",
        commitment: "confirmed",
        dataSlice: { offset: 0, length: 0 },
      },
    ])
    const [config, mint] = res.value
    if (mint) {
      const data = await api<Project>("launch/inspect", market(p, artist))
      if (
        data.name !== p.title ||
        data.symbol !== p.symbol ||
        data.uri !== p.url ||
        data.mint !== p.mint ||
        data.config !== p.config ||
        data.artist !== artist ||
        data.builder !== p.wallet
      )
        throw Error("The market differs from the proposal.")
      setPool(data.pool)
      setStep("review")
      return
    }
    if (wallet.address !== p.wallet)
      throw Error(
        "Waiting for the builder to launch. Check again after confirmation."
      )
    if (sig) {
      const r = await rpc<{ value: ({ err: unknown } | null)[] }>(
        "getSignatureStatuses",
        [[sig], { searchTransactionHistory: true }]
      )
      if (
        !r.value[0] ||
        (!r.value[0].err &&
          (!config || localStorage.getItem(key + ".step") === "pool"))
      )
        throw Error(
          "Pending confirmation. Check the transaction before continuing."
        )
    }
    setStep(config ? "pool" : "config")
  }
  async function send() {
    if (!built) return
    if (
      BigInt(
        await rpc<number>("getBlockHeight", [{ commitment: "confirmed" }])
      ) >= BigInt(built.height)
    ) {
      setBuilt(undefined)
      throw Error("Transaction expired. Review again.")
    }
    const id = await wallet.send(built.raw, built.signer)
    setSig(id)
    setStep("check")
    setBuilt(undefined)
    localStorage.setItem(key, id)
    localStorage.setItem(key + ".step", step)
  }
  return (
    <fieldset disabled={busy || pending} className="min-w-0 space-y-4">
      {sig && (
        <a
          href={receipt(sig)}
          className="block underline"
          target="_blank"
          rel="noreferrer"
        >
          View submitted transaction
        </a>
      )}
      {step === "check" ? (
        <Button onClick={() => run(check)}>Check deployment</Button>
      ) : step === "review" ? (
        <>
          <p className="break-all">
            Verified pool {pool}
            <br />
            Mint {p.mint}
          </p>
          {wallet.address === artist ? (
            <Button onClick={bind}>Sign final listing approval</Button>
          ) : (
            <p>Ready for final artist review.</p>
          )}
        </>
      ) : (
        <>
          <p>
            {step === "config"
              ? "Step 1 of 2 · Create fee configuration"
              : "Step 2 of 2 · Create token and market"}
          </p>
          {built ? (
            <>
              <p>
                Estimated cost including rent and fees · {sol(built.debit)} test
                SOL
              </p>
              <Button onClick={() => run(send)}>Confirm in wallet</Button>
            </>
          ) : (
            <Button
              onClick={() =>
                run(async () => setBuilt(await prepareLaunch(p, artist, step)))
              }
            >
              Review cost
            </Button>
          )}
        </>
      )}
      {pending && <p role="status">Checking Devnet…</p>}
      {error && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
    </fieldset>
  )
}
