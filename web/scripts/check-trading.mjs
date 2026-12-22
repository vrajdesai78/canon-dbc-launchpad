// Run against the local Next.js app with Playwright Core and Chrome available.
// Wallet, transaction status and quote requests use isolated read-only fixtures.
const { chromium } = await import(
  process.env.PLAYWRIGHT_CORE || "playwright-core"
)
const b = await chromium.launch({
  channel: "chrome",
  headless: true,
  args: ["--disable-gpu"],
})
const p = await b.newPage({ viewport: { width: 1280, height: 820 } })
const errors = []
p.on("pageerror", (e) => errors.push(e.message))
p.setDefaultTimeout(35000)
await p.addInitScript(() => {
  const address = "BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ"
  let v = 0n
  for (const ch of address)
    v =
      v * 58n +
      BigInt(
        "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz".indexOf(ch)
      )
  const publicKey = Uint8Array.from(
    v.toString(16).padStart(64, "0").match(/../g),
    (s) => parseInt(s, 16)
  )
  const chains = ["solana:devnet"]
  const accounts = [
    { address, publicKey, chains, features: ["solana:signTransaction"] },
  ]
  let live = false
  const wallet = {
    version: "1.0.0",
    name: "ReadOnly",
    chains,
    get accounts() {
      return live ? accounts : []
    },
    icon: "data:image/svg+xml;base64,PHN2Zy8+",
    features: {
      "standard:connect": {
        version: "1.0.0",
        connect: async () => {
          live = true
          console.log("connect")
          return { accounts }
        },
      },
      "standard:disconnect": { version: "1.0.0", disconnect: async () => {} },
      "standard:events": { version: "1.0.0", on: () => () => {} },
      "solana:signTransaction": {
        version: "1.0.0",
        supportedTransactionVersions: ["legacy"],
        signTransaction: async ({ transaction }) => {
          if (window.silentWallet)
            return new Promise((resolve) => {
              window.answerLate = () =>
                resolve([{ signedTransaction: transaction }])
            })
          throw Error("read only")
        },
      },
    },
  }
  window.addEventListener("wallet-standard:app-ready", (e) =>
    e.detail.register(wallet)
  )
})
const home = "http://127.0.0.1:3000",
  drip = "8pDWesk72Mz7WSB5FyhkU7QkTCPZhL6HeqYpiDqyKnVm"
import assert from "node:assert/strict"
import fs from "node:fs"
const spec = JSON.parse(
  fs.readFileSync(new URL("../../api/openapi.json", import.meta.url))
)
const built =
  spec.paths["/v1/buy"].post.responses[200].content["application/json"].example
const wallet = built.quote.wallet
// The recorded example trades a retired pair. Rebind its accounts to DRIP so
// the instruction check runs against a transaction that matches the quote.
{
  const { PublicKey, Transaction } = await import("@solana/web3.js")
  const accounts = new Map(
    Object.entries({
      "2vLSnaPzzwhkgbV5ebgKA5RCwXpWrTzaLdFxPU2LV2rV":
        "121HMsAnf1qGpK7x5MZQfZ3HxJKbhwc8hpp3JKHEctbM",
      DRT2aznjcZkQQB4TcAVT5YkcHVKwf1eb4DkSzE5jWF8p:
        "DpcR6Z3ibZAsnHsVscw8rJ5BJK9YWZKTRxGU4p4NhBWv",
      FkoymzFxBRv9mX2pPwL3HpGe4639mQG9i9qqspWGkwgr: drip,
      "4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE": built.quote.quoteMint,
      "5jQ5eyswxX53FGszifokXuo8oWyvq9CAqnV8osaph1nF":
        "9nQbrpj1ANGLhkyrVbc8AojxtRQTHfAb59JeFe7ks4P",
      "2P4nZk8FpadKtKmm8vLvM8GG8jByNgyiVxxiRuv34jyN": built.quote.pool,
      G6VW2BA1zVFU9pZVCuhftxHPy5s5SJYoGZnUXVonjgsB:
        "2PqeHsLnsugtR68q3D9cLwmYBTD5EWHF7knL8FQBrJoC",
      "3VaKZxeyX3jDF4M9n8nngmHztDnJdq5dvSq8PZjBWVMZ":
        "uwhqFtkvv34xAY6h37hsoei3d3ohwHzg3p84tpZ8EMF",
    })
  )
  const old = Transaction.from(Buffer.from(built.unsignedTransaction, "base64"))
  const tx = new Transaction({
    feePayer: old.feePayer,
    recentBlockhash: old.recentBlockhash,
  })
  for (const ix of old.instructions) {
    for (const k of ix.keys)
      if (accounts.has(k.pubkey.toBase58()))
        k.pubkey = new PublicKey(accounts.get(k.pubkey.toBase58()))
    tx.add(ix)
  }
  built.unsignedTransaction = tx
    .serialize({ requireAllSignatures: false, verifySignatures: false })
    .toString("base64")
}
// The same order as a partial fill that offers more than the curve can take.
const offered = "20000000000"
const filled = structuredClone(built)
Object.assign(filled.quote, {
  mode: "partialFill",
  requestedAmount: offered,
  amountIn: "5363139454",
  amountOut: "15257494641",
  minimumAmountOut: "15181207167",
})
{
  const { Transaction } = await import("@solana/web3.js")
  const tx = Transaction.from(Buffer.from(built.unsignedTransaction, "base64"))
  const swap = tx.instructions.at(-1)
  assert.equal(swap.data.subarray(0, 8).toString("hex"), "414b3f4ceb5b5b88")
  swap.data.writeBigUInt64LE(BigInt(offered), 8)
  swap.data.writeBigUInt64LE(BigInt(filled.quote.minimumAmountOut), 16)
  swap.data[24] = 1
  filled.unsignedTransaction = tx
    .serialize({ requireAllSignatures: false, verifySignatures: false })
    .toString("base64")
}
let count = 0,
  publicCalls = 0,
  poolData = "AA==",
  builds = 0,
  broken = false,
  moved = false,
  stale = false,
  oversized = false,
  impact = 0,
  funds = "1234567890",
  chain = null,
  height = 1,
  submitted = 0
