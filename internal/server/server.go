package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"preview/internal/fsview"
	"preview/internal/preview"
	"preview/internal/web"
	"preview/internal/web/assets"
)

type Server struct {
	root    string
	mux     *http.ServeMux
	preview http.Handler
}

func New(root string) http.Handler {
	s := &Server{
		root:    root,
		mux:     http.NewServeMux(),
		preview: preview.New(root),
	}
	s.routes()
	return s.mux
}

func (s *Server) routes() {
	s.mux.Handle("/_preview/", http.StripPrefix("/_preview/", assets.Handler()))
	s.mux.Handle("/preview/", s.preview)
	s.mux.HandleFunc("/browse/", s.handleBrowse)
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/browse/", http.StatusFound)
	})
}

func (s *Server) handleBrowse(w http.ResponseWriter, r *http.Request) {
	reqPath := strings.TrimPrefix(r.URL.Path, "/browse")
	if reqPath == "" {
		reqPath = "/"
	}

	listing, err := fsview.ReadDir(s.root, reqPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	page := web.DirectoryPage{
		Path:       listing.Path,
		ParentHref: listing.ParentHref,
		Entries:    make([]web.DirectoryEntry, 0, len(listing.Entries)),
	}
	for _, entry := range listing.Entries {
		page.Entries = append(page.Entries, web.DirectoryEntry{
			Name:    entry.Name,
			Href:    entry.Href,
			IsDir:   entry.IsDir,
			Size:    formatSize(entry.Size),
			ModTime: entry.ModTime.Format("2006-01-02 15:04:05"),
		})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := web.RenderDirectory(w, page); err != nil {
		http.Error(w, "template render failed", http.StatusInternalServerError)
	}
}

func formatSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return trimFloat(float64(n)/1024) + " KB"
	case n < 1024*1024*1024:
		return trimFloat(float64(n)/(1024*1024)) + " MB"
	default:
		return trimFloat(float64(n)/(1024*1024*1024)) + " GB"
	}
}

func trimFloat(v float64) string {
	return strings.TrimSuffix(strconv.FormatFloat(v, 'f', 1, 64), ".0")
}
