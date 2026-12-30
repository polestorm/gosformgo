package sform

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Hostile input (SAFE-003): a form file and events from the page. Each check is shared by the fuzzer and the random
// test; an empty text means everything matches.

// seedForms are the forms the fuzzers start from: examples from the gallery (they show every element) and from the
// tests.
func seedForms(t testing.TB) []string {
	out := []string{previewXML, liveForm}
	files, _ := filepath.Glob("../cmd/sformdemo/gallery/*.sform.xml")
	more, _ := filepath.Glob("../cmd/sformdemo/*.sform.xml")
	if len(files) == 0 {
		t.Fatal("the gallery is not here")
	}
	for _, name := range append(files, more...) {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(data))
	}
	return out
}

var (
	anyTag   = regexp.MustCompile(`<(/?)([a-zA-Z][a-zA-Z0-9]*)((?: [a-zA-Z][a-zA-Z0-9:-]*(?:="[^"<]*")?)*) ?/?>`)
	oneAttr  = regexp.MustCompile(` ([a-zA-Z][a-zA-Z0-9:-]*)(?:="([^"<]*)")?`)
	badName  = regexp.MustCompile(`(?i)^(?:on.*|style|srcdoc|formaction)$`)
	badURL   = regexp.MustCompile(`(?i)^\s*(?:javascript|data|vbscript):`)
	voidTags = map[string]bool{"input": true, "br": true, "hr": true, "img": true, "col": true, "wbr": true, "meta": true, "link": true,
		"path": true, "circle": true, "rect": true, "line": true, "polyline": true, "polygon": true, "ellipse": true}
	badTags = map[string]bool{"script": true, "iframe": true, "embed": true, "base": true, "meta": true, "link": true, "style": true, "form": false}
)

// checkHTML: tags are closed in order, outside them there is no "<" character, and inside them nothing that runs a
// script.
func checkHTML(page string) string {
	var open []string
	at := 0
	for _, m := range anyTag.FindAllStringSubmatchIndex(page, -1) {
		if i := strings.IndexByte(page[at:m[0]], '<'); i >= 0 {
			return fmt.Sprintf("a stray < in the page: %.80q", page[at+i:])
		}
		at = m[1]
		tag, attrs := strings.ToLower(page[m[4]:m[5]]), page[m[6]:m[7]]
		if badTags[tag] || slices.ContainsFunc(oneAttr.FindAllStringSubmatch(attrs, -1), func(m []string) bool {
			url := m[1] == "href" || m[1] == "src" || m[1] == "action" || m[1] == "data"
			return badName.MatchString(m[1]) || url && badURL.MatchString(m[2])
		}) {
			return fmt.Sprintf("dangerous: %.200q", page[m[0]:m[1]])
		}
		switch {
		case m[3] > m[2]:
			if len(open) > 0 && voidTags[tag] && open[len(open)-1] != tag {
				continue // </path> after a self-closed tag
			}
			if len(open) == 0 || open[len(open)-1] != tag {
				return fmt.Sprintf("</%s> closes %v: %.200q", tag, open, page[max(0, m[0]-120):m[1]])
			}
			open = open[:len(open)-1]
		case !voidTags[tag] && page[m[1]-2] != '/':
			open = append(open, tag)
		}
	}
	if i := strings.IndexByte(page[at:], '<'); i >= 0 {
		return fmt.Sprintf("a stray < in the page: %.80q", page[at+i:])
	}
	if len(open) > 0 {
		return fmt.Sprintf("left open: %v", open)
	}
	return ""
}

// checkForm: a file either has errors with a code and a line, or gives repeatable HTML and a program skeleton that
// compiles as to syntax.
func checkForm(xml string) (form *Form, problem string) {
	defer func() {
		if p := recover(); p != nil {
			form, problem = nil, fmt.Sprintf("panic: %v\n%s", p, frames())
		}
	}()
	form, err := Parse(strings.NewReader(xml))
	if err != nil {
		var all Errors
		if !errors.As(err, &all) || len(all) == 0 {
			return nil, fmt.Sprintf("not a list of errors: %v", err)
		}
		for _, e := range all {
			if !strings.HasPrefix(e.Code, "sform.") || e.Line < 1 || e.Line > strings.Count(xml, "\n")+1 || e.Message == "" {
				return nil, fmt.Sprintf("a poor error: %#v", e)
			}
		}
		return nil, ""
	}
	var first, second strings.Builder
	if err := form.HTML(&first, nil); err != nil {
		return nil, "HTML: " + err.Error()
	}
	if form.HTML(&second, nil); first.String() != second.String() {
		return nil, "the same form gives two different pages"
	}
	if msg := checkHTML(first.String()); msg != "" {
		return nil, msg
	}
	if msg := checkText(form, xml); msg != "" {
		return nil, "text: " + msg
	}
	if _, err := form.Contract.Skeleton("main"); err != nil {
		return nil, "skeleton: " + err.Error()
	}
	return form, ""
}

