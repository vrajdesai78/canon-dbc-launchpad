import type { NextRequest } from "next/server"
const routes = new Set([
  "metadata",
  "quote",
  "quote/preview",
  "buy",
  "sell",
  "fees/claim",
  "launch/config",
  "launch/target",
  "launch/list",
  "launch/pool",
  "launch/inspect",
  "launch/locks",
  "studio",
])
type Params = { params: Promise<{ route: string[] }> }
async function proxy(r: NextRequest, { params }: Params) {
  const path = (await params).route.join("/")
  const asset = /^assets\/bafkrei[a-z2-7]{52}$/.test(path)
  if (
    asset || /^history\/[1-9A-HJ-NP-Za-km-z]{32,44}$/.test(path)
      ? r.method !== "GET"
      : !routes.has(path) ||
        (r.method === "GET" && path !== "studio" && path !== "metadata")
  )
    return Response.json({ error: "Unknown route" }, { status: 404 })
  if (
    r.method === "POST" &&
    r.headers.get("content-type") !== "application/json"
  )
    return new Response(null, { status: 415 })
  if (
    r.method === "POST" &&
    path === "metadata" &&
    (!Number(r.headers.get("content-length")) ||
      Number(r.headers.get("content-length")) > 2097152)
  )
    return Response.json({ error: "Choose a smaller image." }, { status: 413 })
  try {
    const upstream = await fetch(
      (process.env.CANON_API_URL ?? "http://127.0.0.1:8080") +
        "/v1/" +
        path +
        (path.startsWith("history/") &&
        r.nextUrl.searchParams.get("refresh") === "1"
          ? "?refresh=1"
          : ""),
      {
        method: r.method,
        headers: { "Content-Type": "application/json" },
        cache: "no-store",
        body: r.method === "POST" ? await r.text() : undefined,
        signal: AbortSignal.any([r.signal, AbortSignal.timeout(21000)]),
      }
    )
    if (asset)
      return new Response(upstream.body, {
        status: upstream.status,
        headers: {
          "Content-Type":
            upstream.headers.get("content-type") || "application/octet-stream",
          "Cache-Control": upstream.headers.get("cache-control") || "no-store",
          "X-Content-Type-Options": "nosniff",
          "Access-Control-Allow-Origin": "*",
        },
      })
    return Response.json(await upstream.json(), {
      status: upstream.status,
      headers:
        upstream.status === 429
          ? { "Retry-After": upstream.headers.get("Retry-After") ?? "1" }
          : {},
    })
  } catch {
    return Response.json(
      { error: "Canon is unavailable. Try again shortly." },
      { status: 503 }
    )
  }
}
export { proxy as POST, proxy as GET }
