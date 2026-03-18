package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDefaultAddressIs8123(t *testing.T) {
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.addr != "0.0.0.0:8123" {
		t.Fatalf("unexpected default addr: %q", cfg.addr)
	}
}

func TestRootDefaultsToCurrentDir(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.root != cwd {
		t.Fatalf("unexpected root: got %q want %q", cfg.root, cwd)
	}
}

func TestParseConfigAcceptsRootAndAddr(t *testing.T) {
	dir := filepath.Clean(t.TempDir())
	cfg, err := parseConfig([]string{"--addr", "127.0.0.1:9999", dir})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.addr != "127.0.0.1:9999" {
		t.Fatalf("unexpected addr: %q", cfg.addr)
	}
	if cfg.root != dir {
		t.Fatalf("unexpected root: %q", cfg.root)
	}
}

func TestAdvertisedURLsIncludeLocalhostAndLanIPs(t *testing.T) {
	got := advertisedURLs("8123", []string{"192.168.1.23", "10.0.0.5", "192.168.1.23"})
	want := []string{
		"http://127.0.0.1:8123",
		"http://localhost:8123",
		"http://10.0.0.5:8123",
		"http://192.168.1.23:8123",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected urls:\n got: %v\nwant: %v", got, want)
	}
}
