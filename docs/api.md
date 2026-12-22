# Canon Go API for the UI rebuild

## Parent token launches · parent-v1

Use the DRIP keys in the embedded catalog to inspect an existing pair. For a new launch, replace builder with the creator wallet, use the parent's shared config and generate a fresh mint signer. Keep the treasury in the legacy `artist` field and the selected parent mint in `quoteMint`. Current parents are MET, JUP, KMNO and BONK.

1. Upload a square image to POST /v1/metadata. Use its returned URI only if `localOnly` is false. Set `CANON_METADATA_ORIGIN` to the permanent public HTTPS origin on the Go API and serve the same persistent upload volume through the public app. Local uploads are previews only.
2. POST /v1/launch/target with `quoteMint` for the shared config, then POST /v1/launch/pool with that config plus name, symbol and uri. The creator and the fresh mint sign one transaction. Add `firstBuyUnits`, in raw paired-token units, to buy for the creator in that same transaction. The response then includes `firstBuy` with the exact amounts, and the transaction fails if the output would be lower.
3. POST /v1/launch/inspect then /v1/launch/list with the five keys. The latter checks the chain and lists the mint at once. Every API also finds it on chain within about a minute, whichever server launched it. No Studio approval is required.
4. GET /v1/projects returns the public catalog and later parent-v1 listings. Child pairs have independent status. Both mints have six decimals. Parent reserve, threshold, unclaimed and lifetime fee fields use Units in place of Lamports. SupplyBaseUnits describes issuance. Earlier TIDE, NOTES, PROOF, CANON and REEF markets are not listed.
5. POST /v1/quote then /v1/buy or /v1/sell as before. On DAMM, migration is optional. The API finds the finalized migration transaction on chain, whoever sent it, and remembers it. Trading fees use distributableFeeUnits and protocolFeeUnits. Rent and network fees remain lamports. POST /v1/launch/locks accepts the five keys and returns the migration signature. It requires zero vested liquidity and at most 10 raw units unlocked, because integer rounding at migration can leave one unit out of the creator lock. The partner receives floor(total / 5) raw units.
6. POST /v1/fees/claim accepts mint, wallet, role (builder or treasury), source (dbc or damm) and migration for DAMM. Treasury amountOut is gross. Subtract burnUnits, default zero, for the wallet credit. The treasury must sign the claim and burn. Recheck finalized receipts. The frontend lists finalized burn receipts by child mint. New markets have none until a verified claim is recorded.

## Interactive reference

