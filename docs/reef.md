# REEF / TIDE · 20 December 2026

Devnet verification with the published Go SDK, the existing Go service and dedicated test signers. TIDE is a six-decimal SPL mint. REEF launched with 100,000 units and a 1,000 TIDE graduation target. Metadata points to the local Next.js /reef.json and is only available while that host is running.

| Phase | Protocol | Distributable | Creator | Canon kept | TIDE burned | Remainder |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| DBC | 2.054595 | 8.218385 | 6.574707 | 0.821839 | 0.821839 | 0 |
| DAMM v2 | 0.027404 | 0.109620 | 0.087695 | 0.010962 | 0.010961 | 0.000002 |

The DBC trades reached the threshold before the DBC claims and burn. Both claims preceded migration. TIDE supply fell from 100,000 to 99,999.178161 to 99,999.167200. The two DAMM raw units are undistributed rounding dust. Protocol and LP columns use simulation fee deltas. Finalized token balances verify fills and fee credits. Network fees and rent are separate.

Migration left one raw liquidity unit unlocked in the creator position. A separate permanent lock transaction closed the gap. Finalized pool 615uzGsMwBJG5EVnRnM5pVkeXtQJfDrsKVKig6VKoAZR has 92049253034972110692784689326 total and permanently locked units. The creator holds 73639402427977688554227751461 and the treasury 18409850606994422138556937865. Neither has unlocked or vested principal. The partner share rounds down to a whole unit. Future migrations still require operator intervention and lock verification.

From api/ run `CANON_VERIFY_RPC=https://api.devnet.solana.com go test ./internal/launch -run '^TestReefReceipts$' -count=1 -v` for a read-only check. The fixture includes all 14 transactions. Deltas below are raw six-decimal units for the signing trader or claimant. The fund transfer only covers test wallet costs.

| Transaction | Slot | REEF delta | TIDE delta | Burn units |
| --- | ---: | ---: | ---: | ---: |
| [config](https://explorer.solana.com/tx/nPo9NKDDkaZa6dK6TmibVSi8UompbtQorSNza6BPtFNZqyit9ZqfVyDb9uCyW2DM5zvBaxGniqu5E8x8WpQLdVM?cluster=devnet) | 535221803 |  |  |  |
| [pool](https://explorer.solana.com/tx/3nhER1bPhygpTsSJefCgfDma6cYcVHNCePmtgd9J1EVzkxtdC2n2brPBMR7sG88ZhPnpFuiYkCC1pjda1YMJySZq?cluster=devnet) | 535221811 |  |  |  |
| [fund](https://explorer.solana.com/tx/5PN4vKUSUd1U8NGGNAqh3HexqPBd2nnoU2rpSW1CdCEEV3JxUDPhS33bUJZn5Mq8p3vLL9HGqwTRK7mmA5B87yJr?cluster=devnet) | 535221818 |  |  |  |
| [buy](https://explorer.solana.com/tx/3UWX34MEoDA2APFrXat9tcp9e4PJ6GCtKhryaSg7X6rsjjVZbaJNkpyu54dhTBLjnvBSsE1anGybhcUGbNtavDHz?cluster=devnet) | 535221828 | 31912607431 | -200000000 | 0 |
| [sell](https://explorer.solana.com/tx/AaCdgqVSrXQuJjW3DNeQfR6woMNkM7iGKQrC3NxZhHxVVgHewcKRE98nNHHKbnPgwvyuUndSRNTxEFaYpeVVVeo?cluster=devnet) | 535221839 | -1000000000 | 8469690 | 0 |
| [fill](https://explorer.solana.com/tx/4XdXZfrKcugBWshnzKoBpauMX7Z9ksYRKWNjZ2e8YXYBpqoKARN12sbk8zvKyfQ84XKHprkztH5oY3DdBqHRQ5dz?cluster=devnet) | 535221850 | 44087392540 | -818742671 | 0 |
| [dbc-builder](https://explorer.solana.com/tx/r3aoCtXiKpQvQsYTMU8zRuT3xVq24uhCxxsUvedkwnPjoN6KcFNBce94wyr38exSXjCJ8XfRrBxhmGzqphW7Kuu?cluster=devnet) | 535221860 | 0 | 6574707 | 0 |
| [dbc-treasury](https://explorer.solana.com/tx/vR2gugdhCSh1LWPMeLhiqiW3CEDF7Sj8tqZXvKxHzwmLPQFAxX5qALo9ULrNm7eNVkK2JovcV2vTZ8jyXw3bMLt?cluster=devnet) | 535221952 | 0 | 821839 | 821839 |
| [migration](https://explorer.solana.com/tx/4Wxz4mhMhzpYqpmjsfPYtt5e3NncxGRkEYhxkvroEMXoczczD7fdicDQM9tgU3kK5xCerb7Z8FL7vLH73csxCD1q?cluster=devnet) | 535221976 |  |  |  |
| [lock](https://explorer.solana.com/tx/2ZRTf3pgThgov3pJxTzMK9rJSE3V7bFvhaEGqmpcCA7AHXharMamP2HuRtFJqMJbQnVtMdPC8Vhgm6EpcdxAg68s?cluster=devnet) | 535222545 |  |  |  |
| [post-buy](https://explorer.solana.com/tx/554dwXUULs6Qs5GTkDC7LhqmLpj6JpzRyq9Uf9yUR5TfrTp29Drxnar22qJ8Pryt7xVuexxBWmw4K38xV8kxHT8s?cluster=devnet) | 535222644 | 1187528331 | -50000000 | 0 |
| [post-sell](https://explorer.solana.com/tx/4weTm7rG7X7UjMGcHxb92xZHdiv63uUaMQDAUYTndwxch7MQe5e5Nu6opDNoJqh6emhEYxtyH84FoBfdYZC5YaT7?cluster=devnet) | 535222672 | -100000000 | 4379285 | 0 |
| [damm-builder](https://explorer.solana.com/tx/2epbYsPorKwySET3Ny6UkxV39EoAx3Qa6dXAAQJZUE1Wb6zrUCDKopLYqv5nVdUuGfcmDZ5mwh3ZSeQ7eLLbRVvN?cluster=devnet) | 535222696 | 0 | 87695 | 0 |
| [damm-treasury](https://explorer.solana.com/tx/2tL4wKah679yG3DEx9Lurp7WuLPsvJ1aEFkYm8eGouWgo8VTT4aqSEsCrYDvYu5HSc2ocxdvyJMPXxuPDeeK5BR9?cluster=devnet) | 535222722 | 0 | 10962 | 10961 |
