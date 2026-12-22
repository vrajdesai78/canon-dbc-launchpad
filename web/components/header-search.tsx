"use client"
import { FormEvent, useEffect, useRef } from "react"
import { usePathname, useRouter, useSearchParams } from "next/navigation"
import { Search, X } from "lucide-react"

export function HeaderSearch() {
  const router = useRouter()
  const path = usePathname()
  const params = useSearchParams()
  const input = useRef<HTMLInputElement>(null)
  const current = path === "/" ? (params.get("q") ?? "") : ""
  useEffect(() => {
    function shortcut(e: KeyboardEvent) {
      if (
        e.key === "/" &&
        !e.ctrlKey &&
        !e.metaKey &&
        !e.altKey &&
        document.activeElement === document.body
      ) {
        e.preventDefault()
        input.current?.focus()
      }
    }
    window.addEventListener("keydown", shortcut)
    return () => window.removeEventListener("keydown", shortcut)
  }, [])
  function go(q: string) {
    router.push(q ? "/?q=" + encodeURIComponent(q) : "/")
  }
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    go(String(new FormData(event.currentTarget).get("q") ?? "").trim())
  }
  return (
    <form
      className="header-search"
      onSubmit={submit}
      role="search"
      aria-label="Search markets"
    >
      <Search size={17} aria-hidden />
      <input
        ref={input}
        key={current}
        name="q"
        aria-label="Search name or mint"
        placeholder="Search name or mint"
        defaultValue={current}
      />
      {current ? (
        <button type="button" aria-label="Clear search" onClick={() => go("")}>
          <X size={17} />
        </button>
      ) : (
        <kbd aria-hidden>/</kbd>
      )}
    </form>
  )
}
