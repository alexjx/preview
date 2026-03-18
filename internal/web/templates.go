package web

import (
	"html/template"
	"io"
	"strings"
)

type Crumb struct {
	Name string
	Href string
}

type DirectoryEntry struct {
	Name    string
	Href    string
	IsDir   bool
	Size    string
	ModTime string
}

type DirectoryPage struct {
	Path       string
	ParentHref string
	Breadcrumbs []Crumb
	Entries    []DirectoryEntry
}

type MarkdownPage struct {
	Title   string
	Source  string
	Content template.HTML
}

var directoryTemplate = template.Must(template.New("directory").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="light">
  <title>{{if .Path}}{{.Path}}{{else}}/{{end}}</title>
  <style>{{.CSS}}</style>
</head>
<body class="shell shell-dir">
  <main class="frame">
    <header class="hero">
      <div>
        <p class="eyebrow">File Preview</p>
        <h1>{{if .Path}}{{.Path}}{{else}}/{{end}}</h1>
      </div>
      <div class="crumbs">
        <a href="/browse/">root</a>
        {{range .Breadcrumbs}}
          <span>/</span><a href="{{.Href}}">{{.Name}}</a>
        {{end}}
      </div>
    </header>

    {{if .ParentHref}}
      <nav class="parent"><a href="{{.ParentHref}}">..</a></nav>
    {{end}}

    {{if .Entries}}
      <section class="table">
        <div class="row head">
          <div>Name</div>
          <div>Size</div>
          <div>Modified</div>
        </div>
        {{range .Entries}}
          <a class="row {{if .IsDir}}dir{{else}}file{{end}}" href="{{.Href}}">
            <div class="name">{{.Name}}</div>
            <div class="size">{{.Size}}</div>
            <div class="time">{{.ModTime}}</div>
          </a>
        {{end}}
      </section>
    {{else}}
      <section class="empty">
        <p>这个目录是空的。</p>
      </section>
    {{end}}
  </main>
</body>
</html>
`))

var markdownTemplate = template.Must(template.New("markdown").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="light">
  <title>{{.Title}}</title>
  <style>{{.CSS}}</style>
</head>
<body class="markdown-shell shell">
  <main class="markdown-frame">
    <header class="markdown-hero">
      <a class="back" href="/browse/">Back to browse</a>
      <p class="eyebrow">Markdown Preview</p>
      <h1>{{.Title}}</h1>
      <p class="source">{{.Source}}</p>
    </header>
    <article class="markdown-card">
      <section class="markdown-content">{{.Content}}</section>
    </article>
  </main>
</body>
</html>
`))

const directoryCSS = `
:root {
  color-scheme: light;
  --bg: #eef2ff;
  --bg2: #f8fafc;
  --panel: rgba(255, 255, 255, 0.78);
  --panel-strong: #ffffff;
  --text: #0f172a;
  --muted: #64748b;
  --line: rgba(148, 163, 184, 0.24);
  --accent: #2563eb;
  --accent-soft: rgba(37, 99, 235, 0.10);
  --shadow: 0 24px 80px rgba(15, 23, 42, 0.10);
}

* { box-sizing: border-box; }
html, body { margin: 0; min-height: 100%; }
body.shell {
  font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  color: var(--text);
  background:
    radial-gradient(circle at top left, rgba(37, 99, 235, 0.18), transparent 34%),
    radial-gradient(circle at top right, rgba(14, 165, 233, 0.12), transparent 28%),
    linear-gradient(180deg, var(--bg) 0%, var(--bg2) 100%);
}
.frame, .markdown-frame {
  width: min(1120px, calc(100% - 32px));
  margin: 0 auto;
  padding: 32px 0 48px;
}
.hero, .markdown-hero {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 24px;
}
.eyebrow {
  margin: 0 0 8px;
  text-transform: uppercase;
  letter-spacing: .16em;
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
}
h1 {
  margin: 0;
  font-size: clamp(28px, 4vw, 44px);
  line-height: 1.08;
  letter-spacing: -0.04em;
}
.crumbs, .source {
  color: var(--muted);
  font-size: 14px;
}
.crumbs a, .parent a, .back {
  color: var(--accent);
  text-decoration: none;
}
.crumbs a:hover, .parent a:hover, .back:hover {
  text-decoration: underline;
}
.parent {
  margin: 0 0 16px;
}
.table {
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 22px;
  background: var(--panel);
  box-shadow: var(--shadow);
  backdrop-filter: blur(16px);
}
.row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 120px 180px;
  gap: 16px;
  align-items: center;
  padding: 14px 18px;
  text-decoration: none;
  color: inherit;
}
.row.head {
  background: rgba(255,255,255,0.70);
  color: var(--muted);
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: .08em;
}
.row + .row {
  border-top: 1px solid var(--line);
}
.row.file:hover, .row.dir:hover {
  background: var(--accent-soft);
}
.name { font-weight: 600; }
.size, .time { color: var(--muted); font-size: 14px; }
.empty {
  border: 1px dashed var(--line);
  border-radius: 22px;
  background: rgba(255,255,255,0.6);
  padding: 28px;
  color: var(--muted);
}
@media (max-width: 760px) {
  .hero, .markdown-hero { flex-direction: column; align-items: start; }
  .row { grid-template-columns: minmax(0, 1fr) 88px; }
  .row.head .time, .row .time { display: none; }
}
`

