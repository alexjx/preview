package fsview

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"
	"time"
)

type Entry struct {
	Name    string
	Href    string
	IsDir   bool
	Size    int64
	ModTime time.Time
	Kind    Kind
}

type Listing struct {
	Path       string
	ParentHref  string
	Entries    []Entry
}

func ReadDir(root, reqPath string) (Listing, error) {
	target, err := Resolve(root, reqPath)
	if err != nil {
		return Listing{}, err
	}

	info, err := os.Stat(target)
	if err != nil {
		return Listing{}, err
	}
	if !info.IsDir() {
		return Listing{}, fmt.Errorf("%s is not a directory", reqPath)
	}

	displayPath := browseDisplayPath(reqPath)
	entries, err := os.ReadDir(target)
	if err != nil {
		return Listing{}, err
	}

	out := make([]Entry, 0, len(entries))
	for _, de := range entries {
		meta, err := de.Info()
		if err != nil {
			return Listing{}, err
		}
		childPath := path.Join(strings.TrimSuffix(displayPath, "/"), de.Name())
		if displayPath == "/" {
			childPath = "/" + de.Name()
		}
		entry := Entry{
			Name:    de.Name(),
			IsDir:   de.IsDir(),
			Size:    meta.Size(),
			ModTime: meta.ModTime(),
		}
		if entry.IsDir {
			entry.Href = browseHref(childPath)
		} else {
			entry.Href = previewHref(childPath)
		}
		if entry.IsDir {
			entry.Kind = KindBinary
		} else {
			entry.Kind = Classify(de.Name())
		}
		out = append(out, entry)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})

	return Listing{
		Path:      displayPath,
		ParentHref: parentBrowseHref(displayPath),
		Entries:   out,
	}, nil
}

func browseDisplayPath(reqPath string) string {
	clean := path.Clean("/" + reqPath)
	if clean == "." || clean == "" {
		return "/"
	}
	if clean == "/" {
		return "/"
	}
	if !strings.HasSuffix(clean, "/") {
		clean += "/"
	}
	return clean
}

func browseHref(displayPath string) string {
	return "/browse" + escapeURLPath(displayPath)
}

func previewHref(displayPath string) string {
	return "/preview" + escapeURLPath(displayPath)
}

func parentBrowseHref(displayPath string) string {
	if displayPath == "/" {
		return ""
	}
	trimmed := strings.TrimSuffix(displayPath, "/")
	parent := path.Dir(trimmed)
	if parent == "." || parent == "" || parent == "/" {
		return "/browse/"
	}
	return browseHref(parent + "/")
}

func escapeURLPath(p string) string {
	if p == "" || p == "/" {
		return "/"
	}
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return "/" + strings.Join(parts, "/")
}
