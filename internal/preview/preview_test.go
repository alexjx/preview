package preview

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTextServedAsPlainText(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "note.txt"), "hello")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/preview/note.txt", nil)
	New(root).ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("unexpected content type: %q", ct)
	}
	if got := rec.Body.String(); got != "hello" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestHTMLServedAsHTML(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "page.html"), "<h1>ok</h1>")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/preview/page.html", nil)
	New(root).ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("unexpected content type: %q", ct)
	}
	if got := rec.Body.String(); !strings.Contains(got, "<h1>ok</h1>") {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestImageServedInline(t *testing.T) {
	root := t.TempDir()
	imgPath := filepath.Join(root, "pic.png")
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	mustWriteBytes(t, imgPath, buf.Bytes())

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/preview/pic.png", nil)
	New(root).ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "image/png") {
		t.Fatalf("unexpected content type: %q", ct)
	}
	if got := rec.Body.Bytes(); len(got) == 0 {
		t.Fatal("expected image body")
	}
}

func TestBinaryServedAsDownload(t *testing.T) {
	root := t.TempDir()
	mustWriteBytes(t, filepath.Join(root, "blob.bin"), []byte{0x01, 0x02, 0x03})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/preview/blob.bin", nil)
	New(root).ServeHTTP(rec, req)

	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Fatalf("expected attachment disposition, got %q", cd)
	}
}

func TestMarkdownRendersStyledHTML(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "readme.md"), "# Hello\n\n- one")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/preview/readme.md", nil)
	New(root).ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("unexpected content type: %q", ct)
	}
	out := rec.Body.String()
	if !strings.Contains(out, `markdown-shell`) {
		t.Fatalf("expected markdown shell in output: %s", out)
	}
	if !strings.Contains(out, "<h1") {
		t.Fatalf("expected rendered markdown content: %s", out)
	}
}

func mustWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func mustWriteBytes(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
