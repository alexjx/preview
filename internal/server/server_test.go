package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDirectoryListingUsesPreviewPrefix(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, "docs"))
	mustWrite(t, filepath.Join(root, "docs", "note.txt"), "hello")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/browse/docs/", nil)
	New(root).ServeHTTP(rec, req)

	out := rec.Body.String()
	if !strings.Contains(out, `/preview/docs/note.txt`) {
		t.Fatalf("expected preview prefix in directory output: %s", out)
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
