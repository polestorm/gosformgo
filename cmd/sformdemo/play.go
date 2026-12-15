package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/polestorm/gosformgo/sform"
)

// Strona do prób formatu: po lewej plik formularza, po prawej to, co narysuje z niego odbiorca. Po drugiej
// stronie nie ma programu, więc wartości w klamrach ustawia się przełącznikami, a zdarzenia trafiają do
// dziennika zamiast do procedur.

//go:embed play/play.html play/play.js play/play.css
var playFiles embed.FS

// playSamples to formularze demonstracji, od których można zacząć próbę.
var playSamples = []struct {
	name string
	text []byte
}{
	{"Klient", customerForm},
	{"Faktura", invoiceForm},
	{"Lista faktur", invoicesForm},
	{"Struktura", unitsForm},
	{"Plan audytów", planForm},
	{"Certyfikat", certificateForm},
	{"Menu", menuForm},
}

// eventAttrs to atrybuty, które nazywają procedury programu.
var eventAttrs = []string{"onclick", "onchange", "onselect", "onopen", "onshow", "oncreate", "onnewrow", "onpost", "ondelete", "onday", "ondayopen", "onmonth"}

type playRequest struct {
	XML   string            `json:"xml"`
	Bools map[string]bool   `json:"bools"`
	Texts map[string]string `json:"texts"`
}

type playProblem struct {
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type playValue struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type playResponse struct {
	HTML     string                       `json:"html"`
	Problems []playProblem                `json:"problems"`
	Values   []playValue                  `json:"values"`
	Handlers map[string]map[string]string `json:"handlers"` // klucz elementu: zdarzenie: procedura
	Contract []string                     `json:"contract"`
}

func playRender(req playRequest) playResponse {
	var resp playResponse
	form, err := sform.Parse(strings.NewReader(req.XML))
	if err != nil {
		var problems sform.Errors
		var one *sform.Error
		switch {
		case errors.As(err, &problems):
			for _, p := range problems {
				resp.Problems = append(resp.Problems, playProblem{p.Line, p.Code, p.Message})
			}
		case errors.As(err, &one):
			resp.Problems = append(resp.Problems, playProblem{one.Line, one.Code, one.Message})
		default:
			resp.Problems = append(resp.Problems, playProblem{Message: err.Error()})
		}
		return resp
	}
	c := form.Contract
	vals := &sform.Values{Bools: req.Bools, Texts: req.Texts, Sources: map[string][]sform.Item{}}
	for _, src := range c.Sources {
		// Program podałby tu listę; do próby wystarczą trzy pozycje.
		for i := 1; i <= 3; i++ {
			vals.Sources[src] = append(vals.Sources[src], sform.Item{Value: fmt.Sprint(i), Label: fmt.Sprintf("%s %d", src, i)})
		}
		resp.Contract = append(resp.Contract, "lista "+src)
	}
	var html strings.Builder
	form.HTML(&html, vals)
	resp.HTML = html.String()
	for _, v := range c.Values {
		resp.Values = append(resp.Values, playValue{v.Name, v.Type})
	}
	for _, f := range c.Fields {
		resp.Contract = append(resp.Contract, "pole "+f.Name+" ("+f.Element+")")
	}
	for _, t := range c.Tables {
		var cols []string
		for _, col := range t.Columns {
			cols = append(cols, col.Name)
		}
		resp.Contract = append(resp.Contract, "wiersz tabeli "+t.Name+": "+strings.Join(cols, ", "))
	}
	for _, h := range c.Handlers {
		arg := ""
		if h.Row {
			arg = "row int"
		}
		resp.Contract = append(resp.Contract, "procedura "+h.Name+"("+arg+")")
	}
	resp.Handlers = map[string]map[string]string{}
	var walk func(n *sform.Node)
	walk = func(n *sform.Node) {
		for _, ev := range eventAttrs {
			if v, ok := n.Attr(ev); ok {
				if resp.Handlers[n.Key] == nil {
					resp.Handlers[n.Key] = map[string]string{}
				}
				resp.Handlers[n.Key][ev] = v.Raw
			}
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(form.Root)
	return resp
}

// playHandler obsługuje adresy pod /play/.
func playHandler(theme string) http.Handler {
	mux := http.NewServeMux()
	static := func(path, name, kind string) {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			data, _ := playFiles.ReadFile("play/" + name)
			if name == "play.html" {
				var options strings.Builder
				for i, s := range playSamples {
					fmt.Fprintf(&options, "<option value=\"%d\">%s</option>", i, s.name)
				}
				data = []byte(strings.NewReplacer("{{samples}}", options.String(), "{{theme}}", theme).Replace(string(data)))
			}
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(data)
		})
	}
	static("/play/{$}", "play.html", "text/html; charset=utf-8")
	static("/play/play.js", "play.js", "text/javascript; charset=utf-8")
	static("/play/play.css", "play.css", "text/css; charset=utf-8")
	mux.HandleFunc("GET /play/sform.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		io.WriteString(w, sform.Stylesheet()+themes)
	})
	mux.HandleFunc("GET /play/sample/{n}", func(w http.ResponseWriter, r *http.Request) {
		var n int
		if _, err := fmt.Sscan(r.PathValue("n"), &n); err != nil || n < 0 || n >= len(playSamples) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(playSamples[n].text)
	})
	mux.HandleFunc("POST /play/render", func(w http.ResponseWriter, r *http.Request) {
		var req playRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(playRender(req))
	})
	return mux
}
