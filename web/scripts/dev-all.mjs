import { spawn } from "node:child_process"
import { setTimeout as sleep } from "node:timers/promises"

const base = process.env.CANON_API_URL || "http://127.0.0.1:8080"
async function healthy() {
  const res = await fetch(base + "/health", {
    signal: AbortSignal.timeout(1800),
  }).catch(() => null)
  if (!res) return false
  const data = await res.json()
  if (!res.ok || data.network !== "devnet" || data.preset !== "canon-v1")
    throw Error("Expected a Canon Devnet API at " + base)
  return true
}

let api, web
function stop() {
  for (const child of [web, api]) {
    if (child?.pid && child.exitCode === null && child.signalCode === null) {
      try {
        process.kill(-child.pid, "SIGTERM")
      } catch {}
    }
  }
}
process.once("SIGINT", stop)
process.once("SIGTERM", stop)
try {
  if (!(await healthy())) {
    if (process.env.CANON_API_URL)
      throw Error("Configured API unavailable at " + base)
    api = spawn("go", ["run", "./cmd/api"], {
      cwd: new URL("../../api/", import.meta.url),
      stdio: "inherit",
      detached: true,
      env: {
        ...process.env,
        SOLANA_RPC_URL:
          process.env.SOLANA_RPC_URL || "https://api.devnet.solana.com",
      },
    })
    api.on("error", console.error)
    const until = Date.now() + 60000
    while (!(await healthy())) {
      if (
        !api.pid ||
        api.exitCode !== null ||
        api.signalCode ||
        Date.now() > until
      )
        throw Error("Canon API failed to start. Check the Go output above.")
      await sleep(400)
    }
  }
  console.log("Canon Devnet API ready at", base)
  web = spawn(
    process.execPath,
    ["node_modules/next/dist/bin/next", "dev", ...process.argv.slice(2)],
    { stdio: "inherit", detached: true }
  )
  process.exitCode = await new Promise((resolve) =>
    web.once("exit", (code) => resolve(code ?? 0))
  )
} finally {
  stop()
}
