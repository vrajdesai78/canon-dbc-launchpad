---
name: Canon
description: Dark market home. Token imagery carries color. Trading stays beside the facts.
colors:
  ink: "#101010"
  paper: "#FFFFFF"
  raised: "#181A1C"
  line: "#2A2A2A"
  muted: "#999999"
  gold: "#FBDC7B"
  gold-light: "#F5E28D"
  gold-deep: "#E4BF2F"
  warning: "#E7B2A8"
  up: "#45D09D"
  down: "#F16056"
  accent: "#242628"
  line-strong: "#3A3A3A"
  control: "#6B6B6B"
typography:
  headline:
    fontFamily: "Schibsted Grotesk, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "-0.03em"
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
  control: "0.625rem"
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

## Canon home board · Market and launch

A buyer should be able to identify the exact mint, see what one unit costs, check liquidity and start a trade from Explore. A creator should see the result of a name, symbol or image change before connecting a wallet. MET, JUP, KMNO and BONK are the quote currencies. Select by mint. Each currency has a separate acquisition link. Treat the quote asset as a unit everywhere.

### Reference decisions

| Reference | What Canon borrows | How to tell it worked |
| --- | --- | --- |
| [Stonk.fun](https://www.stonkfun.xyz/) and [its pairing model](https://app.blockworks.com/projects/stonkfun/about) | The pair determines what you spend. Keep it visible above the amount input. | A buyer can identify which asset they need and reach its market in one click. |
| [Pump.fun Create](https://pump.fun/create) | Image, name, ticker, description, secondary links and an adjacent preview. | An unconnected visitor can draft, connect and review without retyping. |
| [Bags Trade](https://bags.fm/trade) and [Bags DBC launch options](https://docs.bags.fm/api-reference/get-supported-quote-tokens) | Dense identity rows, phase filters, prominent trade actions. | One actual market gets one useful panel. Multiple markets get a selectable list. Empty filters offer a reset. |
| [Jupiter Studio](https://studio.jup.ag/) | Clear navigation, lookup by mint, market-specific lock evidence. | A buyer can inspect a migration or burn without connecting. |

### Navigation

Explore opens the home board. Header holds Canon, Explore, Holdings, Creator, centred search by name or mint with a `/` shortcut, Launch token and the wallet. Holdings groups the connected wallet’s SPL balances by catalog mint and estimates value in the trading currency. Creator filters child launches by builder and shows activity for one at a time. Keep native acquisition pools out of My launches. Keep lock checks accessible from the selected pair. Launch token opens the form directly.

### Buyer path

1. Explore opens on the home board. Show New below 50% of the curve, Migrating soon from 50% through migration, and Graduated for confirmed DAMM v2 pools. Show only child markets. Keep the four quote tokens as ecosystem filters. Use stage tabs on narrow screens. Stage columns are open rows with artwork, a quote-token badge, curve progress and price and cap chips. Board figures are rounded; the market page keeps full precision. Search name, symbol or mint. Never manufacture other rows, trends, social endorsements, dollar figures, or a safety score. A row opens the market page.
2. Default to MCap. Switch to Price in the selected quote currency. Keep zero circulating value separate from FDV. Show the selected token artwork, symbol pair, copyable address, venue, indicative price, estimated market cap, liquidity and 24-hour quote volume. Put the trade control next to this identity on desktop, immediately below it on narrow screens. Clear entered amounts when changing sides or mints.
3. Quote in the actual input currency. Price does not imply a fill. Show the wallet-specific output, minimum, trading fee, network fee, rent and slippage live beside the amount. One click opens the wallet for the quote on screen. Show when the price was last checked, not a countdown. Never sign worse terms than those shown. Explain a short balance and block the order. Flag a price more than 5% from the current one, and ask for agreement above 15%. Fee claims keep a separate review. Preserve pending signatures and the outbound Explorer link.
4. Below the trade, offer buy and sell filters plus newest and largest ordering. Distinguish the fee payer from the trader. Expose actual executions, fee allocation, supply, fully diluted valuation, reserves and dated evidence. Never count pending burns. Burn receipts name the quote token, the Canon claim, the half that was burned, and the half Canon kept. Liquidity locks stay with token details. Burns are treasury-signed, with no guaranteed schedule.

### Creator path

Use one form and a live market preview. The upload controls the crop. Keep optional links closed initially. Show the 1,000 quote token target and net 80/10/10 economics before signing. Save wallet-bound keys in IndexedDB and resume confirmed steps. Warn when a listed market already uses the name or symbol, without blocking. An optional first buy joins the launch transaction, up to half the target. My launches leads with unclaimed fees. One signature launches the token. On mobile the preview and fee terms precede the action. No metadata URL input, artist step or optional rewards.

### Data rules

The Go service uses the active Q64.64 square root price and token decimals. Indicative price is quote per base. Estimated market cap uses issued supply minus unsold curve inventory and, after migration, the current supply including LP inventory. External vesting and ownership exclusions are unknown. FDV uses current total supply. Liquidity values both reserves at spot and excludes accrued DAMM fees. It is not executable exit depth. Market figures carry no dollar conversion.

Use finalized opposing vault deltas for activity. Report net movement per transaction. Hide full-day volume if the signature window or RPC response is incomplete. Show the sample count and last executions independently. Never fabricate price candles or a 24-hour percentage from a shorter history. The issuer, claim rights, fees, raw mint and pool links are inspectable. Network selection is enforced in code and wallet prompts.

### Visual and interaction rules

Use the tokens above. Schibsted Grotesk labels, tabular numeric figures, Source Code Pro addresses. Dark canvas, charcoal surfaces, hairline separators, paper primary controls. Gold follows [MetEngine’s palette](https://www.metengine.xyz/brand), without its oranges: `#FBDC7B` for accents, a `#F5E28D` to `#E4BF2F` fill for Launch token and curve progress, and `#E4BF2F` for burns and fees. Green marks graduated markets, buys and gains. Stage headings and burn links carry no icons. No status dots, no slanted arrow icons, and no facts strung together with middle dots. Market pages show one square token picture beside the name, never a stretched banner. Home keeps navigation, search, ecosystem filters and three market stages. Market pages keep identity, trade, and activity. No hero copy or activity ticker. The mark is a square C around a smaller block, the paired token. Straight edges only, one colour, drawn on a 16px grid in `web/app/icon.svg`. The share card uses the mark, the name, one line and the token pictures, with no third-party logos. Every page shares the header's 1480px shell and left edge. Page titles use `.page-title`, 28px or 24px on phones, and section headings use `.section-title`, 20px. Controls are 44px high with the `--radius` corner, cards use 1rem, and header controls are pills. Controls are soft fills without outlines, after [21st.dev](https://21st.dev/). Hover and press changes take 150ms. Tabular numerals are for tables only. Labels and table headers are muted grey. Only Launch token gets the gold fill. Group thousands in every figure. Split markets roughly two-thirds to one-third order, with 20–28px internal spacing. Use native controls with visible keyboard focus and reduced motion. Verify at 390 and 1280 pixels, long names, missing quotes, failed reads, wallet rejection and the single-market empty states.

### Trade charts and freshness

TradingView Lightweight Charts renders finalized swaps from the selected mint. Plot execution prices or estimated market caps with quote volume. Group same-second trades and show the last execution for that second. Minute, hour and day candles use only observed fills. The time axis skips empty buckets. The headline is a pool snapshot, so it may differ from the last trade. Show Buy and Sell as colored text with no directional glyph.

Use a compact plot below 12 points. Keep volume in the readout and add the histogram from 12 points onward. Color the line by the change from first to last plotted value.

Prices, progress, stages and new launches update within seconds over the live feed. Without it, refresh visible history every 12 seconds and the catalog every 30 seconds on market pages. Preserve the last chart on failure. A timestamp identifies cached catalog data during an outage, for up to five minutes. When no snapshot exists, show a retry panel. Trade preparation always uses a fresh wallet-specific quote.
