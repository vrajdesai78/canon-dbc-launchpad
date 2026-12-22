import Link from "next/link"
export const metadata = { title: "Page not found" }
export default function NotFound() {
  return (
    <>
      <h1 className="page-title">Page not found</h1>
      <p className="mt-2 mb-5 text-muted-foreground">
        Check the link, or find a token from the market list.
      </p>
      <Link className="market-action" href="/">
        See all markets
      </Link>
    </>
  )
}
