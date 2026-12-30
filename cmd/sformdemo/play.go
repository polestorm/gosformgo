package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/polestorm/gohighlightgo/highlight"
	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/gosformgo/sform/styles"
)

// The page of controls and format trials: on the left the list and the form file, on the right that form, really
// working (sform.Preview). There is no program on the other side: the data are samples, values in braces are
// set with switches, and procedure calls go to the log.

//go:embed play/*.html play/*.js play/*.css
var playFiles embed.FS

//go:embed gallery/*.sform.xml gallery/*.sdata.xml
var galleryFiles embed.FS

// playSample is a form one can start a trial from.
type playSample struct {
	name string
	text []byte
	file string // gallery file; empty for the program's forms
	data []byte // data file of the sample (*.sdata.xml, ADR 0061); empty: the preview makes up the data itself
}

// gallerySamples are the forms that show the controls, in the order of the file names; the title is in the form.
var gallerySamples = func() []playSample {
	var out []playSample
	files, err := galleryFiles.ReadDir("gallery")
	must(err)
	for _, f := range files {
		base, ok := strings.CutSuffix(f.Name(), ".sform.xml")
		if !ok {
			continue
		}
		text, err := galleryFiles.ReadFile("gallery/" + f.Name())
		must(err)
		data, _ := galleryFiles.ReadFile("gallery/" + base + ".sdata.xml")
		caption, _ := parse(text).Root.Attr("caption")
		out = append(out, playSample{caption.Raw, text, f.Name(), data})
	}
	return out
}()

// demoSamples are the forms of the demonstration program; here without their procedures.
var demoSamples = []playSample{
	{"Klient", customerForm, "", nil},
	{"Faktura", invoiceForm, "", nil},
	{"Lista faktur", invoicesForm, "", nil},
	{"Struktura", unitsForm, "", nil},
	{"Plan audytów", planForm, "", nil},
	{"Niezgodność", nonconformityForm, "", nil},
	{"Certyfikat", certificateForm, "", nil},
	{"Menu", menuForm, "", nil},
}

// trialSamples are forms for trials in the browser; they have no program and work like the controls.
var trialSamples = []playSample{{"Próba skrótów", keysForm, "", nil}}

// playStyles are the named styles of the package sform/styles; playThemes are all to choose from, the first follows the
// system setting.
var (
	playStyles = styles.All()
	playThemes = sform.Themes("pl", playStyles...)
)

// playStylesheet: the library stylesheet with the package styles, followed by the demo stylesheet (as in App: Styles
// first, then CSS).
func playStylesheet() []byte {
	var b strings.Builder
	b.WriteString(sform.Stylesheet())
	for _, s := range playStyles {
		b.WriteString("\n" + s.CSS)
	}
	b.WriteString("\n" + themes + fontsCSS())
	return []byte(b.String())
}

type playRequest struct {
	XML   string            `json:"xml"`
	Data  string            `json:"data"` // data document; empty: the preview's sample data
	Bools map[string]bool   `json:"bools"`
	Texts map[string]string `json:"texts"`
}

