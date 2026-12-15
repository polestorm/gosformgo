package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed invoice.sform.xml
var invoiceForm []byte

// InvoiceLine is one row of the table Lines: plain data, named like the controls in the columns.
type InvoiceLine struct {
	Name     string
	Quantity string
	Unit     string
	NetPrice string
	VatRate  string
	NetValue string
}

// InvoiceForm is the program side of the form InvoiceForm.
type InvoiceForm struct {
	Number            sform.Edit
	IssueDate         sform.Date
	Customer          sform.Choice
	DueDate           sform.Date
	Currency          sform.Choice
	Rate              sform.Number
	Lines             sform.Table[InvoiceLine]
	AddLine           sform.Button
	RemoveLine        sform.Button
	NetTotal          sform.Number
	VatTotal          sform.Number
	GrossTotal        sform.Number
	SplitPaymentPanel sform.Panel
	SplitPayment      sform.Check
	Status            sform.Note
	Save              sform.Button
	Cancel            sform.Button

	gross float64
}

func newLine() InvoiceLine { return InvoiceLine{Quantity: "1", Unit: "szt.", VatRate: "23"} }

func (f *InvoiceForm) FormShow() {
	now := time.Now()
	f.Number.Value = now.Format("FV/2006/01/") + "001"
	f.IssueDate.Value = now.Format("2006-01-02")
	f.DueDate.Value = now.AddDate(0, 0, 14).Format("2006-01-02")
	f.Currency.Value = "PLN"
	f.Lines.Rows = []InvoiceLine{newLine()}
	f.Lines.Selected = -1
	f.recalculate()
}

func (f *InvoiceForm) MaxIssueDate() string { return time.Now().Format("2006-01-02") }

func (f *InvoiceForm) Customers() []sform.Item {
	return []sform.Item{{Value: "1", Label: "Acme sp. z o.o."}, {Value: "2", Label: "Borealis S.A."}, {Value: "3", Label: "Cumulus GmbH"}}
}

func (f *InvoiceForm) Currencies() []sform.Item {
	return []sform.Item{{Value: "PLN", Label: "PLN"}, {Value: "EUR", Label: "EUR"}, {Value: "USD", Label: "USD"}}
}

func (f *InvoiceForm) Units() []sform.Item {
	return []sform.Item{{Value: "szt.", Label: "szt."}, {Value: "godz.", Label: "godz."}, {Value: "kg", Label: "kg"}}
}

func (f *InvoiceForm) VatRates() []sform.Item {
	return []sform.Item{{Value: "23", Label: "23%"}, {Value: "8", Label: "8%"}, {Value: "5", Label: "5%"}, {Value: "0", Label: "0%"}}
}

func (f *InvoiceForm) IsForeignCurrency() bool {
	return f.Currency.Value != "" && f.Currency.Value != "PLN"
}
func (f *InvoiceForm) HasSelectedLine() bool { return f.Lines.Current() != nil }

// RequiresSplitPayment: uproszczenie na potrzeby demonstracji (sam próg kwoty brutto w złotych).
func (f *InvoiceForm) RequiresSplitPayment() bool { return !f.IsForeignCurrency() && f.gross > 15000 }

func (f *InvoiceForm) CurrencyChange() { f.Rate.Value = "" }

// LineChange dostaje numer wiersza, w którym użytkownik coś zmienił.
func (f *InvoiceForm) LineChange(row int) {
	f.Lines.SetError(row, "Name", "")
	f.recalculate()
}

func (f *InvoiceForm) AddLineClick() {
	f.Lines.Rows = append(f.Lines.Rows, newLine())
	f.Lines.Selected = len(f.Lines.Rows) - 1
	f.recalculate()
}

func (f *InvoiceForm) RemoveLineClick() {
	f.Lines.Remove(f.Lines.Selected)
	f.recalculate()
}

func (f *InvoiceForm) SaveClick() {
	f.Lines.ClearErrors()
	f.Customer.Error = ""
	ok := true
	if f.Customer.Value == "" {
		f.Customer.Error, ok = "Wybierz nabywcę", false
	}
	for i, line := range f.Lines.Rows {
		if strings.TrimSpace(line.Name) == "" {
			f.Lines.SetError(i, "Name", "Podaj nazwę")
			ok = false
		}
	}
	f.Status.Visible = true
	if !ok {
		f.Status.Text = "Popraw zaznaczone pola."
		return
	}
	f.Status.Text = fmt.Sprintf("Zapisano fakturę %s, %d poz., brutto %s %s.", f.Number.Value, len(f.Lines.Rows), f.GrossTotal.Value, f.Currency.Value)
}

func (f *InvoiceForm) CancelClick() {
	f.Customer.Value, f.Customer.Error = "", ""
	f.SplitPayment.Value = false
	f.Status.Visible = false
	f.Lines.ClearErrors()
	f.FormShow()
}

// recalculate liczy wartości pozycji i podsumowanie. Liczby zmiennoprzecinkowe wystarczą demonstracji;
// prawdziwy program liczyłby pieniądze typem dziesiętnym.
func (f *InvoiceForm) recalculate() {
	var net, vat float64
	for i := range f.Lines.Rows {
		line := &f.Lines.Rows[i]
		value := number(line.Quantity) * number(line.NetPrice)
		line.NetValue = money(value)
		net += value
		vat += value * number(line.VatRate) / 100
	}
	f.gross = net + vat
	f.NetTotal.Value, f.VatTotal.Value, f.GrossTotal.Value = money(net), money(vat), money(f.gross)
}

func number(s string) float64 {
	v, _ := strconv.ParseFloat(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(s), " ", ""), ",", "."), 64)
	return v
}

func money(v float64) string { return strings.Replace(strconv.FormatFloat(v, 'f', 2, 64), ".", ",", 1) }
