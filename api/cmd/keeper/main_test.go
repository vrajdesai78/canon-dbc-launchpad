package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReserveOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pool")
	if err := reserve(path, "first"); err != nil {
		t.Fatal(err)
	}
	if err := reserve(path, "second"); !os.IsExist(err) {
		t.Fatal(err)
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != "first" {
		t.Fatal("receipt changed")
	}
}
