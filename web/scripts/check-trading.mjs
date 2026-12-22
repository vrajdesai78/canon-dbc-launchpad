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
        signTransaction: async () => {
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
let count = 0,
  publicCalls = 0,
  builds = 0,
  broken = false,
  chain = null,
  height = 1,
  submitted = 0
await p.route("**/api/history/**", (r) =>
  r.fulfill({ json: { complete24h: true, fills: [], asOf: 1 } })
)
await p.route("**/api/quote**", (r) => {
  const req = r.request().postDataJSON()
  const q = { ...built.quote }
  if (broken) return r.fulfill({ status: 503, json: { error: "Offline" } })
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
  return r.fulfill({ json: built })
})
await p.route("https://api.devnet.solana.com/**", (r) => {
  const { method } = r.request().postDataJSON()
  if (method === "sendTransaction") submitted++
  if (method === "getSignatureStatuses" && chain === "offline") return r.abort()
  const result = {
    getGenesisHash: "EtWTRABZaYq6iMfeYKouRu166VU2xqa1wcaWoxPkrZBG",
    getBalance: { value: 50000000 },
    getTokenAccountsByOwner: { value: [] },
    getSignatureStatuses: { value: [chain] },
    getBlockHeight: height,
    getMultipleAccounts: { value: [{}, {}] },
  }[method]
  return r.fulfill({ json: { result } })
})
await p.goto(home + "/projects/" + drip)
const panel = p.locator(".trade-panel")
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
assert.equal(await panel.getByText(/Review buy/).count(), 0)
await p.waitForTimeout(5400)
assert(publicCalls >= 2)
broken = true
await panel.getByText(/Quote expired/).waitFor()
broken = false
await panel.getByText(/Quote expired/).click()
await panel.getByText(/Quote updated/).waitFor()
console.log("preview refresh, failure, expiration, manual retry passed")
await p.locator(".mast-actions button").first().click()
await p.getByText("ReadOnly", { exact: true }).click()
await panel.getByRole("button", { name: /Review buy/ }).click()

await panel.getByText("Confirm in wallet").waitFor()
assert(count >= 2)
assert.equal(builds, 1)
const frozen = count
await p.waitForTimeout(5600)
assert.equal(frozen, count)
console.log("fresh review frozen")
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
await restore(draft)
const warning = p.getByText(/Local metadata only/)
await warning.waitFor()
await p.reload()
await warning.waitFor()
await restore({
  ...draft,
  note: { ...draft.note, url: "https://example.org/drip" },
})
assert.equal(await warning.count(), 0)
await restore({
  ...draft,
  metadataLocalOnly: true,
  signature,
  lastValidBlockHeight: "9",
})
await warning.waitFor()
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
