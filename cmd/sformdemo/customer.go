package main

import (
	_ "embed"
	"fmt"
	"log"
	"strings"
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
	return []sform.Item{{Value: "PL", Label: "Polska"}, {Value: "DE", Label: "Niemcy"}, {Value: "FR", Label: "Francja"}}
}

func (f *CustomerForm) KindChange() {
	f.NIP.Error, f.PESEL.Error = "", ""
	f.Status.Visible = false
}

// NIPChange porządkuje wpisany numer i od razu sprawdza cyfrę kontrolną.
func (f *CustomerForm) NIPChange() {
	f.NIP.Value = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, f.NIP.Value)
	f.NIP.Error = ""
	if f.NIP.Value != "" && !validNIP(f.NIP.Value) {
		f.NIP.Error = "Nieprawidłowy NIP"
	}
}

func (f *CustomerForm) SaveClick() {
	f.Name.Value = strings.TrimSpace(f.Name.Value)
	f.Name.Error = ""
	if f.Name.Value == "" {
		f.Name.Error = "Podaj nazwę"
	}
	if f.IsCompany() {
		f.NIPChange()
		if f.NIP.Value == "" {
			f.NIP.Error = "Podaj NIP"
		}
	}
	f.Status.Visible = true
	if f.Name.Error != "" || (f.IsCompany() && f.NIP.Error != "") {
		f.Status.Text = "Popraw zaznaczone pola."
		// Kursor w pierwszym polu do poprawy, jak SetFocus w Delphi.
		if f.Name.Error != "" {
			f.Name.SetFocus()
		} else {
			f.NIP.SetFocus()
		}
		return
	}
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

func validNIP(nip string) bool {
	if len(nip) != 10 {
		return false
	}
	weights := []int{6, 5, 7, 2, 3, 4, 5, 6, 7}
	sum := 0
	for i, w := range weights {
		sum += w * int(nip[i]-'0')
	}
	return sum%11 == int(nip[9]-'0')
}
