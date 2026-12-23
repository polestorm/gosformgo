package main

import (
	"bytes"
	"html"

	"github.com/polestorm/gomdgo/markdown"
	"github.com/polestorm/gomermaidgo/mermaid"
)

// Diagramy w notatkach: blok ```mermaid w tekście markdown rysuje gomermaidgo jako SVG wstawione w stronę.
// Rdzeń sform nie zależy od żadnego z modułów: program podłącza konwerter przez App.Markdown (ADR 0021).

var markdownWithDiagrams = markdown.New(markdown.Config{CodeBlocks: map[string]markdown.CodeBlockFunc{"mermaid": mermaidBlock}})

// renderMarkdown to konwerter notatek programu demo: markdown z diagramami.
func renderMarkdown(src []byte) []byte {
	out, err := markdownWithDiagrams.Render(src)
	if err != nil { // mermaidBlock nie zgłasza błędów, ale konwerter z punktem rozszerzenia może
		return markdown.Render(src)
	}
	return out
}

// mermaidBlock: diagram jako SVG; tło białe, bo rysunek ma czarne kreski, a motywy bywają ciemne. Diagram, którego
// gomermaidgo nie narysuje, zostaje kodem z krótkim komunikatem, a nie znika ani nie psuje całej notatki.
// SVG ma tylko atrybuty prezentacji, bez stylów i skryptów, więc przechodzi przez CSP strony (default-src 'self').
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