// frames are a few places in the library a panic went through.
func frames() string {
	found := regexp.MustCompile(`/sform/[a-z_]+\.go:\d+`).FindAllString(string(debug.Stack()), -1)
	found = slices.DeleteFunc(found, func(at string) bool { return strings.Contains(at, "fuzz_test") })
	return strings.Join(found[:min(len(found), 5)], " ")
}

// session is a page open in a browser, only without a network.
type session struct {
	rt *Runtime
}

func openSession(form *Form) (*session, error) {
	rt, err := Preview{}.Run(form)
	if err != nil {
		return nil, err
	}
	return &session{rt}, nil
}

func (s *session) request(method, path, kind string, body []byte) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://localhost"+path, bytes.NewReader(body))
	r.Header.Set("X-Sform-Token", s.rt.token)
	if kind != "" {
		r.Header.Set("Content-Type", kind)
	}
	w := httptest.NewRecorder()
	s.rt.Handler().ServeHTTP(w, r)
	return w
}

// page loads a page. It checks only the content of the form, because the page wrapper carries a script itself.
func (s *session) page() string {
	if w := s.request("GET", "/", "", nil); w.Code != 200 {
		return fmt.Sprintf("the page: %d %s", w.Code, w.Body)
	}
	return checkHTML(s.rt.snap.html)
}

// step performs one line of a scenario: a kind character, a character choosing the element, the rest is the
// content. A line starting with "{" goes as a whole event, as it is.
//
//	c value   t typing   v selection   n number   b click   e element event   o opening   w view
//	s synchronisation   f file   g page anew   d file download   p spelling
func (s *session) step(line string) string {
	rt := s.rt
	if line == "" {
		return ""
	}
	if line[0] == 'g' {
		return s.page()
	}
	body, kind := []byte(line), "application/json"
	if line[0] != '{' {
		if len(line) < 2 {
			return ""
		}
		n := rt.form.order[int(line[1])%len(rt.form.order)]
		key, rest := n.Key, strings.ReplaceAll(line[2:], `\n`, "\n")
		if line[0] == 'd' {
			if w := s.request("GET", "/file?name="+key+"&i="+strconv.Itoa(len(rest)), "", nil); w.Code != 200 && w.Code != 404 {
				return fmt.Sprintf("a file: %d %s", w.Code, w.Body)
			}
			return ""
		}
		values := map[string]any{}
		if cell, text, ok := strings.Cut(rest, "="); ok && strings.HasPrefix(cell, ".") {
			key, rest = key+cell, text // grid cell: ".0.Count=12"
		}
		event := map[string]string{"kind": "change", "name": key}
		switch line[0] {
		case 'c':
			values[key] = rest
		case 't':
			values[key], event["arg"] = rest, "typing"
		case 'v':
			values[key] = rest != ""
		case 'n':
			values[key] = len(rest) - 1
		case 'b':
			event["kind"] = "click"
		case 'h': // shared event (ADR 0045): enter, exit or hover
			event["kind"] = []string{"enter", "exit", "hover"}[len(rest)%3]
		case 'e', 'o':
			event["kind"], event["arg"] = map[byte]string{'e': "element", 'o': "open"}[line[0]], rest
		case 'w':
			event["kind"], event["name"] = "view", rest
		case 's':
			event["kind"] = "sync"
		case 'y': // copy as text; the content is the width from the page
			event["kind"], event["arg"] = "copy", rest
		case 'p': // spelling: the first character of the content "-" means the whole form
			event["kind"], event["arg"] = "spelling", strings.TrimPrefix(rest, "-")
			if strings.HasPrefix(rest, "-") {
				event["name"] = ""
			}
		case 'f':
		default:
			return ""
		}
		body, _ = json.Marshal(map[string]any{"version": rt.version, "values": values, "event": event})
		if line[0] == 'f' {
			var form bytes.Buffer
			mw := multipart.NewWriter(&form)
			mw.WriteField("event", string(body))
			part, _ := mw.CreateFormFile("file", rest)
			part.Write([]byte(rest))
			mw.Close()
			body, kind = form.Bytes(), mw.FormDataContentType()
		}
	}

	before, locked, version := rt.take(nil), map[string]bool{}, rt.version
	for _, n := range rt.form.order {
		// The signature goes out on a change of what it covers, not from its own event.
		if rt.snap != nil && !rt.snap.editable[n.Key] && !rt.snap.clickable[n.Key] && n.Kind != "signature" {
			locked[n.Key] = true
		}
	}
	w := s.request("POST", "/event", kind, body)
	if line[0] == '{' && w.Code == 400 || line[0] == 'f' && (w.Code == 400 || w.Code == 413) {
		return "" // not JSON, or a file name that cannot be sent
	}
	var resp eventResponse
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &resp) != nil {
		return fmt.Sprintf("the event: %d %s", w.Code, w.Body)
	}
	if resp.Error != "" { // the preview procedures do not fail, so this is a panic of the library
		return "panic: " + resp.Error
	}
	for i, l := range strings.Split(resp.Text, "\n") {
		if cells(l) > copyWidthMax {
			return fmt.Sprintf("the copy: line %d is %d wide", i+1, cells(l))
		}
	}
	for key, now := range rt.take(nil) {
		if was, ok := before[key]; ok && locked[key] && was.Value != now.Value {
			return fmt.Sprintf("the page changed the locked control %s: %q to %q", key, was.Value, now.Value)
		}
	}
	for _, n := range resp.Nodes {
		if msg := checkHTML(n.HTML); msg != "" {
			return n.Key + ": " + msg
		}
	}
	// A tab and a group are switched by the page itself, and the program only remembers it (ADR 0023): then the version
	// stands still, and the page differs from the one last sent only by what it has already shown.
	if now := rt.render(); rt.snap != nil && rt.version != version && now.html != rt.snap.html {
		return "the page shows something else than the state of the form"
	}
	return ""
}

