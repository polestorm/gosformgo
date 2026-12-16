package main

import (
	_ "embed"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed approval.sform.xml
var approvalForm []byte

// ApprovalForm is a window that confirms a step with a reason, a password or both. It is a dialog form: the
// procedure that shows it fills in the plain fields and afterwards reads what the user entered.
type ApprovalForm struct {
	Subject  sform.Note
	Reason   sform.Edit
	Password sform.Edit
	Approve  sform.Button
	Back     sform.Button

	title     string
	askReason bool
	// check sprawdza hasło i zwraca komunikat dla użytkownika; nil znaczy, że okno o hasło nie pyta.
	check func(password string) string
}

func (f *ApprovalForm) FormCreate() {
	if f.askReason {
		f.Reason.SetFocus()
	} else {
		f.Password.SetFocus()
	}
}

func (f *ApprovalForm) Title() string      { return f.title }
func (f *ApprovalForm) AsksReason() bool   { return f.askReason }
func (f *ApprovalForm) AsksPassword() bool { return f.check != nil }

// ApproveClick: dopóki pole ma komunikat, okno zostaje otwarte.
func (f *ApprovalForm) ApproveClick() {
	if f.check != nil {
		f.Password.Error = f.check(f.Password.Value)
		f.Password.Value = ""
	}
}

// approve pokazuje okno i mówi, czy użytkownik zatwierdził krok.
func approve(w *sform.Window, f *ApprovalForm, subject string) bool {
	f.Subject.Text = subject
	return w.ShowModal("ApprovalForm", f) == "approved"
}

// checkPassword zastępuje w przykładzie sprawdzenie hasła zalogowanej osoby.
func checkPassword(password string) string {
	if password != "demo" {
		return "To nie jest właściwe hasło"
	}
	return ""
}
