import Link from "next/link"
import { Aperture, Plus } from "lucide-react"
import { SiteNav } from "./site-nav"
import { Connect } from "./wallet"

export function SiteHeader() {
  return (
    <header className="mast">
      <div className="shell mast-inner">
        <Link
          href="/"
          className="flex items-center gap-2 text-2xl font-extrabold tracking-tight"
        >
          <Aperture size={31} strokeWidth={2.4} />
          Canon
        </Link>
        <SiteNav />
        <div className="mast-actions">
          <Link href="/studio" className="launch-shortcut">
            <Plus size={17} />
            Launch token
          </Link>
          <Connect />
        </div>
      </div>
    </header>
  )
}
