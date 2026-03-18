# Todo

- [x] Redesign directory and markdown pages with a darker, simpler modern visual style
- [x] Reduce typography scale and spacing across preview surfaces
- [x] Make markdown preview feel like a reading page instead of a narrow card
- [x] Re-center the markdown reading column after widening it
- [x] Verify the redesign with `go test ./...`

- [x] Create Go module and command entrypoint
- [x] Implement root directory resolution and path safety
- [x] Implement directory listing renderer
- [x] Implement `/preview/` file routing
- [x] Implement markdown rendering with modern CSS
- [x] Implement direct preview for text, HTML, and images
- [x] Implement direct download response for binary files
- [x] Add unit tests for path handling and file classification
- [x] Add HTTP tests for directory and preview responses
- [x] Verify startup banner and LAN access behavior

## Review

- Redesign completed with a darker modern palette, smaller headings, tighter spacing, and reduced card chrome.
- Markdown width was widened further after the first pass to better fit reading flow.
- Markdown preview now uses a page-like layout instead of a cramped card container.
- Markdown preview was re-centered so the reading column and header sit on the same axis.
- `go test ./...` passed after the template update.
- Smoke-tested `go run ./cmd/preview --addr 127.0.0.1:18123 .` and confirmed `/browse/` returns the styled directory page.
