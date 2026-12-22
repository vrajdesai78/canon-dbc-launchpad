import type { Metadata, Viewport } from "next"
import { Schibsted_Grotesk, Source_Code_Pro } from "next/font/google"

import "./globals.css"
import "./polish.css"
import "./home.css"
import { WalletProvider } from "@/components/wallet"
import { LiveUpdates } from "@/components/live"
import { SiteHeader } from "@/components/site-header"
import { ThemeProvider } from "@/components/theme-provider"
import { cn } from "@/lib/utils"

const sans = Schibsted_Grotesk({
  subsets: ["latin"],
  variable: "--font-sans",
})

const mono = Source_Code_Pro({
  subsets: ["latin"],
  variable: "--font-mono",
})

// Browsers listen to the API directly, because the web host has no sockets.
const live =
  (process.env.CANON_API_URL ?? "http://127.0.0.1:8080").replace(
    /^http/,
    "ws"
  ) + "/v1/live"

const description =
  "Launch a token priced in MET, JUP, KMNO or BONK and trade it on a bonding curve."

export const metadata: Metadata = {
  metadataBase: new URL("https://canon.vrajdesai.dev"),
  title: {
    default: "Canon",
    template: "%s | Canon",
  },
  description,
  openGraph: { siteName: "Canon", type: "website" },
  twitter: { card: "summary_large_image" },
}

export const viewport: Viewport = { themeColor: "#101010" }

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <html
      lang="en"
      className={cn("dark antialiased", sans.variable, mono.variable)}
      suppressHydrationWarning
    >
      <body>
        <ThemeProvider>
          <a
            href="#content"
            className="sr-only focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:z-10 focus:bg-foreground focus:px-3 focus:py-2 focus:text-background"
          >
            Skip to content
          </a>
          <LiveUpdates url={live} />
          <WalletProvider>
            <SiteHeader />
            <main id="content" className="shell content">
              {children}
            </main>
          </WalletProvider>
        </ThemeProvider>
      </body>
    </html>
  )
}
