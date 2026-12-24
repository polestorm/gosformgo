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

// FormCreate wypełnia rejestr przykładowymi fakturami; prawdziwy program podałby Source z bazy.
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

// CanSend jest liczone dla każdego wiersza osobno: Row to wiersz, dla którego rysowana jest akcja.
func (f *InvoicesForm) CanSend() bool { return !f.Invoices.Row().Sent }

func (f *InvoicesForm) SendClick(row int) { f.Invoices.Rows[row].Sent = true }

func (f *InvoicesForm) RemoveClick(row int) {
	if f.Window.Ask(sform.Question{Text: "Usunąć fakturę " + f.Invoices.Rows[row].Number + "?", Kind: "warning", Yes: "Usuń", No: "Zostaw"}).Reply == sform.ReplyYes {
		f.Invoices.Remove(row)
	}
}

// InvoicePost sprawdza wiersz przed zatwierdzeniem; prawdziwy program zapisałby go tu do bazy.
func (f *InvoicesForm) InvoicePost(row int) {
	if f.Invoices.Rows[row].Sent {
		f.Invoices.SetError(row, "Buyer", "Wysłanej faktury nie można zmienić")
	}
}

// HasChecked włącza przycisk dla zaznaczonych wierszy.
func (f *InvoicesForm) HasChecked() bool { return len(f.Invoices.Checked()) > 0 }

// SendCheckedClick wysyła zaznaczone faktury i zdejmuje zaznaczenie.
func (f *InvoicesForm) SendCheckedClick() {
	for _, row := range f.Invoices.Checked() {
		f.Invoices.Rows[row].Sent = true
	}
	f.Invoices.SetChecked()
}
