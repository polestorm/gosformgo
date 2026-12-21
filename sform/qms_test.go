package sform

import (
	"strings"
	"testing"
	"time"
)

// Kontrolki z ADR 0056: termin na dacie, powiązania, obieg i różnice wersji.

func fixedClock(t *testing.T) {
	was := clock
	clock = func() time.Time { return time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local) }
	t.Cleanup(func() { clock = was })
}

// REQ: CTL-060
func TestDue(t *testing.T) {
	fixedClock(t)
	form, err := Parse(strings.NewReader(`<form name="F"><date name="A" due="7"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	n := form.Root.Children[0]
	for _, c := range []struct{ value, en, pl, tone string }{
		{"", "", "", ""},
		{"2027-01-30", "due in 44 days", "za 44 dni", "neutral"},
		{"2026-12-24", "due in 7 days", "za 7 dni", "warning"},
		{"2026-12-18", "due tomorrow", "termin jutro", "warning"},
		{"2026-12-17", "due today", "termin dziś", "warning"},
		{"2026-12-16", "1 day overdue", "po terminie 1 dzień", "danger"},
		{"2026-12-05", "12 days overdue", "po terminie 12 dni", "danger"},
	} {
		en, tone := dueNote(n, c.value, locale{lang: "en"})
		pl, _ := dueNote(n, c.value, locale{lang: "pl"})
		if en != c.en || pl != c.pl || tone != c.tone {
			t.Errorf("%q: %q %q %q, want %q %q %q", c.value, en, pl, tone, c.en, c.pl, c.tone)
		}
	}
	for _, src := range []string{`<date name="A" as="time" due="7"/>`, `<date name="A" precision="month" due="7"/>`} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + src + `</form>`)); err == nil || !strings.Contains(err.Error(), CodeConflict) {
			t.Errorf("%s: want sform.conflict, got %v", src, err)
		}
	}
	html := renderOne(t, `<form name="F"><date name="A" value="2026-12-05" due="7"/></form>`)
	if !strings.Contains(html, `<span class="sf-due sf-tone-danger" id="sf-F-A-unit">12 days overdue</span>`) || !strings.Contains(html, `aria-describedby="sf-F-A-unit"`) {
		t.Errorf("the page does not show the due date: %s", html)
	}
}

func renderOne(t *testing.T, src string) string {
	t.Helper()
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := form.HTML(&b, &Values{}); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

type qmsTarget struct {
	Related       Links
	Flow          Lifecycle
	Changes       Diff
	opened, added []int
	moved         []string
}

func (q *qmsTarget) OpenRelated() { q.opened = append(q.opened, q.Related.Chosen) }
func (q *qmsTarget) AddRelated()  { q.added = append(q.added, 1) }
func (q *qmsTarget) Move() {
	q.moved = append(q.moved, q.Flow.Chosen)
	q.Flow.State = map[string]string{"approve": "doing", "return": "draft"}[q.Flow.Chosen]
	q.Flow.Moves = nil
}

const qmsForm = `<form name="F">
  <links name="Related" caption="Powiązane" onopen="OpenRelated" onadd="AddRelated"/>
  <lifecycle name="Flow" onmove="Move">
    <item value="draft" caption="Projekt"/><item value="review" caption="Do zatwierdzenia"/><item value="doing" caption="W realizacji"/>
  </lifecycle>
  <diff name="Changes" as="split"/>
</form>`

// REQ: CTL-061
func TestLinks(t *testing.T) {
	q := &qmsTarget{Related: Links{Items: []Link{{Kind: "Przyczyna", Number: "NC-1", Title: "Pęknięcie", State: "Zamknięta", Tone: "success"}, {Kind: "Zmiana", Number: "CHG-2"}}}}
	c := bindLive(t, qmsForm, q)
	c.arg = "open:1"
	c.send("element", "Related", nil)
	c.arg = "open:7" // poza listą: nic
	c.send("element", "Related", nil)
	c.arg = "add"
	c.send("element", "Related", nil)
	if len(q.opened) != 1 || q.opened[0] != 1 || len(q.added) != 1 {
		t.Errorf("opened %v, added %v", q.opened, q.added)
	}
	q.Related.Items = nil
	c.arg = "add"
	resp := c.send("element", "Related", nil)
	if html := patchOf(resp, "Related"); !strings.Contains(html, "Brak powiązanych zapisów") || !strings.Contains(html, "Dodaj powiązanie") {
		t.Errorf("an empty list: %s", html)
	}
}

// REQ: CTL-062
func TestLifecycle(t *testing.T) {
	q := &qmsTarget{Flow: Lifecycle{State: "review", Moves: []Move{{Value: "approve", Caption: "Zatwierdź", Tone: "success"}, {Value: "return", Caption: "Zwróć"}}}}
	c := bindLive(t, qmsForm, q)
	c.arg = "move:close" // przejścia, którego program nie dopuszcza, nie ma
	c.send("element", "Flow", nil)
	if len(q.moved) != 0 {
		t.Fatalf("a move the program did not allow: %v", q.moved)
	}
	c.arg = "move:approve"
	resp := c.send("element", "Flow", nil)
	if len(q.moved) != 1 || q.moved[0] != "approve" || q.Flow.State != "doing" {
		t.Fatalf("moved %v, state %q", q.moved, q.Flow.State)
	}
	html := patchOf(resp, "Flow")
	if !strings.Contains(html, `<li class="sf-stage sf-stage-now" aria-current="step"><span class="sf-stage-name">W realizacji</span>`) || strings.Contains(html, "sf-moves") {
		t.Errorf("the page does not follow the program: %s", html)
	}
	c.arg = "move:approve" // przejście już niedostępne
	c.send("element", "Flow", nil)
	if len(q.moved) != 1 {
		t.Error("a move that is no longer allowed was taken")
	}
}

// REQ: CTL-063
func TestDiff(t *testing.T) {
	show := func(ops []diffOp) string {
		var b strings.Builder
		for _, op := range ops {
			switch op.kind {
			case 0:
				b.WriteString(op.text)
			case -1:
				b.WriteString("[-" + op.text + "-]")
			default:
				b.WriteString("{+" + op.text + "+}")
			}
		}
		return b.String()
	}
	for _, c := range []struct{ old, new, want string }{
		{"raz na zmianę", "co dwie godziny", "[-raz na zmianę-]{+co dwie godziny+}"},
		{"Próbkę pobiera kontroler.", "Próbkę pobiera operator.", "Próbkę pobiera [-kontroler-]{+operator+}."},
		{"a b c", "a c", "a [-b -]c"},
		{"", "nowy", "{+nowy+}"},
		{"ten sam", "ten sam", "ten sam"},
	} {
		if got := show(textDiffOps(c.old, c.new)); got != c.want {
			t.Errorf("%q → %q: %s, want %s", c.old, c.new, got, c.want)
		}
	}
	// Bardzo długie teksty: wiersz po wierszu, bez zjadania pamięci.
	long := strings.Repeat("słowo ", 3000)
	if ops := textDiffOps(long+"\n", long+"\nkoniec"); show(ops) != long+"\n{+koniec+}" {
		t.Errorf("long text: %d ops", len(ops))
	}
	q := &qmsTarget{Changes: Diff{Old: "raz na zmianę", New: "co dwie godziny"}}
	c := bindLive(t, qmsForm, q)
	q.Changes.New = "raz na dobę"
	resp := c.send("element", "Related", nil)
	html := patchOf(resp, "Changes")
	if !strings.Contains(html, `<div class="sf-diff-text">raz na <del>zmianę</del></div>`) ||
		!strings.Contains(html, `<ins>dobę</ins>`) {
		t.Errorf("split view: %s", html)
	}
}
