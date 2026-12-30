package main

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed invoices.sform.xml
var invoicesForm []byte

// InvoicesForm is the program side of the form InvoicesForm: a register of invoices to browse.
type InvoicesForm struct {
	Window      sform.Window
	Invoices    sform.Grid[InvoicesFormInvoicesRow]
	SendChecked sform.Button
	CloseForm   sform.Button
}

// InvoicesFormInvoicesRow is one row of the grid Invoices.
type InvoicesFormInvoicesRow struct {
	ID     int `sform:"key"`
	Number string
	Issued time.Time
	Buyer  string
	Gross  sform.Decimal
	Sent   bool
}

// FormCreate fills the register with sample invoices; a real program would provide Source from a database.
func (f *InvoicesForm) FormCreate() {
	buyers := []string{"Alfa sp. z o.o.", "Beta S.A.", "Gamma s.c.", "Delta Jan Kowalski", "Epsilon sp.k.", "Zeta sp. z o.o.", "Łąka i Synowie"}
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	for i := 1; i <= 47; i++ {
		f.Invoices.Rows = append(f.Invoices.Rows, InvoicesFormInvoicesRow{
			ID:     i,
			Number: fmt.Sprintf("FV/%03d/2026", i),
			Issued: start.AddDate(0, 0, (i*7)%75),
			Buyer:  buyers[(i*3)%len(buyers)],
			Gross:  sform.NewDecimal(int64(12345+i*i*977%900000), 2),
			Sent:   i%3 == 0,
		})
	}
}

// CanSend is computed for each row separately: Row is the row for which the action is drawn.
func (f *InvoicesForm) CanSend() bool { return !f.Invoices.Row().Sent }

func (f *InvoicesForm) SendClick(row int) { f.Invoices.Rows[row].Sent = true }

func (f *InvoicesForm) RemoveClick(row int) {
	if f.Window.Ask(sform.Question{Kind: "delete", Subject: "Faktura " + f.Invoices.Rows[row].Number}).Reply == sform.ReplyYes {
		f.Invoices.Remove(row)
	}
}

// InvoicePost checks the row before it is committed; a real program would save it to the database here.
func (f *InvoicesForm) InvoicePost(row int) {
	if f.Invoices.Rows[row].Sent {
		f.Invoices.SetError(row, "Buyer", "Wysłanej faktury nie można zmienić")
	}
}

// HasChecked enables the button for the checked rows.
func (f *InvoicesForm) HasChecked() bool { return len(f.Invoices.Checked()) > 0 }

// SendCheckedClick sends the checked invoices and clears the checks.
func (f *InvoicesForm) SendCheckedClick() {
	for _, row := range f.Invoices.Checked() {
		f.Invoices.Rows[row].Sent = true
	}
	f.Invoices.SetChecked()
}