// play performs a scenario on a fresh form.
func play(form *Form, script string) (msg string) {
	defer func() {
		if p := recover(); p != nil {
			msg = fmt.Sprintf("panic: %v\n%s", p, frames())
		}
	}()
	s, err := openSession(form)
	if err != nil {
		return "preview: " + err.Error()
	}
	msg = s.page()
	for i, line := range strings.Split(script, "\n") {
		if msg != "" || i == 40 {
			break
		}
		if msg = s.step(line); msg != "" {
			msg = fmt.Sprintf("step %d %q: %s", i+1, line, msg)
		}
	}
	if msg == "" {
		msg = s.page()
	}
	return msg
}

// REQ: SAFE-003
func FuzzForm(f *testing.F) {
	for _, xml := range seedForms(f) {
		f.Add(xml)
	}
	f.Fuzz(func(t *testing.T, xml string) {
		// There is no preview here: each new set of names is a new reflect type, and Go never frees those.
		if _, msg := checkForm(xml); msg != "" {
			t.Error(msg)
		}
	})
}

// REQ: SAFE-003
func FuzzEvent(f *testing.F) {
	var forms []*Form
	r := rand.New(rand.NewPCG(3, 4))
	for i, xml := range seedForms(f) {
		form, err := Parse(strings.NewReader(xml))
		if err != nil {
			f.Fatal(err)
		}
		forms = append(forms, form)
		f.Add(uint8(i), randomScript(r, form, 12))
	}
	f.Fuzz(func(t *testing.T, which uint8, script string) {
		if msg := play(forms[int(which)%len(forms)], script); msg != "" {
			t.Error(msg)
		}
	})
}

// Words from which values and events are made: element commands, fields and values of the examples, and boundary
// entries.
var eventVerbs = []string{"sort", "page", "open", "action", "edit", "post", "cancel", "insert", "delete", "width", "hide", "show", "move", "shift", "filter", "nofilter",
	"month", "day", "dayopen", "select", "toggle", "find", "leave", "pick", "remove", "clear", "look-find", "look-open", "look-leave", "look-pick", "look-clear"}
