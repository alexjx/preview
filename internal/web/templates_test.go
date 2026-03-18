package web

import (
	"bytes"
	"strings"
	"testing"
)

func TestDirectoryRenderUsesPreviewPrefix(t *testing.T) {
	page := DirectoryPage{
		Path:       "/",
		ParentHref:  "",
		Entries: []DirectoryEntry{
			{Name: "docs", Href: "/browse/docs/", IsDir: true},
			{Name: "note.txt", Href: "/preview/note.txt", IsDir: false},
		},
	}

	var buf bytes.Buffer
	if err := RenderDirectory(&buf, page); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, `/preview/note.txt`) {
		t.Fatalf("expected preview prefix in output: %s", out)
	}
}

func TestMarkdownRenderIncludesModernShell(t *testing.T) {
	page := MarkdownPage{
		Title:   "Readme",
		Source:  "/preview/readme.md",
		Content: "<h1>Hello</h1>",
	}

	var buf bytes.Buffer
	if err := RenderMarkdown(&buf, page); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, `markdown-shell`) {
		t.Fatalf("expected markdown shell class in output: %s", out)
	}
	if !strings.Contains(out, `Hello`) {
		t.Fatalf("expected content in output: %s", out)
	}
}
