# Trading and fee claims on Devnet

Current scope · 20 December 2026. TIDE is the supported parent token. Direct launches replace the artist workflow for new markets. The 80/20 split after protocol fees pays the creator and Canon respectively. Canon burns half its claim in the signed transaction. There is no cashback. The earlier workflow below remains historical. See [REEF verification](reef.md).

Run the Go service from the [README](../README.md). All four routes accept POST JSON. Send public wallet addresses only. The service returns unsigned transactions for the wallet to inspect, sign and submit. Never send a private key. Only catalog mints with the Canon v1 preset are supported.

## Quote and build

Example request to `/v1/quote` for Field Notes using the Devnet trial buyer.

```json
{
  "mint": "4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE",
  "wallet": "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq",
  "side": "buy",
  "mode": "exactIn",
  "amount": "1000000",
  "slippageBps": 50
}
```

Use a funded wallet. A buy spends lamports and receives raw token units. A sell reverses those units. Amounts and budgets are positive integer strings. Slippage defaults to 50 basis points and accepts integers from 0 to 1000.

| Mode | Amount | On-chain protection |
|---|---|---|
| exactIn (default) | Input | minimumAmountOut |
| partialFill | Maximum offered input | minimumAmountOut based on simulated fill |
| exactOut | Desired output | maximumAmountIn |

The service reads the market and routes automatically. DBC uses the pinned Go SDK and chain clock. Trading pauses between curve completion and migration. Graduated orders require the finalized migration signature in `migration` (see [trial fixture](../api/testdata/devnet.json)). Canon verifies the original locked positions and owners. DAMM v2 uses Go instruction builders based on the Meteora IDL and Devnet simulation. DAMM exactOut also requires `budget` in input units. The final maximum cannot exceed that budget. Leave budget out in every other case.

The response includes `quoteId`, `expiresAt` and `quote`. Show the venue, pool, amountIn, amountOut, slippage limit, distributableFeeLamports, protocolFeeLamports, networkFeeLamports and ataRentLamports. Temporary wrapped SOL accounts can require additional upfront funds. Preserve string precision.

Within ten seconds POST the following to `/v1/buy` or `/v1/sell` on the same API instance. Use the original wallet and returned ID.

```json
{"wallet":"2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq","quoteId":"REPLACE_WITH_QUOTE_ID"}
```

The server simulates the cached message again. The response contains `quote`, base64 `unsignedTransaction`, `signers` and `lastValidBlockHeight`. Verify the wallet, program instructions, limits and blockhash validity before signing. The quote deadline applies to retrieval. The transaction remains valid until blockhash expiry and execution prices can change within its limits. If submission is uncertain, check the signature before retrying.

## Claim fees

POST to `/v1/fees/claim` for a direct unsigned build with the same response shape.

```json
{
  "mint":"4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE",
  "wallet":"7yzgiPKtttSLWuP7bHqVgh4pTprqEyGg2VfN9mpWEVBR",
  "role":"artist",
  "source":"dbc"
}
```

Use builder for the pool creator or artist for the partner. Only the matching wallet can sign and receive funds. Use dbc for outstanding curve fees, including after migration. Use damm plus migration for the locked position. No alternate receiver is accepted. Compare gross quote.amountOut against network fees and new token account rent before signing. First claims can reduce available SOL. The example returns 422 when fees have already been collected.

## Errors and checks

400 indicates malformed input or unknown fields. 409 requires a new quote. 422 indicates an invalid order, failed verification or simulation, or no payout. 429 indicates the 1,024-entry quote cache is full. 503 indicates unavailable Devnet state.

From api/ run this unsigned check while Field Notes is active.

```sh
SOLANA_RPC_URL=https://api.devnet.solana.com CANON_HTTP_STEP=threshold go test -count=1 -v -run '^TestDevnetHTTP$' ./cmd/api
```

The [signed trial](devnet.md) used the same loopback handlers with CANON_VENUE set to dbc or damm. TestDevnetHTTP uses local trial keys via SOLANA_KEYPAIR_PATH and CANON_TRIAL_KEYS for the other steps. Steps buy, sell, exactOut, sellOut, partialFill, builder and artist submit real Devnet transactions. The fund step tops up test wallets. Do not replay completed steps. Preview, wrong and empty checks use the lowercase step names preview, wrong and empty and submit nothing.
