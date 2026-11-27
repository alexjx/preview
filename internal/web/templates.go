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
  <meta name="color-scheme" content="dark">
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
  <meta name="color-scheme" content="dark">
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
  {{.Mermaid}}
</body>
</html>
`))

const directoryCSS = `
:root {
  color-scheme: dark;
  --bg: #08111f;
  --bg2: #0f172a;
  --panel: rgba(15, 23, 42, 0.84);
  --panel-strong: rgba(17, 24, 39, 0.96);
  --text: #e2e8f0;
  --muted: #8ea0b8;
  --line: rgba(148, 163, 184, 0.18);
  --accent: #7dd3fc;
  --accent-2: #34d399;
  --accent-soft: rgba(125, 211, 252, 0.10);
  --shadow: 0 30px 90px rgba(2, 6, 23, 0.48);
}

* { box-sizing: border-box; }
html, body { margin: 0; min-height: 100%; }
body.shell {
  font-family: "IBM Plex Sans", "Noto Sans", "SF Pro Text", "Segoe UI", sans-serif;
  font-size: 14px;
  line-height: 1.55;
  -webkit-font-smoothing: antialiased;
  color: var(--text);
  background:
    radial-gradient(circle at top left, rgba(52, 211, 153, 0.14), transparent 30%),
    radial-gradient(circle at top right, rgba(125, 211, 252, 0.14), transparent 34%),
    linear-gradient(180deg, var(--bg) 0%, var(--bg2) 100%);
}
.frame, .markdown-frame {
  width: min(1080px, calc(100% - 28px));
  margin: 0 auto;
  padding: 26px 0 40px;
}
.hero, .markdown-hero {
  display: flex;
  align-items: start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 18px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--line);
}
.eyebrow {
  margin: 0 0 6px;
  text-transform: uppercase;
  letter-spacing: .18em;
  color: var(--accent-2);
  font-size: 11px;
  font-weight: 700;
}
h1 {
  margin: 0;
  font-size: clamp(24px, 3vw, 36px);
  line-height: 1.12;
  letter-spacing: -0.03em;
  font-weight: 650;
}
.crumbs, .source {
  color: var(--muted);
  font-size: 12px;
}
.crumbs a, .parent a, .back {
  color: var(--accent);
  text-decoration: none;
}
.crumbs a:hover, .parent a:hover, .back:hover {
  text-decoration: underline;
}
.parent {
  margin: 0 0 14px;
}
.table {
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 20px;
  background: var(--panel);
  box-shadow: var(--shadow);
}
.row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 104px 160px;
  gap: 12px;
  align-items: center;
  padding: 11px 16px;
  text-decoration: none;
  color: inherit;
}
.row.head {
  background: rgba(255, 255, 255, 0.03);
  color: var(--muted);
  font-size: 11px;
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
.size, .time { color: var(--muted); font-size: 12px; }
.empty {
  border: 1px dashed var(--line);
  border-radius: 20px;
  background: rgba(15, 23, 42, 0.64);
  padding: 24px;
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
  width: min(1200px, calc(100% - 28px));
}
.markdown-shell .markdown-hero,
.markdown-shell .markdown-card {
  width: min(94ch, 100%);
  margin-left: auto;
  margin-right: auto;
}
.markdown-shell .markdown-hero {
  margin-bottom: 18px;
}
.markdown-card {
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  padding: 0;
}
.markdown-content {
  max-width: none;
  margin: 0;
  line-height: 1.76;
  font-size: 15px;
  color: #dbe4f0;
}
.markdown-content h1,
.markdown-content h2,
.markdown-content h3,
.markdown-content h4 {
  line-height: 1.18;
  letter-spacing: -0.025em;
  margin: 1.3em 0 0.55em;
}
.markdown-content h1 { font-size: clamp(1.75rem, 3vw, 2.4rem); }
.markdown-content h2 { font-size: 1.35rem; }
.markdown-content h3 { font-size: 1.08rem; }
.markdown-content h4 { font-size: 0.98rem; }
.markdown-content p, .markdown-content ul, .markdown-content ol, .markdown-content blockquote, .markdown-content pre, .markdown-content table {
  margin: 0 0 1em;
}
.markdown-content a { color: var(--accent); }
.markdown-content blockquote {
  border-left: 3px solid rgba(125, 211, 252, 0.4);
  background: rgba(125, 211, 252, 0.06);
  padding: 12px 16px;
  border-radius: 14px;
  color: #b7c5d8;
}
.markdown-content code {
  font-family: "IBM Plex Mono", "SFMono-Regular", Menlo, Monaco, Consolas, monospace;
  font-size: 0.92em;
  background: rgba(148, 163, 184, 0.12);
  border-radius: 8px;
  padding: 0.15em 0.36em;
}
.markdown-content pre {
  overflow: auto;
  padding: 16px 18px;
  border-radius: 18px;
  background: #020617;
  color: #dbe4f0;
  box-shadow: inset 0 1px 0 rgba(255,255,255,0.05);
}
.markdown-content pre code {
  background: transparent;
  padding: 0;
  color: inherit;
}
.markdown-content .preview-mermaid {
  overflow-x: auto;
  margin: 0 0 1em;
  white-space: normal;
}
.markdown-content table {
  width: 100%;
  border-collapse: collapse;
  overflow: hidden;
  border-radius: 16px;
}
.markdown-content th, .markdown-content td {
  border: 1px solid var(--line);
  padding: 10px 12px;
  text-align: left;
}
.markdown-content th {
  background: rgba(125, 211, 252, 0.08);
}
.markdown-content hr {
  border: 0;
  border-top: 1px solid var(--line);
  margin: 1.4em 0;
}
.markdown-content img {
  max-width: 100%;
  border-radius: 16px;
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
	var mermaid template.HTML
	if mermaidScriptOffset([]byte(page.Content)) >= 0 {
		mermaid = mermaidScript
	}
	return markdownTemplate.Execute(w, struct {
		MarkdownPage
		CSS     template.CSS
		Mermaid template.HTML
	}{
		MarkdownPage: page,
		CSS:          template.CSS(markdownCSS),
		Mermaid:      mermaid,
	})
}
