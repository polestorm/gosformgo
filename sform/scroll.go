package sform

import _ "embed"

//go:embed assets/scroll.css
var scrollCSS string

//go:embed assets/scroll.js
var scrollJS string

// scrollArea rysuje treść, która może być szersza od formularza, w ramce przewijanej w bok (tabela, drzewo, plan
// miesiąca). Po stronie, po której coś się schowało, strona odsłania cień i strzałkę; program o tym nie wie, bo
// szerokość zna tylko przeglądarka.
func (r *renderer) scrollArea(n *Node, content func()) {
	loc := r.st.loc()
	r.tag("div", a("class", "sf-scroll"), a("data-sf-scroll", n.Key))
	r.tag("div", a("class", "sf-scroll-area"))
	content()
	r.b.WriteString("</div>")
	for _, side := range [][3]string{{"-1", "‹", "columns-before"}, {"1", "›", "columns-after"}} {
		r.tag("div", a("class", "sf-scroll-side"), a("data-sf-side", side[0]), on("hidden", true))
		r.tag("button", a("type", "button"), a("class", "sf-button"), a("id", r.id(n)+"-"+side[2]), a("data-sf-more", side[0]),
			a("data-sf-label", loc.msg(side[2])), a("aria-label", loc.msg(side[2])))
		r.b.WriteString(side[1] + "</button></div>")
	}
	r.end("div")
}
