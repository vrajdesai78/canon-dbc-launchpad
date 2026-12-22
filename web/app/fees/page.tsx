import Link from "next/link"
import { tide } from "@/lib/markets"
import { receipt } from "@/lib/chain"
import { ArrowUpRight } from "lucide-react"
export const metadata = { title: "Fee receipts" }
const rows = [
  [
    "Curve",
    "Builder",
    "646,465",
    "0",
    "+641,465",
    "64zYuf2EJNoWz7GPxYSy1ZWi7LogLHRm6irA62HvSgyxkkq7h2dsU6QFx2YvmSr2X5FXYfUgnT2UdRLPaKP73QiD",
  ],
  [
    "Curve",
    "Artist",
    "161,617",
    "0",
    "+156,617",
    "5TqwTzwv1y58V58pVCNeEGK66KXsE4QBrsKcf3gSX7b547yPpLnHZpn75pkrourBaWEmyLm2LimeYn9VV7T8e8vR",
  ],
  [
    "DAMM v2",
    "Builder",
    "41,263",
    "754,475",
    "−718,212",
    "3Reirgg3GwzPr43a3j6o8WVgRKN1zfpxfUyFFVGLiWi9EFeS8xHC4BitUcwdunyMvvjQmEjNkxaGuEbysCwxyEGd",
  ],
  [
    "DAMM v2",
    "Artist",
    "10,315",
    "754,475",
    "−749,160",
    "3ATUzqKpFDMGkAzLqG4Ti3u6XktwooiGxmVWeAPnN6SvpXVSJ1PCdtaQBnELwLzgwq4oZk1Ba3QvM22hfP6d7kEw",
  ],
]
export default function Fees() {
  return (
    <div className="mx-auto max-w-5xl space-y-7">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="display-title">TIDE fee receipts</h1>
        <Link href={"/projects/" + tide} className="pill-action">
          Open project <ArrowUpRight size={16} />
        </Link>
      </div>
      <p className="text-muted-foreground">
        First four claims · Devnet slot 534833621 · Amounts in lamports
      </p>
      <section className="border-y py-5">
        <div className="grid gap-x-12 gap-y-3 sm:grid-cols-2">
          {[
            ["Trading fees", "1,074,574"],
            ["Protocol", "214,913"],
            ["Paid to wallets", "859,660"],
            ["Rounding", "1"],
          ].map(([label, value]) => (
            <div className="flex items-baseline justify-between" key={label}>
              <p className="text-sm text-muted-foreground">{label}</p>
              <p className="font-semibold tabular-nums">{value}</p>
            </div>
          ))}
        </div>
        <div className="mt-6 flex h-1 overflow-hidden rounded-full">
          <div className="w-4/5 bg-[#c4a46a]" />
          <div className="flex-1 bg-[#f4e2c9]" />
        </div>
        <div className="mt-3 flex flex-wrap justify-between gap-2 font-semibold">
          <span className="text-fee">Builder 80% · 687,728</span>
          <span className="text-[#f4e2c9]">Artist 20% · 171,932</span>
        </div>
      </section>
      <div className="hidden overflow-x-auto sm:block">
        <table className="w-full min-w-[630px] text-right text-sm tabular-nums">
          <thead>
            <tr>
              {[
                "Source",
                "Wallet",
                "Gross",
                "Rent",
                "Network",
                "Net",
                "Receipt",
              ].map((label) => (
                <th className="py-4 first:text-left" key={label}>
                  {label}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map(([source, role, gross, rent, net, sig]) => (
              <tr key={sig} className="border-t">
                <td className="py-5 text-left">{source}</td>
                <td>{role}</td>
                <td>{gross}</td>
                <td>{rent}</td>
                <td>5,000</td>
                <td>{net}</td>
                <td>
                  <a
                    className="underline"
                    target="_blank"
                    rel="noreferrer"
                    href={receipt(sig)}
                  >
                    Explorer
                  </a>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="divide-y border-y sm:hidden">
        {rows.map(([source, role, gross, rent, net, sig]) => (
          <section className="space-y-2 py-4 text-sm tabular-nums" key={sig}>
            <h2 className="flex justify-between font-bold">
              {source} · {role}
              <a
                className="font-normal underline"
                href={receipt(sig)}
                target="_blank"
                rel="noreferrer"
              >
                <span className="inline-flex items-center gap-1">
                  Explorer
                  <ArrowUpRight size={14} aria-hidden />
                </span>
              </a>
            </h2>
            <dl className="grid grid-cols-2 gap-2">
              {[
                ["Gross", gross],
                ["Net", net],
                ["Rent", rent],
                ["Network", "5,000"],
              ].map(([label, value]) => (
                <div key={label}>
                  <dt className="text-muted-foreground">{label}</dt>
                  <dd>{value}</dd>
                </div>
              ))}
            </dl>
          </section>
        ))}
      </div>
    </div>
  )
}
