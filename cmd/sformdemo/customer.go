package main

import (
	_ "embed"
	"fmt"
	"log"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed customer.sform.xml
var customerForm []byte

// CustomerForm is the program side of the form CustomerForm. The fields come from "sform skeleton";
// the form file is the source of the names.
type CustomerForm struct {
	Name       sform.Edit
	Kind       sform.Choice
	NIP        sform.Edit
	PESEL      sform.Edit
	Country    sform.Choice
	Since      sform.Date
	Active     sform.Check
	Street     sform.Edit
	PostalCode sform.Edit
	City       sform.Edit
	Email      sform.Edit
	Phone      sform.Edit
	Notes      sform.Edit
	Status     sform.Note
	Save       sform.Button
	Cancel     sform.Button
}

func (f *CustomerForm) FormShow() {
	f.Since.Value = f.Today()
}

func (f *CustomerForm) IsCompany() bool  { return f.Kind.Value == "company" }
func (f *CustomerForm) IsPerson() bool   { return f.Kind.Value == "person" }
func (f *CustomerForm) Today() time.Time { return time.Now() }

func (f *CustomerForm) Countries() []sform.Item {
	return []sform.Item{{Value: "PL", Caption: "Polska"}, {Value: "DE", Caption: "Niemcy"}, {Value: "FR", Caption: "Francja"}}
}

func (f *CustomerForm) KindChange() { f.Status.Visible = false }

// SaveClick działa dopiero wtedy, gdy wszystkie pola zgadzają się z plikiem formularza: wymagane są wypełnione,
// a NIP, PESEL, telefon, kod i e-mail poprawne. Sprawdza to biblioteka.
func (f *CustomerForm) SaveClick() {
	f.Status.Visible = true
	f.Status.Text = fmt.Sprintf("Zapisano: %s (%s).", f.Name.Value, time.Now().Format("15:04:05"))
	log.Printf("saved: %+v", *f)
}

func (f *CustomerForm) CancelClick() {
	*f = CustomerForm{}
	f.Kind.Value, f.Country.Value, f.Active.Value = "company", "PL", true
	for _, c := range []*sform.Control{&f.Name.Control, &f.Kind.Control, &f.NIP.Control, &f.PESEL.Control,
		&f.Country.Control, &f.Since.Control, &f.Active.Control, &f.Street.Control, &f.PostalCode.Control,
		&f.City.Control, &f.Email.Control, &f.Phone.Control, &f.Notes.Control, &f.Save.Control, &f.Cancel.Control} {
		c.Visible, c.Enabled = true, true
	}
	f.Since.Value = f.Today()
}