await p.route("**/api/history/**", (r) =>
  r.fulfill({ json: { complete24h: true, fills: [], asOf: 1 } })
)
await p.route("**/api/quote**", (r) => {
  const req = r.request().postDataJSON()
  const q = { ...(oversized ? filled : built).quote }
  if (oversized && req.mode === "exactIn")
    return r.fulfill({ status: 422, json: { error: "Too large" } })
  if (oversized) assert.equal(req.amount, offered)
  if (broken) return r.fulfill({ status: 503, json: { error: "Offline" } })
  if (moved) {
    q.amountOut = String(BigInt(q.amountOut) - 2n)
    q.minimumAmountOut = String(BigInt(q.minimumAmountOut) - 2n)
  }
  if (impact) q.priceImpactBps = impact
  if (req.wallet) count++
  else {
    publicCalls++
    delete q.wallet
    delete q.ataRentLamports
    delete q.networkFeeLamports
    delete q.priceImpactBps
  }
  return r.fulfill({
    json: {
      quote: q,
      quotedAt: new Date(),
      expiresAt: new Date(Date.now() + 10000),
      quoteId: req.wallet ? "a".repeat(32) : undefined,
    },
  })
})
await p.route("**/api/buy", (r) => {
  builds++
  if (stale) {
    moved = true
    return r.fulfill({ status: 409, json: { error: "stale" } })
  }
  return r.fulfill({ json: oversized ? filled : built })
})
let mintExists = true
await p.route("https://api.devnet.solana.com/**", (r) => {
  const { method } = r.request().postDataJSON()
  if (method === "sendTransaction") submitted++
  if (method === "getSignatureStatuses" && chain === "offline") return r.abort()
  const result = {
    getGenesisHash: "EtWTRABZaYq6iMfeYKouRu166VU2xqa1wcaWoxPkrZBG",
    getBalance: { value: 50000000 },
    getTokenAccountsByOwner: {
      value: [
        {
          account: {
            data: {
              parsed: { info: { tokenAmount: { amount: funds } } },
            },
          },
        },
      ],
    },
    getSignatureStatuses: { value: [chain] },
    getBlockHeight: height,
    getAccountInfo: { value: { data: [poolData, "base64"] } },
    getMultipleAccounts: { value: [{}, mintExists ? {} : null] },
  }[method]
  return r.fulfill({ json: { result } })
})
await p.goto(home + "/projects/" + drip)
const panel = p.locator(".trade-panel").filter({ visible: true })
await panel.waitFor()
for (const width of [390, 320, 1280]) {
  await p.setViewportSize({ width, height: 850 })
  await p.locator(".mast-inner").waitFor()
  const valid = await p.evaluate(() => {
    const panel = document.querySelector(".trade-panel"),
      plot = document.querySelector(".plot")
    const mobile = innerWidth <= 850
    const targets = [
      ...document.querySelectorAll(
        "nav a,.market-stage button,.market-stage select,.market-address .copy"
      ),
    ]
    return (
      document.documentElement.scrollWidth <= innerWidth &&
      (!mobile ||
        (panel.compareDocumentPosition(plot) &
          Node.DOCUMENT_POSITION_FOLLOWING &&
          panel.getBoundingClientRect().top <
            plot.getBoundingClientRect().top)) &&
      targets.every(
        (t) => !t.offsetWidth || (t.offsetWidth >= 44 && t.offsetHeight >= 44)
      )
    )
  })
  assert(valid, "layout at " + width)
}
await panel.locator("input").first().fill("1")
await panel.getByText("Unavailable", { exact: true }).waitFor()
assert.equal(
  await panel.getByRole("button", { name: /Confirm buy/ }).count(),
  0
)
await panel.getByText(/Price checked/).waitFor()
await p.waitForTimeout(5400)
assert.equal(publicCalls, 1, "an unchanged pool must not ask for a quote")
poolData = "AQ=="
await p.waitForTimeout(5400)
assert.equal(publicCalls, 2, "a changed pool must refresh the quote")
poolData = "Ag=="
broken = true
await panel.getByText(/Quote expired/).waitFor()
broken = false
await panel.getByText(/Quote expired/).click()
await panel.getByText(/Price checked/).waitFor()
console.log("preview refresh, failure, expiration, manual retry passed")
await p.locator(".mast-actions button").first().click()
await p.getByText("ReadOnly", { exact: true }).click()
const buy = panel.getByRole("button", { name: "Confirm buy", exact: true })
await panel
  .getByText(/^Network fee/)
  .first()
  .waitFor()
