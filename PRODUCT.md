# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Next.js with TypeScript in web/. shadcn/ui is the component layer. Go 1.26+ API in api/. Confirmed in the repository contract and by Vraj on 18 December 2026.

## Users

An artist publishes an original without issuing a token. A builder requests permission to launch one approved project around that work. A buyer inspects the approval, buys on Devnet, redeems a real file, and can sell. Either recipient claims their own trading-fee share.

## Product Purpose

Canon lets an artist authorize one builder to launch a Devnet market around an existing work, and lets a buyer see who approved that exact mint before signing. Success is a correct explanation of approval, receipt, and fee roles, plus an unaided redemption. Holding the token is not copyright, project ownership, revenue participation, or a guaranteed resale.

## Positioning

The listing is bound by two proposal signatures and the artist's signature on the actual deployment. A signed message is off-chain. Canon governs its own listings. It does not stop a third-party pool, prove legal title, or promise returns.

## Operating Context

Solana Devnet only. Three separate wallets: artist as fee claimer, builder as pool creator and payer, buyer. The browser holds signer secrets. The Go API builds unsigned transactions and reads chain state. Postgres and private object storage are the planned durable stores. The buyer pays the builder for the file. The 80/20 split applies only to the distributable DBC trading fee.

## Capabilities and Constraints

P0 is the example journey, receipts, risk reporting, and the curve-complete handoff. Explore, an original, studio, review, market, public verify, and library are the surfaces. The protected preset is classic SPL, wrapped SOL, six decimals, 100,000 whole tokens, a 25% migration target, 0.1 test SOL migration reserve, a flat 1% quote fee, and configured 80/20 permanent locks. Leftover receiver, protocol fees, creator, and metadata rights are recorded from the chain. Configured locks are separate from observed DAMM positions.

No custom Solana program, server-owned user wallet, escrow, promised burn, safety score, or fabricated activity. Direct original-token launches, grandchildren, commissions, vesting, configurable taxes, paid licenses, and multi-party splits are deferred. Migration submission is P1.

## Brand Commitments

Name: Canon. Quiet black, confirmed 18 December 2026. Dark chrome. The work carries the color. Fees stay visible. No social feed.

## Evidence on Hand

docs/devnet.md records one finalized Devnet trial. The Go API can inspect a launch and build unsigned config and pool transactions. No approved public project, artwork pack, or live frontend exists yet. Do not invent prices, holders, volume, or approvals.

## Product Principles

Keep Devnet explicit in product copy, wallet review, and receipts. Separate a signature that proves wallet control from a transaction that spends. Separate configured settings from observed accounts. Keep a sell path when a new buy is disabled. Say unknown when the evidence is missing.

## Accessibility & Inclusion

Public pages stay readable without a wallet. Keyboard access and a visible focus state are required. The three-wallet walkthrough must work on desktop and mobile.

Current scope · 22 December 2026. MET, JUP, KMNO and BONK are the supported parent tokens. Direct launches replace the artist workflow for new markets. The 80/20 split after protocol fees pays the creator and Canon respectively. Canon burns half its claim in the signed transaction. There is no cashback. The earlier workflow below remains historical.
