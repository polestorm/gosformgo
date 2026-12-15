// Command sformdemo serves two example forms from a local server, with their event procedures in Go.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/polestorm/gosformgo/sform"
)

// mount czyta formularz, wiąże go ze strukturą programu i wystawia pod adresem prefix.
func mount(mux *http.ServeMux, prefix string, source []byte, target any) {
	form, err := sform.Parse(bytes.NewReader(source))
	if err != nil {
		log.Fatalf("%s: %v", prefix, err)
	}
	rt, err := sform.Bind(form, target)
	if err != nil {
		log.Fatalf("%s: %v", prefix, err)
	}
	rt.Lang = "pl"
	mux.Handle(prefix, http.StripPrefix(strings.TrimSuffix(prefix, "/"), rt.Handler()))
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8765", "address to listen on")
	flag.Parse()

	mux := http.NewServeMux()
	mount(mux, "/customer/", customerForm, &CustomerForm{})
	mount(mux, "/invoice/", invoiceForm, &InvoiceForm{})
	mount(mux, "/certificate/", certificateForm, &CertificateForm{})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><html lang="pl"><head><meta charset="utf-8"><title>sform</title>
<link rel="stylesheet" href="customer/sform.css"></head><body class="sf-page"><div class="sf-form">
<h1 class="sf-title">StormForm: przykłady</h1>
<p><a href="customer/">Kontrahent</a></p><p><a href="invoice/">Faktura</a></p><p><a href="certificate/">Certyfikat</a></p></div></body></html>`)
	})

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://%s/\n", ln.Addr())
	log.Fatal(http.Serve(ln, mux))
}
