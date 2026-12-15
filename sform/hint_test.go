package sform

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const hintForm = `<form name="HintForm">
  <group caption="Wysyłka" hint="Dane logowania do KSeF.">
    <fields>
      <edit name="Dir" label="Katalog" hint="{DirHint}"/>
      <choice name="Login" label="Logowanie" as="radio">
        <item value="token" label="tokenem" hint="zwykle"/>
        <item value="cert" label="certyfikatem" enabled="false" hint="wkrótce"/>
      </choice>
      <choice name="Format" label="Format">
        <item value="zugferd" label="ZUGFeRD"/>
        <item value="ubl" label="UBL" enabled="false" hint="wkrótce"/>
      </choice>
      <choice name="Rate" label="Stawka" source="Rates"/>
    </fields>
  </group>
</form>`

type hintTarget struct {
	Dir                 Edit
	Login, Format, Rate Choice
}

func (f *hintTarget) DirHint() string { return "Pełna ścieżka <C:\\Faktury>" }
func (f *hintTarget) Rates() []Item {
	return []Item{{Value: "zw", Label: "zw"}, {Value: "oo", Label: "oo", Disabled: true, Hint: "na zamówienie"}}
}

// REQ: CTL-013
func TestHintsAndDisabledItems(t *testing.T) {
	form, err := Parse(strings.NewReader(hintForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &hintTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	target.Format.Value = "ubl" // program może ustawić pozycję wyłączoną; strona nie
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = tokenRe.FindStringSubmatch(page)[1]
	for _, want := range []string{
		`<p class="sf-hint">Dane logowania do KSeF.</p>`,
		`aria-describedby="sf-HintForm-Dir-hint"`,
		`<div class="sf-hint" id="sf-HintForm-Dir-hint">Pełna ścieżka &lt;C:\Faktury&gt;</div>`,
		`value="token"> tokenem <span class="sf-item-hint">zwykle</span>`,
		`value="cert" disabled> certyfikatem <span class="sf-item-hint">wkrótce</span>`,
		`<option value="ubl" selected disabled>UBL (wkrótce)</option>`,
		`<option value="oo" disabled>oo (na zamówienie)</option>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	c.send("change", "Login", map[string]any{"Login": "cert", "Rate": "oo"})
	if target.Login.Value == "cert" || target.Rate.Value == "oo" {
		t.Errorf("the page chose a disabled item: %q %q", target.Login.Value, target.Rate.Value)
	}
	c.send("change", "Login", map[string]any{"Login": "token", "Rate": "zw"})
	if target.Login.Value != "token" || target.Rate.Value != "zw" {
		t.Errorf("enabled items should be accepted: %q %q", target.Login.Value, target.Rate.Value)
	}
}
