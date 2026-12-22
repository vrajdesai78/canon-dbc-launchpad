import { rpc } from "./chain"
export type Pending = {
  version: 1
  signature: string
  lastValidBlockHeight?: string
}
export const labels = {
  pending: "Submitted · Checking transaction",
  confirmed: "Confirmed · Waiting for finality",
  unknown: "Confirmation unavailable · Check Explorer before retrying",
  legacy: "Status unknown · Check Explorer before clearing or retrying",
  expired:
    "Not confirmed before expiry · Check Explorer before reviewing another trade",
  failed: "Transaction failed",
  finalized: "Transaction complete",
}
export function readPending(raw: string): Pending {
  if (raw.startsWith("{")) {
    try {
      const record = JSON.parse(raw)
      if (
        record.version === 1 &&
        typeof record.signature === "string" &&
        /^\d+$/.test(record.lastValidBlockHeight)
      )
        return record
    } catch {
      /* Keep unrecognized records locked. */
    }
  }
  return { version: 1, signature: raw }
}
export async function reconcile(
  p: Pending,
  call = rpc
): Promise<keyof typeof labels> {
  const legacy = !p.lastValidBlockHeight
  try {
    const { value } = await call<{
      value: ({ err: unknown; confirmationStatus: string } | null)[]
    }>("getSignatureStatuses", [
      [p.signature],
      { searchTransactionHistory: true },
    ])
    const state = value[0]
    if (state === undefined) throw Error()
    if (state?.err) return "failed"
    if (state?.confirmationStatus === "finalized") return "finalized"
    if (legacy) return "legacy"
    if (state?.confirmationStatus === "confirmed") return "confirmed"
    if (state === null) {
      const height = await call<number>("getBlockHeight", [
        { commitment: "confirmed" },
      ])
      if (BigInt(height) > BigInt(p.lastValidBlockHeight!)) return "expired"
    }
    return "pending"
  } catch {
    return legacy ? "legacy" : "unknown"
  }
}
export function clearLegacy() {
  return window.confirm(
    "Clearing does not cancel the transaction. Check Explorer first. Clear pending?"
  )
}
