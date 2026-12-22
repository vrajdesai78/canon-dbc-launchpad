import Link from "next/link"
import { Plus } from "lucide-react"
import { SiteNav } from "./site-nav"
import { Connect } from "./wallet"
import { HeaderSearch } from "./header-search"
import { Suspense } from "react"

export function SiteHeader() {
  return (
    <header className="mast">
      <div className="shell mast-inner">
        <div className="mast-start">
          <Link href="/" className="mast-logo">
            <svg width="24" height="24" viewBox="2 2 12 12" aria-hidden>
              <path
                d="M2 2H14V6H12V4H4V12H12V10H14V14H2ZM6 6H10V10H6Z"
                fill="currentColor"
              />
            </svg>
            Canon
          </Link>
          <SiteNav />
        </div>
        <Suspense fallback={<div className="header-search" />}>
          <HeaderSearch />
        </Suspense>
        <div className="mast-actions">
          <Link
            href="/launch"
            className="launch-shortcut"
            aria-label="Launch token"
          >
            <Plus size={17} />
            <span className="launch-label">Launch token</span>
          </Link>
          <Connect />
        </div>
      </div>
    </header>
  )
}