var markdownCSS = directoryCSS + `
.markdown-shell .markdown-frame {
  width: min(960px, calc(100% - 24px));
}
.markdown-card {
  border: 1px solid var(--line);
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.82);
  box-shadow: var(--shadow);
  backdrop-filter: blur(18px);
  padding: 34px 34px 40px;
}
.markdown-content {
  max-width: 72ch;
  margin: 0 auto;
  line-height: 1.82;
  font-size: 16px;
}
.markdown-content h1,
.markdown-content h2,
.markdown-content h3,
.markdown-content h4 {
  line-height: 1.2;
  letter-spacing: -0.03em;
  margin: 1.4em 0 0.6em;
}
.markdown-content h1 { font-size: clamp(2rem, 4vw, 3rem); }
.markdown-content h2 { font-size: 1.6rem; }
.markdown-content h3 { font-size: 1.25rem; }
.markdown-content p, .markdown-content ul, .markdown-content ol, .markdown-content blockquote, .markdown-content pre, .markdown-content table {
  margin: 0 0 1.1em;
}
.markdown-content a { color: var(--accent); }
.markdown-content blockquote {
  border-left: 4px solid rgba(37, 99, 235, 0.35);
  background: rgba(37, 99, 235, 0.06);
  padding: 14px 18px;
  border-radius: 16px;
  color: #334155;
}
.markdown-content code {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace;
  font-size: 0.95em;
  background: rgba(15, 23, 42, 0.05);
  border-radius: 8px;
  padding: 0.15em 0.36em;
}
.markdown-content pre {
  overflow: auto;
  padding: 18px 20px;
  border-radius: 20px;
  background: #0f172a;
  color: #e2e8f0;
  box-shadow: inset 0 1px 0 rgba(255,255,255,0.06);
}
.markdown-content pre code {
  background: transparent;
  padding: 0;
  color: inherit;
}
.markdown-content table {
  width: 100%;
  border-collapse: collapse;
  overflow: hidden;
  border-radius: 18px;
}
.markdown-content th, .markdown-content td {
  border: 1px solid var(--line);
  padding: 12px 14px;
  text-align: left;
}
.markdown-content th {
  background: rgba(37, 99, 235, 0.08);
}
.markdown-content hr {
  border: 0;
  border-top: 1px solid var(--line);
  margin: 1.6em 0;
}
.markdown-content img {
  max-width: 100%;
  border-radius: 18px;
}
`

func RenderDirectory(w io.Writer, page DirectoryPage) error {
	return directoryTemplate.Execute(w, struct {
		DirectoryPage
		CSS template.CSS
	}{
		DirectoryPage: page,
		CSS:           template.CSS(directoryCSS),
	})
}

func RenderMarkdown(w io.Writer, page MarkdownPage) error {
	if strings.TrimSpace(page.Title) == "" {
		page.Title = "Markdown"
	}
	return markdownTemplate.Execute(w, struct {
		MarkdownPage
		CSS template.CSS
	}{
		MarkdownPage: page,
		CSS:          template.CSS(markdownCSS),
	})
}
