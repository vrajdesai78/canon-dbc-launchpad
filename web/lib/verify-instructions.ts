import { PublicKey, Transaction } from "@solana/web3.js"
import { rpc } from "./chain"
import { treasury, sharedConfigs } from "./markets"
import { quoteDecimals, type Project } from "./projects"
import type { Note } from "./studio"

const dbc = "dbcij3LWUppWqq96dh6gJWwBifmcGfLSB5D4DuSMaqN"
const damm = "cpamdpZCGKUy5JxQXB4dcpGPiikHawvSWAd6mEn1sGG"
const dammConfig = "7F6dnUcRuyM2TwR8myT1dYypFXpPSxqwKNSFNkxyNESd"
const spl = "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
const ata = "ATokenGPvbdGVxr1b2hvZbsiqW5xWH25efTNsLJA8knL"
const system = "11111111111111111111111111111111"
const native = "So11111111111111111111111111111111111111112"
const metadata = "metaqbxxUerdq28cj1RbAWkYQm3ybzjb6a8bt518x1s"
const encode = (s: string) => new TextEncoder().encode(s)
const key = (s: string) => new PublicKey(s).toBytes()
const hex = (v: Uint8Array) =>
  Array.from(v, (n) => n.toString(16).padStart(2, "0")).join("")
const pda = (program: string, ...seeds: Uint8Array[]) =>
  PublicKey.findProgramAddressSync(seeds, new PublicKey(program))[0].toBase58()
function pool(program: string, config: string, mint: string, quote: string) {
  const a = key(mint),
    b = key(quote)
  return pda(
    program,
    encode("pool"),
    key(config),
    ...(hex(a) > hex(b) ? [a, b] : [b, a])
  )
}
function ensure(ok: unknown): asserts ok {
  if (!ok) throw Error("Transaction does not match the review.")
}
function le(value: string | bigint | number, width = 8) {
  const n = BigInt(value)
  ensure(n >= BigInt(0) && n < BigInt(1) << BigInt(width * 8))
  return n
    .toString(16)
    .padStart(width * 2, "0")
    .match(/../g)!
    .reverse()
    .join("")
}
function field(s: string) {
  const data = encode(s)
  return le(data.length, 4) + hex(data)
}
function inspect(raw: Uint8Array, signers: string[], writable: string[]) {
  const tx = Transaction.from(raw)
  ensure(
    tx.signatures.map((k) => k.publicKey.toBase58()).join() === signers.join()
  )
  const message = tx.compileMessage()
  ensure(hex(tx.serializeMessage()) === hex(raw.slice(1 + 64 * signers.length)))
  let i = 0
  const keys = new Set<string>()
  function take(program: string, accounts: string[], data: string) {
    const ix = tx.instructions[i++]
    ensure(
      ix &&
        ix.programId.toBase58() === program &&
        ix.keys.map((k) => k.pubkey.toBase58()).join() === accounts.join() &&
        hex(ix.data) === data
    )
    keys.add(program)
    accounts.forEach((a) => keys.add(a))
  }
  function finish() {
    ensure(
      i === tx.instructions.length && keys.size === message.accountKeys.length
    )
    message.accountKeys.forEach((k, j) =>
      ensure(
        keys.has(k.toBase58()) &&
          message.isAccountWritable(j) === writable.includes(k.toBase58())
      )
    )
  }
  return { take, finish, ix: tx.instructions }
}