await buy.click()
await panel.getByText(/read only/).waitFor()
assert(count >= 1)
assert.equal(builds, 1)
assert.equal(submitted, 0)
console.log("live costs and one-click signing request passed")
stale = true
await buy.click()
await panel.getByText(/Price moved/).waitFor()
assert.equal(builds, 2)
assert.equal(submitted, 0)
stale = moved = false
console.log("worse replacement quote held for confirmation")
for (const side of [/^sell DRIP$/i, /^buy DRIP$/i]) {
  await panel.getByRole("button", { name: side }).click()
  const held = panel.getByRole("button", { name: /^Balance 1,234.56789 / })
  await held.click()
  assert((await held.boundingBox()).height >= 44)
  assert.equal(await panel.locator("input").first().inputValue(), "1234.56789")
}
console.log("clicking the balance fills the maximum")
await panel.locator("input").first().fill("2000")
await panel.getByText("Not enough MET. You have 1,234.56789 MET.").waitFor()
assert(await buy.isDisabled())
console.log("a buy above the balance is explained and blocked")
for (const [bps, asks] of [
  [800, false],
  [2000, true],
]) {
  impact = bps
  await panel.locator("input").first().fill("1")
  await panel.getByText(`about ${bps / 100}% more than`).waitFor()
  const anyway = panel.getByLabel("Buy at this price anyway")
  assert.equal(await anyway.count(), asks ? 1 : 0)
  assert.equal(await buy.isDisabled(), asks)
  if (asks) {
    await anyway.check()
    assert(await buy.isEnabled())
    impact = 4000
    await panel.locator("input").first().fill("1.0")
    await panel.getByText("about 40% more than").waitFor()
    assert(await buy.isDisabled(), "a worse price needs a new answer")
  }
  await panel.locator("input").first().fill("")
}
impact = 0
console.log("large price differences are flagged and need agreement")
// Switching sides reads the balance again.
funds = "50000000000"
await panel.getByRole("button", { name: /^sell DRIP$/i }).click()
await panel.getByRole("button", { name: /^buy DRIP$/i }).click()
await panel.getByRole("button", { name: /^Balance 50,000 / }).waitFor()
await p.evaluate(() => (window.silentWallet = true))
await panel.locator("input").first().fill("1")
await buy.click()
await panel.getByText(/Waiting for your wallet/).waitFor()
await panel.getByRole("button", { name: "Cancel" }).click()
await panel.getByText(/didn’t submit this transaction. You cancelled/).waitFor()
assert(await buy.isEnabled())
await p.evaluate(() => {
  window.answerLate()
  window.silentWallet = false
})
await p.waitForTimeout(1500)
assert.equal(submitted, 0, "a late signature must never be sent")
console.log("a silent wallet can be cancelled and a late answer is dropped")
oversized = true
await panel.locator("input").first().fill("20000")
await panel.getByText(/Only about [\d.,]+ MET is left/).waitFor()
assert.equal(await panel.getByText("Too large").count(), 0)
assert(await buy.isDisabled())
await panel.getByRole("button", { name: "Buy what’s left" }).click()
await panel.getByText(/for about 5,363\.139454 MET/).waitFor()
await panel.getByText(/pay up to 20,000 MET/).waitFor()
assert.equal(await panel.locator("input").first().inputValue(), "20000")
await buy.click()
await panel.getByText(/read only/).waitFor()
assert.equal(builds, 4)
assert.equal(submitted, 0)
oversized = false
console.log("oversized buy offered as a partial fill")
const key = "canon.pending." + wallet + drip,
  signature = "1".repeat(64)
