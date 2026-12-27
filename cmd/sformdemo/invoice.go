package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed invoice.sform.xml
var invoiceForm []byte

// InvoiceProduct to zapis kartoteki towarów wskazywany w pozycji faktury; String jest tym, co widać w komórce.
type InvoiceProduct struct {
	Code, Name, Unit, VatRate string
	Price                     sform.Decimal
}

func (p InvoiceProduct) String() string { return p.Name }

var invoiceProducts = []InvoiceProduct{
	{"MAT-01", "Papier A4, ryza", "szt.", "23", sform.NewDecimal(1850, 2)},
	{"MAT-02", "Toner czarny", "szt.", "23", sform.NewDecimal(24900, 2)},
	{"MAT-03", "Segregator 75 mm", "szt.", "23", sform.NewDecimal(940, 2)},
	{"USL-01", "Doradztwo", "godz.", "23", sform.NewDecimal(22000, 2)},
	{"USL-02", "Szkolenie", "godz.", "23", sform.NewDecimal(35000, 2)},
	{"KSI-01", "Podręcznik użytkownika", "szt.", "5", sform.NewDecimal(6900, 2)},
}

// FindProducts szuka towarów po fragmencie kodu albo nazwy.
func (f *InvoiceForm) FindProducts(text string) []InvoiceProduct {
	text = strings.ToLower(strings.TrimSpace(text))
	var out []InvoiceProduct
	for _, p := range invoiceProducts {
		if strings.Contains(strings.ToLower(p.Code+" "+p.Name), text) {
			out = append(out, p)
		}
	}
	return out
}

// InvoiceLine is one row of the grid Lines: plain data, named like the controls in the columns.
type InvoiceLine struct {
	Product  InvoiceProduct
	priced   string // kod towaru, z którego wzięto cenę
	Quantity sform.Decimal
	Unit     string
	NetPrice sform.Decimal
	VatRate  string
	NetValue sform.Decimal
}

// InvoiceForm is the program side of the form InvoiceForm.
type InvoiceForm struct {
	Number            sform.Edit
	IssueDate         sform.Date
	Customer          sform.Lookup[InvoiceCustomer]
	DueDate           sform.Date
	Currency          sform.Choice
	Rate              sform.Number
	Lines             sform.Grid[InvoiceLine]
	NetTotal          sform.Number
	VatTotal          sform.Number
	GrossTotal        sform.Number
	SplitPaymentPanel sform.Panel
	SplitPayment      sform.Check
	Remarks           sform.Edit
	Attachments       sform.Files
	Status            sform.Note
	Save              sform.Button
	Cancel            sform.Button

	gross sform.Decimal
}

func newLine() InvoiceLine {
	return InvoiceLine{Quantity: sform.NewDecimal(1, 0), Unit: "szt.", VatRate: "23"}
}

func (f *InvoiceForm) FormShow() {
	now := time.Now()
	f.Number.Value = now.Format("FV/2006/01/") + "001"
	f.IssueDate.Value = now
	f.DueDate.Value = now.AddDate(0, 0, 14)
	f.Currency.Value = "PLN"
	f.Customer.Find = findCustomers
	f.Lines.Rows = []InvoiceLine{newLine()}
	f.Lines.Selected = -1
	f.recalculate()
}

func (f *InvoiceForm) MaxIssueDate() time.Time { return time.Now() }

// InvoiceCustomer to zapis kartoteki nabywców pokazywany w polu wyboru.
type InvoiceCustomer struct {
	ID              int
	Name, NIP, City string
}

var invoiceCustomers = []InvoiceCustomer{
	{1, "Acme sp. z o.o.", "5260001246", "Warszawa"}, {2, "Borealis S.A.", "7010002137", "Gdańsk"},
	{3, "Cumulus GmbH", "DE811907980", "Berlin"}, {4, "Delta Transport sp.k.", "6770065406", "Kraków"},
	{5, "Epsilon Logistics", "8992367273", "Wrocław"}, {6, "Fregata s.c.", "5862014478", "Gdynia"},
	{7, "Gamma Med sp. z o.o.", "7792369887", "Poznań"}, {8, "Helios Druk", "7251801126", "Łódź"},
	{9, "Iskra Narzędzia S.A.", "6570008363", "Kielce"}, {10, "Jantar Bursztyn", "5830003993", "Gdańsk"},
	{11, "Kormoran Meble", "7390207757", "Olsztyn"}, {12, "Łąka i Synowie", "9462068994", "Lublin"},
}

// Kartoteka ma więcej nabywców, niż rozwijana lista pokazuje naraz (20), żeby było co przeglądać w oknie
// (browse="dialog"). Nazwy i numery są zmyślone.
func init() {
	cities := []string{"Warszawa", "Kraków", "Poznań", "Gdańsk", "Lublin", "Wrocław", "Szczecin"}
	for _, first := range []string{"Mewa", "Nord", "Orzeł", "Perła", "Rondo", "Sokół", "Tęcza", "Wisła"} {
		for _, second := range []string{"Handel", "Serwis", "Budownictwo", "Logistyka", "Media", "Rolnictwo"} {
			id := len(invoiceCustomers) + 1
			invoiceCustomers = append(invoiceCustomers, InvoiceCustomer{id, first + " " + second, fmt.Sprintf("%010d", 1000000000+id*7919), cities[id%len(cities)]})
		}
	}
}

