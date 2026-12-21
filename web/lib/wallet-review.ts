import { ComputeBudgetProgram, VersionedTransaction } from "@solana/web3.js"

export class ReviewMismatch extends Error {
  constructor(reason: string) {
    super("Canon didn’t submit this transaction. " + reason)
  }
}

function decode(raw: Uint8Array) {
  const tx = VersionedTransaction.deserialize(raw)
  const m = tx.message
  if (
    m.version !== "legacy" ||
    tx.signatures.length !== 1 ||
    m.header.numRequiredSignatures !== 1 ||
    !tx.serialize().every((x, i) => raw[i] === x) ||
    tx.serialize().length !== raw.length
  )
    throw Error()
  const keys = m.accountKeys.map((k) => k.toBase58())
  if (new Set(keys).size !== keys.length) throw Error()
  const key = (i: number) => {
    if (!keys[i]) throw Error()
    return keys[i]
  }
  return {
    payer: key(0),
    blockhash: m.recentBlockhash,
    accounts: keys
      .map((k, i) => [k, m.isAccountWritable(i), m.isAccountSigner(i)])
      .sort(),
    instructions: m.compiledInstructions.map((ix) => ({
      program: key(ix.programIdIndex),
      accounts: ix.accountKeyIndexes.map(key),
      data: Array.from(ix.data),
    })),
  }
}

// Only single-signer legacy trades may reorder equivalent account keys.
// Co-signed launches must preserve the exact message and existing signature.
export function checkWalletReply(raw: Uint8Array, signed: Uint8Array) {
  if (
    signed.length === raw.length &&
    signed.every((b, i) => (i >= 1 && i <= 64) || b === raw[i])
  )
    return
  const changed = new ReviewMismatch(
    "The signed transaction differs from your review. Start a new review."
  )
  if (raw[0] !== 1) throw changed
  try {
    const before = decode(raw),
      after = decode(signed)
    if (JSON.stringify(before) === JSON.stringify(after)) return
    // Accept only compute limit and price additions, with no account operands.
    // The caller must price the original signed bytes before submitting them.
    const budget = ComputeBudgetProgram.programId.toBase58()
    const seen = new Set<number>()
    const instructions = after.instructions.filter((ix) => {
      if (ix.program !== budget) return true
      const tag = ix.data[0]
      if (
        ix.accounts.length ||
        seen.has(tag) ||
        !(
          (tag === 2 && ix.data.length === 5) ||
          (tag === 3 && ix.data.length === 9)
        )
      )
        throw changed
      seen.add(tag)
      return false
    })
    if (seen.size) {
      const accounts = after.accounts.filter(
        ([key, writable, signer]) => key !== budget || writable || signer
      )
      if (
        accounts.length === after.accounts.length - 1 &&
        JSON.stringify(before) ===
          JSON.stringify({ ...after, accounts, instructions })
      ) {
        return VersionedTransaction.deserialize(signed).message.serialize()
      }
      throw changed
    }
    if (before.blockhash !== after.blockhash)
      throw new ReviewMismatch(
        "Your wallet replaced the transaction blockhash. Review a fresh quote."
      )
  } catch (e) {
    if (e instanceof ReviewMismatch) throw e
  }
  throw changed
}