// The digest binds the complete create_config2 discriminator and preset bytes.
// Recheck against Canon's Go ConfigInstructions when changing either preset.
export async function verifyLaunch(
  raw: Uint8Array,
  n: Note,
  artist: string,
  step: "config" | "pool",
  quote = native,
  buy?: { spend: string; receive: string }
) {
  const { config, mint, wallet } = n
  if (quote !== native)
    ensure(
      artist === treasury && step === "pool" && sharedConfigs[quote] === config
    )
  const id = pool(dbc, config, mint, quote)
  const event = pda(dbc, encode("__event_authority"))
  const vault = (m: string) => pda(dbc, encode("token_vault"), key(m), key(id))
  const doc = pda(metadata, encode("metadata"), key(metadata), key(mint))
  const associated = (m: string) => pda(ata, key(wallet), key(spl), key(m))
  ensure(!buy || (step === "pool" && quote !== native))
  const signers = [wallet, step === "config" ? config : mint]
  const { take, finish, ix } = inspect(
    raw,
    signers,
    step === "config"
      ? signers
      : [
          ...signers,
          id,
          vault(mint),
          vault(quote),
          doc,
          ...(buy ? [associated(mint), associated(quote)] : []),
        ]
  )
  if (step === "config") {
    const digest = hex(
      new Uint8Array(
        await crypto.subtle.digest("SHA-256", new Uint8Array(ix[0].data))
      )
    )
    ensure(
      digest ===
        "417d27cc3a36cd0ea4aa72263fa65d9ac3f5da3cf07baaf561ab83a5f1bcdfb1"
    )
    take(
      dbc,
      [config, artist, artist, quote, wallet, system, event, dbc],
      hex(ix[0].data)
    )
  } else {
    take(
      dbc,
      [
        config,
        pda(dbc, encode("pool_authority")),
        wallet,
        mint,
        quote,
        id,
        vault(mint),
        vault(quote),
        doc,
        metadata,
        wallet,
        spl,
        spl,
        system,
        event,
        dbc,
      ],
      "8c55d7b06636684f" + field(n.title) + field(n.symbol) + field(n.url)
    )
    if (buy) {
      ensure(BigInt(buy.spend) > BigInt(0) && BigInt(buy.receive) > BigInt(0))
      const base = associated(mint),
        payment = associated(quote)
      take(ata, [wallet, base, wallet, mint, system, spl], "01")
      take(ata, [wallet, payment, wallet, quote, system, spl], "01")
      take(
        dbc,
        [
          pda(dbc, encode("pool_authority")),
          config,
          id,
          payment,
          base,
          vault(mint),
          vault(quote),
          mint,
          quote,
          wallet,
          spl,
          spl,
          dbc,
          event,
          dbc,
        ],
        "414b3f4ceb5b5b88" + le(buy.spend) + le(buy.receive) + "00"
      )
    }
  }
  finish()
}
type Terms = {
  wallet: string
  venue: string
  pool: string
  side: string
  mode: string
  requestedAmount: string
  amountOut: string
  maximumAmountIn?: string
  minimumAmountOut?: string
  burnUnits?: string
}
export async function verifyTrade(
  raw: Uint8Array,
  p: Project,
  q: Terms,
  role: string
) {
  const { wallet, side } = q,
    { mint, quoteMint: quote, config } = p
  const claim = side === "claim",
    buy = side === "buy",
    curve = q.venue === "dbc"
  const program = curve ? dbc : damm
  const id = pool(program, curve ? config : dammConfig, mint, quote)
  ensure(p.pool === pool(dbc, config, mint, quote) && q.pool === id)
  const authority = pda(program, encode("pool_authority")),
    event = pda(program, encode("__event_authority"))
  const vault = (m: string) =>
    pda(program, encode("token_vault"), key(m), key(id))
  const a = vault(mint),
    b = vault(quote)
  const associated = (m: string) => pda(ata, key(wallet), key(spl), key(m))
  const base = associated(mint)
  let payment = associated(quote)
  const writable = [wallet, base, a, b]
  const { take, finish, ix } = inspect(raw, [wallet], writable)
  take(ata, [wallet, base, wallet, mint, system, spl], "01")
  if (quote === native) {
    const alloc = ix[2].data
    const seed = new TextDecoder().decode(alloc.slice(44, -40))
    ensure(
      curve
        ? seed === (claim ? "dbc-claim-wsol" : "dbc-swap-wsol")
        : /^[a-f0-9]{32}$/.test(seed)
    )
    payment = (
      await PublicKey.createWithSeed(
        new PublicKey(wallet),
        seed,
        new PublicKey(spl)
      )
    ).toBase58()
    const rent = await rpc<number>("getMinimumBalanceForRentExemption", [165])
    const funding = buy
      ? BigInt(q.maximumAmountIn ?? q.requestedAmount)
      : BigInt(0)
    take(system, [wallet, payment], "02000000" + le(BigInt(rent) + funding))
    take(
      system,
      [payment, wallet],
      "09000000" +
        hex(key(wallet)) +
        le(seed.length) +
        hex(encode(seed)) +
        le(165) +
        hex(key(spl))
    )
    take(spl, [payment, native], "12" + hex(key(wallet)))
  } else take(ata, [wallet, payment, wallet, quote, system, spl], "01")
  writable.push(payment)
  if (!claim || curve) writable.push(id)
  const tail = [a, b, mint, quote, wallet, spl, spl]
  if (!claim) {
    const mode = ["exactIn", "partialFill", "exactOut"].indexOf(q.mode)
    ensure(mode >= 0 && !q.burnUnits)
    const limit = mode === 2 ? q.maximumAmountIn : q.minimumAmountOut
    ensure(limit && BigInt(limit) > BigInt(0))
    take(
      program,
      [
        authority,
        ...(curve ? [config] : []),
        id,
        ...(buy ? [payment, base] : [base, payment]),
        ...tail,
        program,
        event,
        program,
      ],
      "414b3f4ceb5b5b88" + le(q.requestedAmount) + le(limit) + le(mode, 1)
    )
  } else {
    const creator = role === "builder"
    ensure(role && wallet === (creator ? p.builder : p.artist))
    if (curve) {
      take(
        dbc,
        [
          authority,
          ...(creator ? [] : [config]),
          id,
          base,
          payment,
          ...tail,
          event,
          dbc,
        ],
        (creator ? "52dcfabd03556b2d" : "08ec5931987db151") +
          le(0) +
          le(q.amountOut)
      )
    } else {
      const position = ix[quote === native ? 4 : 2].keys[2].pubkey.toBase58()
      const { value } = await rpc<{
        value: { owner: string; data: [string, string] } | null
      }>("getAccountInfo", [
        position,
        { encoding: "base64", commitment: "finalized" },
      ])
      ensure(value?.owner === damm)
      const data = Uint8Array.from(atob(value.data[0]), (c) => c.charCodeAt(0))
      ensure(
        data.length === 408 &&
          hex(data.slice(0, 8)) === "aabc8fe47a40f7d0" &&
          hex(data.slice(8, 40)) === hex(key(id))
      )
      const nftMint = data.slice(40, 72)
      ensure(position === pda(damm, encode("position"), nftMint))
      const nft = pda(damm, encode("position_nft_account"), nftMint)
      const token = await rpc<{
        value: { owner: string; data: [string, string] } | null
      }>("getAccountInfo", [
        nft,
        { encoding: "base64", commitment: "finalized" },
      ])
      ensure(
        token.value?.owner === "TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb"
      )
      const bytes = Uint8Array.from(atob(token.value.data[0]), (c) =>
        c.charCodeAt(0)
      )
      ensure(
        hex(bytes.slice(0, 72)) === hex(nftMint) + hex(key(wallet)) + le(1)
      )
      writable.push(position)
      take(
        damm,
        [
          authority,
          id,
          position,
          base,
          payment,
          a,
          b,
          mint,
          quote,
          nft,
          wallet,
          spl,
          spl,
          event,
          damm,
        ],
        "b4269a118521a2d3"
      )
    }
    const burn =
      role === "treasury" ? BigInt(q.amountOut) / BigInt(2) : BigInt(0)
    ensure(BigInt(q.burnUnits ?? "0") === burn)
    if (burn) {
      ensure(wallet === treasury && quote !== native)
      writable.push(quote)
      take(
        spl,
        [payment, quote, wallet],
        "0f" + le(burn) + le(quoteDecimals(p), 1)
      )
    }
  }
  if (quote === native) take(spl, [payment, wallet, wallet], "09")
  finish()
}
