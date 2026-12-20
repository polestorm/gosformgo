package sform

import (
	"encoding/xml"
	"reflect"
	"strconv"
	"strings"
)

// Przeglądanie listy wyboru w oknie (ADR 0013 pkt 9, opt-in browse="dialog"). Rozwijana lista pokazuje najwyżej
// 20 zapisów; gdy program znalazł więcej, na jej końcu stoi „Pokaż wszystkie (N)…”, a przycisk „…” obok
// strzałki (albo Ctrl+Enter) otwiera okno od razu. Okno to zwykły formularz z RegisterDialog (jak Ask), z tabelą przeglądową o kolumnach listy:
// sortowanie, filtry kolumn i strony robi tabela. Rejestruje je sam element, gdy formularz trafia do App; bez
// App (podgląd, samo Bind) pole działa jak bez browse.

// browsePage to liczba wierszy na stronie tabeli w oknie.
const browsePage = 15

// lookupBrowser to okno przeglądania dla zapisu R.
type lookupBrowser[R any] struct {
	Rows                  Grid[R]
	Choose, Cancel, Clear Button
	Window

	caption, choose, cancel, clear string
	clearable                      bool
}

func (b *lookupBrowser[R]) Caption() string    { return b.caption }
func (b *lookupBrowser[R]) ChooseText() string { return b.choose }
func (b *lookupBrowser[R]) CancelText() string { return b.cancel }
func (b *lookupBrowser[R]) ClearText() string  { return b.clear }
func (b *lookupBrowser[R]) Clearable() bool    { return b.clearable }
func (b *lookupBrowser[R]) Picked() bool       { return b.Rows.Current() != nil }

// Show: okno otwiera się na stronie wskazanego wiersza (strona ustawiona wcześniej wróciłaby do pierwszej przy
// przywróceniu układu tabeli).
func (b *lookupBrowser[R]) Show() {
	if b.Rows.Selected >= 0 {
		b.Rows.GoTo(b.Rows.Selected/browsePage + 1)
	}
}

// RowsOpen: dwuklik albo Enter w wierszu wybiera go od razu.
func (b *lookupBrowser[R]) RowsOpen(row int) {
	b.Rows.Selected = row
	b.Window.CloseWith("ok")
}

func (l *Lookup[R]) registerBrowser(a *App, form *Form) error {
	return RegisterDialog[lookupBrowser[R]](a, form)
}

func (l *Lookup[R]) browser(rows reflect.Value, caption string, required bool, loc locale) any {
	found, _ := rows.Interface().([]R)
	d := &lookupBrowser[R]{Rows: Grid[R]{Rows: found, Selected: -1}, caption: caption, choose: loc.msg("browse-choose"),
		cancel: loc.msg("browse-cancel"), clear: loc.msg("browse-clear"), clearable: l.Chosen && !required}
	// Wybrany już zapis jest wskazany, a tabela otwiera się na jego stronie.
	d.Rows.Selected = chosenIndex(rows, reflect.ValueOf(&l.Row).Elem(), l.Chosen)
	return d
}

func (l *Lookup[R]) browsed(d any) (reflect.Value, bool) {
	cur := d.(*lookupBrowser[R]).Rows.Current()
	if cur == nil {
		return reflect.Value{}, false
	}
	return reflect.ValueOf(cur).Elem(), true
}

// browseName to nazwa okna przeglądania pola: osobna dla każdego pola, bo kolumny są jego.
func browseName(form *Form, n *Node) string {
	return "SformBrowse" + form.Contract.FormName + n.attrs["name"].Raw
}

