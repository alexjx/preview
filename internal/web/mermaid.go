package web

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

const mermaidScript = `<script defer src="/_preview/mermaid-preview.js"></script>`

// WithMermaid adds the renderer to HTML with diagram source, preserving the
// original markup and relative URLs.
func WithMermaid(src []byte) []byte {
	at := mermaidScriptOffset(src)
	if at < 0 {
		return src
	}
	out := make([]byte, 0, len(src)+len(mermaidScript))
	out = append(out, src[:at]...)
	out = append(out, mermaidScript...)
	return append(out, src[at:]...)
}

func mermaidScriptOffset(src []byte) int {
	tokens := html.NewTokenizer(bytes.NewReader(src))
	offset, bodyEnd, htmlEnd := 0, -1, len(src)
	hasDiagram := false
	for {
		start := offset
		kind := tokens.Next()
		offset += len(tokens.Raw())
		switch kind {
		case html.ErrorToken:
			if !hasDiagram {
				return -1
			}
			if bodyEnd >= 0 {
				return bodyEnd
			}
			return htmlEnd
		case html.EndTagToken:
			tag, _ := tokens.TagName()
			switch string(tag) {
			case "body":
				bodyEnd = start
			case "html":
				htmlEnd = start
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			if hasDiagram {
				continue
			}
			tag, hasAttributes := tokens.TagName()
			switch string(tag) {
			case "pre", "div":
				hasDiagram = hasAttributes && hasClass(tokens, "mermaid")
			case "code":
				hasDiagram = hasAttributes && hasClass(tokens, "language-mermaid")
			}
		}
	}
}

func hasClass(tokens *html.Tokenizer, want string) bool {
	for {
		key, value, more := tokens.TagAttr()
		if string(key) == "class" {
			for _, class := range strings.Fields(string(value)) {
				if strings.EqualFold(class, want) {
					return true
				}
			}
			return false
		}
		if !more {
			return false
		}
	}
}
