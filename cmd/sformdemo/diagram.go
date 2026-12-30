package main

import (
	"bytes"
	"html"

	"github.com/polestorm/gomdgo/markdown"
	"github.com/polestorm/gomermaidgo/mermaid"
)

// Diagrams in notes: gomermaidgo draws a ```mermaid block in markdown text as SVG inserted into the page.
// The sform core depends on none of the modules: the program plugs in the converter through App.Markdown (ADR 0021).

var markdownWithDiagrams = markdown.New(markdown.Config{CodeBlocks: map[string]markdown.CodeBlockFunc{"mermaid": mermaidBlock}})

// renderMarkdown is the note converter of the demo program: markdown with diagrams.
func renderMarkdown(src []byte) []byte {
	out, err := markdownWithDiagrams.Render(src)
	if err != nil { // mermaidBlock reports no errors, but a converter with an extension point may
		return markdown.Render(src)
	}
	return out
}

// mermaidBlock: the diagram as SVG; the background is white, because the drawing has black lines and themes can be
// dark. A diagram that gomermaidgo cannot draw stays as code with a short message; it neither vanishes nor breaks
// the whole note.
// The SVG has only presentation attributes, no styles and scripts, so it passes the page CSP (default-src 'self').
func mermaidBlock(b markdown.CodeBlock) ([]byte, error) {
	svg, err := mermaid.Render(string(b.Code), mermaid.WithBackground("white"))
	var out bytes.Buffer
	if err != nil {
		out.WriteString(`<div class="demo-diagram-error"><p>Diagram: ` + html.EscapeString(err.Error()) + `</p><pre><code>`)
		out.WriteString(html.EscapeString(string(b.Code)))
		out.WriteString("</code></pre></div>")
		return out.Bytes(), nil
	}
	out.WriteString(`<figure class="demo-diagram">`)
	out.Write(svg)
	out.WriteString("</figure>")
	return out.Bytes(), nil
}
