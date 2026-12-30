package main

import (
	_ "embed"
	"strings"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed nonconformity.sform.xml
var nonconformityForm []byte

// Stages of the card after the QMS pattern "quarantine → decision": reported, on hold, decided, closed.
type ncStage int

const (
	ncReported ncStage = iota
	ncHeld
	ncDecided
	ncClosed
)

// ncStages describes a stage: its name, its meaning, the button for the next step and the instruction.
var ncStages = [...]struct{ value, name, tone, next, guide string }{
	ncReported: {"reported", "Zgłoszona", "warning", "Wstrzymaj", `Opisz **fakty**, bez szukania winnych i przyczyny.

1. Podaj, czego dotyczy niezgodność i gdzie ją wykryto.
2. Dołącz dowody: zdjęcie, protokół pomiaru.
3. Naciśnij _Wstrzymaj_. Od tej chwili partii **nie wolno użyć** do czasu decyzji.`},
	ncHeld: {"held", "Wstrzymana", "danger", "Zatwierdź decyzję", `Wyrób jest wstrzymany. Oceń go i zdecyduj, co dalej:

| Decyzja | Kiedy |
|---|---|
| przeróbka | da się usunąć wadę według zatwierdzonej instrukcji |
| zezwolenie | wyrób spełnia wymagania prawne, a odstępstwo jest uzasadnione |
| zwrot | wada powstała u dostawcy |
| złomowanie | w pozostałych przypadkach |

Przy wadze **dużej** potrzebne jest co najmniej jedno działanie korygujące.`},
	ncDecided: {"decided", "Po decyzji", "info", "Zamknij kartę", `Decyzja jest zatwierdzona i nie można jej zmienić. Wykonaj działania i zaznacz je jako _wykonane_; potem zamknij kartę.`},
	ncClosed:  {"closed", "Zamknięta", "success", "", `Karta jest zamknięta. Można ją tylko przeglądać.`},
}

// NCBatch is a product batch chosen in the report.
type NCBatch struct {
	Number, Product, Supplier string
	Size                      int
}

func (b NCBatch) String() string { return b.Number + " " + b.Product }

var ncBatches = []NCBatch{
	{"P-2611-04", "Kaniula 18G", "własna produkcja", 5000},
	{"P-2611-09", "Kaniula 20G", "własna produkcja", 5000},
	{"D-2612-01", "Folia opakowaniowa", "Epsilon Logistics", 120},
	{"D-2612-02", "Etykiety UDI", "Helios Druk", 20000},
}

// NCAction is one correction or corrective action.
type NCAction struct {
	What, Kind, Person string
	Due                time.Time
	Done               bool
}

// NonconformityForm is a nonconformity report modelled on the records of a quality system: one record that goes
// through four stages, each with its own required fields.
type NonconformityForm struct {
	Window       sform.Window
	Stage        sform.Stages
	Guide        sform.Note
	Subject      sform.Edit
	Source       sform.Choice
	Batch        sform.Lookup[NCBatch]
	Quantity     sform.Number
	Detected     sform.Date
	Severity     sform.Choice
	Description  sform.Edit
	Evidence     sform.Files
	EvidenceView sform.Viewer
	Place        sform.Edit
	Team         sform.Transfer
	Assessment   sform.Edit
	Decision     sform.Choice
	Reason       sform.Edit
	Approver     sform.Choice
	Actions      sform.Grid[NCAction]
	NeedsCAPA    sform.Check
	History      sform.History
	Status       sform.Note
	Save         sform.Button
	Next         sform.Button
	CloseForm    sform.Button
	ReportPart   sform.Panel
	DecisionPart sform.Panel
	Approval     sform.Signature

	stage      ncStage
	entered    [len(ncStages)]time.Time // when the card entered the stage
	statusTone string
	saved      sform.Snapshot // values at the last history entry
}

func (f *NonconformityForm) FormCreate() {
	f.Source.Value, f.Severity.Value = "product", "minor"
	f.Detected.Value = time.Now()
	f.Batch.Find = func(text string) (out []NCBatch) {
		for _, b := range ncBatches {
			if strings.Contains(strings.ToLower(b.Number+" "+b.Product+" "+b.Supplier), strings.ToLower(strings.TrimSpace(text))) {
				out = append(out, b)
			}
		}
		return out
	}
	f.saved = f.Window.Snapshot()
	f.enter(ncReported, "Założenie karty", "")
}

// record appends a history entry together with what changed since the previous one.
func (f *NonconformityForm) record(what, note, tone string) {
	f.History.Add(sform.Entry{Who: "Anna Wilk", What: what, Note: note, Tone: tone, Changes: f.Window.Changes(f.saved)})
	f.saved = f.Window.Snapshot()
}

// enter moves to the stage and records this in the history.
func (f *NonconformityForm) enter(stage ncStage, what, note string) {
	f.stage, f.entered[stage] = stage, time.Now()
	f.Stage.Value, f.Guide.Text = ncStages[stage].value, ncStages[stage].guide
	f.record(what, note, ncStages[stage].tone)
}

func (f *NonconformityForm) HasEvidence() bool { return len(f.Evidence.Items) > 0 }

func (f *NonconformityForm) Title() string {
	return "Niezgodność NC-" + time.Now().Format("2006") + "-018"
}

// Stages is the course of the card; under a stage already passed stands the date it was entered.
func (f *NonconformityForm) Stages() []sform.Item {
	var out []sform.Item
	for i, s := range ncStages {
		it := sform.Item{Value: s.value, Caption: s.name}
		if at := f.entered[i]; !at.IsZero() {
			it.Hint = at.Format("02.01, 15:04")
		}
		out = append(out, it)
	}
	return out
}

func (f *NonconformityForm) StageTone() string  { return ncStages[f.stage].tone }
func (f *NonconformityForm) StatusTone() string { return f.statusTone }
func (f *NonconformityForm) NextStep() string   { return ncStages[f.stage].next }

func (f *NonconformityForm) IsHeld() bool    { return f.stage >= ncHeld }
func (f *NonconformityForm) IsDecided() bool { return f.stage >= ncDecided }
func (f *NonconformityForm) IsClosed() bool  { return f.stage == ncClosed }
func (f *NonconformityForm) IsOpen() bool    { return f.stage != ncClosed }

func (f *NonconformityForm) ConcernsBatch() bool {
	return f.Source.Value == "product" || f.Source.Value == "delivery"
}
func (f *NonconformityForm) IsConcession() bool     { return f.Decision.Value == "concession" }
func (f *NonconformityForm) Today() time.Time       { return time.Now() }
func (f *NonconformityForm) DetectedDay() time.Time { return f.Detected.Value }

// BatchSize limits the nonconforming quantity to the batch size.
func (f *NonconformityForm) BatchSize() sform.Decimal {
	if !f.Batch.Chosen {
		return sform.NewDecimal(1_000_000, 0)
	}
	return sform.NewDecimal(int64(f.Batch.Row.Size), 0)
}

func (f *NonconformityForm) People() []sform.Item {
	return []sform.Item{{Value: "anna", Caption: "Anna Wilk"}, {Value: "ewa", Caption: "Ewa Sowa"}, {Value: "jan", Caption: "Jan Kos"},
		{Value: "marek", Caption: "Marek Dąb"}, {Value: "ola", Caption: "Ola Brzoza"}}
}

// Decisions: rework and scrapping apply to a product, and return only to a delivery.
func (f *NonconformityForm) Decisions() []sform.Item {
	if !f.ConcernsBatch() {
		return []sform.Item{{Value: "correct", Caption: "Poprawa procesu"}, {Value: "accept", Caption: "Bez dalszych działań"}}
	}
	return []sform.Item{{Value: "rework", Caption: "Przeróbka"}, {Value: "concession", Caption: "Przyjęcie w ramach zezwolenia"},
		{Value: "return", Caption: "Zwrot do dostawcy", Disabled: f.Source.Value != "delivery", Hint: "tylko dostawa"}, {Value: "scrap", Caption: "Złomowanie"}}
}

func (f *NonconformityForm) ActionKinds() []sform.Item {
	return []sform.Item{{Value: "correction", Caption: "Korekcja"}, {Value: "corrective", Caption: "Korygujące"}}
}

// SourceChange: the decision depends on the source, so after the source changes it must be made again.
func (f *NonconformityForm) SourceChange() { f.Decision.Value = "" }

func (f *NonconformityForm) ActionNew(row int) {
	f.Actions.Rows[row] = NCAction{Kind: "correction", Due: time.Now().AddDate(0, 0, 14)}
}

func (f *NonconformityForm) ActionDelete(row int) { f.Actions.Remove(row) }

// missing is the rules between fields that the form file does not describe; an empty text means one may go on.
func (f *NonconformityForm) missing() string {
	corrective, open := false, 0
	for _, a := range f.Actions.Rows {
		corrective = corrective || a.Kind == "corrective"
		if !a.Done {
			open++
		}
	}
	switch {
	case f.stage == ncHeld && f.Severity.Value == "major" && !corrective:
		return "Przy dużej wadze dodaj co najmniej jedno działanie korygujące."
	case f.stage == ncDecided && open > 0:
		return "Karty nie można zamknąć, dopóki wszystkie działania nie są wykonane."
	}
	return ""
}

func (f *NonconformityForm) say(tone, text string) {
	f.statusTone, f.Status.Text, f.Status.Visible = tone, text, true
}

// SaveClick saves a draft: required fields may still be empty.
func (f *NonconformityForm) SaveClick() {
	f.record("Zapis szkicu", "", "")
	f.say("success", "Zapisano szkic ("+time.Now().Format("15:04:05")+").")
}

// NextClick works only when the fields visible at this stage agree with the form file.
func (f *NonconformityForm) NextClick() {
	f.Status.Visible = false
	if text := f.missing(); text != "" {
		f.say("danger", text)
		f.Actions.SetFocus()
		return
	}
	switch f.stage {
	case ncReported:
		f.enter(ncHeld, "Wstrzymanie", "")
		f.Place.SetFocus()
	case ncHeld:
		f.enter(ncDecided, "Decyzja: "+f.decisionName(), "")
		f.Actions.SetFocus()
	case ncDecided:
		sign := &ApprovalForm{title: "Zamknięcie karty", askReason: true, check: checkPassword}
		if approve(&f.Window, sign, "Zamkniętej karty nie można już zmieniać.") {
			f.enter(ncClosed, "Zamknięcie karty", sign.Reason.Value)
		}
	}
}

// ApprovalSign: the person who enters the password signs.
func (f *NonconformityForm) ApprovalSign() {
	sign := &ApprovalForm{title: "Zatwierdzenie decyzji", check: checkPassword}
	if approve(&f.Window, sign, "Decyzja: "+f.decisionName()+".") {
		f.Approval.Sign("Anna Wilk", "kierownik jakości")
	}
}

func (f *NonconformityForm) decisionName() string {
	for _, it := range f.Decisions() {
		if it.Value == f.Decision.Value {
			return it.Caption
		}
	}
	return f.Decision.Value
}
