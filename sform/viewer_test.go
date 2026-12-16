package sform

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

type viewerTarget struct {
	Scans       Files
	Shown, Mine Viewer
	Note        Edit
}

// REQ: CTL-040
func TestViewer(t *testing.T) {
	f := &viewerTarget{}
	f.Scans.Items = []Attachment{{Name: "a.pdf", Data: []byte("%PDF-a")}, {Name: "b.png", Data: []byte("png-b")}, {Name: "c.html", Data: []byte("<script>")}}
	c := bindLive(t, `<form name="F"><fields><files name="Scans" label="Skany"/><edit name="Note" label="N"/></fields>
  <viewer name="Shown" label="Podgląd" from="Scans"/><viewer name="Mine"/></form>`, f)
	address := regexp.MustCompile(`file\?name=Shown&amp;i=\d+`)
	now := func() string { return strings.ReplaceAll(address.FindString(c.get("/")), "&amp;", "&") }
	open := func(path string) (int, string) {
		t.Helper()
		resp, err := http.Get(c.srv.URL + "/" + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}

	first := now()
	if code, body := open(first); code != 200 || body != "%PDF-a" || !strings.Contains(c.get("/"), `<object class="sf-viewer-page"`) {
		t.Errorf("the first file is not shown: %d %q", code, body)
	}
	if page := c.get("/"); strings.Count(page, "sf-viewer-none") != 2 { // brak pliku i treść zastępcza PDF
		t.Error("a viewer without a file should say so")
	}
	c.send("change", "Note", map[string]any{"Note": "x"})
	if f.Note.Value != "x" || now() != first {
		t.Error("a change of another field must not change the address of the file")
	}

	c.tell("Shown", "1:a.pdf") // lista zmieniła się, zanim strona się dowiedziała
	c.tell("Shown", "9:b.png")
	c.tell("Shown", "x")
	if f.Shown.File.Name != "a.pdf" {
		t.Errorf("shown %q", f.Shown.File.Name)
	}
	c.tell("Shown", "1:b.png")
	second := now()
	if code, body := open(second); second == first || code != 200 || body != "png-b" {
		t.Errorf("the chosen file: %s %d %q", second, code, body)
	}
	if code, _ := open(first); code != 404 {
		t.Errorf("the old address answers %d", code)
	}

	c.tell("Shown", "2:c.html")
	if page := c.get("/"); !strings.Contains(page, "Tego pliku nie można tu pokazać.") || strings.Contains(page, "<iframe") {
		t.Error("a file that may hold a script must not be shown")
	}
	f.Scans.Items = f.Scans.Items[:2]
	if page := c.get("/"); !strings.Contains(page, `<span class="sf-viewer-name">a.pdf</span>`) {
		t.Error("a removed file is still shown")
	}
	f.Scans.Items = nil
	c.get("/")
	if f.Shown.File.Name != "" {
		t.Error("an empty list still shows a file")
	}
	f.Mine.File = Attachment{Name: "raport.txt", Data: []byte("r")}
	if page := c.get("/"); !strings.Contains(page, `title="raport.txt" sandbox=""`) {
		t.Error("the file of the program is not shown")
	}
}

// REQ: CTL-040
func TestViewerInTheFile(t *testing.T) {
	for _, from := range []string{"Nope", "Note"} {
		_, err := Parse(strings.NewReader(`<form name="F"><edit name="Note" label="N"/><viewer name="V" from="` + from + `"/></form>`))
		if err == nil || !strings.Contains(err.Error(), CodeBadReference) {
			t.Errorf("from=%s: %v", from, err)
		}
	}
}
