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
	const source = `<!-- <pre class="mermaid">example</pre> --><h1>ok</h1>`
	mustWrite(t, filepath.Join(root, "page.html"), source)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/preview/page.html", nil)
	New(root).ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("unexpected content type: %q", ct)
	}
	if got := rec.Body.String(); got != source {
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
	if strings.Contains(out, "/_preview/mermaid-preview.js") {
		t.Fatal("ordinary Markdown should not load the Mermaid renderer")
	}
}

func TestMermaidPreviewLoadsRenderer(t *testing.T) {
	const renderer = `<script defer src="/_preview/mermaid-preview.js"></script>`
	for _, tt := range []struct {
		name, source, want string
	}{
		{
			name:   "diagram.md",
			source: "# Diagram\n\n```mermaid\nflowchart LR\nA --> B\n```",
			want:   `<pre><code class="language-mermaid">flowchart LR`,
		},
		{
			name: "diagram.html",
			source: `<!doctype html><body><img src="image.png"><PRE class="chart mermaid">flowchart LR
A --> B</PRE></BODY>`,
			want: `<img src="image.png"><PRE class="chart mermaid">`,
		},
		{
			name: "fragment.htm",
			source: `<div class=mermaid>flowchart LR
A --> B</div>`,
			want: `<div class=mermaid>`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			mustWrite(t, filepath.Join(root, tt.name), tt.source)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/preview/"+tt.name, nil)
			New(root).ServeHTTP(rec, req)

			out := rec.Body.String()
			if !strings.Contains(out, tt.want) {
				t.Fatalf("missing diagram source %q", tt.want)
			}
			if strings.Count(out, renderer) != 1 {
				t.Fatal("expected one local Mermaid renderer script")
			}
			if bodyEnd := strings.Index(strings.ToLower(out), "</body>"); bodyEnd >= 0 && strings.Index(out, renderer) > bodyEnd {
				t.Fatal("expected renderer script inside the body")
			}
		})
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
