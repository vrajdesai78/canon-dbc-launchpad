"use client"

import { useState } from "react"
import Link from "next/link"
import Image from "next/image"
import {
  Plus,
  ArrowDown,
  ArrowRight,
  ArrowRightLeft,
  LockKeyhole,
} from "lucide-react"
import parents from "@/lib/parents.json"
import { pairArt } from "@/lib/markets"

const examples = [
  [
    "MET",
    "DRIP",
    "Meteor Supply",
    "print a run of T-shirts for Meteora liquidity providers",
  ],
  ["JUP", "ARMY", "CatArmy", "book a venue for a local Jupiter meetup"],
  [
    "KMNO",
    "GUARD",
    "Liquidation Guard",
    "run a loan alert service for Kamino borrowers",
  ],
  [
    "BONK",
    "BREW",
    "BonkBrew",
    "produce a small batch of coffee for the BONK community",
  ],
] as const
const topics = [
  "Ecosystem pairing",
  "Bonding curve",
  "Trading fees",
  "Burns",
  "Graduation",
]

export function Walkthrough({
  initialCoin,
  burned,
}: {
  initialCoin?: string
  burned: Record<string, string>
}) {
  const [choice, select] = useState(() =>
    Math.max(
      0,
      examples.findIndex(([coin]) => coin === initialCoin)
    )
  )
  const [fees, change] = useState(100)
  const [symbol, token, name, purpose] = examples[choice]
  const parent = parents.find((p) => p.symbol === symbol)!
  const art = "/ecosystems/" + token + ".jpg"
  const mint = Object.keys(pairArt).find((key) => pairArt[key] === art)
  const targets = parent.curves
    .map((c) =>
      (Number(c.target) / 10 ** parent.decimals).toLocaleString("en-US")
    )
    .join(", ")
    .replace(/, (?=[^ ]+$)/, " or ")
  const pages = [
    [
      "What could you build?",
      <>
        Canon lets you pair a new token with one your community already uses.
        For example, {name} launched <b>{token}</b> so people can buy and sell
        it with <b>{symbol}</b>.
      </>,
      <>
        As the creator, you could use your share of trading fees to {purpose}.
        Earnings depend on trading activity.
      </>,
    ],
    [
      "How the first trades work",
      <>
        Meteora’s Dynamic Bonding Curve (DBC) sets the price of {token}. As
        people buy, the pool collects {symbol} and the price rises. Selling
        moves the price back down.
      </>,
      <>
        The curve provides a market from the first trade. You don’t have to
        deposit both tokens to start a pool.
      </>,
    ],
    [
      "Where the fees go",
      <>
        Canon’s pools charge 1% on the curve and 0.25% after graduation. The
        protocol takes its share first. The creator earns 80% of the remaining
        fees.
      </>,
      <>
        The other 20% goes to Canon, which burns half of it. Move the slider to
        see the split.
      </>,
    ],
    [
      `Why burn ${symbol}?`,
      <>
        Canon claims its share once a day and burns half of it in the same
        transaction. That {symbol} is gone from the supply for good.
      </>,
      <>
        Every burn has a public receipt on the token’s page. A smaller supply
        doesn’t guarantee a higher price.
      </>,
    ],
    [
      "From curve to liquidity pool",
      <>
        You choose when it graduates: after raising {targets} {symbol}. The bar
        on each token shows how close it is.
      </>,
      <>
        Trading pauses for a few seconds while Canon moves the funds into a
        Meteora DAMM v2 pool. That liquidity is locked for good, and you keep
        earning fees from it.
      </>,
    ],
  ] as const

  const anchors = ["example", "curve", "fees", "burns", "graduation"]
  return (
    <article className="learn">
      <div className="learn-intro">
        <div className="learn-pitch">
          <h1>Launch a token for your community.</h1>
          <p>
            Pair it with MET, JUP, KMNO or BONK. You earn 80% of fees after
            Meteora’s cut, and 10% goes to reducing your pair’s supply.
          </p>
          <a href="#example">
            <span>How Canon works</span>
            <ArrowDown size={17} aria-hidden />
          </a>
        </div>
        <div className="fee-preview">
          <div className="learn-line">
            <Image alt="" width={42} height={42} src={art} unoptimized />
            <select
              aria-label="Example market"
              value={choice}
              onChange={(e) => select(Number(e.target.value))}
            >
              {examples.map(([coin, ticker], i) => (
                <option value={i} key={coin}>
                  {ticker} / {coin}
                </option>
              ))}
            </select>
          </div>
          <label className="learn-line" htmlFor="preview-fees">
            Fees after Meteora’s cut{" "}
            <b>
              {fees} {symbol}
            </b>
          </label>
          <input
            type="range"
            id="preview-fees"
            min="10"
            max="500"
            step="10"
            value={fees}
            onChange={(e) => change(Number(e.target.value))}
          />
          <div className="learn-line">
            Creator earns{" "}
            <b>
              {(fees * 8) / 10} {symbol}
            </b>
          </div>
          <div className="learn-line">
            Canon keeps{" "}
            <b>
              {fees / 10} {symbol}
            </b>
          </div>
          <a className="learn-line" href="#burns">
            Burned{" "}
            <b>
              {fees / 10} {symbol}
            </b>
          </a>
        </div>
      </div>
      <div className="learn-picker">
        <span>See it with</span>
        <div
          className="learn-coins"
          role="group"
          aria-label="Example ecosystem"
        >
          {examples.map(([coin], i) => (
            <button
              key={coin}
              onClick={() => select(i)}
              aria-pressed={choice === i}
            >
              <Image
                alt=""
                width={18}
                height={18}
                src={parents.find((p) => p.symbol === coin)!.image}
              />
              {coin}
            </button>
          ))}
        </div>
      </div>
      {pages.map(([heading, first, second], slide) => (
        <section className="learn-body" key={topics[slide]} id={anchors[slide]}>
          <div className="learn-copy">
            <small>{topics[slide]}</small>
            <h2>{heading}</h2>
            <p>{first}</p>
            <p>{second}</p>
            {slide === 0 && mint && (
              <Link href={"/projects/" + mint}>
                View {token} / {symbol} <ArrowRight size={16} />
              </Link>
            )}
          </div>
          <div className="learn-demo">
            <div className="learn-visual">
              {slide === 0 && (
                <>
                  <div className="learn-pair">
                    <figure>
                      <Image alt="" width={72} height={72} src={parent.image} />
                      {symbol}
                    </figure>
                    <ArrowRightLeft size={25} />
                    <figure>
                      <Image
                        alt=""
                        width={72}
                        height={72}
                        src={art}
                        unoptimized
                      />
                      {token}
                    </figure>
                  </div>
                  <p>
                    {name} trades against {symbol}
                  </p>
                </>
              )}
              {slide === 1 && (
                <>
                  <div className="learn-axis">Price in {symbol}</div>
                  <svg
                    viewBox="0 0 320 128"
                    role="img"
                    aria-label="Illustration of a rising price as reserves increase"
                  >
                    <path
                      d="M1 1V127H319 M1 43H319 M1 85H319"
                      stroke="#383838"
                      fill="none"
                    />
                    <path
                      d="M1 118Q196 108 315 6"
                      stroke="#e4bf2f"
                      strokeWidth="3"
                      fill="none"
                    />
                    <circle cx="315" cy="6" r="5" fill="#fbdc7b" />
                  </svg>
                  <div className="learn-axis">{symbol} reserves →</div>
                  <p>Illustrative curve</p>
                </>
              )}
              {slide === 2 && (
                <>
                  <label htmlFor="fee-amount">
                    Fees after Meteora’s cut{" "}
                    <b>
                      {fees} {symbol}
                    </b>
                  </label>
                  <input
                    id="fee-amount"
                    type="range"
                    min="10"
                    max="500"
                    step="10"
                    value={fees}
                    onChange={(e) => change(Number(e.target.value))}
                  />
                  <div className="learn-bar" />
                  {["Creator", "Burn", "Canon"].map((label, i) => (
                    <div className="learn-line" key={label}>
                      <span>
                        {label} {i ? 10 : 80}%
                      </span>
                      <b>
                        {(fees / 10) * (i ? 1 : 8)} {symbol}
                      </b>
                    </div>
                  ))}
                </>
              )}
              {slide === 3 && (
                <>
                  <strong>
                    {fees / 10} {symbol} burned
                  </strong>
                  <p>
                    When Canon claims {fees / 5} {symbol}
                  </p>
                  <div className="learn-line">
                    <span>Removed from supply</span>
                    <b>50%</b>
                  </div>
                  <div className="learn-line">
                    <span>Kept by Canon</span>
                    <b>50%</b>
                  </div>
                  {burned[symbol] && (
                    <div className="learn-line learn-total">
                      <span>Burned so far</span>
                      <b>
                        {burned[symbol]} {symbol}
                      </b>
                    </div>
                  )}
                </>
              )}
              {slide === 4 && (
                <>
                  <LockKeyhole size={38} />
                  <strong>
                    {token} / {symbol}
                  </strong>
                  <p>Permanent liquidity split</p>
                  <div className="learn-line">
                    <span>Creator position</span>
                    <b>80%</b>
                  </div>
                  <div className="learn-line">
                    <span>Canon position</span>
                    <b>20%</b>
                  </div>
                </>
              )}
            </div>
          </div>
        </section>
      ))}
      <footer>
        <Link href="/">Explore markets</Link>
        <Link href="/launch" className="launch-shortcut">
          <Plus size={17} aria-hidden /> Launch token
        </Link>
      </footer>
    </article>
  )
}