type playProblem struct {
	File    string `json:"file"` // "data" for the data document, empty for the form
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type playValue struct {
	Name string `json:"name"`
	Type string `json:"type"`
	On   bool   `json:"on"` // yes/no value the preview starts from
}

type playAttribute struct {
	Name string `json:"name"`
	Note string `json:"note"`
}

type playElement struct {
	Name       string          `json:"name"`
	Attributes []playAttribute `json:"attributes"`
}

type playResponse struct {
	Run      int           `json:"run"` // number of the running preview; 0 means the form has errors
	Problems []playProblem `json:"problems"`
	Values   []playValue   `json:"values"`
	Contract []string      `json:"contract"`
	Elements []playElement `json:"elements"`
}

// playRun is one running preview together with its log of calls.
type playRun struct {
	handler http.Handler
	mu      sync.Mutex
	calls   []string
}

func (r *playRun) called(event, procedure string, row int) {
	arg := ""
	if row >= 0 {
		arg = strconv.Itoa(row)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.calls = append(r.calls, event+": "+procedure+"("+arg+")"); len(r.calls) > 50 {
		r.calls = r.calls[1:]
	}
}

// playRender checks the file and starts the form; run is empty when the file has errors.
func playRender(req playRequest) (resp playResponse, run *playRun) {
	report := func(file string, err error) {
		var problems sform.Errors
		var one *sform.Error
		switch {
		case errors.As(err, &problems):
			for _, p := range problems {
				resp.Problems = append(resp.Problems, playProblem{file, p.Line, p.Code, p.Message})
			}
		case errors.As(err, &one):
			resp.Problems = append(resp.Problems, playProblem{file, one.Line, one.Code, one.Message})
		default:
			resp.Problems = append(resp.Problems, playProblem{File: file, Message: err.Error()})
		}
	}
	form, err := sform.Parse(strings.NewReader(req.XML))
	if err != nil {
		report("", err)
		return resp, nil
	}
	var data *sform.Data
	if strings.TrimSpace(req.Data) != "" {
		if data, err = sform.ReadData(strings.NewReader(req.Data)); err != nil {
			report("data", err)
			return resp, nil
		}
	}
	run = &playRun{}
	preview := sform.Preview{Bools: req.Bools, Texts: req.Texts, Called: run.called, Data: data}
	rt, err := preview.Run(form)
	if err != nil {
		file := ""
		if data != nil {
			file = "data" // an error after the form was checked concerns the data
		}
		report(file, err)
		return resp, nil
	}
	rt.Lang, rt.Markdown, rt.DatePicker, rt.Styles = "pl", renderMarkdown, true, playStyles
	rt.RichText = form.Contract.FormName == "RichTextForm" // the editor is chosen by the program, not by the form file
	run.handler = rt.Handler()

	c, defaults := form.Contract, preview.Defaults(form)
	for _, v := range c.Values {
		on := defaults[v.Name]
		if dv := data.Value(v.Name); dv != nil {
			on = dv.Text == "true"
		}
		resp.Values = append(resp.Values, playValue{v.Name, v.Type, on})
	}
	for _, src := range c.Sources {
		resp.Contract = append(resp.Contract, "lista "+src)
	}
	for _, f := range c.Fields {
		resp.Contract = append(resp.Contract, "pole "+f.Name+" ("+f.Element+")")
	}
	for _, t := range c.Grids {
		var cols []string
		for _, col := range t.Columns {
			cols = append(cols, col.Name)
		}
		resp.Contract = append(resp.Contract, "zapis "+t.Name+": "+strings.Join(cols, ", "))
	}
	for _, f := range c.Finders {
		resp.Contract = append(resp.Contract, "szukanie "+f.Name+"(text string)")
	}
	for _, h := range c.Handlers {
		arg := ""
		if h.Row {
			arg = "row int"
		}
		resp.Contract = append(resp.Contract, "procedura "+h.Name+"("+arg+")")
	}
	used := map[string]bool{}
	var walk func(n *sform.Node)
	walk = func(n *sform.Node) {
		used[n.Kind] = true
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(form.Root)
	for _, e := range sform.Vocabulary() {
		if used[e.Name] {
			resp.Elements = append(resp.Elements, describe(e))
		}
	}
	return resp, run
}

var typeNames = map[string]string{"text": "tekst", "bool": "true | false", "integer": "liczba całkowita", "number": "liczba", "date": "data",
	"name": "nazwa", "event": "nazwa procedury", "source": "nazwa listy z programu", "names": "lista"}

func describe(e sform.ElementInfo) playElement {
	out := playElement{Name: e.Name}
	for _, at := range e.Attributes {
		note := typeNames[at.Type]
		if len(at.Values) > 0 {
			note = strings.Join(at.Values, " | ")
		}
		if at.Program {
			note += " albo {Nazwa}"
		}
		if at.Required {
			note += ", wymagany"
		}
		switch at.Inherit {
		case "down":
			note += "; przechodzi na to, co w środku, chyba że element ma własny"
		case "lock":
			note += "; zamyka wszystko, co w środku"
		}
		out.Attributes = append(out.Attributes, playAttribute{at.Name, note})
	}
	return out
}

// playServer keeps a dozen or so recent previews; older ones disappear.
type playServer struct {
	mu   sync.Mutex
	last int
	runs map[int]*playRun
}

const playKept = 16

func (s *playServer) add(r *playRun) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last++
	s.runs[s.last] = r
	delete(s.runs, s.last-playKept)
	return s.last
}

func (s *playServer) get(id string) *playRun {
	n, _ := strconv.Atoi(id)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runs[n]
}

func themeOptions(theme string) string {
	var options strings.Builder
	for _, t := range playThemes {
		selected := ""
		if t.Value == theme {
			selected = " selected"
		}
		fmt.Fprintf(&options, "<option value=\"%s\"%s>%s</option>", t.Value, selected, t.Caption)
	}
	return options.String()
}

func playPage(theme string) []byte {
	var list strings.Builder
	group := func(title string, first int, samples []playSample, program bool) {
		fmt.Fprintf(&list, "<h2>%s</h2>\n", title)
		for i, s := range samples {
			live := ""
			if program {
				live = " data-live=\"../" + parse(s.text).Contract.FormName + "/\""
			}
			fmt.Fprintf(&list, "<button type=\"button\" data-sample=\"%d\"%s>%s</button>\n", first+i, live, html.EscapeString(s.name))
		}
	}
	// Proposals for approval (the qms-* files) stand apart, after the rest of the gallery; the file names put them at
	// the end.
	k := len(gallerySamples)
	for k > 0 && strings.HasPrefix(gallerySamples[k-1].file, "qms-") {
		k--
	}
	group("Kontrolki", 0, gallerySamples[:k], false)
	if k < len(gallerySamples) {
		group("QMS: do zatwierdzenia", k, gallerySamples[k:], false)
	}
	group("Formularze programu", len(gallerySamples), demoSamples, true)
	group("Próby", len(gallerySamples)+len(demoSamples), trialSamples, false)
	page, _ := playFiles.ReadFile("play/play.html")
	return []byte(strings.NewReplacer("{{samples}}", list.String(), "{{themes}}", themeOptions(theme), "{{fonts}}", fontOptions(), "{{theme}}", theme, "{{version}}", html.EscapeString(sform.BuildCommit())).Replace(string(page)))
}

// colorsCSS is the syntax colours for the page themes: dark themes get dark ones, the others light ones, and the
// default theme follows the system setting.
func colorsCSS() []byte {
	css := func(name string) string { s, _ := highlight.ThemeCSS(name); return s }
	dark := []string{`[data-sf-theme="dark"]`}
	for _, s := range playStyles {
		if s.Dark {
			dark = append(dark, `[data-sf-theme="`+s.Name+`"]`)
		}
	}
	return []byte(css("auto") +
		"[data-sf-theme]:not([data-sf-theme=\"\"]) {\n" + css("light") + "}\n" +
		":is(" + strings.Join(dark, ", ") + "):not([data-sf-theme=\"\"]) {\n" + css("dark") + "}\n")
}

// playHandler serves the addresses under /play/.
func playHandler(theme string) http.Handler {
	server := &playServer{runs: map[int]*playRun{}}
	mux := http.NewServeMux()
	static := func(path, kind string, data []byte) {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(data)
		})
	}
	file := func(name string) []byte { data, _ := playFiles.ReadFile("play/" + name); return data }
	css := playStylesheet()
	static("/play/{$}", "text/html; charset=utf-8", playPage(theme))
	static("/play/play.js", "text/javascript; charset=utf-8", file("play.js"))
	static("/play/play.css", "text/css; charset=utf-8", file("play.css"))
	static("/play/fonts/{$}", "text/html; charset=utf-8", fontsPage(themeOptions(theme)))
	static("/play/fonts.js", "text/javascript; charset=utf-8", file("fonts.js"))
	mux.HandleFunc("GET /play/fonts/{file}", serveFont)
	mux.HandleFunc("GET /play/style/{file}", serveFont) // style typefaces at the address from their stylesheet (style/…)
	mux.HandleFunc("GET /play/run/{id}/style/{file}", serveFont)
	static("/play/colors.css", "text/css; charset=utf-8", colorsCSS())
	static("/play/sform.css", "text/css; charset=utf-8", css)
	static("/play/run/{id}/sform.css", "text/css; charset=utf-8", css) // preview stylesheet together with the themes
	samples := append(append(append([]playSample{}, gallerySamples...), demoSamples...), trialSamples...)
	// The shortcut trial has its own address: the page opens on it straight away.
	mux.HandleFunc("GET /play/keys", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, fmt.Sprintf("/play/?sample=%d", len(samples)-1), http.StatusFound)
	})
	mux.HandleFunc("GET /play/sample/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 0 || n >= len(samples) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(samples[n].text)
	})
	// The data file of the sample and the names of both files: the page shows them in two editor tabs.
	mux.HandleFunc("GET /play/sample/{n}/files", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 0 || n >= len(samples) {
			http.NotFound(w, r)
			return
		}
		s := samples[n]
		form, data := s.file, ""
		if form != "" {
			data = strings.TrimSuffix(form, ".sform.xml") + ".sdata.xml"
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"form": form, "dataFile": data, "data": string(s.data)})
	})
	mux.HandleFunc("POST /play/render", func(w http.ResponseWriter, r *http.Request) {
		var req playRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		resp, run := playRender(req)
		if run != nil {
			resp.Run = server.add(run)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	// The form file with syntax colours; the HTML is safe, and the tags do not cross a line end.
	mux.HandleFunc("POST /play/color", func(w http.ResponseWriter, r *http.Request) {
		text, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		colored, _ := highlight.HTML("xml", text)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(colored)
	})
	mux.HandleFunc("GET /play/run/{id}/calls", func(w http.ResponseWriter, r *http.Request) {
		run := server.get(r.PathValue("id"))
		if run == nil {
			http.NotFound(w, r)
			return
		}
		run.mu.Lock()
		calls := append([]string{}, run.calls...)
		run.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(calls)
	})
	mux.HandleFunc("/play/run/{id}/", func(w http.ResponseWriter, r *http.Request) {
		run := server.get(r.PathValue("id"))
		if run == nil {
			http.NotFound(w, r)
			return
		}
		http.StripPrefix("/play/run/"+r.PathValue("id"), run.handler).ServeHTTP(w, r)
	})
	return mux
}
