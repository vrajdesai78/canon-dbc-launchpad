"use client"
import { useEffect } from "react"
import { usePathname, useRouter } from "next/navigation"

// Names what changed. Figures always come from the usual reads.
type Event = { type: "market" | "launch" | "resume"; mint?: string }
const listeners = new Set<(e: Event) => void>()
export function onLive(listen: (e: Event) => void) {
  listeners.add(listen)
  return () => {
    listeners.delete(listen)
  }
}

// One socket for the whole visit. Pages keep their slower timers, so losing it
// only makes updates less frequent.
function connect(url: string) {
  let socket: WebSocket | undefined,
    retry: ReturnType<typeof setTimeout>,
    wait = 1000,
    dropped = false,
    stopped = false
  const emit = (e: Event) => listeners.forEach((listen) => listen(e))
  function open() {
    clearTimeout(retry)
    if (stopped || document.hidden || socket) return
    const ws = new WebSocket(url)
    socket = ws
    let opened = 0
    ws.onopen = () => {
      opened = Date.now()
      if (dropped) emit({ type: "resume" })
      dropped = false
    }
    ws.onmessage = ({ data }) => {
      try {
        const e = JSON.parse(data) as Event
        if (["market", "launch", "resume"].includes(e.type)) emit(e)
      } catch {}
    }
    ws.onclose = () => {
      if (socket === ws) socket = undefined
      dropped = true
      wait =
        opened && Date.now() - opened > 30000 ? 1000 : Math.min(wait * 2, 60000)
      if (!stopped) retry = setTimeout(open, wait * (0.5 + Math.random()))
    }
  }
  open()
  document.addEventListener("visibilitychange", open)
  return () => {
    stopped = true
    clearTimeout(retry)
    document.removeEventListener("visibilitychange", open)
    socket?.close()
  }
}

export function LiveUpdates({ url }: { url: string }) {
  const router = useRouter()
  const path = usePathname()
  useEffect(() => connect(url), [url])
  useEffect(() => {
    // The launch form and guide show no prices.
    if (!/^\/(|holdings|creator|projects\/.+)$/.test(path)) return
    let timer: ReturnType<typeof setTimeout> | undefined
    let last = 0
    const stop = onLive((e) => {
      if (
        path.startsWith("/projects/") &&
        e.mint &&
        path !== "/projects/" + e.mint
      )
        return
      if (timer || document.hidden) return
      timer = setTimeout(
        () => {
          timer = undefined
          last = Date.now()
          router.refresh()
        },
        Math.max(100, last + 1500 - Date.now())
      )
    })
    return () => {
      stop()
      clearTimeout(timer)
    }
  }, [path, router])
  return null
}
