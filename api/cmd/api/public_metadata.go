package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
)

var publicAssets = &http.Client{
	Timeout:       5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Only the CID comes from the caller. Never follow a user-supplied host or redirect.
func readAsset(ctx context.Context, client *http.Client, prefix, uri, kind string, limit int64) ([]byte, error) {
	id, ok := strings.CutPrefix(uri, prefix)
	if !ok || !assetID.MatchString(id) {
		return nil, errors.New("invalid asset URI")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, prefix+id, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	media, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if err != nil || res.StatusCode != http.StatusOK || media != kind {
		return nil, errors.New("unexpected asset response")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(data)) > limit || contentID(data) != id {
		return nil, errors.New("invalid asset content")
	}
	return data, nil
}

func verifyMetadata(ctx context.Context, client *http.Client, rawOrigin string, q request) error {
	origin := publicOrigin(rawOrigin)
	if origin == "" {
		return errors.New("Public artwork hosting is unavailable.")
	}
	prefix := origin + "/api/assets/"
	data, err := readAsset(ctx, client, prefix, q.URI, "application/json", 32<<10)
	var doc tokenDocument
	if err != nil || json.Unmarshal(data, &doc) != nil || doc.Name != q.Name || doc.Symbol != q.Symbol {
		return errors.New("Public metadata is unavailable or does not match the token. Check the name, symbol and metadata URL.")
	}
	picture, err := readAsset(ctx, client, prefix, doc.Image, "image/jpeg", 1<<20)
	if err != nil {
		return errors.New("The public token image is unavailable or has changed.")
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(picture))
	if err != nil || cfg.Width != cfg.Height || cfg.Width > 1024 {
		return errors.New("Expected a square JPEG up to 1024 pixels.")
	}
	if _, err := jpeg.Decode(bytes.NewReader(picture)); err != nil {
		return errors.New("The public token image could not be decoded.")
	}
	return nil
}