// findCustomers szuka nabywców po fragmencie nazwy, NIP-u albo miasta.
func findCustomers(text string) []InvoiceCustomer {
	text = strings.ToLower(strings.TrimSpace(text))
	var out []InvoiceCustomer
	for _, c := range invoiceCustomers {
		if strings.Contains(strings.ToLower(c.Name+" "+c.NIP+" "+c.City), text) {
			out = append(out, c)
		}
	}
	return out
}

func (f *InvoiceForm) Currencies() []sform.Item {
	return []sform.Item{{Value: "PLN", Caption: "PLN"}, {Value: "EUR", Caption: "EUR"}, {Value: "USD", Caption: "USD"}}
}

func (f *InvoiceForm) Units() []sform.Item {
	return []sform.Item{{Value: "szt.", Caption: "szt."}, {Value: "godz.", Caption: "godz."}, {Value: "kg", Caption: "kg"}}
}

func (f *InvoiceForm) VatRates() []sform.Item {
	return []sform.Item{{Value: "23", Caption: "23%"}, {Value: "8", Caption: "8%"}, {Value: "5", Caption: "5%"}, {Value: "0", Caption: "0%"}}
}

func (f *InvoiceForm) CurrencyCode() string { return f.Currency.Value }

func (f *InvoiceForm) IsForeignCurrency() bool {
	return f.Currency.Value != "" && f.Currency.Value != "PLN"
}

// RequiresSplitPayment: uproszczenie na potrzeby demonstracji (sam próg kwoty brutto w złotych).
func (f *InvoiceForm) RequiresSplitPayment() bool {
	return !f.IsForeignCurrency() && f.gross.Cmp(splitPaymentLimit) > 0
}

var splitPaymentLimit = sform.NewDecimal(15000, 0)

func (f *InvoiceForm) CurrencyChange() { f.Rate.Clear() }

// LineChange dostaje numer wiersza, w którym użytkownik coś zmienił.
func (f *InvoiceForm) LineChange(row int) {
	line := &f.Lines.Rows[row]
	if p := line.Product; p.Code != line.priced {
		// Wskazany inny towar: cena, jednostka i stawka przychodzą z kartoteki, dalej można je zmienić.
		line.priced, line.NetPrice = p.Code, p.Price
		if p.Code != "" {
			line.Unit, line.VatRate = p.Unit, p.VatRate
		}
	}
	f.recalculate()
}

// LineNew wypełnia nowy wiersz wartościami domyślnymi (przycisk „Dodaj” rysuje sama tabela).
func (f *InvoiceForm) LineNew(row int) {
	f.Lines.Rows[row] = newLine()
	f.recalculate()
}

// LineDelete: o usunięciu decyduje program; tu usuwa wiersz i przelicza sumy.
func (f *InvoiceForm) LineDelete(row int) {
	f.Lines.Remove(row)
	f.recalculate()
}

// LinesCancel: użytkownik cofnął zmiany w wierszu albo jego dodanie, więc sumy trzeba policzyć od nowa.
func (f *InvoiceForm) LinesCancel() { f.recalculate() }

// SaveClick: nabywcę, datę i towar w każdej pozycji sprawdziła już biblioteka, bo plik mówi, że są wymagane.
func (f *InvoiceForm) SaveClick() {
	f.Status.Visible = true
	f.Status.Text = fmt.Sprintf("Zapisano fakturę %s, %d poz., brutto %s %s.", f.Number.Value, len(f.Lines.Rows), strings.Replace(f.GrossTotal.Value.String(), ".", ",", 1), f.Currency.Value)
}

func (f *InvoiceForm) CancelClick() {
	f.Customer.Clear()
	f.Customer.Error = ""
	f.SplitPayment.Value = false
	f.Status.Visible = false
	f.Lines.ClearErrors()
	f.FormShow()
}

// recalculate liczy wartości pozycji i podsumowanie na liczbach dziesiętnych, bez błędów zaokrągleń
// binarnych: wartość pozycji i VAT pozycji są zaokrąglane do groszy, a sumy są sumami groszy.
func (f *InvoiceForm) recalculate() {
	var net, vat sform.Decimal
	hundred := sform.NewDecimal(100, 0)
	for i := range f.Lines.Rows {
		line := &f.Lines.Rows[i]
		line.NetValue = line.Quantity.Mul(line.NetPrice).Round(2, sform.HalfAway)
		net = net.Add(line.NetValue)
		if rate, err := sform.ParseDecimal(line.VatRate); err == nil {
			vat = vat.Add(line.NetValue.Mul(rate).Quo(hundred, 2, sform.HalfAway))
		}
	}
	f.gross = net.Add(vat)
	f.NetTotal.Value, f.VatTotal.Value, f.GrossTotal.Value = net, vat, f.gross
	f.NetTotal.Empty, f.VatTotal.Empty, f.GrossTotal.Empty = false, false, false
}
