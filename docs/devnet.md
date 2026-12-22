# Devnet transactions

Two tokens launched from the live site with a normal wallet. Every step below went through the Go API and the SDK.

## ACD / KMNO

A launch with a first buy, then a sale after graduation. Mint `2CNoHVvYcPfePcnWbm6yZpP4hqsC9FhzbrRRk3X9QNEY`, 22 December 2026.

| UTC | Step | Result |
| --- | --- | --- |
| 13:51:15 | [Launch and first buy](https://explorer.solana.com/tx/4p1Ly8ck8gcPzV6yva1Pys6h7N2inxqMRGtGiPhNvCh7s2S9GuzrmfYUj5fQxEbUfqc6G4hDbPH6kJGpxTTNCYG1?cluster=devnet) | 100 KMNO for 18,593.489136 ACD, in one transaction |
| 13:53:04 | [Buy](https://explorer.solana.com/tx/4B6m5MkpR9zQuLBhpPPRVdreB1YLnTUY9wTJiVPpJVahoQZUULMe35T6HVgMYPfVv8HiDHujDMZcAwJN1baNvHET?cluster=devnet) | 910.101011 KMNO for 56,406.510835 ACD, filling the curve |
| 13:53:29 | [Migration](https://explorer.solana.com/tx/VzbpYXTAkpg87mqKJypWdFLShRLqawt1CrooJ6qqYNzaC5txG9YBpxkNg3DKiZxzezCYxYE11S91VieyYGatj5K?cluster=devnet) | Sent by the keeper |
| 13:55:37 | [Sell on DAMM v2](https://explorer.solana.com/tx/2taUs2Csh2uLzimNaSUwdpzuM1j22uAK1s34ai5288cQPSnTsgot5yo9pVgBQj9XkjT4gXQUDfKpefYQz4SkaLf7?cluster=devnet) | 74,999.999971 ACD for 747.00225 KMNO |
| 14:11:50 | [Claim and burn](https://explorer.solana.com/tx/4jxvx7VkvxEjCux6nwm7Nn8cynK45KkoMiFiA4pCS6kvc3zKnafpijwXjohBBuvdm6V7KhfsLUvBJZ6Fktc4AaCm?cluster=devnet) | 0.808081 KMNO burned, the same amount kept |

## MCON / MET

The first migration triggered over the websocket, two seconds after the curve filled. Mint `2YiLZYSNZnJnHmg21eDpAkXeH7rVEmu3V6tMJghgZ5q6`.

| UTC | Step | Result |
| --- | --- | --- |
| 14:21:33 | [Launch](https://explorer.solana.com/tx/3a3M2tU8L2mjrcu9bPK5VHgsg6y4wvAFWQx5MHHG7YkRsQ7QGksFK6iPRGgTwo2Hdh4Q5Cyc5EiJXBGP2rA6Kmrx?cluster=devnet) | |
| 14:22:32 | [Buy](https://explorer.solana.com/tx/F2guyyUSKLJyeupAoGkY3zxJUynkvNKAhq15nrvCrAaB592nAuWXiTRJapkBQn87Agf857SEfXLkvEHv5uKUWGw?cluster=devnet) | 300 MET for 41,922.835611 MCON |
| 14:22:50 | [Buy](https://explorer.solana.com/tx/5B6gaVr5ZDsdynP6nd9GjL5LMRSBR6px18hD3G3ZsXY7MPW8bmb4zFYUhDsuhdojeUyBczcNDLXu79nVbfFvek8D?cluster=devnet) | 710.101011 MET for 33,077.16436 MCON, filling the curve |
| 14:22:52 | [Migration](https://explorer.solana.com/tx/5tUJUqJ9VpP4m7DeLpukJT3rDEBKcRU29QaoX2nymmZz194aX7mriNhXPebMj85HSnkwL7ewYofBfbSMazV8vwsY?cluster=devnet) | Sent by the keeper |
| 14:26:41 | [Claim and burn](https://explorer.solana.com/tx/64ZWv2J32xKA8LfdBa4LVwkPwSj4qDVKCrZH9MDET7QjZiVkszjgCDh7trxsbmi9UMLe6QXjwxM9F7ZSBsUnLkXG?cluster=devnet) | 0.808081 MET burned, the same amount kept |

## Selling on the curve

[50,000 JPD for 9,955.586916 JUP](https://explorer.solana.com/tx/4ecRCPwiUsazEpMVNXnkoFYzk5Jr3RqFyktMgqTUZUMCLdgZeZcvhXHvMz58b5TQEzh5QoG7deZFrtgJNopnKLiJ?cluster=devnet).

## Shared settings

Each pair has three immutable DBC configs, one per graduation target. Every launch reuses one of them.

| Pair | Graduates at | Config |
| --- | --- | --- |
| MET | 1,000 | `CwEhRfWbvFLYBF2fyVEdWzr5xSCBy8k4hoy1dCe5w6nC` |
| MET | 5,000 | `5SZrXKm2aiX7bpGkWET4GdYoroQE5wAE1NAx6cQbFQnf` |
| MET | 10,000 | `aToJW5goYnXwX6LwEPZVkzkDrzhp7tRy35LZRs6NTJt` |
| JUP | 1,000 | `9mwbvkGkgPv6HJzNv89vYQUwGagsy68yHFYLJAaUT6Js` |
| JUP | 5,000 | `C21NzWzVNdQwnvRSXfNb3QGMPvhUEEtPV14UPKcXfVA7` |
| JUP | 10,000 | `ACCtpsaocT1YtsJqzxg7AZbMKLYY3fnsAjwJJg8yaKEd` |
| KMNO | 1,000 | `4xLyCs4fZECB4Z9NQ6oGqZn8Nqq247zM67xBskVQjDoK` |
| KMNO | 5,000 | `E5mpTqbpUk1ysuWECKTdxjX3V6YxXFSJDbUT43k95sx4` |
| KMNO | 10,000 | `Htkou3ADae9ZZkaLpFZ82ZYyJumUGjSQsBekvJGo4xHs` |
| BONK | 1,000 | `3XP9cajiGbek5JmBB5HWiVspD9CbLctoq9JyaPcVSceP` |
| BONK | 5,000 | `AZHiLjCKT8KohM9VTtBEgc4CQPG1on2rJxEbxokVs5wj` |
| BONK | 10,000 | `AKXBsZsbTjfKLpemDS2kQDwSrcGT8Qg71dxK23dgbkZQ` |

The treasury that receives Canon's share is `DjYdSSekAf3JXmCQTmZrQHZZV1aWCRzQo8LX9uhEN58h`.
