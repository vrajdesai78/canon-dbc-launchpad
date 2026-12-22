import type { NextConfig } from "next"
import { mkdirSync, readFileSync, writeFileSync, existsSync } from "node:fs"
import { createRequire } from "node:module"

// Kit 0.2.6 ignores env in registerMwa. Its default selector prefers
// mainnet. Build a Devnet-only copy without editing installed dependencies.
const loadPackage = createRequire(import.meta.url)
const entry = loadPackage.resolve("@jup-ag/wallet-adapter")
let kit = readFileSync(entry, "utf8")
function replaceOnce(before: string, after: string) {
  if (kit.split(before).length !== 2)
    throw Error(
      "Review Jupiter Devnet restrictions before upgrading the wallet kit."
    )
  kit = kit.replace(before, after)
}
replaceOnce(
  "chains: ['solana:mainnet', 'solana:devnet']",
  "chains: ['solana:devnet']"
)
const output = "build/jupiter-devnet.js"
mkdirSync("build", { recursive: true })
if (!existsSync(output) || readFileSync(output, "utf8") !== kit)
  writeFileSync(output, kit)
const nextConfig: NextConfig = {
  devIndicators: false,
  poweredByHeader: false,
  // Keep other sites from framing a page that opens wallets.
  headers: async () => [
    {
      source: "/:path*",
      headers: [
        { key: "Content-Security-Policy", value: "frame-ancestors 'none'" },
        { key: "X-Content-Type-Options", value: "nosniff" },
        { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
      ],
    },
  ],
  // Wallets may have saved the first drawings, which photos replaced.
  redirects: async () => [
    { source: "/studio", destination: "/launch", permanent: true },
    {
      source:
        "/ecosystems/:token(DRIP|GUILD|ARMY|JPD|GUARD|YLAB|BREW|ARCADE).svg",
      destination: "/ecosystems/:token.jpg",
      permanent: false,
    },
  ],
}
export default nextConfig
