package main

import (
	"bytes"
	_ "embed"
	"fmt"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed certificate.sform.xml
var certificateForm []byte

// CertificateForm is the program side of the form CertificateForm.
type CertificateForm struct {
	Certificate sform.File
	Key         sform.File
	Password    sform.Edit
	Guide       sform.Note
	Status      sform.Note
	Forget      sform.Button
	Check       sform.Button
	CloseForm   sform.Button
	Window      sform.Window
}

func (f *CertificateForm) CloseClick() { f.Window.Close() }

func (f *CertificateForm) FormShow() {}

func (f *CertificateForm) HasBothFiles() bool { return !f.Certificate.Empty() && !f.Key.Empty() }
func (f *CertificateForm) HasAnything() bool {
	return !f.Certificate.Empty() || !f.Key.Empty() || f.Password.Value != ""
}

func (f *CertificateForm) FilesChange() { f.Status.Visible = false }

// CheckClick: demonstracja sprawdza tylko nagłówki PEM; prawdziwy program czytałby certyfikat i klucz.
func (f *CertificateForm) CheckClick() {
	f.Certificate.Error, f.Key.Error, f.Password.Error = "", "", ""
	ok := true
	if !bytes.Contains(f.Certificate.Data, []byte("BEGIN CERTIFICATE")) {
		f.Certificate.Error, ok = "To nie wygląda na certyfikat w formacie PEM", false
	}
	if !bytes.Contains(f.Key.Data, []byte("PRIVATE KEY")) {
		f.Key.Error, ok = "To nie wygląda na klucz prywatny w formacie PEM", false
	}
	if ok && bytes.Contains(f.Key.Data, []byte("ENCRYPTED")) && f.Password.Value == "" {
		f.Password.Error, ok = "Klucz jest zaszyfrowany: podaj hasło", false
	}
	f.Status.Visible = true
	if !ok {
		f.Status.Text = "Popraw zaznaczone pola."
		return
	}
	f.Status.Text = fmt.Sprintf("Pliki wyglądają poprawnie: %s (%d B), %s (%d B).",
		f.Certificate.Name, len(f.Certificate.Data), f.Key.Name, len(f.Key.Data))
}

func (f *CertificateForm) ForgetClick() {
	f.Certificate.Clear()
	f.Key.Clear()
	f.Password.Value = ""
	f.Certificate.Error, f.Key.Error, f.Password.Error = "", "", ""
	f.Status.Visible = false
}
