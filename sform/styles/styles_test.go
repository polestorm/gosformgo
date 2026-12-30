package styles

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/gosformgo/sform"
)

// Every font has files, a licence and a recorded origin with a checksum; every file is used; the style sheet does
// not reach outside the program.
// REQ: APP-019
func TestFonts(t *testing.T) {
	sources, err := fs.ReadFile(Fonts, "SOURCES.tsv")
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	faces := FontFaces("/f/")
	if strings.Contains(faces, "http") {
		t.Error("the font rules lead outside the program")
	}
	for _, m := range regexp.MustCompile(`url\("/f/([^"]+)"\)`).FindAllStringSubmatch(faces, -1) {
		used[m[1]] = true
		data, err := fs.ReadFile(Fonts, m[1])
		if err != nil || !strings.HasPrefix(string(data), "wOF2") {
			t.Errorf("%s: no font file: %v", m[1], err)
			continue
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(data)); !strings.Contains(string(sources), m[1]+"\t") || !strings.Contains(string(sources), sum) {
			t.Errorf("%s: no source or another checksum", m[1])
		}
	}
	all, _ := fs.Glob(Fonts, "*.woff2")
	if len(all) != len(used) {
		t.Errorf("%d font files, %d used", len(all), len(used))
	}
	for _, f := range fonts {
		slug := strings.TrimSuffix(strings.TrimSuffix(f.files[0].slug, "-400"), "-700")
		if lic, err := fs.ReadFile(Fonts, "OFL-"+slug+".txt"); err != nil || !strings.Contains(string(lic), "SIL OPEN FONT LICENSE") {
			t.Errorf("%s: no licence", f.family)
		}
	}
}

// A style is a whole: name and captions, a font from the package only with an @font-face rule, files under style/.
// REQ: APP-019
func TestStyles(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range All() {
		if seen[s.Name] || s.Name == "" || s.Name == "light" || s.Name == "dark" {
			t.Errorf("style name %q: empty, repeated or built in", s.Name)
		}
		seen[s.Name] = true
		if s.Captions["en"] == "" || s.Captions["pl"] == "" {
			t.Errorf("%s: captions %v", s.Name, s.Captions)
		}
		if !strings.Contains(s.CSS, `[data-sf-theme="`+s.Name+`"] {`) || strings.Contains(s.CSS, "http") {
			t.Errorf("%s: style sheet\n%s", s.Name, s.CSS)
		}
		if dark := strings.Contains(s.CSS, "color-scheme: dark"); dark != s.Dark {
			t.Errorf("%s: Dark is %v, color-scheme says %v", s.Name, s.Dark, dark)
		}
		// A font from the package that a style points to has an @font-face rule; there are no rules for fonts it does not
		// point to.
		block := s.CSS[strings.Index(s.CSS, "[data-sf-theme"):]
		for _, family := range FontFamilies() {
			named := regexp.MustCompile(`--sf-(font|figures):[^;]*(^|[ ,"])` + regexp.QuoteMeta(family) + `("|,|;)`).MatchString(block)
			face := strings.Contains(s.CSS, fmt.Sprintf("font-family: %q;", family))
			if named != face {
				t.Errorf("%s: font %s named %v, @font-face %v", s.Name, family, named, face)
			}
		}
		for _, m := range regexp.MustCompile(`url\("style/([^"]+)"\)`).FindAllStringSubmatch(s.CSS, -1) {
			if _, err := fs.Stat(s.Files, m[1]); err != nil {
				t.Errorf("%s: %s is not in Files", s.Name, m[1])
			}
		}
	}
	if len(seen) != 12 {
		t.Errorf("%d styles", len(seen))
	}
}

// A program with Install supplies the styles: a style sheet with the style's rules, the font file under style/,
// the style in the list in the bar.
// REQ: APP-019
func TestInstall(t *testing.T) {
	form, err := sform.Parse(strings.NewReader(`<form name="F"><appbar><themes/></appbar></form>`))
	if err != nil {
		t.Fatal(err)
	}
	app := sform.NewApp("pl")
	Install(app)
	app.Theme = "storm"
	rt, err := app.Add(form, &struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) (int, string, string) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", path, nil)
		req.Host = "127.0.0.1" // the local window answers only the address of this machine (K5)
		rt.Handler().ServeHTTP(rec, req)
		return rec.Code, rec.Header().Get("Content-Type"), rec.Body.String()
	}
	_, _, page := get("/")
	for _, want := range []string{`data-sf-theme="storm"`, `<option value="storm" selected>Burza</option>`, `<option value="red-tape">Czerwona taśma</option>`, `<option value="dark">Ciemny</option>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if _, _, css := get("/sform.css"); !strings.Contains(css, `[data-sf-theme="storm"] {`) || !strings.Contains(css, `url("style/encode-sans-latin.woff2")`) {
		t.Error("the style sheet lacks the style or its font")
	}
	if code, kind, body := get("/style/encode-sans-latin.woff2"); code != 200 || kind != "font/woff2" || !strings.HasPrefix(body, "wOF2") {
		t.Errorf("font file: %d %s", code, kind)
	}
	for _, bad := range []string{"/style/SOURCES.tsv.missing", "/style/../styles.go", "/style/"} {
		if code, _, _ := get(bad); code == 200 { // ServeMux itself redirects ../, without a file
			t.Errorf("%s: %d", bad, code)
		}
	}
	if items := sform.Themes("pl", All()...); len(items) != 15 || items[3].Caption != "Kawowy" {
		t.Errorf("Themes: %v", items)
	}
}

// Readability of every style by WCAG 2.2: text and messages 4.5:1 on the field background, the accent as an
// outline 3:1.
// REQ: APP-019
func TestContrast(t *testing.T) {
	for _, l := range looks {
		v := map[string]string{}
		for _, m := range regexp.MustCompile(`--sf-([a-z-]+): (#[0-9a-f]{6})`).FindAllStringSubmatch(l.vars, -1) {
			v[m[1]] = m[2]
		}
		check := func(fg, bg string, min float64) {
			if r := ratio(v[fg], v[bg]); r < min {
				t.Errorf("%s: %s on %s is %.2f:1, want %.1f:1", l.name, fg, bg, r, min)
			}
		}
		for _, fg := range []string{"text", "muted", "err", "ok", "warn-text", "info"} {
			check(fg, "surface", 4.5)
		}
		check("text", "bg", 4.5)
		check("accent-text", "accent", 4.5)
		check("accent", "surface", 3)
	}
}

func ratio(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func luminance(hex string) float64 {
	var c [3]float64
	for i := range c {
		n, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		s := float64(n) / 255
		if s <= 0.04045 {
			c[i] = s / 12.92
		} else {
			c[i] = math.Pow((s+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}
