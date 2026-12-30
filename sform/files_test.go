package sform

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type filesTarget struct {
	Scans, Other Files
	locked, gone bool
	changes      int
}

func (f *filesTarget) Locked() bool { return f.locked }
func (f *filesTarget) Shown() bool  { return !f.gone }
func (f *filesTarget) ScansChange() { f.changes++ }

// REQ: CTL-016
func TestFiles(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="FilesForm"><group caption="A" visible="{Shown}">
  <files name="Scans" caption="Skany" accept="pdf,png" readonly="{Locked}" onchange="ScansChange"/></group>
  <files name="Other" caption="Inne"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &filesTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]

	// Several files at once: a bad one does not hinder the others, and the reason for the refusal stays until the next
	// choice.
	c.tell("Scans", "pick:")
	c.upload("Scans", "zły.exe", []byte("x"))
	c.upload("Scans", "umowa <1>.pdf", []byte("%PDF-1"))
	c.upload("Scans", "skan.png", []byte("png"))
	if len(target.Scans.Items) != 2 || target.changes != 2 || !strings.Contains(target.Scans.Error, "zły.exe") {
		t.Fatalf("items %d, changes %d, error %q", len(target.Scans.Items), target.changes, target.Scans.Error)
	}
	page := c.get("/")
	for _, want := range []string{
		`type="file" multiple`, `accept=".pdf,.png"`,
		`<a href="file?name=Scans&amp;i=0" target="_blank" rel="noopener">umowa &lt;1&gt;.pdf</a>`,
		`data-sf-unfile="Scans" data-sf-at="1:skan.png"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	c.tell("Scans", "pick:")
	if target.Scans.Error != "" {
		t.Error("a new choice should clear the old refusal")
	}

	open := func(query string) (int, http.Header, string) {
		t.Helper()
		resp, err := http.Get(srv.URL + "/file?" + query)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header, string(body)
	}
	if code, h, body := open("name=Scans&i=0"); code != 200 || body != "%PDF-1" || h.Get("Content-Type") != "application/pdf" ||
		!strings.HasPrefix(h.Get("Content-Disposition"), "inline") || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("open a pdf: %d %v %q", code, h, body)
	}
	// A file in which the browser could execute something is only downloaded.
	target.Other.Items = []Attachment{{Name: "strona.html", Data: []byte("<script>")},
		{Name: "a.txt", Size: 2048, Load: func() ([]byte, error) { return []byte("treść"), nil }},
		{Name: "b.txt", Load: func() ([]byte, error) { return nil, errors.New("brak sieci") }}}
	if page = c.get("/"); !strings.Contains(page, "2 kB") {
		t.Error("a file kept elsewhere shows its Size")
	}
	if _, h, _ := open("name=Other&i=0"); h.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") {
		t.Errorf("html served as %v", h)
	}
	if code, _, body := open("name=Other&i=1"); code != 200 || body != "treść" {
		t.Errorf("Load: %d %q", code, body)
	}
	if code, _, _ := open("name=Other&i=2"); code != 500 {
		t.Errorf("a failed Load: %d", code)
	}
	// SVG is shown, but opened directly it will not run a script or reach outside (CTL-078).
	target.Other.Items = append(target.Other.Items, Attachment{Name: "schemat.svg", Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)})
	c.get("/")
	if _, h, _ := open("name=Other&i=3"); h.Get("Content-Type") != "image/svg+xml" || !strings.HasPrefix(h.Get("Content-Disposition"), "inline") ||
		h.Get("Content-Security-Policy") != "default-src 'none'; style-src 'unsafe-inline'; sandbox" {
		t.Errorf("svg served as %v", h)
	}
	if _, h, _ := open("name=Scans&i=0"); h.Get("Content-Security-Policy") != "" {
		t.Error("a pdf must not get the sandbox: the browser's viewer would stop")
	}
	for _, query := range []string{"name=Scans&i=9", "name=Scans&i=-1", "name=Nope&i=0", "name=Scans&i=x", ""} {
		if code, _, _ := open(query); code != 404 {
			t.Errorf("%s: %d", query, code)
		}
	}

	// Deletion: the name must match the number.
	c.tell("Scans", "remove:0:skan.png")
	c.tell("Scans", "remove:7:skan.png")
	if len(target.Scans.Items) != 2 {
		t.Fatal("removed a file under a wrong name")
	}
	c.tell("Scans", "remove:0:umowa <1>.pdf")
	if len(target.Scans.Items) != 1 || target.Scans.Items[0].Name != "skan.png" || target.changes != 3 {
		t.Errorf("after removing: %+v, changes %d", target.Scans.Items, target.changes)
	}
	// Read-only: opening is allowed, adding and deleting are not.
	target.locked = true
	if page = c.get("/"); strings.Contains(page, `data-sf-unfile="Scans"`) || strings.Contains(page, `data-sf-files="Scans"`) {
		t.Error("a read-only list offers changes")
	}
	c.tell("Scans", "remove:0:skan.png")
	c.upload("Scans", "nowy.pdf", nil)
	if code, _, _ := open("name=Scans&i=0"); code != 200 || len(target.Scans.Items) != 1 {
		t.Errorf("read-only: open %d, items %d", code, len(target.Scans.Items))
	}
	// The page will not get files from a hidden group.
	target.gone = true
	c.get("/")
	if code, _, _ := open("name=Scans&i=0"); code != 404 {
		t.Errorf("a hidden file was served: %d", code)
	}
}
