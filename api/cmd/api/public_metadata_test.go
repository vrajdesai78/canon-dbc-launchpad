package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"testing"
)

type assetTransport func(*http.Request) (*http.Response, error)

func (f assetTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPublicMetadata(t *testing.T) {
	const origin = "https://media.example.org"
	const prefix = origin + "/api/assets/"
	var buf bytes.Buffer
	require(t, jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 32, 32)), nil))
	picture := buf.Bytes()
	imageURL := prefix + contentID(picture)
	doc := tokenDocument{Name: "Test", Symbol: "TEST", Image: imageURL}
	encode := func(d tokenDocument) []byte { b, err := json.Marshal(d); require(t, err); return b }
	data := encode(doc)
	q := request{Name: doc.Name, Symbol: doc.Symbol, URI: prefix + contentID(data)}
	client := *publicAssets
	var calls int
	status := 200
	kind := "image/jpeg"
	client.Transport = assetTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Fatal("expected anonymous GET")
		}
		body, media, code := data, "application/json; charset=utf-8", 200
		switch r.URL.String() {
		case q.URI:
		case imageURL:
			body, media, code = picture, kind, status
		default:
			t.Fatalf("unexpected outbound request %s", r.URL)
		}
		return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {media}, "Location": {"https://example.org"}}, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})
	require(t, verifyMetadata(t.Context(), &client, origin, q))
	reject := func(reason string) {
		t.Helper()
		if verifyMetadata(t.Context(), &client, origin, q) == nil {
			t.Fatal("accepted", reason)
		}
	}
	for _, status = range []int{404, 302, 503} {
		reject("unavailable or redirected image")
	}
	status = 200
	kind = "text/html"
	reject("wrong image type")
	kind = "image/jpeg"
	q.Symbol = "OTHER"
	reject("changed symbol")
	q.Symbol = doc.Symbol
	q.Name = "Other"
	reject("changed name")
	q.Name = doc.Name
	data = append(data, ' ')
	reject("substituted JSON")
	picture = []byte("not JPEG")
	data = encode(doc)
	reject("substituted image")
	imageURL = prefix + contentID(picture)
	doc.Image = imageURL
	data = encode(doc)
	q.URI = prefix + contentID(data)
	reject("undecodable image")
	doc.Image = "https://example.org/image"
	data = encode(doc)
	q.URI = prefix + contentID(data)
	reject("foreign image")
	calls = 0
	for _, bad := range []string{"", "https://other.example", "http://media.example.org", "https://media.example.org/path", "https://user@media.example.org", "https://media.example.org?x=1", "https://localhost", "https://127.0.0.1"} {
		if verifyMetadata(t.Context(), &client, bad, q) == nil {
			t.Fatal("accepted origin", bad)
		}
	}
	for _, uri := range []string{"", "ipfs://" + contentID(data), "https://localhost/api/assets/" + contentID(data), q.URI + "?x=1", strings.Replace(q.URI, ".org/", ".org.example.org/", 1)} {
		q.URI = uri
		reject(uri)
	}
	if calls != 0 {
		t.Fatal("fetched untrusted URL")
	}
}
