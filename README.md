# Canon

[Open Canon on Solana Devnet](https://canon.vrajdesai.dev) · [Go API health](https://canonapi.vrajdesai.dev/health)

Launch and trade tokens against MET, JUP, KMNO or BONK on Solana Devnet. Explore lists parent markets. Launch accepts a token image, name, ticker and optional description. The browser checks the public metadata and artwork before the mint key and connected wallet sign one shared-config launch transaction.

[Interface guide](DESIGN.md) · [Markets and migrations](docs/markets.md) · [Go API](docs/api.md)

The current parent-v1 flow supersedes the artist walkthrough below. Historical native-quote pools and their APIs remain available. The treasury claims its share manually. Canon's claim builder includes a burn of half the quote tokens collected, rounded down. The treasury could bypass the app, so only confirmed burns count. No automatic burn service, trader incentives or custom program.

[Silver Tide creator verification](docs/devnet.md#silver-tide-creator-launch--19-december-2026) · [Read-only inspection fixture](api/testdata/silver-tide.json)

## Go launch backend

[API integration guide](docs/api.md) · [Scalar](http://127.0.0.1:8080/docs) · [OpenAPI 3.1](api/openapi.json) · [Verification evidence](docs/devnet.md)

Run from api/ with Go 1.26+ and access to Devnet. The module pins the published fork. No sibling checkout, signing key or custom program is required to run the API. Local runs listen on `127.0.0.1:8080`. A host that sets `PORT` makes the process listen on `0.0.0.0` and that port. On Railway, set the service root to `api`, set `RAILPACK_GO_BIN=api`, and set `SOLANA_RPC_URL` to a Devnet endpoint. Railpack otherwise builds the module-root `package api` from `docs.go`, and the resulting `out` file is not executable.

```sh
go mod verify
go test ./...
go vet ./...
go build ./...
SOLANA_RPC_URL=https://api.devnet.solana.com go run ./cmd/api
```

From another shell in api/:

```sh
curl -sS http://127.0.0.1:8080/health
curl -sS http://127.0.0.1:8080/v1/projects
curl -sS -H 'Content-Type: application/json' --data-binary @testdata/devnet.json http://127.0.0.1:8080/v1/launch/inspect
```

The trial has graduated. Verify its finalized DAMM v2 lock proof without any keys or spending from api/:

```sh
CANON_VERIFY_RPC=https://api.devnet.solana.com go test -v -count=1 -run TestFinalizedLocks ./internal/launch
curl -sS -H 'Content-Type: application/json' --data-binary @testdata/devnet.json http://127.0.0.1:8080/v1/launch/locks
```

The locks endpoint finds the migration transaction on chain, or accepts its signature. It allows up to 10 raw units of unlocked rounding. It checks the initial 80/20 split and both NFT owners using a finalized snapshot and a legacy SDK migration receipt. Inspect reports DBC state only. A missing proof is inconclusive.

`GET /v1/projects` inspects embedded trials and artist-bound deployments and returns the same observed fields as inspect, plus any markets it could not verify. Both catalog and inspect return approved only for the exact artist-bound deployment.

All POST /v1/launch routes take builder, artist, config and mint public keys as base58 strings. For a new launch use the parent's shared config from POST /v1/launch/target and a fresh mint signer. The fixture is for readback only.

- config builds an unsigned config transaction for the builder and new config. Listed parents already have one, so launches skip it.
- pool requires a confirmed matching config and additional name, symbol and uri fields. Builder and new mint sign. Both build routes return unsignedTransaction (base64), signers and lastValidBlockHeight. The caller simulates and submits both builds. Studio handles approvals separately.
- inspect derives the pool, checks the expected parties, token, curve, fees, metadata and vaults, then returns observed balances and configured allocations. It does not authenticate the input identities. Unverifiable requests return 422. Amounts are decimal strings.

[Finalized trial and fee reconciliation](docs/devnet.md). The opt-in integration test spends Devnet SOL. It uses a funded Solana CLI keypair as builder and creates private Devnet signers in a new directory outside Git. Keep this directory secure for recovery. Use a fresh directory per independent trial and inspect submitted signatures before retrying any interrupted run.

```sh
export SOLANA_RPC_URL=https://api.devnet.solana.com
export SOLANA_KEYPAIR_PATH="$HOME/.config/solana/id.json"
export CANON_DEVNET_RUN="$HOME/.config/solana/canon-trial-01"
go test -count=1 -v -run '^TestDevnetLaunch$' ./internal/launch
```

## Web

Run from web/ with Node 22+. The app is Next.js 16 with TypeScript, Tailwind CSS, and shadcn/ui. It does not import the Go SDK. The catalog distinguishes the three unverified trials from artist-approved listings.

```sh
npm install
npm run typecheck
npm run lint
npm run build
npm run dev:all
```

Open [Creator Studio](http://127.0.0.1:3000/studio). Use the same host throughout. On macOS and Linux, `npm run dev:all` starts the Go API if needed and checks its health before opening Next.js. To manage the processes separately, start the Go API from api/ and run `npm run dev` from web/. If Explore reports a connection refusal, check `curl http://127.0.0.1:8080/health`. Set CANON_API_URL on the Next.js server if the API is elsewhere. Use a Wallet Standard account with Devnet, message signing and transaction signing support. Jupiter Unified Wallet Kit provides discovery and connection through Canon’s wallet picker. The pinned kit registers two mobile chains by default. next.config.ts builds a Devnet-only copy in the ignored build directory and fails if the expected registration changes. Canon verifies the genesis hash before signing and submitting. The browser submits signed transactions only to the fixed Devnet RPC. Wallets limited to sign-and-send are excluded.

1. The builder opens New project, chooses artwork, enters a name and ticker, then optionally adds a description, website, X and Telegram. Canon crops a square preview and can save the draft in this browser.
2. The artist uses Publish original to sign the source URL and terms. Both participants need access to the same running Canon instance. All submitted messages and wallet addresses are public.
3. The builder selects the work, reviews the project and signs the proposal. Canon saves the image and creates the token document before requesting a signature. My activity shows the request to both wallets. Use Refresh to see new decisions. The artist can approve or decline. The seven-day window covers the launch and final review.
4. After approval the builder selects Check deployment, reviews a simulated cost and confirms configuration in their wallet. Check again after confirmation, then repeat for the pool. Keep the original browser profile and origin throughout. The two non-exportable account keys are in IndexedDB. Clearing browser storage before completing deployment requires a new proposal. Check any pending transaction on Explorer before retrying.
5. The artist checks deployment and signs final approval to list the exact mint. The Go service checks the public accounts and metadata fields. A failed or expired review cannot undo a launch. The original three trials remain unverified. Explore reads live in development. Production uses a 12-second revalidation interval. Transaction builds use fresh Devnet state.

Studio uses a single local API process and a git-ignored public journal in api/studio.local.json. Keep this file across restarts. GET /v1/studio exposes signed records. POST /v1/studio accepts the signed UTF-8 message and base58 signature. This local prototype has no private document storage, production abuse controls, automatic public IPFS pinning, purchase fulfillment or recovery for lost browser keys. Library stores bookmarks locally and filters projects by wallet. Project pages expose exact-input trading and role-specific claims. On sell, Max fills the connected wallet’s available token balance for exact-input and partial-fill orders. Newly migrated pools need no extra input. The [keeper](docs/api.md#parent-graduation-and-migration) can migrate filled curves automatically. Review the wallet simulation and transaction before confirming.

## Post-graduation trial

[Devnet trading and claim receipts](docs/devnet.md) cover both swap directions and both DAMM v2 position owners. Recheck the original trial's live accounting from api/ without signing keys. This is a snapshot-specific test, not a general fee estimator.

```sh
SOLANA_RPC_URL=https://api.devnet.solana.com CANON_AMM_STEP=audit go test -count=1 -v -run '^TestDevnetPositionFees$' ./internal/launch
```

## Token artwork

Keep api/uploads.local/ on persistent storage alongside the Studio journal. The Go service stores the normalized image and token JSON under their content IDs. A cancelled signature can leave unreferenced files. Use public artwork only. The default local mode creates ipfs:// references without publishing the files externally. Canon can read them through its own server. Public IPFS clients need both raw blocks pinned separately with their exact CIDs.

Set `CANON_METADATA_ORIGIN` on the Go API to the permanent HTTPS origin serving `/api/assets/{cid}`, for example `https://canon.vrajdesai.dev`. Use a public host without credentials, a path, query or fragment. Restart the API after changing it. The browser reads the origin from `GET /v1/metadata` at runtime. No frontend environment setting is needed. If unset, uploads are for local previews only.

The API and browser must both be able to fetch the JSON and JPEG anonymously without redirects. Allow cross-origin reads from the web app. Both check the content IDs, token name, symbol and image. The browser repeats the check at confirmation. Start over with a hosted upload if an unsigned draft uses local artwork or a previous origin.

Maintain that origin and the storage volume for the life of the token. An origin change will not rewrite previously signed proposals. Restrict upload access and apply quotas before public deployment.

## Trading API

[Quote, buy, sell and claim fees](docs/trading-api.md) on DBC and DAMM v2. The wallet signs and submits. See [finalized Devnet receipts](docs/devnet.md) for both venues.

## Catalog walkthrough

With the Go API and web server running, [Explore](http://localhost:3000/) lists DRIP, GUILD, ARMY, JPD, GUARD, YLAB, BREW and ARCADE. Each child page links to its MET, JUP, KMNO or BONK parent. [Verify MET](http://localhost:3000/verify?q=A6rFcxMCcyXELAqiP6XAVwszaUMzEJdAu4vaT4VmjVje) reads the finalized DAMM positions via the Go API. Migration receipts are prefilled for those four parents. Earlier TIDE, NOTES, PROOF, CANON, REEF, INK, LENS and ECHO markets stay on chain as historical evidence and are not listed.
