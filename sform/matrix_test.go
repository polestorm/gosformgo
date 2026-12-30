package sform

import (
	"strings"
	"testing"
)

const matrixForm = `<form name="RiskForm">
  <matrix name="Risk" caption="Ryzyko" required="true" readonly="{Closed}" onchange="RiskChange">
    <level value="low" caption="Małe" tone="success"/><level value="high" caption="Duże" tone="danger"/>
    <columns caption="Skutek"><step value="1" caption="Lekki"/><step value="2" caption="Ciężki" hint="uraz"/></columns>
    <rows caption="Szansa"><step value="b" caption="Często" levels="low high"/><step value="a" caption="Rzadko" levels="low low"/></rows>
  </matrix>
  <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
</form>`

type matrixTarget struct {
	Risk           Matrix
	Save           Button
	closed         bool
	changed, saved int
}

func (f *matrixTarget) Closed() bool { return f.closed }
func (f *matrixTarget) RiskChange()  { f.changed++ }
func (f *matrixTarget) SaveClick()   { f.saved++ }

// REQ: CTL-039
func TestMatrix(t *testing.T) {
	f := &matrixTarget{}
	c := bindLive(t, matrixForm, f)
	if f.Risk.Level() != "" {
		t.Error("a level before any choice")
	}
	c.send("click", "Save", map[string]any{"Risk": ""})
	if f.saved != 0 || f.Risk.Error == "" {
		t.Errorf("saved %d without a choice, error %q", f.saved, f.Risk.Error)
	}
	c.send("change", "Risk", map[string]any{"Risk": `["b","2"]`})
	if f.Risk.Row != "b" || f.Risk.Column != "2" || f.Risk.Level() != "high" || f.changed != 1 || f.Risk.Error != "" {
		t.Errorf("after the choice: %q %q %q, %d changes, error %q", f.Risk.Row, f.Risk.Column, f.Risk.Level(), f.changed, f.Risk.Error)
	}
	page := c.get("/")
	if !strings.Contains(page, `aria-hidden="true">Duże (Szansa: Często, Skutek: Ciężki)</output>`) || strings.Count(page, " checked") != 1 {
		t.Error("the page does not show the choice")
	}
	if strings.Index(page, ">Często<") > strings.Index(page, ">Rzadko<") {
		t.Error("the rows are not in the order of the file")
	}
	for _, bad := range []any{`["b","9"]`, `["",""]`, `["b"]`, `b`, 7} {
		c.send("change", "Risk", map[string]any{"Risk": bad})
	}
	if f.Risk.Row != "b" || f.Risk.Column != "2" || f.changed != 1 {
		t.Errorf("accepted a cell that does not exist: %q %q", f.Risk.Row, f.Risk.Column)
	}
	f.closed = true
	c.get("/")
	c.send("change", "Risk", map[string]any{"Risk": ""}) // state from before the refresh
	c.send("change", "Risk", map[string]any{"Risk": ""})
	if f.Risk.Row != "b" {
		t.Error("a read-only matrix has changed")
	}
	f.closed = false
	c.get("/")
	c.send("change", "Risk", map[string]any{"Risk": `["b","2"]`})
	c.send("change", "Risk", map[string]any{"Risk": ""})
	if f.Risk.Row != "" || f.Risk.Column != "" || f.Risk.Level() != "" {
		t.Error("the choice cannot be taken back")
	}
}

// REQ: CTL-039
func TestMatrixInTheFile(t *testing.T) {
	const a, b = `<step value="a"/>`, `<step value="b"/>`
	const cols, rows = `<columns>` + a + b + `</columns>`, `<rows>` + a + b + `</rows>`
	for source, code := range map[string]string{
		cols:                                CodeConflict,
		rows:                                CodeConflict,
		cols + rows + rows:                  CodeConflict,
		cols + `<rows>` + a + `</rows>`:     CodeConflict,
		cols + `<rows>` + a + a + `</rows>`: CodeConflict,
		cols + `<rows>` + a + `<step value=""/></rows>`:                                    CodeBadValue,
		`<level value="x"/>` + cols + rows:                                                 CodeConflict,
		`<level value="x y"/>` + cols + rows:                                               CodeBadValue,
		cols + `<rows>` + a + `<step value="b" levels="x x"/></rows>`:                      CodeBadValue,
		rows + `<columns>` + a + `<step value="b" levels="x x"/></columns>`:                CodeConflict,
		`<level value="x"/>` + cols + `<rows>` + a + `<step value="b" levels="x"/></rows>`: CodeConflict,
		`<level value="x" tone="red"/>` + cols + rows:                                      CodeBadValue,
	} {
		_, err := Parse(strings.NewReader(`<form name="F"><matrix name="M">` + source + `</matrix></form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><matrix name="M" caption="L">` + rows + cols + `</matrix></form>`)); err != nil {
		t.Errorf("a matrix without levels: %v", err)
	}
}
