// Command sformdemo serves an example program with several forms from a local server, with their event procedures in Go.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/gosformgo/sform/styles"
)

//go:embed themes.css
var themes string

func parse(source []byte) *sform.Form {
	form, err := sform.Parse(bytes.NewReader(source))
	must(err)
	return form
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8765", "address to listen on")
	theme := flag.String("theme", "", "look of the program: light, dark, one of sform/styles (such as storm or red-tape) or empty for the default")
	overForm := flag.Bool("modal-over-form", true, "show modal windows over a still picture of the form that opened them; false shows them on a plain grey page")
	settings := flag.String("settings", "", "directory for what users set up in forms; empty keeps nothing")
	flag.Parse()

	app := sform.NewApp("pl")
	app.Theme, app.CSS = *theme, themes+fontsCSS()
	styles.Install(app)    // style nazwane z krojami (ADR 0066)
	app.Name = "StormForm" // wersję pokazuje commit, z którego zbudowano program (go build)
	app.Markdown = renderMarkdown
	app.ModalOverForm = *overForm // okno modalne nad obrazem formularza (ADR 0010 pkt 10)
	app.DatePicker = true         // własne okienko daty; bez tego okienko daje przeglądarka
	app.MaxPerOwner = 1000        // strona kontrolek otwiera nowy egzemplarz przy każdym wybraniu formularza z listy
	if *settings != "" {
		app.Settings = sform.FileSettings(*settings)
	}
	// Menu jest jedno (formularz główny); pozostałe formularze otwierają się jako osobne egzemplarze,
	// więc dwie faktury w dwóch kartach nie wchodzą sobie w drogę.
	must(sform.RegisterSingle(app, parse(menuForm), func(*sform.Create) (*MenuForm, error) { return &MenuForm{}, nil }))
	must(sform.Register(app, parse(customerForm), func(*sform.Create) (*CustomerForm, error) { return &CustomerForm{}, nil }))
	must(sform.Register(app, parse(invoiceForm), func(*sform.Create) (*InvoiceForm, error) { return &InvoiceForm{}, nil }))
	must(sform.Register(app, parse(invoicesForm), func(*sform.Create) (*InvoicesForm, error) { return &InvoicesForm{}, nil }))
	must(sform.Register(app, parse(unitsForm), func(*sform.Create) (*UnitsForm, error) { return &UnitsForm{}, nil }))
	must(sform.Register(app, parse(planForm), func(*sform.Create) (*PlanForm, error) { return &PlanForm{}, nil }))
	must(sform.Register(app, parse(nonconformityForm), func(*sform.Create) (*NonconformityForm, error) { return &NonconformityForm{}, nil }))
	must(sform.RegisterDialog[ApprovalForm](app, parse(approvalForm)))
	must(sform.Register(app, parse(certificateForm), func(*sform.Create) (*CertificateForm, error) { return &CertificateForm{}, nil }))

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	// Obok programu: strona do prób formatu, która rysuje plik formularza bez programu po drugiej stronie.
	mux := http.NewServeMux()
	mux.Handle("/play/", playHandler(*theme))
	mux.Handle("/", app.Handler())
	fmt.Printf("http://%s/\nhttp://%s/play/\n", ln.Addr(), ln.Addr())
	log.Fatal(http.Serve(ln, mux))
}
