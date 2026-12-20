package sform

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const editForm = `<form name="EditForm">
  <grid name="Items" editable="true" insertable="true" deletable="true" readonly="{Locked}"
         onnewrow="ItemNew" onchange="ItemChange" onpost="ItemPost" ondelete="ItemDelete">
    <column field="Name" caption="Nazwa" required="true"/>
    <column field="Amount" caption="Kwota"/>
    <column field="Issued" caption="Data" editable="false"/>
    <column field="Paid" caption="Zapłacona" readonly="{PaidLocked}"/>
  </grid>
  <grid name="All" editable="true"/>
  <grid name="Lines" editing="always" editable="true" onpost="LinePost">
    <column field="Name" caption="Nazwa" required="true"/>
    <column field="Amount" caption="Kwota"/>
  </grid>
  <buttons><button name="Save" caption="Zapisz" onclick="SaveClick"/></buttons>
</form>`

type editTarget struct {
	Items, All, Lines Grid[itemRow]
	Save              Button

	locked, keep                    bool
	changed, posted, deleted, lines []int
	newOnPost                       []bool
	saved                           int
}

func (f *editTarget) Locked() bool     { return f.locked }
func (f *editTarget) PaidLocked() bool { return f.Items.Row().ID == 1 }
func (f *editTarget) ItemNew(row int)  { f.Items.Rows[row].Name = "nowa" }
func (f *editTarget) ItemChange(row int) {
	f.changed = append(f.changed, row)
}
func (f *editTarget) ItemPost(row int) {
	f.posted, f.newOnPost = append(f.posted, row), append(f.newOnPost, f.Items.IsNew(row))
	if f.Items.Row().Name == "zła" {
		f.Items.SetError(row, "Name", "Taka nazwa już jest")
	} else {
		f.Items.SetError(row, "Name", "")
	}
}
func (f *editTarget) ItemDelete(row int) {
	f.deleted = append(f.deleted, row)
	if !f.keep {
		f.Items.Remove(row)
	}
}
func (f *editTarget) LinePost(row int) { f.lines = append(f.lines, row) }
func (f *editTarget) SaveClick()       { f.saved++ }

