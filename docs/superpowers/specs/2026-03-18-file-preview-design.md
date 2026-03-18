# File Preview CLI Design

## Goal

Build a Go command-line tool that turns the current directory, or a user-specified directory, into an HTTP server for browsing and previewing files.

Primary use case:
- Run anywhere in the local network.
- Open the server in a browser.
- Browse directories like a normal file server.
- Preview markdown, text, HTML, and images inline.
- Download binary files directly.

## Non-Goals

- Authentication.
- Authorization.
- Upload, edit, delete, or rename operations.
- Remote storage.
- Indexing or search.
- SPA frontend.
- Database.

## Product Behavior

### Startup

- Default bind address: `0.0.0.0:8123`
- Default root directory: current working directory
- User may pass an alternate directory path
- The server prints the listening URL on startup
- The server is intended for LAN access and is intentionally open

### Browsing

- The root path and directory paths render an HTML directory listing
- Directory listings show:
  - name
  - type
  - size
  - modified time
  - parent directory link
  - current path breadcrumbs
- Directory entries are sorted with directories first, then files by name
- Empty directories show a clear empty-state message

### Preview behavior

- Markdown files are rendered to a styled HTML page
- Text files are returned as plain text and can be read directly in the browser
- HTML files are returned as HTML and rendered by the browser
- Image files are returned with the correct image content type and rendered inline
- Binary files are returned as direct downloads, without a separate download page

## Routing

The server must separate internal routes from user filesystem paths.

### Internal routes

- `/` and directory paths: directory browsing
- `/preview/<path>`: file preview and file download response
- `/assets/*`: embedded server assets only

### Why `/preview/`

This avoids collisions with real user files or folders such as `assets/`, `preview/`, or `static/`.
All file links generated inside directory listings must point to `/preview/`.

## Architecture

The implementation should remain a single Go binary with server-side rendering.

### Packages

- `cmd/preview`
  - CLI entrypoint
  - parses flags
  - determines root directory and listen address
  - starts the HTTP server

- `internal/server`
  - HTTP server setup
  - routing
  - startup and shutdown

- `internal/fsview`
  - maps URL paths to filesystem paths
  - enforces root directory boundaries
  - reads directory entries
  - collects metadata for display

- `internal/preview`
  - handles `/preview/` requests
  - classifies file type
  - selects response mode

- `internal/render`
  - converts markdown to HTML
  - provides markdown-specific rendering defaults

- `web` or embedded assets
  - shared styles
  - directory template
  - markdown template

## File Type Rules

### Markdown

- Extensions: `.md`, `.markdown`
- Render with `goldmark`
- Use a modern document layout
- Keep the page readable on desktop and mobile

### Text

- Extensions such as `.txt`, `.log`, `.csv`, `.json`, `.yaml`, `.yml`, `.toml`, `.xml`, and common source files
- Return as plain text
- Browser should display them directly

### HTML

- Extensions: `.html`, `.htm`
- Return as raw HTML
- Browser renders them directly

### Images

- Common formats: `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.svg`, `.bmp`, `.ico`
- Return with the correct image content type
- Browser previews them inline

### Binary

- Any non-text, non-image, non-markdown file
- Return as a direct download response
- No dedicated download page is needed

## Path Handling

Path handling must prevent escaping the root directory.

Rules:
- Resolve the configured root directory to an absolute path
- Clean incoming request paths
- Join request paths to the root
- Reject any request that resolves outside the root
- Handle symbolic links safely by checking the resolved target path

This protection remains necessary even though the tool is intentionally open on the LAN.

## Directory Listing UX

Directory pages should be practical and plain.

Recommended contents:
- title and breadcrumb trail
- parent directory link
- directory/file rows
- file metadata
- empty directory message

Recommended behavior:
- clicking a directory stays in the browsing route
- clicking a file opens `/preview/<path>`
- no client-side application state is needed

## Markdown Visual Design

Markdown rendering should feel like a modern document reader rather than default browser HTML.

Design principles:
- centered reading column
- comfortable line length
- restrained background treatment
- subtle card or panel surface
- clear typographic hierarchy
- polished spacing between block elements
- readable tables, blockquotes, lists, and code blocks
- responsive layout on smaller screens

Implementation guidance:
- use a dedicated CSS file or embedded stylesheet
- keep styles shared where possible
- avoid a heavy front-end framework
- keep the visual identity consistent across markdown and directory pages

## Error Handling

- 404 for missing files, missing directories, and root escape attempts
- 500 for template, rendering, or IO failures
- unsupported file types should still be downloadable
- avoid exposing internal stack traces in browser responses

## Configuration

Minimal flags are enough for the first version.

Recommended interface:
- positional path argument for root directory
- `--addr` for listen address, defaulting to `0.0.0.0:8123`

Avoid splitting address configuration into separate host and port flags unless there is a concrete need.

## Testing Strategy

### Unit tests

- path normalization
- root boundary enforcement
- file type classification
- directory sorting
- URL generation for preview links

### HTTP tests

- directory listing response
- markdown preview response
- text preview response
- HTML preview response
- image preview response
- binary download response
- 404 and escape path behavior

### Fixture coverage

Use fixture directories containing:
- nested subdirectories
- markdown files
- HTML files
- text files
- image files
- binary files
- spaces and unicode in names
- symbolic links

## Implementation Summary

The first implementation should be a small, maintainable Go application with:

- a single binary
- server-side rendered directory pages
- markdown preview with modern styling
- direct inline preview for text, HTML, and images
- direct download behavior for binaries
- `/preview/` route isolation to avoid conflicts
- default bind address `0.0.0.0:8123`

