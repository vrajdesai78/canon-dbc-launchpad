package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetadata(t *testing.T) {
	for _, origin := range []string{"", "https://canon.example"} {
		dir := t.TempDir()
		mux := http.NewServeMux()
		metadataRoutes(mux, dir, origin)
		var config struct{ Origin string }
		exercise(t, mux, "/v1/metadata", nil, 200, &config)
		if config.Origin != origin {
			t.Fatal("unexpected public origin", config.Origin)
		}
		var picture bytes.Buffer
		if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 64, 64))); err != nil {
			t.Fatal(err)
		}
		draft := tokenInput{Name: "Paper Kite", Symbol: "KITE", Image: picture.Bytes(), Description: "A paper kite.", Website: "https://example.org"}
		upload := func(status int) string {
			data, _ := json.Marshal(draft)
			req := httptest.NewRequest("POST", "/v1/metadata", bytes.NewReader(data))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if w.Code != status {
				t.Fatalf("status %d: %s", w.Code, w.Body)
			}
			var result struct {
				URI       string
				LocalOnly *bool
			}
			json.Unmarshal(w.Body.Bytes(), &result)
			if status == 200 && (result.LocalOnly == nil || *result.LocalOnly != (origin == "")) {
				t.Fatal("localOnly mismatch")
			}
			return result.URI
		}
		uri := upload(200)
		if uri == "" || uri != upload(200) {
			t.Fatal("not stable")
		}
		prefix := "ipfs://"
		if origin != "" {
			prefix = origin + "/api/assets/"
		}
		read := func(uri, kind string) []byte {
			id := strings.TrimPrefix(uri, prefix)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("GET", "/v1/assets/"+id, nil))
			if w.Code != 200 || w.Header().Get("Content-Type") != kind || contentID(w.Body.Bytes()) != id {
				t.Fatal("bad asset", uri, w.Code)
			}
			return w.Body.Bytes()
		}
		var doc tokenDocument
		if json.Unmarshal(read(uri, "application/json"), &doc) != nil || doc.Symbol != "KITE" || doc.Extensions["website"] != draft.Website {
			t.Fatal(doc)
		}
		read(doc.Image, "image/jpeg")
		draft.Name = "Other"
		if upload(200) == uri {
			t.Fatal("changed content reused URI")
		}
		draft.Website = "javascript:alert(1)"
		upload(422)
		draft.Website = ""
		draft.Image = []byte("invalid")
		upload(422)
	}
}

func TestMetadataExample(t *testing.T) {
	mux := http.NewServeMux()
	metadataRoutes(mux, t.TempDir(), "")
	var picture bytes.Buffer
	require(t, png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 64, 64))))
	var response struct{ URI string }
	exercise(t, mux, "/v1/metadata", tokenInput{Name: "Paper Kite", Symbol: "KITE", Image: picture.Bytes()}, 200, &response)
	w := httptest.NewRecorder()
	path := "/v1/assets/" + strings.TrimPrefix(response.URI, "ipfs://")
	mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
		t.Fatal("asset missing")
	}
}

func TestMetadataOrigin(t *testing.T) {
	for _, test := range []struct{ raw, want string }{
		{"https://cdn.example.org/", "https://cdn.example.org"},
		{"https://assets.example.org:8443", "https://assets.example.org:8443"},
		{"http://cdn.example.org", ""}, {"https://cdn.example.org/path", ""},
		{"https://user:pass@cdn.example.org", ""}, {"https://127.0.0.1", ""},
		{"https://cdn.example.org?foo=bar", ""}, {"https://cdn.example.org#frag", ""},
	} {
		mux := http.NewServeMux()
		metadataRoutes(mux, t.TempDir(), test.raw)
		var cfg struct{ Origin string }
		exercise(t, mux, "/v1/metadata", nil, 200, &cfg)
		if cfg.Origin != test.want {
			t.Fatalf("unexpected origin %q", cfg.Origin)
		}
		if test.want == "" {
			exercise(t, mux, "/v1/metadata", tokenInput{}, 503, nil)
		}
	}
}
