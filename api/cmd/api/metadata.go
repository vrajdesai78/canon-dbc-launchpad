package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base32"
	"encoding/json"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type tokenInput struct {
	Name        string `json:"name"`
	Symbol      string `json:"symbol"`
	Description string `json:"description"`
	Image       []byte `json:"image"`
	Website     string `json:"website"`
	Twitter     string `json:"twitter"`
	Telegram    string `json:"telegram"`
}

type tokenDocument struct {
	Name        string            `json:"name"`
	Symbol      string            `json:"symbol"`
	Description string            `json:"description"`
	Image       string            `json:"image"`
	External    string            `json:"external_url,omitempty"`
	Extensions  map[string]string `json:"extensions,omitempty"`
}

var assetID = regexp.MustCompile("^bafkrei[a-z2-7]{52}$")
var symbolPattern = regexp.MustCompile("^[A-Z0-9]{1,10}$")

// Raw, single-block CIDv1 with SHA-256. Hashing alone does not publish to IPFS.
func contentID(data []byte) string {
	sum := sha256.Sum256(data)
	return "b" + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(append([]byte{1, 0x55, 0x12, 32}, sum[:]...)))
}

func validLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && len(s) <= 300
}

// Only server configuration can select the host used for public asset reads.
func publicOrigin(raw string) string {
	origin := strings.TrimSuffix(raw, "/")
	u, err := url.Parse(origin)
	if err != nil || !validLink(origin) || origin != "https://"+u.Host || len(origin+"/api/assets/")+59 > 200 {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return ""
	}
	if ip, err := netip.ParseAddr(host); err == nil && (!ip.IsGlobalUnicast() || ip.IsPrivate()) {
		return ""
	}
	return origin
}

func metadataRoutes(mux *http.ServeMux, dir, origin string) {
	metadataWithLimit(mux, dir, origin, 4096)
}
func metadataWithLimit(mux *http.ServeMux, dir, origin string, limit int) {
	var lock sync.Mutex
	host := publicOrigin(origin)
	mux.HandleFunc("GET /v1/metadata", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"origin": host})
	})
	prefix := "ipfs://"
	if host != "" {
		prefix = host + "/api/assets/"
	}
	mux.HandleFunc("GET /v1/assets/{cid}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("cid")
		if !assetID.MatchString(id) {
			http.NotFound(w, r)
			return
		}
		data, err := os.ReadFile(filepath.Join(dir, id))
		if err != nil || contentID(data) != id {
			http.NotFound(w, r)
			return
		}
		kind := "image/jpeg"
		if json.Valid(data) {
			kind = "application/json"
		}
		w.Header().Set("Content-Type", kind)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write(data)
	})
	mux.HandleFunc("POST /v1/metadata", func(w http.ResponseWriter, r *http.Request) {
		fail := func(code int, msg string) { reply(w, code, map[string]string{"error": msg}) }
		lock.Lock()
		existing, readErr := os.ReadDir(dir)
		lock.Unlock()
		if (readErr != nil && !os.IsNotExist(readErr)) || len(existing) >= limit {
			fail(503, "Artwork storage unavailable or full.")
			return
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			fail(415, "Send a JSON request.")
			return
		}
		if origin != "" && host == "" {
			fail(503, "Check the server artwork hosting configuration.")
			return
		}
		var in tokenInput
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
			fail(400, "Invalid upload. Choose a smaller image.")
			return
		}
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" || len(in.Name) > 32 || !symbolPattern.MatchString(in.Symbol) || len(in.Description) > 2400 {
			fail(422, "Check the name, ticker and description.")
			return
		}
		links := map[string]string{}
		for k, v := range map[string]string{"twitter": in.Twitter, "telegram": in.Telegram, "website": in.Website} {
			if v != "" {
				if !validLink(v) {
					fail(422, "Use HTTPS for social links and your website.")
					return
				}
				links[k] = v
			}
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(in.Image))
		if err != nil || cfg.Width < 1 || cfg.Width != cfg.Height || cfg.Width > 1024 {
			fail(422, "Choose a square PNG or JPEG up to 1024 pixels.")
			return
		}
		img, _, err := image.Decode(bytes.NewReader(in.Image))
		if err != nil {
			fail(422, "This image could not be read.")
			return
		}
		var picture bytes.Buffer
		if jpeg.Encode(&picture, img, &jpeg.Options{Quality: 90}) != nil || picture.Len() > 1<<20 {
			fail(422, "Choose a smaller image.")
			return
		}
		photoID := contentID(picture.Bytes())
		doc, _ := json.Marshal(tokenDocument{in.Name, in.Symbol, in.Description, prefix + photoID, in.Website, links})
		id := contentID(doc)
		lock.Lock()
		defer lock.Unlock()
		if err = os.MkdirAll(dir, 0700); err != nil {
			fail(503, "Artwork storage unavailable.")
			return
		}
		files, err := os.ReadDir(dir)
		count := len(files)
		for _, key := range []string{photoID, id} {
			if _, e := os.Stat(filepath.Join(dir, key)); os.IsNotExist(e) {
				count++
			}
		}
		if err != nil || count > limit {
			fail(503, "Artwork storage unavailable or full.")
			return
		}
		for key, data := range map[string][]byte{photoID: picture.Bytes(), id: doc} {
			path := filepath.Join(dir, key)
			if _, err = os.Stat(path); err == nil {
				continue
			}
			if err = os.WriteFile(path+".tmp", data, 0600); err != nil || os.Rename(path+".tmp", path) != nil {
				fail(503, "Could not save the token artwork.")
				return
			}
		}
		reply(w, 200, map[string]any{"uri": prefix + id, "image": prefix + photoID, "localOnly": origin == ""})
	})
}
