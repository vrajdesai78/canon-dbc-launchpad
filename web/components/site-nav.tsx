"use client"
import Link, { useLinkStatus } from "next/link"
import { usePathname } from "next/navigation"
function Pending() {
  const { pending } = useLinkStatus()
  return pending ? <span aria-hidden className="route-progress" /> : null
}
const links = [
  ["/", "Explore"],
  ["/holdings", "Holdings"],
  ["/creator", "Creator"],
  ["/info", "Info"],
]
export function SiteNav() {
  const path = usePathname()
  return (
    <nav aria-label="Primary" className="route-tabs">
      {links.map(([href, label]) => (
        <Link
          key={href}
          href={href}
          aria-current={
            path === href || (href === "/" && path.startsWith("/projects/"))
              ? "page"
              : undefined
          }
        >
          {label}
          <Pending />
        </Link>
      ))}
    </nav>
  )
}