async function resume(value) {
  await p.evaluate(([k, v]) => localStorage.setItem(k, v), [key, value])
  await p.reload()
}
const record = JSON.stringify({
  version: 1,
  signature,
  lastValidBlockHeight: "2",
})
await resume(record)
await panel.getByText(/Submitted/).waitFor()
chain = { confirmationStatus: "confirmed", err: null }
await panel.getByText(/Waiting for finality/).waitFor()
chain.confirmationStatus = "finalized"
await panel.getByText(/Transaction complete/).waitFor()
console.log("pending -> confirmed -> finalized")
for (const [status, text] of [
  [{ err: "failed" }, "Transaction failed"],
  [null, "Not confirmed before expiry"],
  ["offline", "Confirmation unavailable"],
]) {
  chain = status
  height = 3
  await resume(record)
  await panel.getByText(text, { exact: false }).waitFor()
  console.log(text)
}
chain = null
await resume(signature)
await panel.getByText("Clear pending").waitFor()
p.once("dialog", (d) => d.dismiss())
await panel.getByText("Clear pending").click()
assert(await p.evaluate((k) => localStorage.getItem(k), key))
p.once("dialog", (d) => d.accept())
await panel.getByText("Clear pending").click()
assert.equal(await p.evaluate((k) => localStorage.getItem(k), key), null)
assert.equal(submitted, 0)
console.log("legacy clear passed")

const launchKey = "canon.parent." + wallet
const draft = {
  step: "config",
  parent: "MET",
  note: {
    title: "Meteor Supply",
    symbol: "DRIP",
    wallet,
    config:
      spec.paths["/v1/launch/list"].post.requestBody.content["application/json"]
        .example.config,
    mint: drip,
    url: "ipfs://art",
  },
}
async function restore(d) {
  await p.evaluate(
    ([key, data]) => localStorage.setItem(key, JSON.stringify(data)),
    [launchKey, d]
  )
  await p.goto(home + "/studio")
  await p.getByText("Meteor Supply / MET", { exact: true }).waitFor()
}
const origin = "https://media.example.org"
await p.route("**/api/metadata", (r) => r.fulfill({ json: { origin } }))
await restore(draft)
mintExists = false
let launchBuilds = 0
await p.route("**/api/launch/pool", (r) => {
  launchBuilds++
  return r.abort()
})
async function blockedDraft(message) {
  await p.getByRole("button", { name: "Resume launch" }).click()
  await p.getByRole("alert").filter({ hasText: message }).waitFor()
  assert.equal(launchBuilds, 0)
}
await blockedDraft(/needs public Canon metadata/)
await p.reload()
await blockedDraft(/needs public Canon metadata/)
await restore({
  ...draft,
  note: { ...draft.note, url: "https://example.org/drip" },
})
await blockedDraft(/needs public Canon metadata/)
await restore({ ...draft, metadataLocalOnly: true })
await blockedDraft(/uses local artwork/)
const publicURI =
  origin +
  "/api/assets/bafkreieo6lrdcorgbpfvxl2wnlkrknhmhbim2z2je27cqn4bsqddkek6ty"
await p.route(publicURI, (r) => r.fulfill({ status: 404 }))
await restore({ ...draft, note: { ...draft.note, url: publicURI } })
await blockedDraft(/Couldn’t verify/)
mintExists = true
await restore({
  ...draft,
  metadataLocalOnly: true,
  signature,
  lastValidBlockHeight: "9",
})
assert.equal(launchBuilds, 0)
await p.getByText(/Submitted/).waitFor()
chain = { confirmationStatus: "finalized", err: null }
await p.reload()
await p.getByText("Resume launch").waitFor()
assert.equal(
  await p.evaluate((k) => JSON.parse(localStorage.getItem(k)).step, launchKey),
  "pool"
)
let listed = 0
await p.route("**/api/launch/inspect", (r) =>
  r.fulfill({
    json: { name: "Meteor Supply", symbol: "DRIP", uri: "ipfs://art" },
  })
)
await p.route("**/api/launch/list", (r) => {
  listed++
  return r.fulfill({ json: { mint: drip } })
})
await p.evaluate(
  ([k, d]) => localStorage.setItem(k, JSON.stringify(d)),
  [launchKey, { ...draft, step: "pool", signature, lastValidBlockHeight: "9" }]
)
await p.reload()
await p.waitForURL(home + "/projects/" + drip)
assert.equal(listed, 1)
assert.equal(submitted, 0)
assert.deepEqual(errors, [])
console.log("metadata and launch reload passed")
await b.close()
