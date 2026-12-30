package sform

import (
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func itemsOf(values string) (out []Item) {
	for _, v := range strings.Fields(values) {
		out = append(out, Item{Value: strings.TrimSuffix(v, "!"), Disabled: strings.HasSuffix(v, "!")})
	}
	return out
}

func valuesOf(items []Item) string {
	var out []string
	for _, it := range items {
		out = append(out, it.Value)
	}
	return strings.Join(out, " ")
}

// REQ: CTL-021
func TestRearrange(t *testing.T) {
	for _, c := range []struct{ list, arg, want string }{
		{"a b c d", `{"op":"up","items":["c"]}`, "a c b d"},
		{"a b c d", `{"op":"up","items":["a","b","d"]}`, "a b d c"}, // at the top there is nowhere further to go
		{"a b c d", `{"op":"down","items":["b","c"]}`, "a d b c"},
		{"a b c d", `{"op":"down","items":["d"]}`, "a b c d"},
		{"a b c d", `{"op":"place","items":["d","a"],"before":"c"}`, "b a d c"},
		{"a b c d", `{"op":"place","items":["a"]}`, "b c d a"},
		{"a b c d", `{"op":"place","items":["b","c"],"before":"c"}`, "a b c d"}, // dropped onto itself
		{"a b c d", `{"op":"place","items":["a","c"],"before":"c"}`, "b a c d"},
		{"a b c d", `{"op":"place","items":["a"],"before":"gone"}`, "b c d a"},
		{"a! b c", `{"op":"down","items":["a"]}`, "a b c"}, // the user does not move a fixed item
		{"a! b c", `{"op":"up","items":["b"]}`, "a b c"},
		{"a! b c", `{"op":"place","items":["c"],"before":"a"}`, "a c b"},
		{"a b! c", `{"op":"up","items":["c"]}`, "c b a"},
		{"a b! c d", `{"op":"place","items":["d"],"before":"b"}`, "a b d c"},
		{"a a b", `{"op":"place","items":["a"]}`, "b a a"}, // a repeated value is not lost
		{"a b", `{"op":"steal","items":["a"]}`, "a b"},
		{"a b", `{"op":"up","items":["x"]}`, "a b"},
		{"a b", `nonsense`, "a b"},
	} {
		list := itemsOf(c.list)
		got := list
		if m, ok := readMove(c.arg, list); ok {
			var changed bool
			if got, changed = rearrange(list, m); changed != (valuesOf(got) != valuesOf(list)) {
				t.Errorf("%s %s: changed = %v", c.list, c.arg, changed)
			}
		}
		if valuesOf(got) != c.want {
			t.Errorf("%s %s: %s, want %s", c.list, c.arg, valuesOf(got), c.want)
		}
	}
}

type listsTarget struct {
	Order  SortList
	Free   SortList
	People Transfer
	Rights Transfer
	Save   Button

	locked                 bool
	orders, people, rights int
	saves                  int
}

func (f *listsTarget) Locked() bool      { return f.locked }
func (f *listsTarget) OrderChange()      { f.orders++ }
func (f *listsTarget) PeopleChange()     { f.people++ }
func (f *listsTarget) RightsChange()     { f.rights++ }
func (f *listsTarget) SaveClick()        { f.saves++ }
func (f *listsTarget) AllRights() []Item { return itemsOf("read write print admin!") }

func newLists(t *testing.T) (*liveClient, *listsTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(`<form name="F">
  <sortlist name="Order" caption="Kolejność" readonly="{Locked}" onchange="OrderChange"><item value="a" caption="&lt;A&gt;"/><item value="b"/><item value="c"/></sortlist>
  <sortlist name="Free" caption="Od programu"/>
  <transfer name="People" caption="Osoby" ordered="true" required="true" onchange="PeopleChange"><item value="x" caption="Xawery"/><item value="y"/><item value="z"/></transfer>
  <transfer name="Rights" caption="Prawa" filterable="true" source="AllRights" onchange="RightsChange"/>
  <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &listsTarget{Free: SortList{Items: itemsOf("k l")}, Rights: Transfer{Values: []string{"old", "admin"}}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// REQ: CTL-021
func TestSortList(t *testing.T) {
	c, f := newLists(t)
	if valuesOf(f.Order.Items) != "a b c" || valuesOf(f.Free.Items) != "k l" {
		t.Fatalf("start: %v %v", f.Order.Items, f.Free.Items)
	}
	if page := c.get("/"); !strings.Contains(page, `data-sf-item="a"><span class="sf-grip" aria-hidden="true"></span><span>&lt;A&gt;</span>`) {
		t.Error("the page lacks the escaped label")
	}
	c.tell("Order", `{"op":"place","items":["c"],"before":"a"}`)
	if valuesOf(f.Order.Items) != "c a b" || f.orders != 1 {
		t.Errorf("order %s, procedure ran %d times", valuesOf(f.Order.Items), f.orders)
	}
	c.tell("Order", `{"op":"up","items":["c"]}`)
	c.tell("Order", `{"op":"remove","items":["c"]}`)
	if valuesOf(f.Order.Items) != "c a b" || f.orders != 1 {
		t.Errorf("nothing should have changed: %s, %d", valuesOf(f.Order.Items), f.orders)
	}
	f.locked = true
	page := c.get("/")
	c.token = tokenRe.FindStringSubmatch(page)[1]
	c.tell("Order", `{"op":"down","items":["c"]}`)
	if valuesOf(f.Order.Items) != "c a b" {
		t.Error("a read-only list was changed")
	}
}

// REQ: CTL-022
func TestTransfer(t *testing.T) {
	c, f := newLists(t)
	c.tell("People", `{"op":"add","items":["z","x"]}`)
	c.tell("People", `{"op":"place","items":["y"],"before":"z"}`)
	if want := []string{"x", "y", "z"}; !reflect.DeepEqual(f.People.Values, want) || f.people != 2 {
		t.Errorf("people %v, want %v; procedure ran %d times", f.People.Values, want, f.people)
	}
	c.tell("People", `{"op":"up","items":["z"]}`)
	c.tell("People", `{"op":"remove","items":["x"]}`)
	if want := []string{"z", "y"}; !reflect.DeepEqual(f.People.Values, want) || f.people != 4 {
		t.Errorf("people %v, want %v; procedure ran %d times", f.People.Values, want, f.people)
	}
	c.tell("People", `{"op":"add","items":["z","stranger"]}`)
	if len(f.People.Values) != 2 || f.people != 4 {
		t.Errorf("an unknown or already chosen item was added: %v", f.People.Values)
	}

	// Without ordered, the order is the order of all items; an unknown value from the program stays visible.
	if page := c.get("/"); !strings.Contains(page, `data-sf-item="old"`) {
		t.Error("a value outside the items is not shown")
	} else if strings.Count(page, `type="search"`) != 1 || !strings.Contains(page, `data-sf-filter="sf-F-Rights-available"`) {
		t.Error("only the available items of Rights should have a search field")
	}
	c.tell("Rights", `{"op":"add","items":["write"]}`)
	c.tell("Rights", `{"op":"place","items":["read"]}`)
	c.tell("Rights", `{"op":"up","items":["write"]}`)
	c.tell("Rights", `{"op":"remove","items":["admin"]}`) // the user does not move a disabled item
	if want := []string{"read", "write", "admin", "old"}; !reflect.DeepEqual(f.Rights.Values, want) || f.rights != 2 {
		t.Errorf("rights %v, want %v; procedure ran %d times", f.Rights.Values, want, f.rights)
	}
	c.tell("Rights", `{"op":"remove","items":["old"]}`)
	if page := c.get("/"); len(f.Rights.Values) != 3 || strings.Contains(page, `data-sf-item="old"`) {
		t.Errorf("rights %v", f.Rights.Values)
	}
}

// REQ: CTL-022
func TestRequiredTransfer(t *testing.T) {
	c, f := newLists(t)
	resp := c.send("click", "Save", nil)
	if f.saves != 0 || f.People.Error == "" || resp.Focus != "People" {
		t.Fatalf("saves %d, error %q, focus %q", f.saves, f.People.Error, resp.Focus)
	}
	c.tell("People", `{"op":"add","items":["x"]}`)
	if f.People.Error != "" {
		t.Error("the message stays after an item was chosen")
	}
	if c.send("click", "Save", nil); f.saves != 1 {
		t.Error("the button should work now")
	}
}

// REQ: CTL-021
// REQ: CTL-022
func TestListFileErrors(t *testing.T) {
	for name, src := range map[string]string{
		"repeated item":     `<sortlist name="A"><item value="a"/><item value="a"/></sortlist>`,
		"no items":          `<transfer name="A"/>`,
		"items twice":       `<transfer name="A" source="S"><item value="a"/></transfer>`,
		"sortlist required": `<sortlist name="A" required="true"/>`,
	} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + src + `</form>`)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
