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
)

//go:embed themes.css
var themes string

func main() {
	addr := flag.String("addr", "127.0.0.1:8765", "address to listen on")
	theme := flag.String("theme", "", "look of the program: coffee, rainy-day or empty for the default")
	flag.Parse()

	app := sform.NewApp("pl")
	app.Theme, app.CSS = *theme, themes
	confirm := &ConfirmForm{}
	for _, f := range []struct {
		source []byte
		target any
	}{
		{menuForm, &MenuForm{confirm: confirm}}, // pierwszy formularz jest główny
		{confirmForm, confirm},
		{customerForm, &CustomerForm{}},
		{invoiceForm, &InvoiceForm{}},
		{certificateForm, &CertificateForm{}},
	} {
		form, err := sform.Parse(bytes.NewReader(f.source))
		if err != nil {
			log.Fatal(err)
		}
		if _, err := app.Add(form, f.target); err != nil {
			log.Fatal(err)
		}
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://%s/\n", ln.Addr())
	log.Fatal(http.Serve(ln, app.Handler()))
}
