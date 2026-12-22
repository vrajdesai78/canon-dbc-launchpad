"use client"
import { usePathname } from "next/navigation"
import { Rows } from "@/components/progress"
export default function Loading() {
  const path = usePathname()
  const account = path === "/holdings" || path === "/creator"
  if (path === "/")
    return (
      <div role="status" aria-label="Opening markets" className="home-board">
        <div className="board-tools">
          <div className="placeholder h-10 w-28" />
          <div className="placeholder h-10 w-full max-w-sm" />
        </div>
        <div className="home-columns">
          {[0, 1, 2].map((i) => (
            <div className="home-section" key={i} data-visible={i === 0}>
              <div className="placeholder mb-4 h-7 w-36" />
              {[0, 1, 2].map((j) => (
                <div className="flex items-center gap-4 py-5" key={j}>
                  <div className="placeholder size-14 shrink-0" />
                  <div className="grid flex-1 gap-3">
                    <div className="placeholder h-4 w-3/4" />
                    <div className="placeholder h-3 w-1/2" />
                  </div>
                  <div className="placeholder h-12 w-24" />
                </div>
              ))}
            </div>
          ))}
        </div>
      </div>
    )
  return (
    <div role="status" aria-label="Opening page">
      <div className="placeholder mb-7 h-10 w-44" />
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
