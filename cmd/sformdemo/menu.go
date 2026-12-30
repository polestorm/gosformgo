package main

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed menu.sform.xml
var menuForm []byte

// MenuForm is the main form of the demonstration: it opens the other forms and runs a long operation.
type MenuForm struct {
	Window        sform.Window
	Customer      sform.Button
	Invoices      sform.Button
	Invoice       sform.Button
	Units         sform.Button
	Plan          sform.Button
	Nonconformity sform.Button
	Certificate   sform.Button
	Count         sform.Number
	Sending       sform.Progress
	Result        sform.Note
	Send          sform.Button
}

func (f *MenuForm) CustomerClick()      { f.Window.Open("CustomerForm") }
func (f *MenuForm) InvoicesClick()      { f.Window.Open("InvoicesForm") }
func (f *MenuForm) InvoiceClick()       { f.Window.Open("InvoiceForm") }
func (f *MenuForm) UnitsClick()         { f.Window.Open("UnitsForm") }
func (f *MenuForm) PlanClick()          { f.Window.Open("PlanForm") }
func (f *MenuForm) NonconformityClick() { f.Window.Open("NonconformityForm") }
func (f *MenuForm) CertificateClick()   { f.Window.Open("CertificateForm") }

// SendClick asks in a question window, then "sends" the invoices while showing progress; it can be interrupted.
func (f *MenuForm) SendClick() {
	count := int(f.Count.Value.Float64())
	if count < 1 {
		f.Count.Error = "Podaj liczbę większą od zera"
		return
	}
	f.Count.Error = ""
	if f.Window.Ask(sform.Question{Text: fmt.Sprintf("Wysłać %d faktur?", count)}).Reply != sform.ReplyYes {
		return
	}
	f.Result.Visible = false
	f.Sending.Start(count, "łączę z serwerem")
	sent := 0
	for sent < count && !f.Sending.Cancelled() {
		time.Sleep(250 * time.Millisecond)
		sent++
		f.Sending.Report(sent, fmt.Sprintf("faktura %d z %d", sent, count))
	}
	f.Sending.Done()
	f.Result.Visible = true
	if sent < count {
		f.Result.Text = fmt.Sprintf("Przerwano: wysłano %d z %d.", sent, count)
	} else {
		f.Result.Text = fmt.Sprintf("Wysłano wszystkie: %d.", count)
	}
}
