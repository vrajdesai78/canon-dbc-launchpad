// Package api embeds Canon's public HTTP contract in the server binary.
package api

import _ "embed"

//go:embed openapi.json
var contract string

// OpenAPI returns the OpenAPI document as embedded at build time.
func OpenAPI() string { return contract }
