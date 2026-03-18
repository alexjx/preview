package fsview

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

type Kind int

const (
	KindBinary Kind = iota
	KindMarkdown
	KindText
	KindHTML
	KindImage
)

var ErrEscape = errors.New("path escapes root")

func Resolve(root, reqPath string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	absRoot, err = filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", err
	}

	if hasParentRef(reqPath) {
		return "", ErrEscape
	}

	clean := path.Clean("/" + reqPath)
	rel := strings.TrimPrefix(clean, "/")
	target := filepath.Join(absRoot, filepath.FromSlash(rel))

	if !withinRoot(absRoot, target) {
		return "", ErrEscape
	}

	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return target, nil
		}
		return "", err
	}
	if !withinRoot(absRoot, resolved) {
		return "", ErrEscape
	}
	return target, nil
}

func Classify(name string) Kind {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".md", ".markdown":
		return KindMarkdown
	case ".html", ".htm":
		return KindHTML
	case ".txt", ".log", ".csv", ".json", ".yaml", ".yml", ".toml", ".xml", ".go", ".js", ".ts", ".css", ".sh", ".py":
		return KindText
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".ico":
		return KindImage
	default:
		return KindBinary
	}
}

func withinRoot(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	if root == target {
		return true
	}
	prefix := root + string(filepath.Separator)
	return strings.HasPrefix(target, prefix)
}

func hasParentRef(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

func DirEntryName(e fs.DirEntry) string {
	return fmt.Sprint(e.Name())
}
