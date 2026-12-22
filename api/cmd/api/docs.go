package main

import (
	"io"
	"net/http"

	"github.com/vrajdesai78/canon/api"
)

func documentation(mux *http.ServeMux) {
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, api.OpenAPI())
	})
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; worker-src 'self' blob:; frame-ancestors 'none'")
		io.WriteString(w, `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,"><title>Canon API</title>
<meta name="viewport" content="width=device-width, initial-scale=1"></head>
<body style="background:#151514;color:white">
<div id="reference"></div><a id="fallback" href="/openapi.json" style="color:inherit">Canon OpenAPI specification</a>
<script crossorigin="anonymous" integrity="sha384-xe2T/vWpnA8/GyHv6E94/qAF/Ajwj9UzVI2Q5fRon0voFzu5RRIIc+3+XDsFp5zB" src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.89.0"></script>
<script src="/docs/init.js"></script></body></html>`)
	})
	mux.HandleFunc("GET /docs/init.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		io.WriteString(w, `Scalar.createApiReference('#reference', {
  url: '/openapi.json',
  darkMode: true,
  withDefaultFonts: false,
  agent: { disabled: true },
  hideOpenInAiLinks: true,
  showDeveloperTools: 'never',
  persistAuth: false,
  telemetry: false
})
document.querySelector('#fallback').remove()`)
	})
}
