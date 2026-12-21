"use client"
import { usePathname } from "next/navigation"
import { Rows } from "@/components/progress"
export default function Loading() {
  const path = usePathname()
  const account = path === "/holdings" || path === "/creator"
  return (
    <div role="status" aria-label="Opening page">
      <div className="placeholder mb-7 h-10 w-44" />
      {path === "/" && (
        <div className="mb-5 grid grid-cols-2 gap-3 md:grid-cols-4">
          {[0, 1, 2, 3].map((i) => (
            <div className="placeholder h-20" key={i} />
          ))}
        </div>
      )}
      {!account && (
        <div className="market-stage mb-6">
          <div className="space-y-6 p-5">
            <div className="placeholder aspect-[3.32]" />
            <div className="placeholder h-8 w-2/5" />
            <div className="placeholder h-4 w-3/5" />
            <div className="placeholder h-20" />
          </div>
          <div className="space-y-7 p-7">
            <div className="placeholder h-11" />
            <div className="placeholder h-16" />
            <div className="placeholder h-5 w-2/3" />
            <div className="placeholder h-12" />
          </div>
        </div>
      )}
      <Rows />
    </div>
  )
}
