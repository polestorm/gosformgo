package main

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed menu.sform.xml
var menuForm []byte

//go:embed confirm.sform.xml
var confirmForm []byte

// MenuForm is the main form of the demonstration: it opens the other forms and runs a long operation.
type MenuForm struct {
	Window      sform.Window
	Customer    sform.Button
	Invoice     sform.Button
	Certificate sform.Button
	Count       sform.Number
	Sending     sform.Progress
	Result      sform.Note
	Send        sform.Button

	confirm *ConfirmForm
}

func (f *MenuForm) CustomerClick()    { f.Window.Open("CustomerForm") }
func (f *MenuForm) InvoiceClick()     { f.Window.Open("InvoiceForm") }
func (f *MenuForm) CertificateClick() { f.Window.Open("CertificateForm") }

// SendClick pyta w oknie modalnym, a potem „wysyła” faktury, pokazując postęp; da się ją przerwać.
func (f *MenuForm) SendClick() {
	count := int(f.Count.Value.Float64())
	if count < 1 {
		f.Count.Error = "Podaj liczbę większą od zera"
		return
	}
	f.Count.Error = ""
	f.confirm.Question.Text = fmt.Sprintf("Wysłać %d faktur?", count)
	if f.Window.ShowModal("ConfirmForm") != "yes" {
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

// ConfirmForm is a modal question with the answers yes and no.
type ConfirmForm struct {
	Window   sform.Window
	Question sform.Note
	Yes, No  sform.Button
}

func (f *ConfirmForm) YesClick() { f.Window.CloseWith("yes") }
func (f *ConfirmForm) NoClick()  { f.Window.Close() }
