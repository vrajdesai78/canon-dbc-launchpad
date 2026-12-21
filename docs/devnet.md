# Canon v1 • 18 December 2026 Devnet trial

Current scope · 20 December 2026. TIDE is the supported parent token. Direct launches replace the artist workflow for new markets. The 80/20 split after protocol fees pays the creator and Canon respectively. Canon burns half its claim in the signed transaction. There is no cashback. The earlier workflow below remains historical. See [REEF verification](reef.md).

All six signatures finalized with no errors (status query slot 534455493). The [public inputs](../api/testdata/devnet.json) can be submitted to the inspection endpoint. Separate artist, builder and buyer wallets. Buyer 2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq. [Pool](https://explorer.solana.com/address/GXsJeuV2xps7MBdr9ee5wGGqbiyzAaAwwDe6oAcutpjT?cluster=devnet).

| Operation | Slot | Network fee (lamports) |
| --- | --- | ---: |
| [Create config](https://explorer.solana.com/tx/31Td9HdTPis9MsyCPjxjNNuT5AdLhrCMTtGJYJmrkE4pSZv7PhrrtVqA9d2GiszUksoKuTe6j2iVo92fm4iaT6u7?cluster=devnet) | 534455404 | 10,000 |
| [Create pool](https://explorer.solana.com/tx/2tF4upY2FjpnNghtk9bhSTiuVQbyDdk6z6LWK9HW7eV1N8kb7tKbbZyFQkzj58smz3Lz6AzVSPMfxUqNM4RCUqCi?cluster=devnet) | 534455416 | 10,000 |
| [Fund test wallets](https://explorer.solana.com/tx/35VFs4snKxGSK4sY8xHWZ4BAqnYQGvmcNw7nTi7UNk6ANhbzwBS2XuHtEWrpneieULEPi7DHMJDBPcB4Mf7qYsSx?cluster=devnet) | 534455426 | 5,000 |
| [Exact-in buy](https://explorer.solana.com/tx/3TFdAgkY17CSBk9fd6jHzCyXpRc5rFxBw3vDL8Mt8ae1jay125Z9f7S2E439knqWJvCEkCyTtuSTtQsyhHB7tgkt?cluster=devnet) | 534455436 | 5,000 |
| [Builder claim](https://explorer.solana.com/tx/2aqacH4G8qt2KJectPNVX4ykUxeZC8hv9SaUUjzSZMx4Y8Cn6Vw9EMiaipVJCtBp6AJfkn3ZuH8hwKYYw5bRpoGS?cluster=devnet) | 534455446 | 5,000 |
| [Artist claim](https://explorer.solana.com/tx/3WHZCh643Vxv6sEwpq46wFAeRf6SHeSEvPduHCE88r4VE8U2v24jZRDvcfEQ2K97y4xR7oD6EQiWPXcaYsMT5Xh5?cluster=devnet) | 534455457 | 5,000 |

The v1 preset passed without changes. SPL supply 100,000 CANON at six decimals. Confirmed absent mint and freeze authorities, immutable Metaplex metadata (trial URI empty), vault mints and authority. Curve allocation 74,999,999,908 base units plus 25,000,000,092 migration base units equals issued supply. The artist is the configured leftover receiver. Actual post-migration leftovers remain unknown.

10,000,000 lamports in, 18,593,489,108 base units quoted and received, minimum 18,500,521,662. Next sqrt price matched. Reserve 9,900,000 of 100,000,000 lamports. Flat 1% fee produced 100,000 lamports, of which 20,000 accrued to the protocol. Builder received 64,000 and artist received 16,000. Each payout and the buy reconciled after separate 754,475 lamport ATA rent and 5,000 lamport network fee per transaction. This small trial cost each claimant more in initial account rent than the gross payout. Claims left lifetime metrics unchanged and both role balances zero. Wrong-role claim attempts were rejected by the SDK before signing.

This verifies configured permanent migration allocations (80% builder, 20% artist), not actual DAMM positions. At that stage there was no migration, sale, artist approval, content delivery or on-chain unauthorized-claim attempt. The API smoke check read the same pool after claims, rejected swapped roles and returned unsigned transaction envelopes with the expected signer pairs. No repeat launch.

## Graduation and finalized position evidence

[Funding](https://explorer.solana.com/tx/MPUwHZR8Usnm3XfLQungwX3JpHaycGLwQkVtUryfnSxkP4ffHn2f1spnjGkv91ZFWaJAJB8fdNQBx8vVqNeoEeu?cluster=devnet) · [Final buy](https://explorer.solana.com/tx/3jz76Psuk4wPG3jv37MoBGUmWkhi1aRAKCTEmiXdBsst93rpvov3opqQ2WxM7ba8CP3ZWWbthKWaPDZKw9XcD4bR?cluster=devnet) · [Migration](https://explorer.solana.com/tx/42oQKDiVyUHEaERbTfGPkoMTM5oFahhKzUukMrWK8zpfGZV8RaBEPDMTwCs6q2qFGrijpDGcgwYFywvSLQfr43UR?cluster=devnet) · [DAMM v2 pool](https://explorer.solana.com/address/26XmjKztwkTUHeicEjSeixahjTepxbB4NsMQQ85emYyw?cluster=devnet)

The first buy simulation rejected insufficient temporary WSOL rent before submission. With a reduced 91,100,000 lamport budget the SDK partial fill spent exactly 91,010,102 and delivered 56,406,510,799 CANON base units at slot 534458548. The actual pool deltas, next price and fees matched the quote. Reserve reached 100,000,000 lamports. Protocol fee 182,020, builder 582,465 and artist 145,617 lamports on that fill. Those new role fees were not claimed.

MigrateToDammV2 finalized at slot 534458556. The Go verifier read the finalized migration instruction, checked the DBC source and derived DAMM destination, verified the NFT account owners and matched position PDAs to both mint signers. At finalized slot 534459051 the pool total and permanent lock counter both equaled 29108529724041892683391270390 raw liquidity units.

| Position | NFT holder | Permanent liquidity | Share | Unlocked | Vested |
| --- | --- | ---: | ---: | ---: | ---: |
| [Builder](https://explorer.solana.com/address/6D9HJn6Jo92RWVPzJ4z2w7iXmj1TYGNWf9cZjbBhgMgy?cluster=devnet) | [BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ](https://explorer.solana.com/address/4w1Z8RhFJrRTa15mKrbbrtVoZTT6RRitrnsZKNahQdpp?cluster=devnet) | 23286823779233514146713016312 | 80% | 0 | 0 |
| [Artist](https://explorer.solana.com/address/AdKzCeVmLbq5mDXixRTY4GbsqLpgbfKhM5xr7RohsEp1?cluster=devnet) | [6QG9S4ZMp65w4LvgehH4eKCvyDGBWQYRzm4k5prUe8ag](https://explorer.solana.com/address/Cq8gBCapas9xU4ecYXMGKgzncmfqiStz89tdpSrQNsvH?cluster=devnet) | 5821705944808378536678254078 | 20% | 0 | 0 |

The separate [raw snapshot](../api/testdata/damm-534458584.json) is base64 in pool, builder position, builder NFT account, artist position, artist NFT account order. Layout reference: [pinned DAMM IDL](https://github.com/MeteoraAg/dynamic-bonding-curve-sdk/blob/a13081cb03131fc12a36eb6c4ebd04235ca5824b/packages/dynamic-bonding-curve/src/idl/damm-v2/idl.json). This strict proof covers the initial pool. Later deposits, NFT transfers or layout changes may prevent a fresh match. Ownership of fee rights can change independently of permanent locks.

## DAMM v2 trading and fee claims • 18 December 2026

TestDevnetPositionFees in api/internal/launch used the existing migrated pool and three original wallets. Canon used the DBC SDK for source and configuration checks, then built DAMM v2 swap and claim_position_fee instructions with solana-go using the pinned IDL above. This is an opt-in integration test only. It adds no public trading API.

Starting at slot 534459984 both LP and protocol counters were zero. An initial sell simulation omitted WSOL cleanup and failed the payer rent check. Simulating with the close instruction included resolved it. No additional funding was needed. The executed trades used the simulated output as the on-chain minimum and matched wallet deltas exactly. Each transaction paid 10,000 lamports in network fees, including a temporary WSOL signer. Rent was recovered within the transaction.

| Action | Slot | Gross result | LP fee increase | Protocol fee increase |
| --- | ---: | --- | ---: | ---: |
| [Sell 5,000 CANON](https://explorer.solana.com/tx/5fvWDjLn2uRNSpBxDCgV87DW82Ar54bts1rnyp25eheRVAQVeQofWLDUxWwaLkLQWkaWGveMpNnnMMHg85VTv53X?cluster=devnet) | 534460091 | 0.016619448 SOL | 33323 | 8330 |
| [Buy for 0.01 SOL](https://explorer.solana.com/tx/48TNpSmepr2XmhTe7j31GATxXznrkkThzkxEqKuUuiMXmM9wmJBoKKVCSGyxk3rKBcN1fNvVNwreoZLG95LfpQrU?cluster=devnet) | 534460144 | 3,207.014143 CANON | 23999 | 5999 |
| [Developer claim](https://explorer.solana.com/tx/2EU1avcATETYtXNb9pye45nZg7a37DYcdowQY9xQAVtZDs6MbTHqaaJEdDPos6QM39k8CwwksFe9PHyee7XNiudK?cluster=devnet) | 534460198 | 45,857 lamports | 0 | 0 |
| [Artist claim](https://explorer.solana.com/tx/2k1EFySH8TVDaGvHQwLe2n9pRvQd3MuZ8NE4K6nCks4FztoywLu3yLT1JBAt7jhss8gZhtSktnihnmRCawQZo4Jx?cluster=devnet) | 534460237 | 11,464 lamports | 0 | 0 |

All four finalized without errors, checked at slot 534460255. The 57,322 LP lamports exclude 14,329 protocol lamports. Both independent payouts matched the floors of 80% and 20% respectively. The position counters summed to 57,321 with one lamport of rounding difference. Developer balance increased 35,857 and artist balance increased 1,464 after network fees. The first claim left the artist's lifetime claims at zero. These are DAMM position payouts, separate from any unpaid DBC curve fees.

The read-only audit at slot 534460303 confirmed the claimed counters and rechecked both NFT owners, zero unlocked and vested liquidity and the exact original 80/20 permanent balances. Pool permanent liquidity remained 29108529724041892683391270390. This single trial does not guarantee the same rounding across multiple accrual periods. The test's audit compares this specific cumulative snapshot and may cease to match after new trades.

## Extra Devnet pools • 18 December 2026

TestDevnetSeedProjects created two more Canon v1 markets. Each launch was a config transaction and a pool transaction. Neither pool was bought, migrated, or approved. The artist for both is 7yzgiPKtttSLWuP7bHqVgh4pTprqEyGg2VfN9mpWEVBR. The builder is the same public key as the original trial. Metadata URIs are empty. Approval remains unchecked.

| Work | Pool | Config signature | Pool signature |
| --- | --- | --- | --- |
| [Field Notes / NOTES](https://explorer.solana.com/address/6J1gtPkcCiLa2YWPKga3aLU4oGFCSck3quJ2gEXNH7Ka?cluster=devnet) | slot 534499892 | [config](https://explorer.solana.com/tx/9HctkWFuUHFC7obdrYdqBxAbKeySQJyVHq3sVks8oFPxpswVJQjUg3htSjP8DhtCUjs146mShdtwzf5qbaNSaPB?cluster=devnet) | [pool](https://explorer.solana.com/tx/3mgWFKZzPN6JdSmyikGq7jP8KdjkDTcCTwJqmUhiJahmie8dGQq2ArkVugJo7HJsaw3UarQQUY7sqQFBE3cqVAC1?cluster=devnet) |
| [Night Proof / PROOF](https://explorer.solana.com/address/4RqwAHDDWXGJf9B2Twin78pKGc3fFKSQRXicJpeyqtS1?cluster=devnet) | slot 534499907 | [config](https://explorer.solana.com/tx/2WCBbouw11t4bDbTHgJVD7Vr51cdBd7RvWrGhMv4wGS26XjkpuFzChgLto7tNxBWDjU7tWWhARYCc56bkzJyxTJL?cluster=devnet) | [pool](https://explorer.solana.com/tx/aNX9Se6AvZDCVvQP8o2VsPjEE6zNmTzAu1FQHEVgHskJi8FaLHQmPqkUm4qm9PAqTSrrJBFLoSnwRg9FgjzP7Po?cluster=devnet) |

## HTTP trading and claims on 2026-12-19

[Test procedure and API contract](trading-api.md). TestDevnetHTTP used Field Notes for DBC and the original migrated trial for DAMM v2. All 14 receipts finalized without errors. Inputs and outputs matched wallet deltas after accounting for network fees and rent. The artist DBC receipt was retrieved by signature after an RPC disconnect. Both partialFill buys consumed the full input. This run did not cross a migration threshold.

Each linked slot opens its transaction. Buys spend lamports for raw base units. Sells reverse those units. Claims show gross lamports. Distributable and protocol fees are in lamports.

| Venue | Action | In | Out | Distributable | Protocol | Slot |
|---|---|---:|---:|---:|---:|---:|
|DBC|Buy exactIn|10000000|18593489108|80000|20000|[534673837](https://explorer.solana.com/tx/3srFVHTf4cM1DB1Tz7jonej5MhaR7SkFjexZiY99AcEz4cCkPf8mcYzEyTJA4i2cvogBrzcYrRXkYsh6sasnRrzq?cluster=devnet)|
|DBC|Sell exactIn|2000000000|1236641|9994|2498|[534673852](https://explorer.solana.com/tx/5xFDMzYTRjkjRYLqjoTHh7bSciFRSX8vRBrBUBZ6V5zGioB3CExRfFBTNsb66q5fwe5uvnbE2wGW2yWTCDvqD3ho?cluster=devnet)|
|DBC|Buy exactOut|61838|100000000|496|123|[534673866](https://explorer.solana.com/tx/SasP3FkHD41MSGJ3ipUkbg4PvwiQSnz7g7GEx4dxxEhPsrhdp1fDYZELjGF6gAvRUpCvezyV8HbsjFgk87sS2bo?cluster=devnet)|
|DBC|Sell exactOut|165114045|100000|809|202|[534673880](https://explorer.solana.com/tx/34vcvZwcDMsBj9axfa1cMYj2MieR5VbTdrke51z41azY1jkGk76DsBypeGof3k58QfLHXn4YAGgzRVBZMogtjJ9y?cluster=devnet)|
|DBC|Buy partialFill|1000000|1594130814|8000|2000|[534673895](https://explorer.solana.com/tx/bswpine1xb5YA1kbBZCzjyChLbKYGb9VeAr657A397KyVfJZTPBFDAPHHt4MXYegkmC9bZodfZEFVZSbxZVyQsy?cluster=devnet)|
|DBC|Builder claim|0|79438|–|–|[534673914](https://explorer.solana.com/tx/3setsQM8BDHNbdcuNA4aAG2YyBwF6CiGZmZEH9M81gENamFM75hUbtD55M8GHVcpBpwy6ZAMyZwFW7M5BqRdij2w?cluster=devnet)|
|DBC|Artist claim|0|19861|–|–|[534673928](https://explorer.solana.com/tx/3p9zMzAvzHRuC352Khj1PVTZZmY7Gh56JGV8z64obRktwzg5ZVb2jBUJrY9ZmBqWbATrmG2zmnh98vm8ixNnUzxd?cluster=devnet)|
|DAMM|Sell exactIn|2000000000|6459286|15548|3887|[534674280](https://explorer.solana.com/tx/2sDvqGU12FBonG3bKWPgQK6zPB68we3Cb5jdmHu3Cm3KdFBCtVKWmW3FKfF4e1ZDB6xXkUHrxdRmfS598ktEVP3t?cluster=devnet)|
|DAMM|Buy exactIn|10000000|2966533026|23999|5999|[534674300](https://explorer.solana.com/tx/nSFP49dwtJR51HB7S1t9UFPrqFavrXBkucHpQa4VwFY6yV46UMoF4XSmoHrEZ6J7hVGhDfwUEMs1geuSqJbFCh1?cluster=devnet)|
|DAMM|Buy exactOut|377215|100000000|796|198|[534674455](https://explorer.solana.com/tx/txR23RQ52rJcn6LHY64BvML6ZNF3eN6t42hnb4F3SkarhPfMUeoRmfZnrQcYmUkSY5qVeWB9smACG9tGGsuHyua?cluster=devnet)|
|DAMM|Sell exactOut|26572264|100000|205|51|[534674475](https://explorer.solana.com/tx/d8q8NfgbsSjYigkLeW4msKAC2stckaBx7VnPMHGXpiir1uRMx54AKwgfKaZcSR5q2PJ8ZZzuwutHd6Fcs9fDgnL?cluster=devnet)|
|DAMM|Buy partialFill|1000000|261946129|2036|509|[534674546](https://explorer.solana.com/tx/EbfjE6rv7tzS74B8BHTSaDtN4HjnfwqZZzpgvqkCtVkwQWJ1Bt3PNMKfYTEqrcy5dZ6w6FjwB2zgrPjSBjYkWv5?cluster=devnet)|
|DAMM|Builder claim|0|34067|–|–|[534674594](https://explorer.solana.com/tx/5YpPZWPSF8s4HgZ7zPy8oTSo6ueZxyBDwrvTqAabTTJ4Tk3WX8BtPxhXvZ2tiU324kKErjZCncfWaxcfTkbzJFSn?cluster=devnet)|
|DAMM|Artist claim|0|8516|–|–|[534674623](https://explorer.solana.com/tx/5cfwnfkxCS9rrqFU58bGN5uSD4DV5yXbCtGDZntWgZFRb5p427qN6Qc1DJBCgWACEBZWQJ4VjpnojddSfTLFiRzF?cluster=devnet)|

Each transaction cost 5,000 lamports. The first DBC buy and both DBC claims each funded a new token account with 754,475 lamports. The builder and artist SOL balances fell by 680,037 and 739,614 lamports respectively despite successful payouts. The DAMM claims increased balances by 29,067 and 3,516 lamports.

DBC distributed all 99,299 lamports with per-swap rounding. DAMM accrued 42,584 LP lamports and 10,644 protocol lamports. The two payouts leave one lamport from this round. The read-only lock audit at slot 534675052 showed unchanged permanent liquidity and cumulative LP fees of 99,906, protocol fees of 24,973 and claims of 79,924 and 19,980. Two lamports remain across both rounds.

An unsigned threshold check at slot 534675333 offered 110,000,000 lamports and simulated spending 91,312,048 for 56,877,494,029 base units. The market stayed active. Both venues rejected wrong-side, wrong-wallet and expired quote builds, unauthorized claimants and empty builder claims.

## Backend contract audit on 2026-12-19

[API guide and repeatable commands](api.md) · [OpenAPI contract](../api/openapi.json)

TestPublicHTTP and TestDevnetContract reached all 12 operations. The first tightly grouped run encountered transient 503 responses. The suite now spaces independent trade and claim scenarios by nine seconds. Two full paced runs passed. TestFinalizedLocks also passed separately. No transaction was submitted during this audit.

| Devnet check | Observed result | Simulation slot |
|---|---|---:|
| Config build | 3,038,200 lamports estimated debit | 534685773 |
| Pool build with existing trial config | 15,373,725 lamports estimated debit | 534685775 |
| DBC buy | 1,000,000 lamports → 1,542,037,678 raw units | 534685817 |
| DBC sell | 10,000,000 raw units → 6,250 lamports | 534685860 |
| DAMM buy | 1,000,000 lamports → 256,661,636 raw units | 534685904 |
| DAMM sell | 10,000,000 raw units → 38,357 lamports | 534685951 |

Both original graduated trial beneficiaries could build unsigned DBC claims for 582,465 builder and 145,617 artist lamports gross. Both DAMM claim requests returned 422 for no new fees. Prior successful DAMM claim receipts are above. Catalog, inspect, lock owners, signer lists, wrong roles, missing and mismatched quote IDs and malformed bodies were checked. These amounts describe one snapshot. Future trades and claims change the results.

The OpenAPI schemas matched 73 captured HTTP response bodies including errors and 22 successful POST bodies across the runs. The TypeScript encoding example matched four captured journal entry instances and their IDs. TestStudioSignatures uses temporary keys, isolated storage and a controlled inspect result for final binding. It rejects altered metadata, mint substitution, bad signers, replays and conflicting decisions, then restores the binding on restart. This does not prove a complete live browser-wallet launch. Neither the local journal nor Devnet balances were modified by the audit.

## Silver Tide creator launch • 19 December 2026

TestCreatorDevnet used the running Go HTTP service with two distinct Devnet wallets. The Go test client signed messages and transactions locally. The API received public records and returned unsigned transactions. No browser or catalog seed edit was involved.

1. The artist published [Silver Key](https://httpbingo.org/base64/QXQgbG93IHRpZGUsIHRoZSBtb29uIGxlYXZlcyBhIHNpbHZlciBrZXkgb24gdGhlIHNhbmQu), a micro-poem with test-only remix permission. The builder proposed Silver Tide (TIDE) with fresh config and mint addresses. The artist approved. GET /v1/projects still returned only the three trials.
2. The client checked both API transaction messages against independently constructed SDK instructions, signed and simulated each, then submitted them to Devnet. Both finalized. Builder debit totaled 18,411,925 lamports including 20,000 lamports in network fees.
3. Before the final signature the market was active and unchecked at slot 534826261. The catalog contained no matching mint and no unread markets. The artist signed bind. Inspection reported approved at slot 534826312. The catalog returned exactly one match at slot 534826319.
4. After restarting the Go server, the four signed records were restored. Inspect and catalog still showed approved at slots 534826495 and 534826501. Four projects, zero unread. The journal lives in the ignored local api/studio.local.json. A different instance without that journal can inspect the on-chain pool but cannot infer artist approval.
5. Quote and unsigned buy retrieval matched on DBC at slot 534826555. A simulated 1,000,000 lamports returned 2,184,251,808 base units with a 2,173,330,548 minimum. No purchase was sent. The launch had zero initial quote reserve, 100,000 TIDE, six decimals, a 0.1 SOL migration threshold and 80/20 configured trading shares and permanent liquidity allocations. No graduation or post-migration lock proof for this mint.

| Step | Finalized slot | Builder debit (lamports) |
|---|---:|---:|
| [Configuration](https://explorer.solana.com/tx/2xaaUVtFN9H5iDrcGHhBDFrUgDpS7Sp6xvnpeNzr2WH7mR5oQ72qt7HujEdvsFhzNq49Car14xW3AqiF2UTqENsx?cluster=devnet) | 534826209 | 3,038,200 |
| [Pool](https://explorer.solana.com/tx/isaYv7Cjmyk6Tw2WxvRo6CijpSgBRJNcMCR7CaSudHFdtpyoFhtB3gwBqCvbXjQ3fw7Ume33R46PaWEjMLMRYbN?cluster=devnet) | 534826253 | 15,373,725 |

[Mint](https://explorer.solana.com/address/HCfvqQtAs7nrJ8BfaFNkaRqWMtiLiEn84qZYxB3mKL7A?cluster=devnet) · [Pool](https://explorer.solana.com/address/4DniYEMxaQKLjij6QENEqiw2heRniG8yCagCMpQuyVMe?cluster=devnet) · [Public inspection inputs](../api/testdata/silver-tide.json). The source and token metadata URLs use a public base64 echo service for the demo and depend on its availability.

| Public Studio action | Signed message ID |
|---|---|
| original | `f05752eaa106f6a363cdce23f5f38f0d0b9b03cf2bcbd7ccfb40fff000f9f803` |
| proposal | `3210a76805a4cc288b82d5d83aef5ad0f5cb006524e9773fc271037f359a42fb` |
| approve | `7492fcacb6524326efe4f1c37c1ac0a4bab38c4912167f613360c9f1f52e7e52` |
| bind | `bb5eb884ed0b572f4c8cd9a8c5c33c289ccd0cca5b7561110869fb0526d1c1f8` |

Read-only checks from api/ with the local server running require no signing keys.

```sh
curl -fsS -H 'Content-Type: application/json' --data-binary @testdata/silver-tide.json http://127.0.0.1:8080/v1/launch/inspect
curl -fsS http://127.0.0.1:8080/v1/projects
curl -fsS http://127.0.0.1:8080/v1/studio
```

The opt-in test is specific to the trial wallet pair in testdata/devnet.json. Set SOLANA_RPC_URL, SOLANA_KEYPAIR_PATH (builder), CANON_ARTIST_KEYPAIR and CANON_CREATOR_DIR (private absolute path outside the checkout). Use the same directory across steps. Run `CANON_CREATOR_STEP=verify go test -count=1 -v -run '^TestCreatorDevnet$' ./cmd/api` to reconcile the existing run using its original keys and deadline. The other steps approve, config, pool and bind perform persistent writes in that order. A fresh run directory generates new account keys. Never create a second run to retry an interrupted transaction. Check the saved signature and accounts first.

## TIDE graduation and DAMM v2 claims

On 19 December 2026, TestTideDevnet used Canon's Go handlers for quotes, trades, claims and lock proofs. The backend called the pinned SDK's MigrateToDammV2 directly. Migration has no public HTTP execution route. A status check at slot 534829702 showed all seven transactions finalized without errors.

| Action | Result | Finalized receipt |
|---|---|---|
|Fund buyer|95,961,551 lamports from builder to trial buyer|[534827344](https://explorer.solana.com/tx/4JaM74uPq4GVyjouLjh1m3ebE1VCPyjG4GLsBNRu946xScJUU6nPHhGqoTbJVZis8uMd6tHZdeGnJckPT8xjUkcM?cluster=devnet)|
|Complete curve|101,010,102 lamports → 74,999.999907 TIDE|[534827380](https://explorer.solana.com/tx/eh9SRAAhhniauwcgqUbzZ1oMcixnqxKb6ZwBFd3yHktV5MVkTouforDAjBivnkZoWn5nVhkfTjXprtzt7J71KoF?cluster=devnet)|
|Migrate to DAMM v2|12,040,250 lamports builder debit including 15,000 network fee|[534827415](https://explorer.solana.com/tx/34pYKfkjXRvkAE1TtJqwM7Vr6AbQybMARYK5VePafWoafQpS2QguvTsm6NFgiwP1MMv1L9mAyv8wv5E3spFe5uL1?cluster=devnet)|
|Sell|4,000 TIDE → 13,754,817 lamports|[534827524](https://explorer.solana.com/tx/3EJcUmXv8KjppueRDo6e6KdoBXqJHirqxxG8bHiCA1LpRoG2Uw2T5JwpcaBGCNTkVf6AhhH3Eg2as2ABbGBgAYd?cluster=devnet)|
|Buy|10,000,000 lamports → 3,007.182978 TIDE|[534827628](https://explorer.solana.com/tx/4VMs1be3HNAEgssUcZf8J5bBBZLhrtMDxuratqCDEjHwHMb7V1nxkt9rJMxgteAVwQcHW18v5NvisekGTUowCZq9?cluster=devnet)|
|Builder claim|41,263 lamports gross|[534827699](https://explorer.solana.com/tx/3Reirgg3GwzPr43a3j6o8WVgRKN1zfpxfUyFFVGLiWi9EFeS8xHC4BitUcwdunyMvvjQmEjNkxaGuEbysCwxyEGd?cluster=devnet)|
|Artist claim|10,315 lamports gross|[534827772](https://explorer.solana.com/tx/3ATUzqKpFDMGkAzLqG4Ti3u6XktwooiGxmVWeAPnN6SvpXVSJ1PCdtaQBnELwLzgwq4oZk1Ba3QvM22hfP6d7kEw?cluster=devnet)|

The buyer offered 101,100,000 lamports. The actual fill left exactly 100,000,000 in quote reserve after 808,082 distributable and 202,020 protocol lamports. The buyer also funded 754,475 lamports of token account rent. The API rejected a quote with awaiting migration between completion and migration. Before the subsequent DBC claims, the original curve still held 646,465 lamports for the builder and 161,617 for the artist.

The [DAMM v2 pool](https://explorer.solana.com/address/FS1jgnPQ53VnymmAFrywqbcBC1DLtUNsDzNDp1qdCjBh?cluster=devnet) had 29,108,529,724,041,892,683,391,270,390 raw liquidity units permanently locked. The verified position NFT holders matched the [approved wallets](../api/testdata/silver-tide.json). Snapshots at 534827424 and 534827831 matched before trading and after both claims.

| Position | Share | Permanent units | Unlocked | Vested |
|---|---:|---:|---:|---:|
| [Builder](https://explorer.solana.com/address/CKAeFEwNi3P4RrcT9RxBb4qV2X5EfrvL83v6thxNdfXc?cluster=devnet) | 80% | 23286823779233514146713016312 | 0 | 0 |
| [Artist](https://explorer.solana.com/address/5hPMEqY957mTyQfiikZBDpScFnUaNqpqXK1uvXDpXUw3?cluster=devnet) | 20% | 5821705944808378536678254078 | 0 | 0 |

Both DAMM fills matched the wallet deltas exactly. An initial buy quote returned 503 before signing. A later quote succeeded. Each swap paid a separate 5,000 lamport network fee. DAMM counters showed 51,579 LP lamports and 12,893 protocol lamports. The two gross claims equal the individually floored 80% and 20% shares. One lamport remained from rounding. Each claimant funded 754,475 lamports of first-time TIDE token account rent plus 5,000 network fee. Available SOL therefore fell by 718,212 builder and 749,160 artist lamports. Both repeat builds returned 422 for no fees. These balances are a snapshot of the first round.

The running API returned one approved, graduated TIDE entry in Explore at slot 534829647. To recheck the current lock proof from api/ without signing, use the fixture including the migration signature.

```sh
curl -fsS -H 'Content-Type: application/json' --data-binary @testdata/silver-tide.json http://127.0.0.1:8080/v1/launch/locks
```

The opt-in test in cmd/api/tide_devnet_test.go is specific to this local signed journal and these trial wallets. The fund, complete, migrate, sell, buy, builder, artist, dbc-builder and dbc-artist stages already executed. Do not replay. The audit stage is read-only and depends on first-round counters and empty claim balances. It can be rerun with SOLANA_RPC_URL set to Devnet and CANON_TIDE_STEP=audit using `go test -count=1 -v -run '^TestTideDevnet$' ./cmd/api`.

## TIDE fee reconciliation, 2026-12-19

After migration the Go API built both remaining DBC claims against the original curve. The [builder at slot 534833310](https://explorer.solana.com/tx/64zYuf2EJNoWz7GPxYSy1ZWi7LogLHRm6irA62HvSgyxkkq7h2dsU6QFx2YvmSr2X5FXYfUgnT2UdRLPaKP73QiD?cluster=devnet) received 646,465 gross and 641,465 net. The [artist at slot 534833377](https://explorer.solana.com/tx/5TqwTzwv1y58V58pVCNeEGK66KXsE4QBrsKcf3gSX7b547yPpLnHZpn75pkrourBaWEmyLm2LimeYn9VV7T8e8vR?cluster=devnet) received 161,617 gross and 156,617 net. Both transactions finalized. Neither required additional account rent.

All figures below are lamports at finalized audit slot 534833621. The builder and artist columns show gross receipts. Protocol figures represent the accrued share.

| Phase | Trading fees | Protocol | Builder | Artist | Rounding |
|---|---:|---:|---:|---:|---:|
| DBC | 1,010,102 | 202,020 | 646,465 | 161,617 | 0 |
| DAMM v2 | 64,472 | 12,893 | 41,263 | 10,315 | 1 |
| Total | 1,074,574 | 214,913 | 687,728 | 171,932 | 1 |

DBC rounds the builder amount down and assigns the balance to the artist in this fill. DAMM paid the two floored position amounts. The four finalized receipts paid 859,660 gross. Subtracting 20,000 in network fees and 1,508,950 in account rent gives a combined available SOL change of −669,290 across claims alone. The builder net was −76,747 and the artist net was −592,543. This excludes funding, launch, migration and trading transactions. Both DBC beneficiary counters were zero. Repeat claim preparations returned 422 for both wallets on both venues. The position locks were unchanged. New trading can change these balances.

## Jupiter wallet integration, 2026-12-20

Chrome used Jupiter Unified Wallet Kit 0.2.6 with two isolated Wallet Standard test adapters. The Go journal, browser profile and test accounts were separate from the regular catalog. Artist publication, proposal, approval and final mint binding produced four accepted signatures. [Paper Kite](https://explorer.solana.com/address/5CPoBL18rQNamukhMuP9CrKWeqgnBSQNh9zCjUejkXf6?cluster=devnet) appeared as approved in the test catalog only. Its example.org URI is a test placeholder.

| Action | Finalized slot |
|---|---:|
|Create configuration|[535209202](https://explorer.solana.com/tx/3UuXbHUSDuKwgov4jhAQfQpyUmLrx4cgpJm4VxGHkyPycT3BoURKSifMYnT8kPK3Mrz661imNRyxeikr4uNRx6Go?cluster=devnet)|
|Launch pool|[535209229](https://explorer.solana.com/tx/4qz2n3VHzEyDiqmnHG4jFvasLFhK41DdDAWZeyLaFfcHmPkfCY46dvX8R5ndd9PSJN8rVQGNFGbh6qxb4gvxrxu5?cluster=devnet)|
|Buy|[535209749](https://explorer.solana.com/tx/59a2QPWuiuCe5eNUdSnmXYkkPnViTbok7Hdo6L54kT4Ecn8aLrEJiXFDQNVNVVqKJVLLiwGbAb6XaYnBZHnpdnzZ?cluster=devnet)|
|Sell|[535209796](https://explorer.solana.com/tx/5k2nzXs5QdPkaSrWXVmde9VsizuqYWdoU9qYZBJQuhM5q6ovfiZLjkB8rdzmA6JB4WJk1NtzZebChiPWbHC9XZ7c?cluster=devnet)|
|Builder claim|[535209836](https://explorer.solana.com/tx/m9tumghzfJSKZMeDYmur3tszdHFBcaAa6Y3yR911raWNrCP8V6Dy2YGmy7RPzUz8ziFXq64UL6Goo6XsqZzpPmC?cluster=devnet)|
|Artist claim|[535210396](https://explorer.solana.com/tx/5pak6QZ8nmSwErVhpwZboXRZDruyYyv4mMh7UYTR8xHvUXwudxxfA7uLWdgBR1ZbjBSuhXEtHyaFfFSCjcP3DZYA?cluster=devnet)|

The client verified Solana Devnet genesis before signing and submitting. Both launch transactions retained the browser’s second signature. The test funded the builder with 0.025 test SOL and transferred 0.002 of that to the artist. The browser submitted a 0.002 SOL buy and a 100 KITE sell. The two claims paid 13,107 and 3,277 lamports gross. The artist payout was below network and account costs. Both counters returned to zero against 16,384 lifetime distributable lamports. A low-balance simulation and a temporary RPC failure both stopped before submission. Further trades may change these counters.

The picker excluded a mainnet-only adapter. A simulated incorrect genesis hash blocked connection. No mainnet transactions, real browser extension tests or mobile hardware tests were performed. This test covered the curve phase. See TIDE above for the separate DAMM v2 tests.
