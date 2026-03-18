# Todo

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

- `go test ./...` passed.
- Smoke-tested `go run ./cmd/preview --addr 127.0.0.1:18123 .` and confirmed `/browse/` returns the styled directory page.
