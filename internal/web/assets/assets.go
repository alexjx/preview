package assets

import (
	"embed"
	"net/http"
)

//go:embed mermaid-preview.js mermaid-12.3.0.min.js mermaid-LICENSE.txt
var files embed.FS

func Handler() http.Handler {
	return http.FileServerFS(files)
}