func newEdit(t *testing.T) (*liveClient, *editTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(editForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &editTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	target.Items.Rows, target.All.Rows, target.Lines.Rows = items(), items()[:1], items()[:2]
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// gridHTML wycina ze strony HTML jedną siatkę.
func gridHTML(page, name string) string {
	_, rest, _ := strings.Cut(page, `data-sf-grid="`+name+`"`)
	out, _, _ := strings.Cut(rest, `</table>`)
	return out
}

// REQ: CTL-009
func TestGridEditsOneRowAtATime(t *testing.T) {
	c, target := newEdit(t)
	page := gridHTML(c.get("/"), "Items")
	if strings.Contains(page, "<input") || !strings.Contains(c.get("/"), `data-sf-grid="Items" data-sf-selected="-1" data-sf-enter="edit"`) {
		t.Error("before editing the grid should show text, and Enter should start editing")
	}
	for _, want := range []string{`class="sf-actions"><span class="sf-hidden-text">Akcje</span><button type="button" id="sf-EditForm-Items-add" class="sf-button sf-icon" data-sf-insert="" title="Dodaj" aria-label="Dodaj">`, `data-sf-edit="" title="Edytuj" aria-label="Edytuj"`, `data-sf-delete="" title="Usuń"`,
		`Nazwa <span class="sf-req" aria-hidden="true">*</span>`} {
		if !strings.Contains(c.get("/"), want) {
			t.Errorf("the grid lacks %s", want)
		}
	}
	c.tell("Items", "edit:1")
	page = gridHTML(c.get("/"), "Items")
	for _, want := range []string{
		`<tr data-sf-row="1" id="sf-EditForm-Items-row-1" class="sf-selected sf-editing">`,
		`name="Items.1.Name" data-sf-value="Items.1.Name" aria-label="Nazwa" required type="text" class="sf-input" value="alfa"`, // kontrolka z kolumny
		`name="Items.1.Amount"`, `sf-number`, // edytor z typu pola: liczba
		`name="Items.1.Paid"`, `type="checkbox"`, // i pole wyboru
		`<td class="sf-date">05.12.2026</td>`, // editable="false": tekst także w edycji
		`data-sf-post="" title="Zatwierdź" aria-label="Zatwierdź"`, `data-sf-undo="" title="Anuluj"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the row in editing lacks %s:\n%s", want, page)
		}
	}
	if strings.Count(page, "<input") != 3 || target.Items.Editing() != 1 {
		t.Errorf("only the edited row has fields: %d inputs, editing %d", strings.Count(page, "<input"), target.Items.Editing())
	}
	// Strona może zmienić tylko wiersz w edycji; procedura zmiany dostaje jego numer.
	c.send("change", "Items.1.Amount", map[string]any{"Items": 1, "Items.1.Amount": "25,5", "Items.0.Name": "włam", "Items.1.Issued": "2020-01-01"})
	if target.Items.Rows[0].Name != "Beta" || target.Items.Rows[1].Amount.String() != "25.5" || !target.Items.Rows[1].Issued.Equal(day(5)) || !slices.Equal(target.changed, []int{1}) {
		t.Errorf("accepted: %+v, changed %v", target.Items.Rows[:2], target.changed)
	}
	// Zatwierdzenie: pole wymagane, potem procedura; błąd zostawia wiersz w edycji.
	c.send("change", "Items.1.Name", map[string]any{"Items": 1, "Items.1.Name": ""})
	c.tell("Items", "post:")
	if page = gridHTML(c.get("/"), "Items"); target.Items.Editing() != 1 || !strings.Contains(page, `role="alert">Wypełnij to pole</div>`) {
		t.Error("an empty required cell should keep the row in editing")
	}
	c.send("change", "Items.1.Name", map[string]any{"Items": 1, "Items.1.Name": "zła"})
	c.tell("Items", "post:")
	if page = gridHTML(c.get("/"), "Items"); target.Items.Editing() != 1 || !strings.Contains(page, `Taka nazwa już jest`) || strings.Contains(page, "Wypełnij") {
		t.Error("the program's error should keep the row in editing")
	}
	// Przycisk formularza najpierw zatwierdza wiersz; z błędem nie działa.
	c.send("click", "Save", map[string]any{"Items": 1})
	if target.saved != 0 {
		t.Error("a form button should not work while the row has an error")
	}
	c.send("click", "Save", map[string]any{"Items": 1, "Items.1.Name": "dobra"})
	if target.saved != 1 || target.Items.Editing() != -1 || target.Items.Rows[1].Name != "dobra" || strings.Contains(gridHTML(c.get("/"), "Items"), "<input") {
		t.Errorf("the button should post the row and then work: saved %d, editing %d", target.saved, target.Items.Editing())
	}
	// Anuluj przywraca wiersz; wskazanie innego wiersza zatwierdza.
	c.tell("Items", "edit:2")
	c.send("change", "Items.2.Name", map[string]any{"Items": 2, "Items.2.Name": "zmiana"})
	c.tell("Items", "cancel:")
	if target.Items.Rows[2].Name != "Gamma" || target.Items.Editing() != -1 {
		t.Errorf("cancel should restore the row: %q", target.Items.Rows[2].Name)
	}
	posts := len(target.posted)
	c.tell("Items", "edit:2")
	c.send("select", "Items", map[string]any{"Items": 3, "Items.2.Name": "Gamma 2"})
	if target.Items.Rows[2].Name != "Gamma 2" || target.Items.Editing() != -1 || len(target.posted) != posts+1 || target.Items.Selected != 3 {
		t.Errorf("leaving the row should post it: editing %d, selected %d", target.Items.Editing(), target.Items.Selected)
	}
	c.tell("Items", "edit:2")
	c.send("select", "Items", map[string]any{"Items": 3, "Items.2.Name": "zła"})
	if target.Items.Editing() != 2 || target.Items.Selected != 2 {
		t.Errorf("a row with an error should stay selected and in editing: %d, %d", target.Items.Editing(), target.Items.Selected)
	}
	c.tell("Items", "cancel:")
	// Komórka zablokowana przez program dla tego wiersza: pole tylko do odczytu, wartość nie jest przyjmowana.
	c.tell("Items", "edit:0")
	if page = gridHTML(c.get("/"), "Items"); !strings.Contains(page, `aria-label="Zapłacona" type="checkbox" checked disabled>`) {
		t.Errorf("a locked cell should not be editable:\n%s", page)
	}
	c.send("change", "Items.0.Paid", map[string]any{"Items": 0, "Items.0.Paid": false})
	if !target.Items.Rows[0].Paid {
		t.Error("a locked cell took a value")
	}
	c.tell("Items", "cancel:")
	// Tabela tylko do odczytu: bez przycisków i bez edycji.
	target.locked = true
	c.tell("Items", "edit:1")
	c.tell("Items", "insert:")
	c.tell("Items", "delete:1")
	if page = c.get("/"); target.Items.Editing() != -1 || len(target.Items.Rows) != 5 || strings.Contains(gridHTML(page, "Items"), "data-sf-edit") || strings.Contains(page, "data-sf-insert") {
		t.Error("a read-only grid should not be edited")
	}
}

// REQ: CTL-009
func TestGridInsertsAndDeletesRows(t *testing.T) {
	c, target := newEdit(t)
	c.get("/")
	c.tell("Items", "insert:")
	if len(target.Items.Rows) != 6 || target.Items.Editing() != 5 || !target.Items.IsNew(5) || target.Items.Rows[5].Name != "nowa" || target.Items.Selected != 5 {
		t.Fatalf("insert: %d rows, editing %d", len(target.Items.Rows), target.Items.Editing())
	}
	// Anulowanie wiersza, który nie był zatwierdzony, usuwa go.
	c.tell("Items", "cancel:")
	if len(target.Items.Rows) != 5 || target.Items.Editing() != -1 {
		t.Errorf("cancelling a new row should remove it: %d rows", len(target.Items.Rows))
	}
	c.tell("Items", "insert:")
	c.tell("Items", "post:")
	if len(target.Items.Rows) != 6 || target.Items.IsNew(5) || !target.newOnPost[len(target.newOnPost)-1] {
		t.Errorf("a posted row stays and is no longer new; onpost should see it as new: %v", target.newOnPost)
	}
	// Usuwanie: z procedurą ondelete decyduje program.
	target.keep = true
	c.tell("Items", "delete:5")
	if len(target.Items.Rows) != 6 || !slices.Equal(target.deleted, []int{5}) {
		t.Errorf("the program refused, the row should stay: %d rows, %v", len(target.Items.Rows), target.deleted)
	}
	target.keep = false
	c.tell("Items", "delete:5")
	c.tell("Items", "delete:9")
	if len(target.Items.Rows) != 5 || len(target.deleted) != 2 {
		t.Errorf("delete: %d rows, %v", len(target.Items.Rows), target.deleted)
	}
	// Usunięcie wiersza przesuwa numer wiersza w edycji.
	c.tell("Items", "edit:3")
	target.Items.Remove(0)
	if target.Items.Editing() != 2 {
		t.Errorf("editing should follow the row: %d", target.Items.Editing())
	}
	// To samo z programu.
	target.Items.Cancel()
	row := target.Items.Insert()
	if row != 4 || target.Items.Editing() != 4 || !target.Items.Post() || target.Items.Editing() != -1 {
		t.Errorf("Insert and Post from the program: row %d, editing %d", row, target.Items.Editing())
	}
	target.Items.Edit(1)
	was := target.Items.Rows[1].Name
	target.Items.Rows[1].Name = "zła"
	if target.Items.Post() || target.Items.Editing() != 1 {
		t.Error("Post should fail on a row with an error")
	}
	target.Items.Cancel()
	if target.Items.Rows[1].Name != was {
		t.Errorf("Cancel from the program: %q", target.Items.Rows[1].Name)
	}
}

// REQ: CTL-009
func TestGridEditsWithoutColumnsAndInPlace(t *testing.T) {
	c, target := newEdit(t)
	// Tabela bez kolumn: edytory z typów pól; klucza rekordu nie da się zmienić.
	c.tell("All", "edit:0")
	page := gridHTML(c.get("/"), "All")
	if strings.Contains(page, `name="All.0.ID"`) || !strings.Contains(page, `name="All.0.Name"`) || !strings.Contains(page, `name="All.0.Issued"`) || !strings.Contains(page, `type="date"`) {
		t.Errorf("editors from field types:\n%s", page)
	}
	c.tell("All", "cancel:")
	// editing="always": pola przez cały czas, bez przycisków wiersza; wiersz jest zatwierdzany, gdy użytkownik
	// z niego wychodzi albo naciska przycisk formularza.
	page = gridHTML(c.get("/"), "Lines")
	if strings.Count(page, "<input") != 4 || strings.Contains(page, "data-sf-edit") || strings.Contains(page, "data-sf-post") {
		t.Errorf("a grid edited in place:\n%s", page)
	}
	c.send("change", "Lines.0.Amount", map[string]any{"Lines": 0, "Lines.0.Amount": "7"})
	if len(target.lines) != 0 {
		t.Error("the row is still being edited; onpost is too early")
	}
	c.send("select", "Lines", map[string]any{"Lines": 1})
	if !slices.Equal(target.lines, []int{0}) {
		t.Errorf("moving to another row should post the changed one: %v", target.lines)
	}
	c.send("change", "Lines.1.Name", map[string]any{"Lines": 1, "Lines.1.Name": ""})
	c.send("click", "Save", map[string]any{"Lines": 1})
	if target.saved != 0 || !strings.Contains(gridHTML(c.get("/"), "Lines"), "Wypełnij to pole") {
		t.Error("a form button should first post the changed row, and not work when it has an error")
	}
	c.send("click", "Save", map[string]any{"Lines": 1, "Lines.1.Name": "ok"})
	if target.saved != 1 || !slices.Equal(target.lines, []int{0, 1}) {
		t.Errorf("after the fix the button works: saved %d, posts %v", target.saved, target.lines)
	}
}

// Komórka bez edytora i podsumowanie mają tyle miejsc po przecinku, ile mówi kolumna.
// REQ: CTL-011
func TestDecimalsOutsideTheEditor(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="T"><column field="Net" type="number" decimals="2" summary="sum"/></grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &struct{ T Grid[struct{ Net Decimal }] }{}
	target.T.Rows = []struct{ Net Decimal }{{NewDecimal(5, 0)}, {NewDecimal(15, 1)}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	html := rt.render().html
	for _, want := range []string{">5.00<", ">1.50<", ">6.50<"} {
		if !strings.Contains(html, want) {
			t.Errorf("the grid lacks %s\n%s", want, html)
		}
	}
}

type labelledRow struct {
	Kind, Person string
	Due          time.Time
	At           time.Time
}

type labelledTarget struct{ Items Grid[labelledRow] }

func (f *labelledTarget) People() []Item {
	if f.Items.Row() == nil {
		return nil
	}
	return []Item{{Value: "jan", Caption: "Jan (" + f.Items.Row().Kind + ")"}}
}

// Komórka poza edycją pokazuje to, co użytkownik zna z pola: etykietę pozycji i datę bez godziny.
// REQ: CTL-009
func TestCellShowsWhatTheEditorShows(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="Items" editable="true">
  <column field="Kind" type="choice"><item value="fix" caption="Korekcja"/></column>
  <column field="Person" type="choice" source="People"/>
  <column field="Due" type="date" summary="max"/>
  <column field="At"/>
</grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 29, 23, 11, 0, 0, time.UTC)
	f := &labelledTarget{}
	f.Items.Rows = []labelledRow{{"fix", "jan", at, at}, {"old", "", time.Time{}, at}}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	html := rt.render().html
	for _, want := range []string{"<td>Korekcja</td>", "<td>Jan (fix)</td>", `<td class="sf-date">2026-12-29</td>`, `<td class="sf-date">2026-12-29 23:11</td>`, "<td>old</td>"} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in:\n%s", want, html)
		}
	}
	if strings.Count(html, "2026-12-29 23:11") != 2 {
		t.Error("the summary of a day column should show the day alone")
	}
}

// Filtr i porządek kolumny z listą dotyczą etykiet, nie wartości, których użytkownik nie widzi.
// REQ: CTL-009
func TestChoiceColumnSearchesLabels(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="Items" sortable="true" filterable="true">
  <column field="Kind" type="choice"><item value="a" caption="Złomowanie"/><item value="b" caption="Korekcja"/></column>
</grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &labelledTarget{}
	f.Items.Rows = []labelledRow{{Kind: "a"}, {Kind: "b"}}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	grid := form.byKey["Items"]
	f.Items.SetSort("Kind", false)
	if got := rt.browse(grid).rows; !slices.Equal(got, []int{1, 0}) {
		t.Errorf("rows in the order of labels: %v", got)
	}
	f.Items.SetFilter("Kind", FilterContains, "złom")
	if got := rt.browse(grid).rows; !slices.Equal(got, []int{0}) {
		t.Errorf("rows found by a label: %v", got)
	}
}
