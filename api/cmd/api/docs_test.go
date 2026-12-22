package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vrajdesai78/canon/api/internal/launch"
)

func TestReference(t *testing.T) {
	mux := routes(t.Context(), &launch.Service{})
	h := withAdmission(mux)
	type content struct {
		Content map[string]struct{ Example json.RawMessage }
	}
	var doc struct {
		Paths map[string]map[string]struct {
			OperationID string
			Summary     string
			RequestBody content
			Responses   map[string]content
		}
	}
	for _, path := range []string{"/docs", "/docs/init.js", "/openapi.json"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(path, w.Code)
		}
		if path == "/openapi.json" {
			require(t, json.Unmarshal(w.Body.Bytes(), &doc))
		}
	}
	seen := map[string]bool{}
	for path, methods := range doc.Paths {
		for method, op := range methods {
			if op.OperationID == "" || seen[op.OperationID] || op.Summary == "" || len(op.Responses["200"].Content["application/json"].Example) == 0 {
				t.Fatal(method, path)
			}
			seen[op.OperationID] = true
			if method == "post" && (len(op.RequestBody.Content["application/json"].Example) == 0 || op.Responses["429"].Content == nil) {
				t.Fatal(path)
			}
			req := httptest.NewRequest(strings.ToUpper(method), strings.NewReplacer("{mint}", "mint", "{cid}", "cid").Replace(path), nil)
			// Resolve against the real mux without executing any RPC or journal work.
			_, pattern := mux.Handler(req)
			if pattern == "" {
				t.Fatal("unregistered operation", path)
			}
		}
	}
	if len(seen) != 21 {
		t.Fatal("check the API inventory", len(seen))
	}
}
