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

// Strona kontrolek i prób formatu: po lewej spis i plik formularza, po prawej ten formularz, działający
// naprawdę (sform.Preview). Programu po drugiej stronie nie ma: dane są przykładowe, wartości w klamrach
// ustawia się przełącznikami, a wywołania procedur trafiają do dziennika.

//go:embed play/*.html play/*.js play/*.css
var playFiles embed.FS

//go:embed gallery/*.sform.xml gallery/*.sdata.xml
var galleryFiles embed.FS

// playSample to formularz, od którego można zacząć próbę.
type playSample struct {
	name string
	text []byte
	file string // plik galerii; pusty dla formularzy programu
	data []byte // plik danych przykładu (*.sdata.xml, ADR 0061); pusty: podgląd wymyśla dane sam
}

// gallerySamples to formularze pokazujące kontrolki, w kolejności nazw plików; tytuł jest w formularzu.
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

// demoSamples to formularze programu demonstracyjnego; tutaj bez swoich procedur.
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

// trialSamples to formularze do prób w przeglądarce; nie mają programu, działają jak kontrolki.
var trialSamples = []playSample{{"Próba skrótów", keysForm, "", nil}}

// playStyles to style nazwane pakietu sform/styles; playThemes to wszystkie do wyboru, pierwszy idzie za ustawieniem
// systemu.
var (
	playStyles = styles.All()
	playThemes = sform.Themes("pl", playStyles...)
)

// playStylesheet: arkusz biblioteki ze stylami pakietu, a za nim arkusz demo (jak w App: najpierw Styles, potem CSS).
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
	Data  string            `json:"data"` // dokument danych; pusty: dane przykładowe podglądu
	Bools map[string]bool   `json:"bools"`
	Texts map[string]string `json:"texts"`
}

type playProblem struct {
	File    string `json:"file"` // "data" dla dokumentu danych, pusty dla formularza
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type playValue struct {
	Name string `json:"name"`
	Type string `json:"type"`
	On   bool   `json:"on"` // wartość tak/nie, od której zaczyna podgląd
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
	Run      int           `json:"run"` // numer działającego podglądu; 0 znaczy, że formularz ma błędy
	Problems []playProblem `json:"problems"`
	Values   []playValue   `json:"values"`
	Contract []string      `json:"contract"`
	Elements []playElement `json:"elements"`
}

// playRun to jeden działający podgląd razem z dziennikiem wywołań.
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

// playRender sprawdza plik i uruchamia formularz; run jest puste, gdy plik ma błędy.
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
			file = "data" // błąd po sprawdzeniu formularza dotyczy danych
		}
		report(file, err)
		return resp, nil
	}
	rt.Lang, rt.Markdown, rt.DatePicker, rt.Styles = "pl", renderMarkdown, true, playStyles
	rt.RichText = form.Contract.FormName == "RichTextForm" // edytor wybiera program, a nie plik formularza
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

// playServer trzyma kilkanaście ostatnich podglądów; starsze znikają.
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
	// Propozycje do zatwierdzenia (pliki qms-*) stoją osobno, za resztą galerii; nazwy plików układają je na końcu.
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

// colorsCSS to kolory składni dla motywów strony: ciemne motywy mają ciemne, pozostałe jasne, a motyw domyślny
// idzie za ustawieniem systemu.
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

// playHandler obsługuje adresy pod /play/.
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
	mux.HandleFunc("GET /play/style/{file}", serveFont) // kroje stylów pod adresem z ich arkusza (style/…)
	mux.HandleFunc("GET /play/run/{id}/style/{file}", serveFont)
	static("/play/colors.css", "text/css; charset=utf-8", colorsCSS())
	static("/play/sform.css", "text/css; charset=utf-8", css)
	static("/play/run/{id}/sform.css", "text/css; charset=utf-8", css) // arkusz podglądu razem z motywami
	samples := append(append(append([]playSample{}, gallerySamples...), demoSamples...), trialSamples...)
	// Próba skrótów ma swój adres: strona otwiera się od razu na niej.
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
	// Plik danych przykładu i nazwy obu plików: strona pokazuje je w dwóch kartach edytora.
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
	// Plik formularza z kolorami składni; HTML jest bezpieczny, a znaczniki nie przechodzą przez koniec wiersza.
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
