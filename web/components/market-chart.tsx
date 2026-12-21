import type { UTCTimestamp } from "lightweight-charts"
import { useEffect, useState, useRef } from "react"
import { Popover } from "radix-ui"
import { Info, RefreshCw } from "lucide-react"
import type { History } from "./pair"

const intervals = [
  ["Trades", 0],
  ["1m", 60],
  ["1h", 3600],
  ["1d", 86400],
] as const
const fmt = (v: number) =>
  v.toLocaleString("en-US", { maximumSignificantDigits: 6 })
const time = (v: number) =>
  new Date(v * 1000).toISOString().slice(5, 19).replace("T", " ")
type Bar = {
  at: number
  open: number
  high: number
  low: number
  close: number
  volume: number
  buy: boolean
  count: number
}
export function MarketChart({
  history,
  price,
  unit,
  refresh,
  busy,
  failed,
}: {
  history?: History | null
  price: boolean
  unit: string
  refresh: () => void
  busy: boolean
  failed: boolean
}) {
  const [period, setPeriod] = useState(0)
  const [selected, select] = useState<number>()
  const bars: Bar[] = []
  for (const f of [...(history?.fills ?? [])].reverse()) {
    const n = Number(price ? f.price : f.estimatedMarketCap)
    if (!Number.isFinite(n)) continue
    const at = period ? Math.floor(f.at / period) * period : f.at
    const prev = bars.at(-1)
    if (prev?.at === at) {
      prev.close = n
      prev.low = Math.min(n, prev.low)
      prev.high = Math.max(n, prev.high)
      prev.volume += Number(f.quote)
      prev.buy = f.side === "buy"
      prev.count++
    } else
      bars.push({
        at,
        open: n,
        high: n,
        low: n,
        close: n,
        buy: f.side === "buy",
        count: 1,
        volume: Number(f.quote),
      })
  }
  const last = bars.length - 1
  const index = Math.min(last, selected ?? last)
  const focus = bars[index]
  return (
    <section className="plot" aria-label="Trade history chart">
      <div className="flex items-center justify-between">
        <div className="choice-strip">
          {intervals.map(([label, value]) => (
            <button
              key={value}
              aria-pressed={period === value}
              onClick={() => {
                select(undefined)
                setPeriod(value)
              }}
            >
              {label}
            </button>
          ))}
        </div>
        <div className="flex items-center">
          <Popover.Root>
            <Popover.Trigger
              aria-label="Chart information"
              className="p-2 hover:text-foreground"
            >
              <Info size={16} />
            </Popover.Trigger>
            <Popover.Portal>
              <Popover.Content
                align="end"
                sideOffset={6}
                collisionPadding={12}
                className="z-50 w-60 rounded-lg border bg-card p-3 text-xs text-muted-foreground shadow-xl"
              >
                {" "}
                <a
                  className="block hover:underline"
                  href="https://www.tradingview.com/"
                  target="_blank"
                  rel="noreferrer"
                >
                  TradingView Lightweight Charts™ · Copyright (с) 2025
                  TradingView, Inc.
                </a>
              </Popover.Content>
            </Popover.Portal>
          </Popover.Root>
          <button
            aria-label="Refresh market"
            disabled={busy}
            className="p-2"
            onClick={refresh}
          >
            <RefreshCw
              size={16}
              className={busy ? "motion-safe:animate-spin" : ""}
            />
          </button>
        </div>
      </div>
      {!focus ? (
        <div
          className={
            history === undefined
              ? "placeholder mt-3 h-56"
              : "grid h-56 place-items-center"
          }
        >
          {history === undefined
            ? null
            : history === null
              ? "Chart unavailable"
              : "No trades recorded"}
        </div>
      ) : (
        <>
          <div className="plot-readout">
            {(failed || !history?.complete24h) && (
              <span role="status" className="text-fee">
                {failed ? "Refresh failed" : "Partial history"}
              </span>
            )}
            <span>{time(focus.at)} UTC</span>
            {period ? (
              <span>
                O {fmt(focus.open)} · H {fmt(focus.high)} · L {fmt(focus.low)} ·
                C {fmt(focus.close)}
              </span>
            ) : (
              <span>
                {focus.buy ? "Buy" : "Sell"} · {fmt(focus.close)} {unit}
              </span>
            )}
            <span>
              Vol {fmt(focus.volume)} {unit}
            </span>
          </div>
          <TradingChart
            count={bars.length}
            data={JSON.stringify(bars)}
            candles={period > 0}
            select={select}
            price={price}
          />
        </>
      )}
    </section>
  )
}

