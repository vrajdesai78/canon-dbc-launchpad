# Canon

A token launchpad for communities, live on Solana Devnet. New tokens trade against MET, JUP, KMNO or BONK instead of SOL, and part of every trading fee goes to reducing the supply of that token.

- **Site** [canon.vrajdesai.dev](https://canon.vrajdesai.dev)
- **API** [canonapi.vrajdesai.dev](https://canonapi.vrajdesai.dev/health), with a [reference](https://canonapi.vrajdesai.dev/docs)
- **SDK** [vrajdesai78/dbc-go](https://github.com/vrajdesai78/dbc-go/pull/1), the Go SDK this backend is built on

[![Watch the Canon demo](web/public/demo.jpg)](https://canon.vrajdesai.dev/demo.mp4)

[Watch the demo](https://canon.vrajdesai.dev/demo.mp4) (3:53, with captions): launch a token, fill its curve and trade it after it graduates.

## Why Canon

Most launchpads price new tokens in SOL. On Canon you pick a community token instead: MET, JUP, KMNO or BONK. Your token trades against it from the first buy.

Trading fees are paid in that token, so every launch works for the community it joins.

| Trading fees, after Meteora's share | |
| --- | --- |
| Creator | 80% |
| Burned | 10% |
| Canon | 10% |

Canon claims its 20% once a day and burns half in the same transaction. Each burn has a receipt on the token's page, and the Info page adds them up.

The four tokens on Devnet are stand-ins we minted for this project. They are not the mainnet tokens.

## Try it

1. Set a wallet to Devnet and get SOL from the [faucet](https://faucet.solana.com).
2. Open [BONK](https://canon.vrajdesai.dev/projects/3ra1Bph8S7N4y6mwk6UnfEKuJs6jm5WHZjgjnD7tepdw) and buy some with SOL.
3. Press **Launch token**, add an image, name and symbol, and pick BONK as the pair. Choose how much BONK the curve raises before it graduates. You can also buy first in the same transaction.
4. Buy and sell on the token's page. Prices update live in every open window.
5. Fill the curve. The smallest target is 1,000 BONK. Canon moves the liquidity to Meteora DAMM v2 a few seconds later, and trading continues there.

## How it works

```
browser ── Next.js ── Go API ── DBC Go SDK ── Solana Devnet
   └── signs and sends        ├── keeper: migrates filled curves
                              └── keeper -burn: claims fees and burns half
```

The Go API builds every launch, quote and trade with the SDK. It never holds a user's key. The browser checks each transaction against what the user approved, then the wallet signs it.

| Step | SDK |
| --- | --- |
| Shared pool settings | `BuildCurve`, `CreateConfig` |
| Launch, with an optional first buy | `CreatePool`, `SwapQuote`, `Swap` |
| List tokens | `GetPoolsByConfig`, `GetPool`, `GetPoolConfig` |
| Quote and trade | `GetSwapSnapshot`, `Quote`, `SwapFromSnapshot` |
| Claim fees | `ClaimCreatorTradingFee`, `ClaimPartnerTradingFee` |
| Graduate | `MigrateToDammV2` |

The SDK covers the bonding curve only, so Canon builds DAMM v2 swaps and position claims itself in [`damm.go`](api/internal/launch/damm.go).

[API guide](docs/api.md) covers the request flow, keeper and settings. [Devnet transactions](docs/devnet.md) links a full run on chain.

## Run it locally

You need Go 1.26 or later and Node.js 22 or later.

```sh
git clone https://github.com/vrajdesai78/canon-dbc-launchpad
cd canon-dbc-launchpad/web
npm ci
npm run dev:all
```

This starts the API on port 8080 and the site on [127.0.0.1:3000](http://127.0.0.1:3000). Both use the public Devnet RPC unless you set `SOLANA_RPC_URL`. No keys are needed.

Launching needs artwork at a public HTTPS address, so a local copy can trade and read but not launch until you set `CANON_METADATA_ORIGIN`.

## Tests

```sh
cd api
go test -race ./...
SOLANA_RPC_URL=https://api.devnet.solana.com ./scripts/test-any-parent.sh
```

The script needs `solana-test-validator`. It runs four markets on a private validator through launch, first buy, trades, migration, claims and burns, and checks every amount.

```sh
cd web
npm run typecheck && npm run lint && npm run build
```

## Limits

- Devnet only. The API and the browser both refuse other networks.
- Creators choose the pair and a graduation target of 1,000, 5,000 or 10,000. Every launch has 100,000 tokens and a 1% curve fee.
- The burn is Canon's policy. The program does not enforce it, which is why every burn has a receipt.
- After graduation 80% of the liquidity belongs to the creator and 20% to Canon. Both are locked for good and can only collect fees.