var eventWords = []string{"", "0", "1", "2", "-1", "3", "99999999999999999999", "1e9", "0,5", "12 345,60", "-0", "2026-12-16", "9999-12-31", "0001-01-01", "2026-02-30", "2026-12-16T10:30", "25:61",
	"true", "false", "A", "B", "Name", "Title", "Count", "Product", "Unit", "Value", "Code", "\x00", "<b>\"'&", "{Name}", "ąę", " ", strings.Repeat("x", 300), "null", "[]", "[1,2]", `["a","b"]`, `{"a":["b","c"]}`}

func pick[T any](r *rand.Rand, from []T) T { return from[r.IntN(len(from))] }

var quotedValue = regexp.MustCompile(`"([^"\n]{1,60})"`)

// randomScript arranges events that have a chance to hit: it takes names and values from the form's page.
func randomScript(r *rand.Rand, form *Form, steps int) string {
	words := slices.Clone(eventWords)
	for _, n := range form.order {
		for _, key := range slices.Sorted(maps.Keys(n.attrs)) {
			words = append(words, n.attrs[key].Raw)
		}
	}
	var page strings.Builder
	if form.HTML(&page, nil) == nil {
		for _, m := range quotedValue.FindAllStringSubmatch(page.String(), 400) {
			words = append(words, m[1])
		}
	}
	word := func() string { return strings.ReplaceAll(pick(r, words), "\n", `\n`) }
	quote := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	var lines []string
	for range steps {
		at := string(rune(r.IntN(min(len(form.order), 128))))
		if at == "\n" {
			at = "\x00"
		}
		var line string
		switch r.IntN(16) {
		case 0, 1, 2:
			line = "c" + at + word()
		case 3:
			line = "c" + at + "." + strconv.Itoa(r.IntN(4)) + "." + word() + "=" + word()
		case 4:
			line = "t" + at + word()
		case 5:
			line = "v" + at + pick(r, []string{"", "1"})
		case 6:
			line = "n" + at + strings.Repeat("1", r.IntN(6))
		case 7:
			line = "b" + at
		case 8:
			line = "h" + at + word()
		case 9, 10:
			line = "e" + at + pick(r, eventVerbs) + ":" + pick(r, []string{word(), strconv.Itoa(r.IntN(5)), strconv.Itoa(r.IntN(5)) + "." + word() + ":" + word(), word() + ":" + word()})
		case 11:
			line = "e" + at + fmt.Sprintf(`{"op":%s,"items":[%s,%s],"before":%s}`, quote(pick(r, []string{"up", "down", "place", "add", "remove"})), quote(word()), quote(word()), quote(word()))
		case 12:
			line = "e" + at + fmt.Sprintf(`filter:{"Field":%s,"Op":%s,"Value":%s,"To":%s}`, quote(word()), quote(pick(r, []string{"=", "<>", "<", ">", "<=", ">=", "contains", "starts", "between", "empty", "filled", "true", "false"})), quote(word()), quote(word()))
		case 13:
			line = "o" + at + word()
		case 14:
			line = pick(r, []string{"w" + at + "pin", "w" + at + "defaults", "s" + at, "g", "p" + at + "-true", "p" + at + "false", "p" + at + "true",
				"y" + at + strconv.Itoa(r.IntN(200)-20), "y" + at + word()})
		case 15:
			line = pick(r, []string{"f", "d"}) + at + pick(r, []string{"a.pdf", "b.png", "../c.txt", "d", "e.PDF"})
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// randomForm builds a form from the vocabulary: elements where they may stand, with attributes of the right kind.
func randomForm(r *rand.Rand) string {
	var out strings.Builder
	esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;", "\x00", "", " ", " ")
	names, kinds := 0, slices.Sorted(maps.Keys(vocabulary))
	name := func() string { // sometimes repeated or shared
		names++
		if r.IntN(12) == 0 {
			names--
		}
		return "N" + strconv.Itoa(names)
	}
	var known []string // names of controls that can be referred to
	var element func(kind string, depth int)
	element = func(kind string, depth int) {
		spec := vocabulary[kind]
		attrs := map[string]string{}
		value := func(as attrSpec) string {
			if as.ref && r.IntN(3) == 0 {
				return "{" + pick(r, append(known, "Shown", "Text", "Number", name())) + "}"
			}
			switch as.kind {
			case kindBool:
				return pick(r, []string{"true", "true", "false"})
			case kindInt:
				return pick(r, []string{"1", "2", "3", "5", "10", "0"})
			case kindNumber:
				return pick(r, []string{"0", "1", "10", "-5", "0.5", "1e3"})
			case kindDate:
				return pick(r, []string{"2026-01-31", "2026-12-31"})
			case kindEnum:
				return pick(r, as.enum)
			case kindName, kindEvent, kindSource:
				return name()
			}
			if len(known) > 0 && r.IntN(3) == 0 {
				return pick(r, known)
			}
			return pick(r, []string{"a", "b", "1", "2", "Nazwa & <b>", "ąę \"x\"", "N1 N2", "szt."})
		}
		specAttrs := kindSpecs(spec, nil)
		for _, key := range slices.Sorted(maps.Keys(specAttrs)) {
			if as := specAttrs[key]; as.required || key == "name" && r.IntN(8) > 0 || r.IntN(7) == 0 {
				attrs[key] = value(as)
			}
		}
		if v, ok := attrs["name"]; ok && spec.control {
			known = append(known, v)
		}
		out.WriteString("<" + kind)
		for _, key := range slices.Sorted(maps.Keys(attrs)) {
			fmt.Fprintf(&out, " %s=\"%s\"", key, esc.Replace(attrs[key]))
		}
		out.WriteString(">")
		if spec.text {
			out.WriteString(esc.Replace(pick(r, eventWords)))
		}
		var inside []string
		for _, k := range kinds {
			if spec.allows(k) {
				inside = append(inside, k)
			}
		}
		if len(inside) > 0 && depth < 6 {
			for range 1 + r.IntN(4) {
				element(pick(r, inside), depth+1)
			}
		}
		out.WriteString("</" + kind + ">\n")
	}
	element("form", 0)
	return out.String()
}

// TestRandomForms: random forms from the vocabulary and random events on those that passed the check.
// REQ: SAFE-003
func TestRandomForms(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	tries, _ := strconv.Atoi(os.Getenv("SFORM_RANDOM"))
	good, wrong, shown := 0, 0, map[string]bool{}
	for n := 0; n < max(tries, 4000) && wrong < 8; n++ {
		xml := randomForm(r)
		form, msg := checkForm(xml)
		script := ""
		if msg == "" && form != nil {
			good++
			for _, n := range form.order {
				shown[n.Kind] = true
			}
			script = randomScript(r, form, 12)
			msg = play(form, script)
		}
		if msg != "" {
			wrong++
			t.Errorf("%s\n%s\n%q", msg, xml, script)
		}
	}
	t.Logf("%d good forms, %d of %d elements", good, len(shown), len(vocabulary))
}

// REQ: SAFE-003
func TestRandomEvents(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	tries, _ := strconv.Atoi(os.Getenv("SFORM_RANDOM"))
	wrong := 0
	for _, xml := range seedForms(t) {
		form, err := Parse(strings.NewReader(xml))
		if err != nil {
			t.Fatal(err)
		}
		for n := 0; n < max(tries/20, 30) && wrong < 8; n++ {
			script := randomScript(r, form, 25)
			if msg := play(form, script); msg != "" {
				wrong++
				t.Errorf("%s: %s\n%q", form.Contract.FormName, msg, script)
			}
		}
	}
}

// A file that is too large has its own error code and does not keep the program busy for long.
// REQ: SAFE-003
func TestFormLimits(t *testing.T) {
	deep := strings.Repeat("<group>", maxFormDepth)
	for name, c := range map[string]struct{ xml, code string }{
		"size":     {"<form>" + strings.Repeat(" ", maxFormBytes) + "</form>", CodeTooLarge},
		"elements": {"<form>" + strings.Repeat("<a/>", maxFormElements) + "</form>", CodeTooLarge},
		"depth":    {"<form>" + deep, CodeTooLarge},
		"pieces":   {"<form>" + strings.Repeat("x<!---->", maxFormBytes/8-2) + "</form>", CodeMissingAttribute},
		"entities": {`<!DOCTYPE form [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;">]><form name="F"><note>&b;</note></form>`, CodeXML},
	} {
		start := time.Now()
		_, err := Parse(strings.NewReader(c.xml))
		var all Errors
		if !errors.As(err, &all) || !slices.ContainsFunc(all, func(e *Error) bool { return e.Code == c.code }) {
			t.Errorf("%s: %.200v", name, err)
		}
		if took := time.Since(start); took > 3*time.Second {
			t.Errorf("%s took %v", name, took)
		}
	}
}
