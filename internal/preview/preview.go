package preview

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"preview/internal/fsview"
	"preview/internal/render"
	"preview/internal/web"
)

type Handler struct {
	root string
}

func New(root string) *Handler {
	return &Handler{root: root}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reqPath := strings.TrimPrefix(r.URL.Path, "/preview")
	if reqPath == "" {
		http.Redirect(w, r, "/browse/", http.StatusFound)
		return
	}
	if reqPath == "/" {
		http.Redirect(w, r, "/browse/", http.StatusFound)
		return
	}

	target, err := fsview.Resolve(h.root, reqPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(target)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if info.IsDir() {
		http.Redirect(w, r, browseRedirect(reqPath), http.StatusFound)
		return
	}

	data, err := os.ReadFile(target)
	if err != nil {
		http.Error(w, "read file failed", http.StatusInternalServerError)
		return
	}

	switch fsview.Classify(filepath.Base(target)) {
	case fsview.KindMarkdown:
		body, err := render.HTML(data)
		if err != nil {
			http.Error(w, "markdown render failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := web.RenderMarkdown(w, web.MarkdownPage{
			Title:   render.TitleFromPath(target),
			Source:  reqPath,
			Content: body,
		}); err != nil {
			http.Error(w, "template render failed", http.StatusInternalServerError)
		}
		return
	case fsview.KindHTML:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(web.WithMermaid(data))
		return
	case fsview.KindText:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(data)
		return
	case fsview.KindImage:
		w.Header().Set("Content-Type", detectImageType(target, data))
		_, _ = w.Write(data)
		return
	default:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filepath.Base(target)))
		_, _ = w.Write(data)
		return
	}
}

func browseRedirect(reqPath string) string {
	trimmed := strings.TrimPrefix(path.Clean(reqPath), "/")
	if trimmed == "" {
		return "/browse/"
	}
	return "/browse/" + trimmed + "/"
}

func detectImageType(target string, data []byte) string {
	if ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(target))); ct != "" {
		return ct
	}
	return http.DetectContentType(data)
}