Run the Go server and open [Scalar](http://127.0.0.1:8080/docs). The binary embeds [the OpenAPI document](http://127.0.0.1:8080/openapi.json). Rebuild after changing the contract. The UI loads a pinned, integrity-checked Scalar bundle from jsDelivr. The JSON endpoint works without the CDN. The client sends requests to this server. Studio and metadata writes persist locally.

## Estimating and reviewing a trade

Without a wallet, POST to `/v1/quote/preview` with the same order fields as `/v1/quote`, omitting wallet. Only DBC is available. Graduated markets return 422 because their exact amounts require wallet simulation. An estimate has no quote ID or transaction and excludes account rent, network fees and wallet balance checks.

```sh
curl -sS http://127.0.0.1:8080/v1/quote/preview -H 'Content-Type: application/json' -d '{"mint":"FkoymzFxBRv9mX2pPwL3HpGe4639mQG9i9qqspWGkwgr","side":"buy","mode":"exactIn","amount":"1000000"}'
```

Amounts are strings of raw units. For exactIn the request specifies input, for exactOut it specifies desired output, and for partialFill it caps input. The original amount is returned as requestedAmount. Check minimumAmountOut or, for exactOut, maximumAmountIn. A DAMM exactOut order also needs an input budget. Price impact is the absolute deviation of the fee-inclusive execution price from the pre-trade spot, truncated to whole basis points. Treat null or absent values as unavailable.

The browser reads the pool account from the public Devnet RPC every five seconds, using the visitor's own allowance. It asks this API for a new quote only when the pool changes, when that read fails, or once a minute. Quotes include network fee and account rent once a wallet is connected. One click requests the protected transaction for the quote on screen and opens the wallet. If that quote has lapsed, the browser fetches a fresh one and continues only when input, limits and network costs are no worse. Otherwise it shows the new amounts and waits for another click. When an exactIn buy is larger than what is left on the curve, the API returns 422 and the browser shows the approximate amount left with an option to switch to partialFill. A partialFill buy can spend up to its full amount if others sell before it lands. The API retains at most 1,024 pending and completed quotes. Completed entries expire after ten seconds. A signed transaction has a separate lastValidBlockHeight. The browser saves its signature and height before broadcast, waits for finalized success and never resubmits automatically. Check Explorer before clearing a legacy pending signature.

## Process limits

The Go listener binds to `127.0.0.1:8080` unless `PORT` is set. With `PORT`, it listens on `0.0.0.0` and that port so a host proxy can reach the process. POSTs share a fixed minute window per direct peer (CANON_POST_RATE_LIMIT, default 30) and CANON_MAX_IN_FLIGHT_POSTS (default 8). A 429 includes Retry-After in seconds. The Next.js proxy shares one bucket across users. Forwarded headers do not change peer identity. These limits are per process. At startup the API waits up to three minutes for the RPC, with increasing pauses, and exits at once if it is not Devnet. CANON_SHUTDOWN_TIMEOUT accepts a Go duration (default 25s). Logs include method, route template, status, elapsed time and category.

## Market data

The supported quote mints are listed in [market evidence](markets.md). Reads that arrive together share one getMultipleAccounts call, so the whole list usually costs one request. GET /v1/projects caches each successful market snapshot with stats for up to 25 seconds. POST /v1/launch/inspect reads directly. Both expose optional stats. The active pool sets price in quote per base. Estimated float excludes unsold curve inventory and includes LP inventory after migration. Estimated market cap and FDV multiply price by float and current supply respectively. Liquidity values both reserves in quote units. Values are decimal strings. Never use these indicative values as swap limits.

`/v1/live` is a WebSocket. The API follows listed pools over its own Solana socket at confirmed commitment and tells browsers which market to reread. Messages carry no figures. Browsers connect to the API host directly and keep their timers as a fallback. `CANON_MAX_LISTENERS` caps connections, 500 by default. Unlisted markets still rely on the timers. The same feed writes `curve filled`, `curve still waiting for migration` and `curve migrated` to the API log. The last names the wallet that migrated and whether it was Canon's keeper.

GET /v1/history/{mint} checks the latest 12 finalized pool signatures per venue. Each fill represents opposing net vault movements within a transaction. Price is quote divided by base, using whole tokens. Payer is the transaction fee payer and may differ from the trader. Timestamps use Unix seconds. Only sum quote amounts since asOf minus 86400 when complete24h is true. Coverage is bounded and can be partial during rate limiting. Responses cache for 10 seconds. A manual refresh with `?refresh=1` can bypass entries older than three seconds. Each fill includes an estimatedMarketCap using the execution price and original issuance, less the post-trade base vault balance during bonding. Graduated estimates include pool inventory and ignore later burns. Unknown mints return 404 and unavailable history returns 503.

## Legacy workflow and shared routes

[OpenAPI 3.1 contract](../api/openapi.json) · [Trading examples](trading-api.md) · [Devnet evidence](devnet.md)

Use the contract to generate client types. This document covers ordering, wallet responsibilities and the decisions a screen needs to make. The live Go mux has **21 operations on 19 paths**. It runs locally on Solana Devnet.

## Start and connect

From `api/` with Go 1.26 or later, run the following.

```sh
export SOLANA_RPC_URL=https://api.devnet.solana.com
go run ./cmd/api
```

The server checks the Devnet genesis hash at startup, then listens on `http://127.0.0.1:8080`. Set `SOLANA_RPC_URL` to a Devnet endpoint. When `PORT` is set, the same process listens on `0.0.0.0:$PORT` instead. Keep credentials in server-side environment variables. Use a same-origin server proxy for browser requests. Only immutable assets allow cross-origin reads. The current Next.js proxy handles Studio, launch and trading routes, while server components fetch the catalog directly. The paths below are the Go routes, independent of that proxy.

* Send one JSON object per POST with `Content-Type: application/json`, at most 4,096 bytes including escaping except for the 2 MiB metadata route. Unknown fields, malformed values and trailing objects fail. Use the lower camel case field names in the contract.
* Public keys and signatures use base58. Transaction bytes use standard base64. Raw amounts, lamports, slots and block heights use decimal strings. Preserve them as strings or BigInt. Percentages, decimals and slippage basis points are JSON numbers. One SOL is 1,000,000,000 lamports.
* API success is HTTP 200. Except for immutable assets, application responses use JSON and `Cache-Control: no-store`. A successful build provides bytes for a wallet. It does not imply a signature, submission or confirmation.
* No API login or bearer token is required. Reads are public. Studio writes require a signed message. The API never needs wallet secrets. A public wallet field alone proves no control of that address.

## Endpoint map

| Method | Path | Client action | Success schema |
|---|---|---|---|
| GET | `/v1/metadata` | Read the trusted HTTPS origin for new launches | `{origin}` |
| POST | `/v1/metadata` | Save token artwork and generate the document | MetadataResult |
| GET | `/v1/assets/{cid}` | Read immutable JPEG or JSON by content ID | Bytes |
| GET | `/health` | Check server identity and liveness | Health |
| GET | `/v1/projects` | Load Explore or match a mint or curve pool | Catalog |
| GET | `/v1/studio` | Load originals, proposals and decisions | Journal |
| POST | `/v1/studio` | Submit one signed public message | Journal |
| POST | `/v1/launch/target` | Read the 1,000 quote-token graduation amount | Target |
| POST | `/v1/launch/config` | Build a config for an operator or a legacy native pair | Deployment |
| POST | `/v1/launch/pool` | Build the launch transaction on a confirmed config | Deployment |
| POST | `/v1/launch/inspect` | Verify a known deployment | Project |
| POST | `/v1/launch/locks` | Verify finalized migration and position locks | Locks |
| GET | `/v1/history/{mint}` | Read finalized fills | History |
| GET | `/v1/live` | Follow market changes over a WebSocket | `{type,mint}` messages |
| POST | `/v1/launch/list` | Register a verified child market | Mint |
| POST | `/v1/quote/preview` | Get a DBC estimate without a wallet | PublicQuote |
| POST | `/v1/quote` | Simulate a wallet-specific order | Quote |
| POST | `/v1/buy` | Retrieve the protected buy | Prepared |
| POST | `/v1/sell` | Retrieve the protected sell | Prepared |
| POST | `/v1/fees/claim` | Simulate and build a claim for one role and venue | Prepared |

## Token creation

POST /v1/metadata accepts name, symbol, image (base64 square JPEG or PNG up to 1024 pixels per side) and optional description, website, twitter and telegram. Use HTTPS for links. The browser accepts PNG, JPEG or WebP up to 5 MB and center-crops to at most 768 pixels before submission. A valid response includes uri, image and localOnly. Send uri unchanged as the proposal URL and the eventual launch URI. No wallet signature is needed for the upload. Check the artist’s signed approval before launch. Uploads are bounded to 4096 stored files per instance and should be treated as public.

The Go server serves re-encoded JPEG and JSON from uploads.local/. The web proxy maps /api/assets/{cid} to /v1/assets/{cid}. Local-only mode computes raw CIDv1 SHA-256 addresses. It does not pin them to IPFS. Configure CANON_METADATA_ORIGIN for public HTTPS serving as described in the README.

## Explore and project detail

```sh
api=http://127.0.0.1:8080
curl -fsS "$api/health"
curl -fsS "$api/v1/projects"
curl -fsS "$api/v1/studio"
for step in inspect locks; do
  curl -fsS -H 'Content-Type: application/json' --data-binary @testdata/devnet.json "$api/v1/launch/$step"
done
```

Health returns `{"network":"devnet","preset":"canon-v1"}`. It does not perform a new RPC check. The catalog returns `{network,projects,unread}`. An unread entry has `mint` and `error`. A 200 may contain partial results. Keep unavailable markets distinct from an empty catalog. The embedded MET, JUP, KMNO and BONK parents are public with `approval: "unchecked"`. Child listings are independent parent-v1 markets. The catalog has no pagination or server-side search.

The catalog and inspect use the same Project schema. Match the full mint, never the symbol alone. Show `approved` only for an exact recorded market binding. This describes the artist wallet signature, not copyright verification. `pool` always identifies the original DBC account. The graduated destination comes from locks or the current trade preview.

| status | Trading action |
|---|---|
| active | Quote on DBC. Progress uses quoteReserveLamports / thresholdLamports. |
| awaiting-migration | Pause swaps. The backend does not expose a migration execution endpoint. |
| graduated | Supply the finalized migration transaction signature to quote on DAMM v2. |

Configured lock percentages describe the preset. Inspect always reports `positionLocks: "unverified"`. Show observed locks only after the locks endpoint succeeds. Its response includes the DAMM pool, finalized slot, migration slot and each position’s owner, position address, NFT mint/account and raw permanent, unlocked and vested liquidity. It supports the original Canon v1 migration layout and ownership pattern. Unexpected position changes make verification inconclusive. The signature is an external input. [testdata/devnet.json](../api/testdata/devnet.json) provides it for the original trial. [testdata/silver-tide.json](../api/testdata/silver-tide.json) provides it for TIDE.

## Studio messages and approvals

Both Studio endpoints return the complete ordered array of `{id,message,signature}`. The entry ID is the lowercase SHA-256 hex digest of the complete UTF-8 message. Each POST takes `{message,signature}`. Derive the new ID locally or match the returned message. Never assume that the last entry belongs to the current wallet. After an uncertain write, read the journal and check the ID before retrying.

The wallet signs the exact bytes below via Solana message signing. This step spends no SOL. All fields after the prefix are strings. Preserve the order, two spaces of indentation, LF line endings and no trailing newline. The server checks the signature against `wallet`, requires the exact canonical JSON emitted by Go and verifies the parent chain. The code below implements the client encoding for plain string values.

```ts
const prefix = "Canon v1 • Solana Devnet • Public record • 80% builder / 20% artist\n"
const fields = [
  "action", "wallet", "parent", "title", "details", "url",
  "symbol", "config", "mint", "deadline"
] as const

function studioMessage(note: Record<typeof fields[number], string>) {
  const body = JSON.stringify(note, [...fields], 2).replace(
    /[<>&\u2028\u2029]/g,
    c => "\\u" + c.charCodeAt(0).toString(16).padStart(4, "0")
  )
  return prefix + body
}
// Sign new TextEncoder().encode(studioMessage(note)).
// POST the original string and the base58 encoding of the 64 signature bytes.
```

| action | Signing wallet | parent | Other fields |
|---|---|---|---|
| original | Artist | Empty string | Title up to 120 UTF-8 bytes, terms in details, public HTTPS source URL. Set symbol, config, mint and deadline to empty strings. |
| proposal | Distinct builder | Original ID | Token title up to 32 bytes, proposal details, generated IPFS CID or HTTPS metadata URL, 1–10 uppercase letters or digits for symbol, fresh config and mint public keys, RFC3339 deadline. |
| approve or decline | Original artist | Proposal ID | Copy all other fields from the proposal byte-for-byte. A decision closes that proposal. |
| bind | Original artist | Approval ID | Copy the same proposal fields. After inspecting the deployment the server checks the name, symbol, URI, parties and preset before listing. |

URLs may be up to 200 bytes without embedded credentials. Titles and details must be nonblank. Details may be up to 2,400 UTF-8 bytes. The outer 4,096-byte request cap still applies. Proposals need a future deadline within eight days. The current app uses seven days. Complete approval and binding before the deadline. A signed approval authorizes the launch workflow but does not list the project. Rejection or expiry before binding prevents listing. A new request requires new config and mint keys. One original may have many proposals.

Each journal is local to one Go process running from a fixed directory. Back up `studio.local.json` before replacing the service. It contains public signed messages. It is not a multi-process database. Reopening verifies signatures and rebuilds the ordered decisions. Use a fresh inspect for current on-chain state. Messages are scoped to this Devnet format without a site-specific challenge. Do not use them as login tokens.

## Build, sign and recover a launch

The four launch routes accept the public-key tuple `{builder,artist,config,mint}`. Use four distinct nonzero on-curve keys. Generate the two fresh account keys before submitting the proposal and retain them locally until both steps confirm. Losing either key before its step may require a new proposal. Do not generate new keys when resuming an existing request.

1. Check for a current signed approval and ensure the connected account matches the builder. The unsigned builders are public utilities. Studio controls Canon listing and does not restrict independent on-chain launches.
2. POST the tuple to config. Expect `{network,unsignedTransaction,signers,lastValidBlockHeight}` with the builder as payer and the config account as the other signer. Simulate for current cost, review the instructions, partially sign with the config account, then have the builder wallet sign the same message and submit to Devnet. Preserve the signature.
3. Wait for confirmation. POST the same tuple to pool with `name`, `symbol` and `uri` from the signed proposal. It rechecks the configuration. The second signer is now the mint. Simulate, review, sign, submit and confirm again. No automatic purchase occurs.
4. POST the tuple to inspect. Check the public addresses and metadata against the exact proposal. The artist then signs bind. Refresh Studio and projects and verify the exact mint has approval set to approved.
5. Save each signature before navigating. Use Devnet RPC signature status and account data to reconcile timeouts. If a config already exists, continue with pool. If a pool exists, inspect and resume binding. Never resubmit an uncertain payment automatically. An expired blockhash needs fresh transaction bytes and new signatures. If final review fails, the deployed pool and spent rent remain on-chain.

Launch builders do not simulate or check account freshness. Both return the unsigned envelope even when signing would later fail. The wallet client must check simulation, fee payer, signer set, program IDs, account roles, transfers, network and expiration. Before issuing a pool transaction the API fetches both assets anonymously from `{origin}/api/assets/{cid}` without redirects. It requires a matching name and symbol, JSON up to 32 KiB, a decodable square JPEG up to 1 MiB and 1024 pixels per side, and matching raw SHA-256 CIDs for both files. Invalid or unreachable assets return 422. The browser reads the current origin from `GET /v1/metadata` via the web proxy and repeats these checks before wallet signing, including for resumed launches. Retry temporary failures. For unsigned local-only drafts, upload the artwork again on the hosted app. Already submitted transactions still reconcile against the chain. These checks establish availability at launch time only.

## Trading and claims

See [request examples and field-by-field trade guidance](trading-api.md). The following rules affect UI state.

* Quote with `mint, wallet, side, amount`. Optional `mode` defaults to exactIn. Also supported are partialFill and exactOut. Use positive integer strings, raw lamports for SOL and mint units for tokens. Slippage defaults to 50 bps, with 0–1000 accepted. Graduated markets require `migration`. Only DAMM exactOut requires `budget`, denominated in input units.
* Use the returned quoteId and wallet at buy or sell within ten seconds on the same process. The server re-simulates the cached bytes. A quote is wallet- and side-specific. Account changes invalidate pending UI actions. A retrieved transaction has its own blockhash lifetime.
* Prepared responses contain `quote,unsignedTransaction,signers,lastValidBlockHeight`. The wallet is the sole signer. Show `minimumAmountOut` or `maximumAmountIn` as appropriate. Keep trading fees, network cost and rent distinct. Quote price can move before execution.
* POST `mint,wallet,role,source` to fees/claim. Builder maps to DBC creator, artist to partner. Use dbc for curve fees even after graduation. Use damm with migration for position fees. Inspect counters reflect DBC only. Compare gross amountOut with networkFeeLamports and ataRentLamports before signing. The server accepts no destination override.
* The Go API has no submission, receipt polling, wallet balance, delivery, private draft or transaction-history endpoint. Use wallet/RPC capabilities or a separate service as appropriate.

## Error handling

Application failures contain `{"error":"..."}`. Launch verification failures also include `"status":"unverified"`. Treat messages as human-readable diagnostics. There are no stable error subcodes.

| HTTP | Meaning and recovery |
|---|---|
| 400 | Malformed, extra or unknown fields, invalid types, or oversized body. Fix the request. |
| 409 | Missing, expired, changed, unavailable or mismatched quote. Request a new quote and review its limits. |
| 422 | Invalid input, wrong identity, expired or duplicate record, failed proof, simulation failure or no payout. Launch routes also map upstream verification failures here. Reconcile before retrying. |
| 429 | 1,024 open quotes. Wait for expiration before requesting another. |
| 500 | Catalog unreadable. Show unavailable state. |
| 503 | Upstream or storage unavailable. Retry reads with backoff. For Studio writes, check the journal first. |

Unknown paths and unsupported methods can return plain-text 404/405. An unknown single launch step matches the launch handler and returns 422. Never assume every non-200 body is JSON.

## Reproduce verification without spending SOL

Run from `api/`. No local wallet keypair is needed. The public Devnet test waits between scenarios to reduce rate-limit errors.

```sh
go mod verify
go test -race -count=1 ./...
go vet ./...
go build ./...
CANON_VERIFY_RPC=https://api.devnet.solana.com go test -count=1 -v \
  -run '^(TestPublicHTTP|TestDevnetContract|TestFinalizedLocks)$' -p 1 ./...
```

TestPublicHTTP uses a temporary journal and ephemeral signing key. TestDevnetContract exercises the real Go handlers with public addresses, independent launch simulations and current market conditions. The fixture assumes the trial wallet still holds tokens and SOL, the first catalog market is active, and the graduated trial has unclaimed DBC fees and empty DAMM claims. If that state changes, reconcile it against the receipts before updating assertions. TestStudioSignatures uses a controlled deployment snapshot for binding and restart tests. Other opt-in signed trials in the repository can spend test SOL. They are excluded by the command above.

Set `CANON_CONTRACT_CAPTURE` to an existing private temporary directory to write individual HTTP samples during these tests. Samples can include signed public records and expiring unsigned messages. Do not commit them.

## Verification

From `api/`, run `go test -race -count=1 ./...`, `go vet ./...`, `go build ./...` and `go mod verify`. For unsigned live checks, set `CANON_VERIFY_RPC` to a Solana Devnet endpoint. Run `go test ./cmd/api -count=1 -v -run '^TestDevnetContract$'` and `go test ./cmd/api -count=1 -v -run '^TestDevnetEstimateParity$'` separately. These depend on the seeded wallet balances, outstanding fees and public RPC capacity. The DRIP partial buy offers 1,100 MET in simulation only.

With the local frontend and API running, use `node web/scripts/check-trading.mjs` from the repository root. This optional browser test uses Chrome and an existing Playwright Core installation. Set `PLAYWRIGHT_CORE` to its absolute module entry point if it is outside the project. It uses a read-only adapter, captured API examples and controlled confirmation statuses. It never requests a real wallet signature.

### Parent graduation and migration

New MET, JUP, KMNO and BONK pairs graduate at 1,000 quote tokens
(1,000,000,000 raw units). Existing curves retain their stored threshold.
POST /v1/launch/target with `quoteMint` returns that amount and the shared
config. Launch review shows the amount in the paired token.

### Shared configs and listing

Each listed parent has one immutable DBC config in `internal/launch/parents.json`.
Every launch reuses it, so the API lists new markets with one program query per
parent and rebuilds each pool address before trusting it. A failed query keeps
the last list. Earlier markets on their own configs stay in `catalog.json`.
Anyone can launch on a shared config outside Canon, but only with its fees,
target and locks. Set CANON_HIDDEN_MINTS to a comma-separated list to keep mints
off the public list.

| Parent | Shared config |
| --- | --- |
| MET | `CwEhRfWbvFLYBF2fyVEdWzr5xSCBy8k4hoy1dCe5w6nC` |
| JUP | `9mwbvkGkgPv6HJzNv89vYQUwGagsy68yHFYLJAaUT6Js` |
| KMNO | `4xLyCs4fZECB4Z9NQ6oGqZn8Nqq247zM67xBskVQjDoK` |
| BONK | `3XP9cajiGbek5JmBB5HWiVspD9CbLctoq9JyaPcVSceP` |

### Unlisted parents

The site lists markets for the parents above. The API accepts any other parent
that is a standard SPL token with 5 to 9 decimals, some supply and no freeze
authority. Token-2022 is not supported.

1. POST /v1/launch/target with `quoteMint`, and `targetUnits` for 1,000, 10,000,
   100,000 or 1,000,000 whole tokens. The default is 1,000.
2. If the reply has no `config`, POST /v1/launch/config with a fresh config signer.
   Later launches with the same parent and target reuse it.
3. POST /v1/launch/pool on that config.

The market then opens at /projects/{mint} and GET /v1/projects/{mint}, with
`listed` false. It does not appear on the home page. A parent whose own ticker is
unusable, or copies a listed parent, is shown by its address. The keeper never
migrates these with `-auto`. Name the mint with `-execute`.

`api/scripts/test-any-parent.sh` runs four such markets through launch, trades,
migration, DAMM trades, claims and burns on a private local validator.


Run the keeper from api/ with SOLANA_RPC_URL set to Devnet.

```sh
go run ./cmd/keeper -once                     # read-only scan
CANON_KEEPER_KEYPAIR=/path/payer.json go run ./cmd/keeper -auto
```

`-auto` migrates every listed pair that has filled its curve and uses the
standard 1,000-token target. Older targets need `-execute MINT1,MINT2`.
Without either flag it never signs. `-max-spend` caps the lamports one process
may spend, 0.1 SOL by default. A BMAS simulation cost 0.01204 SOL.

The keeper follows listed pools over a websocket and checks a market as soon as it
changes, so a filled curve does not wait for the next scan. The scan still runs
after every 20 seconds of rest and covers anything the socket misses. Both use the
same selection, spending cap and receipts. `-once` does not open a socket.

| Variable | Use |
| --- | --- |
| CANON_KEEPER_KEYPAIR | Path to a dedicated Devnet keypair, or its JSON array as a host secret |
| CANON_API_URL | Read the market list from a running API. Unset reads studio.local.json |

Each scan verifies the pool on chain, simulates the signed transaction and
stores its signature and expiry in .keeper/<DBC pool> before sending. A retry
happens only when the signature is absent after its last valid block height is
finalized and the pool is still unmigrated. A transaction that failed on chain
stops for a manual check. Run one instance. Keep .keeper on persistent storage
where possible. Losing it cannot migrate a pool twice, but can cost an extra
network fee. The spending limit resets when the process restarts.

The migration payer gains no position, fee or claim rights. It pays account
rent and the network fee. Burns stay separate, as below.

### Automatic burns

```sh
go run ./cmd/keeper -burn -dry-run -once      # reports claims, needs no key
CANON_TREASURY_KEYPAIR=/path/treasury.json go run ./cmd/keeper -burn
```

Once a day `-burn` claims Canon's fees on each listed pair, from the curve and
from DAMM v2, and burns half in the same transaction. The other half stays in the
treasury. It refuses to run with `-auto` or `-execute`, so run it as its own
service and keep the treasury key away from migration. The key must be the
treasury fixed in the configs. Unlisted parents are never claimed.

| Flag | Default |
| --- | --- |
| `-every` | 24h, or 10 minutes after a failed pass |
| `-min-claim` | 1 whole quote token |
| `-burn-spend` | 20,000,000 lamports a day, reset on restart |

An unclear claim is not repeated until its signature can no longer land. The
burn is Canon's policy, not enforced by the program. Whoever holds the treasury
key could claim without burning. Use Devnet only. GET /v1/projects returns
`burns` read from finalized treasury transactions, whoever sent them.

[Meteora's keeper](https://github.com/MeteoraAg/docs/blob/main/developer-guides/dbc/index.mdx#migration-keeper)
covers selected mainnet mints and thresholds. Custom quote mints need separate
coverage. Mainnet would require a separate deployment, reviewed mint and
config allowlists, protected signing, spend limits, shared durable receipts,
external migration discovery and alerting. This command checks Devnet genesis.
