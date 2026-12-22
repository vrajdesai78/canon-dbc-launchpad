"use client"
import { useEffect } from "react"
import { Button } from "@/components/ui/button"
export default function ErrorPage({
  error,
  retry,
}: {
  error: unknown
  retry: () => void
}) {
  useEffect(() => console.error(error), [error])
  return (
    <>
      <h1 className="page-title">This page stopped working</h1>
      <p className="mt-2 mb-5 text-muted-foreground">
        Your wallet and tokens are not affected. If you just signed something,
        check your wallet before trying again.
      </p>
      <Button variant="outline" className="h-11" onClick={retry}>
        Try again
      </Button>
    </>
  )
}
