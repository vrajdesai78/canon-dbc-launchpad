const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
export function base58(bytes: Uint8Array) {
  let n = BigInt(0),
    out = ""
  for (const byte of bytes) n = n * BigInt(256) + BigInt(byte)
  while (n) {
    out = alphabet[Number(n % BigInt(58))] + out
    n /= BigInt(58)
  }
  for (const b of bytes) {
    if (b) break
    out = "1" + out
  }
  return out
}
export const short = (s: string) => s.slice(0, 5) + "…" + s.slice(-5)
export async function api<T>(
  path: string,
  body?: unknown,
  signal?: AbortSignal
): Promise<T> {
  const res = await fetch("/api/" + path, {
    signal,
    method: body ? "POST" : "GET",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    cache: "no-store",
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || "Please try again.")
  return data
}
export const devnetRPC = "https://api.devnet.solana.com"
export async function verifyDevnet() {
  if (
    (await rpc<string>("getGenesisHash", [])) !==
    "EtWTRABZaYq6iMfeYKouRu166VU2xqa1wcaWoxPkrZBG"
  )
    throw Error("Unexpected network. Connection blocked.")
}
export async function rpc<T>(method: string, params: unknown[]): Promise<T> {
  const res = await fetch(devnetRPC, {
    method: "POST",
    redirect: "error",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ jsonrpc: "2.0", id: 1, method, params }),
    signal: AbortSignal.timeout(12000),
  })
  const data = await res.json()
  if (!res.ok || data.error)
    throw new Error("Network busy. Check your wallet before retrying.")
  return data.result
}
export type Tx = {
  unsignedTransaction: string
  signers: string[]
  lastValidBlockHeight: string
  network?: string
}
export function bytes(tx: Tx) {
  return Uint8Array.from(atob(tx.unsignedTransaction), (c) => c.charCodeAt(0))
}
export function checkSigners(raw: Uint8Array, expected: string[]) {
  const start = 1 + 64 * expected.length
  if (
    raw[0] !== expected.length ||
    raw[start] !== expected.length ||
    expected.some(
      (address, i) =>
        base58(raw.slice(start + 4 + 32 * i, start + 36 + 32 * i)) !== address
    )
  )
    throw new Error("Unexpected transaction signer.")
  // Canon v1 emits legacy messages with fewer than 128 accounts.
  const count = raw[start + 3]
  if (!count || count >= 128) throw Error("Unsupported message format.")
  const keys = Array.from({ length: count }, (_, i) =>
    base58(raw.slice(start + 4 + 32 * i, start + 36 + 32 * i))
  )
  const dbc = "dbcij3LWUppWqq96dh6gJWwBifmcGfLSB5D4DuSMaqN"
  const damm = "cpamdpZCGKUy5JxQXB4dcpGPiikHawvSWAd6mEn1sGG"
  const allowed = [
    dbc,
    damm,
    "11111111111111111111111111111111",
    "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
    "ATokenGPvbdGVxr1b2hvZbsiqW5xWH25efTNsLJA8knL",
  ]
  let cursor = start + 4 + count * 32 + 32
  function length() {
    const first = raw[cursor++]
    return first < 128 ? first : (first & 127) + 128 * raw[cursor++]
  }
  const instructions = length()
  let core = 0
  for (let i = 0; i < instructions; i++) {
    const program = keys[raw[cursor++]]
    if (!allowed.includes(program))
      throw Error("Unexpected transaction program.")
    if (program === dbc || program === damm) core++
    const accounts = length()
    cursor += accounts
    const data = length()
    cursor += data
  }
  // Only a launch, co-signed by its new mint, may add a first buy.
  // verifyLaunch matches both instructions exactly.
  if (
    core < 1 ||
    core > (expected.length === 2 ? 2 : 1) ||
    cursor !== raw.length
  )
    throw Error("Malformed Canon transaction.")
  return start
}
export const receipt = (sig: string) =>
  "https://explorer.solana.com/tx/" + sig + "?cluster=devnet"

export async function tokenBalance(wallet: string, mint: string) {
  const { value } = await rpc<{
    value: {
      account: {
        data: { parsed: { info: { tokenAmount: { amount: string } } } }
      }
    }[]
  }>("getTokenAccountsByOwner", [
    wallet,
    { mint },
    { encoding: "jsonParsed", commitment: "confirmed" },
  ])
  return String(
    value.reduce(
      (n, row) => n + BigInt(row.account.data.parsed.info.tokenAmount.amount),
      BigInt(0)
    )
  )
}
