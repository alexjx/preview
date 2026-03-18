package fsview

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadDirSortsDirectoriesFirst(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, "docs"))
	mustWrite(t, filepath.Join(root, "z.txt"), "z")
	mustWrite(t, filepath.Join(root, "a.txt"), "a")

	listing, err := ReadDir(root, "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(listing.Entries) != 3 {
		t.Fatalf("entry count mismatch: got %d", len(listing.Entries))
	}
	if !listing.Entries[0].IsDir {
		t.Fatalf("expected first entry to be directory, got %#v", listing.Entries[0])
	}
	if listing.Entries[0].Name != "docs" {
		t.Fatalf("unexpected first entry: %#v", listing.Entries[0])
	}
	if listing.Entries[1].Name != "a.txt" || listing.Entries[2].Name != "z.txt" {
		t.Fatalf("unexpected order: %#v", listing.Entries)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