// Stable serialized bars keep the user's zoom when only the poll timestamp changes.
function TradingChart({
  count,
  data,
  candles,
  price,
  select,
}: {
  count: number
  data: string
  candles: boolean
  price: boolean
  select: (i: number | undefined) => void
}) {
  const host = useRef<HTMLDivElement>(null)
  useEffect(() => {
    let stopped = false
    let cleanup: (() => void) | undefined
    async function render() {
      const {
        createChart,
        ColorType,
        AreaSeries,
        CandlestickSeries,
        HistogramSeries,
        CrosshairMode,
      } = await import("lightweight-charts")
      if (stopped || !host.current) return
      const rows: Bar[] = JSON.parse(data)
      const points = rows.map((b) => ({ ...b, time: b.at as UTCTimestamp }))
      const sparse = points.length < 12
      const chart = createChart(host.current, {
        autoSize: true,
        layout: {
          background: { type: ColorType.Solid, color: "#151514" },
          textColor: "#b7b2a8",
          fontSize: 11,
          attributionLogo: true,
        },
        grid: {
          vertLines: { visible: false },
          horzLines: { color: "#2b2b29" },
        },
        crosshair: { mode: CrosshairMode.Normal },
        timeScale: {
          timeVisible: true,
          lockVisibleTimeRangeOnResize: true,
          secondsVisible: !candles,
          borderVisible: false,
          minBarSpacing: 2,
        },
        rightPriceScale: {
          borderVisible: false,
          scaleMargins: { top: 0.12, bottom: sparse ? 0.17 : 0.28 },
        },
        handleScroll: { vertTouchDrag: false },
        localization: { priceFormatter: fmt },
      })
      const green = "#62cda5",
        red = "#f0857c"
      const priceFormat = {
        type: "custom" as const,
        formatter: fmt,
        minMove: 0.000000000001,
      }
      if (candles) {
        const series = chart.addSeries(CandlestickSeries, {
          priceFormat,
          upColor: green,
          downColor: red,
          wickUpColor: green,
          wickDownColor: red,
          borderVisible: false,
        })
        series.setData(
          points.map((b) => ({
            ...b,
            color: (b.open === b.close ? b.buy : b.close > b.open)
              ? green
              : red,
          }))
        )
      } else {
        const change = points[points.length - 1].close - points[0].close
        const trend = change < 0 ? red : change > 0 ? green : "#b7b2a8"
        const series = chart.addSeries(AreaSeries, {
          priceFormat,
          lineColor: trend,
          topColor: trend + "30",
          bottomColor: trend + "01",
          pointMarkersVisible: points.length <= 32,
          pointMarkersRadius: 4,
          lineWidth: 2,
        })
        series.setData(points.map((b) => ({ time: b.time, value: b.close })))
      }
      if (!sparse) {
        const volume = chart.addSeries(HistogramSeries, {
          priceScaleId: "volume",
          lastValueVisible: false,
          priceLineVisible: false,
          priceFormat: { type: "volume" },
        })
        volume
          .priceScale()
          .applyOptions({ scaleMargins: { top: 0.83, bottom: 0 } })
        volume.setData(
          points.map((b) => ({
            time: b.time,
            value: b.volume,
            color: (b.count === 1 ? b.buy : b.close >= b.open)
              ? green + "80"
              : red + "80",
          }))
        )
      }
      // Leave room for candle bodies, but let a short line fill the plot.
      const padding = candles
        ? Math.max(0.6, (12 - points.length) / 2)
        : points.length === 1
          ? 1
          : sparse
            ? 0.12
            : 0.6
      chart
        .timeScale()
        .setVisibleLogicalRange({
          from: -padding,
          to: points.length - 1 + padding,
        })
      chart.subscribeCrosshairMove((e) => {
        const i = points.findIndex((b) => b.time === e.time)
        select(i < 0 ? undefined : i)
      })
      cleanup = () => chart.remove()
    }
    void render()
    return () => {
      stopped = true
      cleanup?.()
    }
  }, [data, candles, select])
  return (
    <div
      ref={host}
      className="plot-area"
      style={count < 12 ? { height: 184 } : undefined}
      role="img"
      aria-label={price ? "Execution price" : "Estimated market cap"}
    />
  )
}
