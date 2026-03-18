package fsview

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveRejectsEscape(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "escape.txt")
	if err := os.WriteFile(outside, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Resolve(root, "../"+filepath.Base(outside))
	if err == nil {
		t.Fatal("expected path escape to be rejected")
	}
}

func TestResolveKeepsInRoot(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "docs", "note.md")
	if err := os.MkdirAll(filepath.Dir(inside), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inside, []byte("# hi"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := Resolve(root, "/docs/note.md")
	if err != nil {
		t.Fatal(err)
	}
	if got != inside {
		t.Fatalf("resolve mismatch: got %q want %q", got, inside)
	}
}

func TestClassifyByExtension(t *testing.T) {
	tests := []struct {
		name string
		want Kind
	}{
		{name: "readme.md", want: KindMarkdown},
		{name: "page.html", want: KindHTML},
		{name: "note.txt", want: KindText},
		{name: "image.png", want: KindImage},
		{name: "archive.bin", want: KindBinary},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Classify(tt.name); got != tt.want {
				t.Fatalf("classify mismatch: got %v want %v", got, tt.want)
			}
		})
	}
}

