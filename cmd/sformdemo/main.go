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
	styles.Install(app)    // named styles with typefaces (ADR 0066)
	app.Name = "StormForm" // the version shows the commit the program was built from (go build)
	app.Markdown = renderMarkdown
	app.ModalOverForm = *overForm // modal window over an image of the form (ADR 0010 point 10)
	app.DatePicker = true         // own date picker; without it the browser provides the picker
	app.MaxPerOwner = 1000        // the controls page opens a new instance each time a form is chosen from the list
	if *settings != "" {
		app.Settings = sform.FileSettings(*settings)
	}
	// There is one menu (the main form); the other forms open as separate instances,
	// so two invoices in two tabs do not get in each other's way.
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
	// Beside the program: a page for format trials that draws a form file without a program on the other side.
	mux := http.NewServeMux()
	mux.Handle("/play/", playHandler(*theme))
	mux.Handle("/", app.Handler())
	fmt.Printf("http://%s/\nhttp://%s/play/\n", ln.Addr(), ln.Addr())
	log.Fatal(http.Serve(ln, mux))
}
