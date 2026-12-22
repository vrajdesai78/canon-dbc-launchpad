# API guide

The [live reference](https://canonapi.vrajdesai.dev/docs) and [openapi.json](../api/openapi.json) list every field. This page covers the order of calls and the settings.

All amounts are strings of raw units. The API returns unsigned transactions and never accepts a private key.

## Launch

1. `POST /v1/metadata` with a square image, name and symbol. Use the returned `uri` only when `localOnly` is false.
2. `POST /v1/launch/target` with `quoteMint`, and `targetUnits` for 1,000, 5,000 or 10,000 whole tokens. It returns the shared `config` for that target. The default is 1,000.
3. `POST /v1/launch/pool` with `builder`, `treasury`, `config`, a new `mint`, `quoteMint`, `name`, `symbol` and `uri`. Add `firstBuyUnits` to buy in the same transaction. The response then has `firstBuy` with the exact amounts, and the transaction fails if it would receive less.
4. Sign with the creator and the new mint, then send.
5. `POST /v1/launch/list` with the same keys to show it at once. The API also finds new pools on chain by itself.

Before step 3 returns, the API downloads the metadata and image from `CANON_METADATA_ORIGIN` and checks their contents against the request.

## Trade

1. `POST /v1/quote` with `mint`, `wallet`, `side`, `mode`, `amount` and `slippageBps`. It simulates the trade and returns a `quoteId`, valid for ten seconds.
2. `POST /v1/buy` or `/v1/sell` with `wallet` and `quoteId` for the unsigned transaction.

| Mode | `amount` is | Protected by |
| --- | --- | --- |
| `exactIn` | What you spend | `minimumAmountOut` |
| `exactOut` | What you receive | `maximumAmountIn` |
| `partialFill` | The most you will spend | `minimumAmountOut` |

`POST /v1/quote/preview` takes the same order without a wallet. It works while the token is on its curve. After graduation, quotes need a wallet, and `exactOut` also needs a `budget`.

`POST /v1/fees/claim` builds a claim for the `builder` or `treasury` role, from the curve (`dbc`) or the locked position (`damm`).

## Read

- `GET /v1/projects` lists every token with its price, progress and burns.
- `GET /v1/projects/{mint}` opens one, listed or not.
- `GET /v1/history/{mint}` returns the latest finalized trades.
- `GET /v1/live` is a websocket. It names the token that changed, and clients read it again.

## Other quote tokens

The site offers MET, JUP, KMNO and BONK. The API also accepts any standard SPL token with 5 to 9 decimals, some supply and no freeze authority. Their targets are 1,000, 10,000, 100,000 or 1,000,000 whole tokens. If no `config` comes back, build one first with `POST /v1/launch/config`. These tokens open by link and stay off the home page.

## Keeper

```sh
go run ./cmd/keeper -once                       # reads only
CANON_KEEPER_KEYPAIR=payer.json go run ./cmd/keeper -auto
CANON_TREASURY_KEYPAIR=treasury.json go run ./cmd/keeper -burn
```

`-auto` migrates each listed token once it reaches its graduation target. Name tokens from before shared configs with `-execute MINT1,MINT2`. It follows pools over a websocket and scans on a timer in case a message is missed. One run spends at most 0.1 SOL unless you change `-max-spend`.

Before sending, it simulates the transaction and saves the signature in `.keeper/`. It never sends a second one until the first can no longer land.

`-burn` claims Canon's share once a day and burns half in the same transaction. Run it as a separate service, so the treasury key stays away from migration. Add `-dry-run` to see the amounts without a key.

## Settings

| Variable | Used by | Purpose |
| --- | --- | --- |
| `SOLANA_RPC_URL` | API, keeper | Devnet RPC, required |
| `CANON_METADATA_ORIGIN` | API | Public HTTPS address that serves `/api/assets/` |
| `PORT` | API | Listen on all interfaces, for hosting |
| `CANON_POST_RATE_LIMIT` | API | POST requests a minute, 30 by default |
| `CANON_MAX_LISTENERS` | API | Websocket connections, 500 by default |
| `CANON_HIDDEN_MINTS` | API | Comma-separated mints to keep off the list |
| `CANON_API_URL` | Site, keeper | Where the API runs |
| `CANON_KEEPER_KEYPAIR` | Keeper | Wallet that pays for migrations |
| `CANON_TREASURY_KEYPAIR` | Keeper | Treasury wallet, for `-burn` only |

Keep `api/uploads.local/` and `api/.keeper/` on storage that survives restarts. On Railway, set the root directory to `api` and `RAILPACK_GO_BIN` to `api` or `keeper`.
