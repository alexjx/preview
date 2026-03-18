# File Preview CLI Implementation Plan

> **For agentic workers:** REQUIRED: Use superpowers:subagent-driven-development (if subagents available) or superpowers:executing-plans to implement this plan. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Go CLI that serves the current directory over HTTP for directory browsing and file preview, including markdown rendering and direct download behavior for binary files.

**Architecture:** A single Go binary exposes two internal route groups: directory browsing on normal paths and file handling under `/preview/`. Server-side templates render directory pages, and a dedicated markdown renderer produces a styled HTML reading view. File classification and path safety stay in a small filesystem layer so routing and rendering remain simple.

**Tech Stack:** Go, `net/http`, `html/template`, `goldmark`, embedded CSS/assets, standard library testing.

---

## Chunk 1: Project Bootstrap and Core Contracts

Create the module, CLI entrypoint, and the small core types that the rest of the implementation will use. Keep this chunk minimal and test the filesystem/path behavior first.

**Files:**
- Create: `go.mod`
- Create: `cmd/preview/main.go`
- Create: `internal/fsview/fsview.go`
- Create: `internal/fsview/fsview_test.go`
- Create: `tasks/todo.md`

- [ ] **Step 1: Write the failing test**

```go
func TestResolveRejectsEscape(t *testing.T)
func TestResolveKeepsInRoot(t *testing.T)
func TestClassifyByExtension(t *testing.T)
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: fail because the module and filesystem helpers do not exist yet.

- [ ] **Step 3: Write minimal implementation**

Implement:
- root path resolution
- path cleaning and root escape rejection
- file kind classification by extension

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: pass for `internal/fsview`.

- [ ] **Step 5: Commit**

Not required in this workspace.

## Chunk 2: HTTP Server, Routing, and Directory Browsing

Build the server, add directory listing behavior, and wire `/preview/` to the file handling layer. Generate links so directory pages point to `/preview/` for files and regular browsing paths for directories.

**Files:**
- Create: `internal/server/server.go`
- Create: `internal/server/server_test.go`
- Create: `internal/fsview/list.go`
- Create: `internal/fsview/list_test.go`
- Create: `internal/web/templates.go`
- Create: `internal/web/templates_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestDirectoryListingUsesPreviewPrefix(t *testing.T)
func TestDirectoryListingSortsDirectoriesFirst(t *testing.T)
func TestPreviewRouteServesFileKinds(t *testing.T)
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: fail because routing and templates are not implemented yet.

- [ ] **Step 3: Write minimal implementation**

Implement:
- `http.ServeMux` routing
- directory listing HTML template
- breadcrumb and parent links
- `/preview/` request dispatch

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: pass for server and template tests.

- [ ] **Step 5: Commit**

Not required in this workspace.

## Chunk 3: File Responses and Markdown Rendering

Implement preview responses for markdown, text, HTML, images, and binary downloads. Add modern markdown styling and keep the direct-response behaviors simple.

**Files:**
- Create: `internal/preview/preview.go`
- Create: `internal/preview/preview_test.go`
- Create: `internal/render/markdown.go`
- Create: `internal/render/markdown_test.go`
- Create: `web/assets.css`

- [ ] **Step 1: Write the failing test**

```go
func TestMarkdownRendersStyledHTML(t *testing.T)
func TestTextServedAsPlainText(t *testing.T)
func TestHTMLServedAsHTML(t *testing.T)
func TestImageServedInline(t *testing.T)
func TestBinaryServedAsDownload(t *testing.T)
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: fail because file response handlers and markdown renderer are missing.

- [ ] **Step 3: Write minimal implementation**

Implement:
- content-type selection
- inline responses for text, HTML, and images
- direct download headers for binaries
- goldmark rendering with a modern markdown stylesheet

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: pass for preview and markdown tests.

- [ ] **Step 5: Commit**

Not required in this workspace.

## Chunk 4: Startup, Flags, and End-to-End Verification

Wire the CLI flags, startup banner, and a small end-to-end verification path. Confirm the default address is `0.0.0.0:8123` and the tool works from the current directory.

**Files:**
- Modify: `cmd/preview/main.go`
- Modify: `internal/server/server.go`
- Create: `internal/server/integration_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestDefaultAddressIs8123(t *testing.T)
func TestServerStartsWithRootDir(t *testing.T)
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: fail because startup wiring and defaults are not complete.

- [ ] **Step 3: Write minimal implementation**

Implement:
- default `--addr 0.0.0.0:8123`
- root path argument handling
- startup log output
- graceful listen and serve path

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: pass for the full suite.

- [ ] **Step 5: Commit**

Not required in this workspace.

