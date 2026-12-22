# Parent markets · 21 December 2026

All four existing quote currencies trade against native SOL on Devnet. Select by mint. The four original child launches retain their 1,000 quote token graduation targets. New backend configurations use the [0.1 SOL simulation](api.md#parent-graduation-and-migration). The three new child metadata URLs reference local files served by Next.js. They are not hosted externally.

| Quote | Mint | Child | Creation |
|---|---|---|---|
| TIDE | HCfvqQtAs7nrJ8BfaFNkaRqWMtiLiEn84qZYxB3mKL7A | REEF | [Receipts](reef.md) |
| NOTES | 4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE | INK | [config](https://explorer.solana.com/tx/4LEJFQXnoEuwPUCejo5WE8FSveuJ37ESfenC5dcSyb3oRz2hnjfBxBtgtBub37TxAj6YVbmiEretDVDYc3TnNhzg?cluster=devnet) · [pool](https://explorer.solana.com/tx/3JhhrreQdergsyqyNFEgMvz7YrWfV5QPnp9ibj6qD6NSB9JQeiDCn5TTGVNqxsAEoJvKFNpNrbck76m79NzJuUrE?cluster=devnet) |
| PROOF | 5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD | LENS | [config](https://explorer.solana.com/tx/2KfThBcSDxemgjJBhSifYMdS4YySCZ2WjtEBbjPBmjcduMkNdudPGRVpWhrZy38x2oFCAELMSU8Wm1JKEVNL4T1K?cluster=devnet) · [pool](https://explorer.solana.com/tx/3jk7bCEXijX3iRDeiBktFwQ4ULjo1uRCwszyfbryi12DtFsxx7dzmZveNAUUq5QshHcqJQPvQqWGguLWCXVn5MnT?cluster=devnet) |
| CANON | AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5 | ECHO | [config](https://explorer.solana.com/tx/3YYyNXYKJBCYjUM6sudkiqghA3bX9yVNNd82SYNhHMuYwUnd48vxAK1MH18P8PXnJUG4WrVmuLHVB46uM5neNZyf?cluster=devnet) · [pool](https://explorer.solana.com/tx/5gqFgZvGuWgzZsxJrPsMCzExebYvQGDci1ZVRQi68Z9SnZPCRpLetMEstRfJ8sUj9j9Qj2gJRPjYmLMoLQ3s8PYm?cluster=devnet) |

The two DBC partial fills used the existing builder wallet. These are setup trades. TestGraduateParents checked the resulting DAMM v2 permanent 80/20 positions with VerifyLocks. No child purchases were made in this run.

- NOTES · [0.091312048 SOL buy](https://explorer.solana.com/tx/2qpYUZau2JKGuUUyy3LdsU3sn6KmUPukwv4Qix5Wj7BmLbBCsh17k2CFS5pUghUJTFzquttVHbJutziH3SRDkqjA?cluster=devnet) · [Migration](https://explorer.solana.com/tx/3u1KN9XaoemptDJ4EWUVewTUfa63iRq2tHUwWxgTGeY7qoAgYyqSQBB97GVVD1gEJeYt27urpN45Jkm4TsLzPstK?cluster=devnet) · Lock check at slot 535390972
- PROOF · [0.101010102 SOL buy](https://explorer.solana.com/tx/2G4oHphBnTmREEkaBdJtTzRtU8FMnL68CWZ2mBRGyFXdKmHW4ryGvGB6gt1fJqVBtMdNMqk3G9yFUNtRpKWw9Jkk?cluster=devnet) · [Migration](https://explorer.solana.com/tx/4zV8VbpgRU3FpkHyG3vpRGymvj92GqTPzuDW3pxTkascUWWhTi128GzF2Vq1sJ9985FFKDJ9yN6k1TqXgCbLecq?cluster=devnet) · Lock check at slot 535391096

## Child curve trades · 21 December 2026

TestChildTrades used the existing builder for INK and LENS and the buyer for ECHO. Each exact-input quote matched the wallet deltas. These six setup transactions represent test activity. The market cap snapshot uses the confirmed curve price and supply outside the curve.

| Market | Buy input | Bought | Sold | Sell output | Circulating | Price | Estimated cap | Slot |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| INK/NOTES | [45](https://explorer.solana.com/tx/2ruymfV2MJk1aY3gTiNX2d4DeFs38HBJbdh1XoMWv9TNZYNR9jSDSKqq12SesWcEGLL4YFR1ygqfQNC6qs8b9vwM?cluster=devnet) NOTES | 9203.700296 | [1500](https://explorer.solana.com/tx/2VmBNLoywEWKXfbzjSc3PwiFDGroTnfQbLpez8W1G6BFK3mvDLM1wx7fpCJt1iPK8WTYrk9o7TnVGSMiqfgnjygK?cluster=devnet) | 7.716461 NOTES | 7703.700296 | 0.0051218945231391 NOTES | 39.457540353987 NOTES | 535393513 |
| LENS/PROOF | [80](https://explorer.solana.com/tx/47raLn235rnNvMfJDdGGAVzoprq1ZK36B2aEVGvrkaHz5CKu7ojAdnAhkc5Pbupgahf1LskuskX8j1yN9JH8deeg?cluster=devnet) PROOF | 15383.287282 | [2500](https://explorer.solana.com/tx/5KNebTqWXDYdUWbULJ3MvX2Zqub9ZmkwZRhvoZRmoQHiyK7UzaXeEM6jFvRn2i17K8hbjmDFv42Ckad9dsEP7hx6?cluster=devnet) | 14.390355 PROOF | 12883.287282 | 0.0056683690060009 PROOF | 73.027226324694 PROOF | 535393513 |
| ECHO/CANON | [120](https://explorer.solana.com/tx/2KRiJvAtiHdFEUScMKmh5ZQXNmWb5x4uAsBpt5PfgFCUMum7CM7wquZDvBey6VpDU7VU84WRH5Ms7RDEqMgWW7Li?cluster=devnet) CANON | 21598.254672 | [4000](https://explorer.solana.com/tx/3bEVpg8v82hFrD7Ki3AcyxQmKny7ABHMLyuLyh1NUzxARH5pRWBbHsTZiqEQ9xq4iw91JrLwrjnNdCMmkZYAF4kx?cluster=devnet) | 25.820894 CANON | 17598.254672 | 0.0062455994485996 CANON | 109.911649675758 CANON | 535393515 |

## Finalized DBC claims · 21 December 2026

All amounts use the quote currency. Treasury claims include the burn in the same transaction. Both claimable balances were zero after settlement.

| Pair | Creator | Treasury gross | Burned | Retained | Supply after |
|---|---:|---:|---:|---:|---:|
| INK/NOTES | [0.337884](https://explorer.solana.com/tx/4hqD3eRUuMLsxpNdJLX4QiszxqtL9qzYtwetGmxDcZ54968VYmzU2cx15zsomZZW49utzks1Ufgu44JxpLrSbHvA?cluster=devnet) | 0.084472 | [0.042236](https://explorer.solana.com/tx/TFdHSbRpJT3pthgiQcJTVB8MB87kC9TgFSSnBaUCTMDbsjwAtfVChpts31ik3qVDGEvc2vu5HRjoWEGwCAngQxH?cluster=devnet) | 0.042236 | 99999.957764 |
| LENS/PROOF | [0.605029](https://explorer.solana.com/tx/4swWNPAB276FTjsjKCN56VdaLJwEi8b5BnFabyAK43afct7uEYrMPVaY9SPqP1hPJXbAxvTuzP1bv15zoJF9qaQq?cluster=devnet) | 0.151258 | [0.075629](https://explorer.solana.com/tx/aFrWvz2ne642ctABKMCVLz4915oVejCYrNPaC6joqQiY4JBCP2oCZDQMtUbRuwUoo87U9a2cLDizQ5TdQBD8x32?cluster=devnet) | 0.075629 | 99999.924371 |
| ECHO/CANON | [0.934924](https://explorer.solana.com/tx/BAK5qvixrUNFYeMZtuzBffUtxu2RrKA4qEGpGwnAVfNtvoXowTNLM9KZFi2BKPdg4rc4Uo2X9tECJKvckCNdbUM?cluster=devnet) | 0.233731 | [0.116865](https://explorer.solana.com/tx/3gP2YyksYX97XFRAa16qcFVZ7X4e3352b8ETb7mKxhwvBth5GCqwPn1ZL79iiKFh7WjXgZorsaENEZhXsTKzoS5V?cluster=devnet) | 0.116866 | 99999.883135 |


## Parent DAMM v2 buys · 22 December 2026

TestParentDepth verified finalized wallet deltas for four 0.102 SOL buys with 0.000005 SOL network fee each and no account rent. TestParentConfigSimulation checked that each new DBC config simulated successfully and its encoded threshold matched the exact input for a simulated 0.1 SOL sale. These are snapshots. No sales or new configs were submitted.

| SOL pair | Buy receipt (tokens received) | Graduation units | Config simulation slot |
|---|---:|---:|---:|
| [NOTES](https://explorer.solana.com/address/Asi9HP9nzWmcGptDFTVVoDpzRpZGrHpzQGCKVnGUkWYB?cluster=devnet) | [12577.070276](https://explorer.solana.com/tx/2bEuozwAjhgqYXpSKzjrv8SsQREkyo1ixo2RzqUBGkV6eD9g5WcqrZ4PTbkSRuEJFbQM2VYGXE7E7eWoFcfHdGpc?cluster=devnet) | 12221.885762 | 535765405 |
| [PROOF](https://explorer.solana.com/address/HZ7k3KqiYHVMfEaegNzUKB71ghrW58fEw2tCvSUahCJK?cluster=devnet) | [12577.070276](https://explorer.solana.com/tx/2Ph9kcR7bEvsBwB4aFmP6MYmY3L8uEYJPWtDWCZMCGWTevzuT4Ae7h1W47hQgeE5Z1z8CbphRbp7YRf59wD9RR2v?cluster=devnet) | 12221.885762 | 535765427 |
| [CANON](https://explorer.solana.com/address/26XmjKztwkTUHeicEjSeixahjTepxbB4NsMQQ85emYyw?cluster=devnet) | [12948.074079](https://explorer.solana.com/tx/3NTU5qecopuqeSyws6GNvor7pP1wMRW7Tty21Y6pC19tJacYBp8S4QUHYy78HpfaVEWxX336RRDQXXX534ksfWFU?cluster=devnet) | 12578.888166 | 535765447 |
| [TIDE](https://explorer.solana.com/address/FS1jgnPQ53VnymmAFrywqbcBC1DLtUNsDzNDp1qdCjBh?cluster=devnet) | [13329.506641](https://explorer.solana.com/tx/9kmW6hr8ssQpBJgD1C97fvCKChyti9oL9npoHBgv8BQevZfQpg2g5mJFktdiPk2CTpvC2uCgTACzE4rWvQj3BMA?cluster=devnet) | 12945.741229 | 535765467 |
