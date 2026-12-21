package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// TestTradingRejectsInvalidRequests exercises failures that must precede RPC.
func TestTradingRejectsInvalidRequests(t *testing.T) {
	h := handler(nil)
	for _, tc := range []struct {
		name, route, body string
		want              int
	}{
		{"number", "quote", `{"amount":10}`, 400},
		{"decimal", "quote", `{"amount":"1.2","side":"buy"}`, 422},
		{"zero", "quote", `{"amount":"0","side":"sell"}`, 422},
		{"overflow", "quote", `{"amount":"18446744073709551616","side":"buy"}`, 422},
		{"slippage", "quote", `{"amount":"10","side":"buy","slippageBps":1001}`, 422},
		{"mode", "quote", `{"amount":"10","side":"buy","mode":"bad"}`, 422},
		{"wallet", "quote", `{"amount":"10","side":"buy"}`, 422},
		{"override", "buy", `{"quoteId":"abc","minimumAmountOut":"0"}`, 400},
		{"unknown", "sell", `{"quoteId":"abc"}`, 409},
		{"receiver", "fees/claim", `{"receiver":"another"}`, 400},
		{"trailing", "fees/claim", `{}{}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/v1/"+tc.route, strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want || strings.Contains(w.Body.String(), "unsignedTransaction") {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
		})
	}
}
