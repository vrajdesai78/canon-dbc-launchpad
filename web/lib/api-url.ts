// Server-side address of the Go API. A trailing slash would turn every request
// into a redirect, which websockets cannot follow.
export const apiURL = (
  process.env.CANON_API_URL ?? "http://127.0.0.1:8080"
).replace(/\/+$/, "")