// browserSource składa plik okna: tabela z kolumnami listy i dwa przyciski. Podpis kolumny w klamrach należy do
// programu formularza, nie do okna, więc kolumna dostaje wtedy nazwę pola.
func browserSource(form *Form, n *Node) string {
	attr := func(s string) string {
		var b strings.Builder
		xml.EscapeText(&b, []byte(s))
		return strings.ReplaceAll(b.String(), `"`, "&#34;")
	}
	var b strings.Builder
	b.WriteString(`<form name="` + browseName(form, n) + `" caption="{Caption}" width="wide" onshow="Show">` + "\n")
	b.WriteString(`  <grid name="Rows" sortable="true" filterable="true" pagesize="` + strconv.Itoa(browsePage) + `" onopen="RowsOpen">` + "\n")
	column := func(field, label string) {
		if label == "" || strings.HasPrefix(label, "{") {
			label = field
		}
		b.WriteString(`    <column field="` + attr(field) + `" caption="` + attr(label) + `"/>` + "\n")
	}
	if len(n.Children) == 0 {
		column(lookupDisplay(n), n.attrs["caption"].Raw)
	}
	for _, col := range n.Children {
		column(col.attrs["field"].Raw, col.attrs["caption"].Raw)
	}
	b.WriteString("  </grid>\n  <buttons>\n")
	b.WriteString(`    <button name="Clear" caption="{ClearText}" icon="clear" result="clear" visible="{Clearable}"/>` + "\n")
	b.WriteString(`    <button name="Cancel" caption="{CancelText}" icon="cancel" result="cancel"/>` + "\n")
	b.WriteString(`    <button name="Choose" caption="{ChooseText}" icon="confirm" result="ok" enabled="{Picked}"/>` + "\n")
	b.WriteString("  </buttons>\n</form>")
	return b.String()
}

// lookupDialogs to zaczep dialogs elementu: pole z browse="dialog" dostaje swoje okno przeglądania.
func lookupDialogs(a *App, form *Form, n *Node, b *binding) error {
	if n.attrs["browse"].Raw != "dialog" || b == nil {
		return nil
	}
	lb, ok := b.ext.(lookupBinding)
	if !ok {
		return nil
	}
	browse, err := Parse(strings.NewReader(browserSource(form, n)))
	if err != nil {
		return err
	}
	return lb.registerBrowser(a, browse)
}

// chosenIndex to numer wybranego zapisu na liście albo -1. Zapis porównujemy całością, bo jego typ zna program.
func chosenIndex(rows, row reflect.Value, chosen bool) int {
	if !chosen || !rows.IsValid() {
		return -1
	}
	for i := range rows.Len() {
		if reflect.DeepEqual(rows.Index(i).Interface(), row.Interface()) {
			return i
		}
	}
	return -1
}

// canBrowse mówi, czy pole może otworzyć okno przeglądania: ma browse="dialog" i stoi w oknie programu (App).
func canBrowse(s state, n *Node) bool {
	rt, ok := s.(*Runtime)
	return ok && n.attrs["browse"].Raw == "dialog" && rt.app != nil && rt.app.classes[browseName(rt.form, n)] != nil
}

// browseRecords otwiera okno przeglądania ze wszystkim, co program znalazł dla tekstu; wybrany wiersz wybiera
// zapis w polu.
func browseRecords(rt *Runtime, n *Node, lb lookupBinding, text string, changed func()) {
	if len(text) > 200 || !canBrowse(rt, n) {
		return
	}
	*lb.state() = lookupState{}
	caption, _ := rt.textProp(n, "caption")
	if caption == "" {
		caption = rt.locale().msg("browse-title")
	}
	d := lb.browser(findRecords(rt, n, text, lb.find), caption, rt.boolProp(n, "required", false), rt.locale())
	result := rt.showModal(browseName(rt.form, n), []any{d})
	if result == "clear" {
		// Pole nieobowiązkowe: „Wyczyść wybór” działa jak skasowanie tekstu w polu.
		if _, was := lb.chosen(); was {
			lb.clear()
			changed()
		}
		return
	}
	if result != "ok" {
		return
	}
	if row, ok := lb.browsed(d); ok {
		lb.pick(row)
		changed()
	}
}

// moreRow dopisuje na końcu rozwijanej listy wiersz „Pokaż wszystkie (N)…”, gdy program znalazł więcej, niż lista
// pokazuje, a pole umie otworzyć okno przeglądania.
func moreRow(r *renderer, ct control, st lookupState, columns int) {
	if ct.grid != nil || !canBrowse(r.st, ct.n) || st.total <= st.found.Len() {
		return
	}
	r.tag("tr", a("role", "option"), a("class", "sf-lookup-more"), a("id", ct.id+"-opt-all"), a("data-sf-pick", "all"))
	r.tag("td", a("colspan", strconv.Itoa(max(columns, 1))))
	r.esc(strings.Replace(r.st.loc().msg("lookup-all"), "%d", strconv.Itoa(st.total), 1))
	r.b.WriteString("</td></tr>\n")
}
