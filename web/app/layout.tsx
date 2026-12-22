import type { Metadata, Viewport } from "next"
import {
  Schibsted_Grotesk,
  Source_Code_Pro,
  Source_Serif_4,
} from "next/font/google"

import "./globals.css"
import "./polish.css"
import "./home.css"
import { WalletProvider } from "@/components/wallet"
import { SiteHeader } from "@/components/site-header"
import { ThemeProvider } from "@/components/theme-provider"
import { cn } from "@/lib/utils"

const sans = Schibsted_Grotesk({
  subsets: ["latin"],
  variable: "--font-sans",
})

const serif = Source_Serif_4({
  subsets: ["latin"],
  variable: "--font-serif",
})

const mono = Source_Code_Pro({
  subsets: ["latin"],
  variable: "--font-mono",
})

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
      className={cn(
        "dark antialiased",
        sans.variable,
        serif.variable,
        mono.variable
      )}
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
