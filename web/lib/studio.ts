import { base58, api, bytes, checkSigners, rpc, type Tx } from "./chain"
export const prefix =
  "Canon v1 • Solana Devnet • Public record • 80% builder / 20% artist\n"
export const empty = {
  action: "original",
  wallet: "",
  parent: "",
  title: "",
  details: "",
  url: "",
  symbol: "",
  config: "",
  mint: "",
  deadline: "",
}
export type Note = typeof empty
export type Entry = { message: string; signature: string; id: string }
export type RecordNote = Note & Entry
export function records(entries: Entry[]): RecordNote[] {
  return entries.map((entry) => ({
    ...JSON.parse(entry.message.slice(prefix.length)),
    ...entry,
  }))
}
export function serialize(n: Note) {
  return (
    prefix +
    JSON.stringify(n, Object.keys(empty), 2).replace(
      /[<>&\u2028\u2029]/g,
      (c) => "\\u" + c.charCodeAt(0).toString(16).padStart(4, "0")
    )
  )
}
// Only these non-exportable, single-use account keys live in IndexedDB.
// The user's wallet remains the fee payer and authorizes each transaction.
async function keys() {
  return new Promise<IDBDatabase>((resolve, reject) => {
    const req = indexedDB.open("canon-launch", 1)
    req.onupgradeneeded = () => req.result.createObjectStore("keys")
    req.onsuccess = () => resolve(req.result)
    req.onerror = () =>
      reject(Error("Enable browser storage to prepare a launch."))
  })
}
export async function newAccount() {
  const db = await keys()
  try {
    const pair = (await crypto.subtle.generateKey("Ed25519", false, [
      "sign",
      "verify",
    ])) as CryptoKeyPair
    const id = base58(
      new Uint8Array(await crypto.subtle.exportKey("raw", pair.publicKey))
    )
    await new Promise<void>((resolve, reject) => {
      const tx = db.transaction("keys", "readwrite")
      tx.objectStore("keys").put(pair.privateKey, id)
      tx.oncomplete = () => resolve()
      tx.onabort = () => reject(Error("Could not save the launch key."))
    })
    return id
  } finally {
    db.close()
  }
}
export function market(p: Note, artist: string) {
  return { builder: p.wallet, artist, config: p.config, mint: p.mint }
}
export async function prepareLaunch(
  p: Note,
  artist: string,
  step: "config" | "pool",
  quoteMint?: string
) {
  const signer = step === "config" ? p.config : p.mint
  const db = await keys()
  const key = await new Promise<CryptoKey | undefined>((resolve, reject) => {
    const req = db.transaction("keys").objectStore("keys").get(signer)
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(Error("Unable to access browser storage."))
  }).finally(() => db.close())
  if (!key)
    throw Error(
      "Use the browser where you signed this proposal. The launch key is stored there."
    )
  const tx = await api<Tx>("launch/" + step, {
    ...market(p, artist),
    quoteMint,
    name: p.title,
    symbol: p.symbol,
    uri: p.url,
  })
  if (tx.network !== "devnet") throw Error("Unexpected network")
  const raw = bytes(tx),
    offset = checkSigners(raw, [p.wallet, signer])
  await (
    await import("./verify-instructions")
  ).verifyLaunch(raw, p, artist, step, quoteMint)
  raw.set(
    new Uint8Array(await crypto.subtle.sign("Ed25519", key, raw.slice(offset))),
    65
  )
  const simulation = await rpc<{
    value: { err: unknown; preBalances: number[]; postBalances: number[] }
  }>("simulateTransaction", [
    btoa(String.fromCharCode(...raw)),
    { encoding: "base64", commitment: "confirmed", sigVerify: false },
  ])
  const v = simulation.value
  if (v.err || !v.preBalances || !v.postBalances)
    throw Error("Simulation failed. Check available funds and launch status.")
  return {
    raw,
    signer,
    debit: String(v.preBalances[0] - v.postBalances[0]),
    height: tx.lastValidBlockHeight,
  }
}
