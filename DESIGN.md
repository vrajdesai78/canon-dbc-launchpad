---
name: Canon
description: Quiet black markets. Token imagery carries color. Trading stays beside the facts.
colors:
  ink: "#0C0C0B"
  paper: "#F4F1EA"
  raised: "#161614"
  line: "#2A2A27"
  muted: "#B7B2A8"
  brass: "#C4A46A"
  warning: "#E7B2A8"
typography:
  display:
    fontFamily: "Source Serif 4, serif"
    fontSize: "1.5rem"
    fontWeight: 400
    lineHeight: 1.2
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Schibsted Grotesk, sans-serif"
    fontSize: "3rem"
    fontWeight: 400
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  body:
    fontFamily: "Schibsted Grotesk, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 400
    lineHeight: 1.6
  label:
    fontFamily: "Schibsted Grotesk, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.4
  data:
    fontFamily: "Source Code Pro, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.6
rounded:
  control: "0.45rem"
  nav: "999px"
spacing:
  page: "1.25rem"
  section: "2.5rem"
components:
  button-primary:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    padding: "0 1rem"
    height: "2.75rem"
  button-primary-hover:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
  input:
    backgroundColor: "{colors.raised}"
    textColor: "{colors.paper}"
    rounded: "{rounded.control}"
    padding: "0 0.625rem"
    height: "2.75rem"
---

## Quiet black · Market and launch

A buyer should be able to identify the exact mint, see what one unit costs, check liquidity and start a trade from Explore. A creator should see the result of a name, symbol or image change before connecting a wallet. TIDE, NOTES, PROOF and CANON are existing quote currencies. Select by mint. Each currency has a separate acquisition link. Treat the quote asset as a unit everywhere.

### Reference decisions

| Reference | What Canon borrows | How to tell it worked |
| --- | --- | --- |
| [Stonk.fun](https://www.stonkfun.xyz/) and [its pairing model](https://app.blockworks.com/projects/stonkfun/about) | The pair determines what you spend. Keep it visible above the amount input. | A buyer can identify which asset they need and reach its market in one click. |
| [Pump.fun Create](https://pump.fun/create) | Image, name, ticker, description, secondary links and an adjacent preview. | An unconnected visitor can draft, connect and review without retyping. |
| [Bags Trade](https://bags.fm/trade) and [Bags DBC launch options](https://docs.bags.fm/api-reference/get-supported-quote-tokens) | Dense identity rows, phase filters, prominent trade actions. | One actual market gets one useful panel. Multiple markets get a selectable list. Empty filters offer a reset. |
| [Jupiter Studio](https://studio.jup.ag/) | Clear navigation, lookup by mint, market-specific lock evidence. | A buyer can inspect a migration or burn without connecting. |

### Navigation

Explore opens the active market. Holdings groups the connected wallet’s SPL balances by catalog mint and estimates value in the trading currency. Creator filters child launches by builder and shows activity for one at a time. Keep native acquisition pools out of My launches. Keep lock checks accessible from the selected pair. Launch token opens the form directly.

### Buyer path

1. Explore opens on a real market. Search name, symbol or mint, filter by stage or recall saved mints. Save locally. Never manufacture other rows, trends, social endorsements, or a safety score.
2. Default to MCap. Switch to Price in the selected quote currency. Keep zero circulating value separate from FDV. Show the selected token artwork, symbol pair, copyable address, venue, indicative price, estimated market cap, liquidity and 24-hour quote volume. Put the trade control next to this identity on desktop, immediately below it on narrow screens. Clear entered amounts when changing sides or mints.
3. Quote in the actual input currency. Price does not imply a fill. Review the wallet-specific output, minimum, fee, rent and slippage before signing. Preserve pending signatures and the outbound Explorer link.
4. Below the trade, offer buy and sell filters plus newest and largest ordering. Distinguish the fee payer from the trader. Expose actual executions, fee allocation, supply, fully diluted valuation, reserves and dated evidence. Never count pending burns. Burn receipts name the quote token, the Canon claim, the half that was burned, and the half Canon kept. Liquidity locks stay with token details. TIDE burns are treasury-signed, with no guaranteed schedule.

### Creator path

Use one form and a live market preview. The upload controls the crop. Keep optional links closed initially. Show the 1,000 quote token target and net 80/10/10 economics before signing. Save wallet-bound keys in IndexedDB and resume confirmed steps. Keep the two signatures distinct. On mobile the preview and fee terms precede the action. No metadata URL input, artist step or optional rewards.

### Data rules

The Go service uses the active Q64.64 square root price and token decimals. Indicative price is quote per base. Estimated market cap uses issued supply minus unsold curve inventory and, after migration, the current supply including LP inventory. External vesting and ownership exclusions are unknown. FDV uses current total supply. Liquidity values both reserves at spot and excludes accrued DAMM fees. It is not executable exit depth. Market figures carry no dollar conversion.

Use finalized opposing vault deltas for activity. Report net movement per transaction. Hide full-day volume if the signature window or RPC response is incomplete. Show the sample count and last executions independently. Never fabricate price candles or a 24-hour percentage from a shorter history. The issuer, claim rights, fees, raw mint and pool links are inspectable. Network selection is enforced in code and wallet prompts.

### Visual and interaction rules

Use the tokens above. Schibsted Grotesk labels, tabular numeric figures, Source Code Pro addresses. Ink canvas, charcoal surfaces, hairline separators, paper primary controls. Gold identifies the burn or fee. Keep the saturated coral print specific to REEF. New launches use their own crop. Keep navigation, filters, market, and activity in that order. No hero copy or activity ticker. Use a 1240px shell, roughly two-thirds market to one-third order, 20–28px internal spacing and 44px main targets. Use native controls with visible keyboard focus and reduced motion. Verify at 390 and 1280 pixels, long names, missing quotes, failed reads, wallet rejection and the single-market empty states.

### Trade charts and freshness

TradingView Lightweight Charts renders finalized swaps from the selected mint. Plot execution prices or estimated market caps with quote volume. Group same-second trades and show the last execution for that second. Minute, hour and day candles use only observed fills. The time axis skips empty buckets. The headline is a pool snapshot, so it may differ from the last trade. Show Buy and Sell as colored text with no directional glyph.

Use a compact plot below 12 points. Keep volume in the readout and add the histogram from 12 points onward. Color the line by the change from first to last plotted value.

Refresh visible history every 12 seconds and the catalog every 30 seconds on market pages. Preserve the last chart on failure. A timestamp identifies cached catalog data during an outage, for up to five minutes. When no snapshot exists, show a retry panel. Trade preparation always uses a fresh wallet-specific quote.
