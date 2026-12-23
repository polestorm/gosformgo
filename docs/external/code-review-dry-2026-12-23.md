# Przegląd kodu: duplikaty i drobne poprawki (2026-12-23)

Zewnętrzna recenzja kodu Go gosformgo (~43 tys. linii, w tym rdzeń `sform/` ~24,4 tys. linii poza testami)
pod kątem zasady DRY i utrzymywalności. Recenzja jest do dyspozycji autorki kodu: proszę o ustosunkowanie się
do każdego punktu (S1–S22) — **adoptować / odrzucić z uzasadnieniem / odłożyć** — w tabeli „Odpowiedzi autorki”
na końcu.

Stan bazowy przed zmianami: `go vet ./...` czysty, `gofmt -l` czysty, `go test ./...` przechodzi (pakiet sform
~21 s). Ogólna ocena: kod wzorowy — rejestr elementów zamiast `switch`-y, spójne kody błędów, właściwa
ostrożność bezpieczeństwa (żeton, granice indeksów, `localRequest`). Recenzja nie dotyka architektury.

Metodologia: recenzent przeczytał rdzeń (sform.go, element.go, html.go, text.go, app.go, runtime.go, data.go),
dwóch agentów przeszukało całość (pakiet sform i mniejsze pakiety), a **każdy punkt poniżej został
zweryfikowany w kodzie przez recenzenta** — znaki ✓ oznaczają potwierdzenie linia po linii. Kilka wyglądających
na duplikaty wzorców celowo pominięto (sekcja „Co celowo bym nie ruszał”).

---

## 1. Gorąca ścieżka i własności bezpieczeństwa (najpierw)

### S1: parsowanie indeksu argumentu zdarzenia — 11 wywołań, 9 tego samego wzorca (✓)

`strconv.Atoi` + granice `[0, count)` przepisane w 8 plikach:

- `lookup.go:284-287`, `:369-373`, `:403-405`, `grid_browse.go:472-475`, `:501`, `grid_edit.go:470-471`,
  `tree.go:333-335`, `calendar.go:213-215` i `:240-243`, `files.go:128-131`, `viewer.go:102-106`.

```go
i, err := strconv.Atoi(rest)
if err != nil || i < 0 || i >= t.rowsValue().Len() {
    return // strona wybiera tylko spośród zapisów, które program jej pokazał
}
```

To własność bezpieczeństwa („strona wybiera tylko spośród tego, co pokazano”) i leży na ścieżce każdego
zdarzenia elementu. Kopie już różnią się kształtem warunku (`err != nil || i < 0 || …` kontra
`err == nil && row >= 0 && …`), a kanoniczny pomocnik `actArg` (parts.go:50-66) istnieje, ale o innej
semantyce (`verb:index`). Proponowany jeden `eventIndex(s string, count int) (int, bool)` używany wszędzie;
dwie odmiany z innymi granicami (strony, `p <= pages`) mogą zostać, bo granica jest inna — ale wzorzec
odczytu niech będzie jeden.

### S2: trójka `visible`/`enabled`/`clickable` — 9 renderów + 5 wariantów (✓)

Kanoniczna (wraz z blokiem etykiety) jest `partOpen` (parts.go:11-23), ale trójka:

```go
visible, enabled := r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
r.snap.clickable[n.Key] = c.shown && visible && enabled
```

stoi osobno w `button.go:38-40`, `grid_browse.go:531-533`, `calendar.go:268-269`, `lifecycle.go:92-94`,
`tree.go:366-367`, `menu.go:158` i `:179`, `toolbar.go:111-112`, `wizard.go:191-192`, `viewer.go:126-128`
(plus warianty `usable`/`ct.enabled && !ct.readonly`: causes.go:137, lookup.go:423, checklist.go:234,
files.go:146, measurements.go:254). To druga strona S1: `prev.clickable` w runtime.go decyduje, czy zdarzenie
ze strony zostanie przyjęte. Rozjazd oznacza, że nowy element może zapomnieć o zapisie stanu i zdarzenia
będą po cichu odrzucane (albo przyjmowane niezgodnie z tym, co narysowano). Proponowany
`r.clickableState(n, c) (enabled bool)`, który czyta oba atrybuty i zapisuje `snap.clickable`/`snap.shown`.

### S3: blok etykiety/aria z `partOpen` przepisany w 5 renderach (✓)

`history.go:69-76`, `diff.go:197-205`, `viewer.go:137-145`, `lifecycle.go:95-102`, `stages.go:69-75`
piszą na nowo fragment `partOpen` (parts.go:11-23): `textProp(n, "caption")`, `role="group"`,
`aria-labelledby`/`aria-label`, `sf-part-label`. Kopie różnią się subtelnie: history/diff/stages **nie**
zapisują `snap.clickable`, viewer bierze aria z `f.Name` zamiast z komunikatu. Konsolidacja wymaga więc
rozszerzenia `partOpen` o flagę „element bez zdarzeń” (pomija `snap.clickable`) i kod aria jako parametr —
sama zamiana na wołanie bez flagi zmieniłaby semantykę. Korzyść: nowe elementy „z podpisem” nie będą już
mogły zapomnieć o stronie dla czytników ekranu.

### S4: mdedit — `NewReplacer` w każdym `Parse` i podwójne `ahead(start)` (✓)

- `internal/mdedit/parse.go:29`: `strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(src)` buduje
  Replacera przy każdym wywołaniu `Parse` (ścieżka edycji markdown): hoist do zmiennej pakietowej.
- `internal/mdedit/write.go:527`: `web.MatchString(ahead(start)[:min(len(ahead(start)), i-start)])` liczy
  `ahead(start)` dwa razy na każdy znak `~`: `t := ahead(start)` raz.

---

## 2. Dwie władze — ryzyko rozjazdu semantyki

### S5: walidacja wartości atrybutu napisana dwukrotnie (✓)

- `sform.go:470-517` (`parser.value`, gałęzie kindBool/kindInt/kindNumber/kindDate/kindEnum/kindList/kindName),
- `var.go:276-315` (`checkValue`, komentarz: „te same reguły co w pliku”).

Te same reguły muszą być zgodne i **już się rozjechały**: komunikaty („a name such as IssueDate (letters and
digits, starting with a capital letter)” kontra „a name such as IssueDate”) oraz obsługa pustego ciągu
(`checkValue` przepuszcza `""` dla number/date, parser nie). Proponowany jeden `validate(as attrSpec, raw
string) (want string, ok bool)`; warstwa parsera robi z `want` swój komunikat, a odmienne traktowanie pustego
ciągu zostaje jawną decyzją (parametr albo osobna gałąź), nie przypadkiem dwóch kopii.

### S6: mdedit — dwie gramatyki etykiety odnośnika w jednym pakiecie (✓)

- `internal/mdedit/parse.go:12-13` (`defStart`, `defAnywhere`): etykieta może zawierać `[`,
- `internal/mdedit/blocks.go:377` (`definition`): etykieta `[` zawierać **nie** może.

Pierwsze decydują „ten akapit to definicja, zostaje Raw”, drugie „te wiersze to definicje, więc `-` może być
nagłówkiem setext” — o tym samym akapicie mogą orzec różnie. Wspólny podwzorzec etykiety albo
`matchLabel(s string) (rest string, ok bool)`.

### S7: protokół „collect” (data-sf-text) trzymany w trzech kopiach po obu stronach (✓)

- accept: `causes.go:106-110`, `measurements.go:146-150`, `checklist.go:192-196` (wariant matrix.go:234-244):
  `raw, ok := values[n.Key].(string)` + `json.Unmarshal` do `map[string]string` + straż `seen.editable`,
- render: `causes.go:143-155`, `measurements.go:255-259`, `checklist.go:235-247`: budowa mapy, `json.Marshal`,
  `a("data-sf-text", …)` + `a("data-sf-collect", "")`.

To kontrakt strony↔program; dryf którejkolwiek kopii psuje go po cichu (strona nic nie przysyła, program nic
nie czyta). Proponowane `decodeSent(values, n, seen, &sent) bool` i `r.collectAttrs(ct, payload)`.

### S8: normalizacja końców wierszy trzema odmianami (✓)

- `internal/mdedit/parse.go:29`: `NewReplacer("\r\n", "\n", "\r", "\n")` — obsługuje samotny `\r`,
- `sform/text.go:265` i `sform/note.go:121`: `strings.ReplaceAll(s, "\r\n", "\n")` — samotnego `\r` nie
  zamienia (wiersz sklejony, w tekście rysowanym znakami wygląda źle).

Wspólny `normalizeEOL` (kiedy mdedit pójdzie w osobną bibliotekę — wtedy u niej, dziś może być malutki
`internal/textutil`; decyzja należy do autorki).

---

## 3. Powtórzenia mechaniczne

### S9: szkielet `bindX` „missing field” — 6 niemal identycznych ciał (✓)

`lookup.go:187-203`, `grid.go:459-489`, `calendar.go:120-140`, `tree.go:286-296` i `:298-316` (dwie odmiany
w jednej funkcji), `chart.go:125-146`. Każda buduje `missing` inaczej, a komunikaty są dla programisty
interfejsem — powinny być jednolite. Wspólny helper przyjmujący listę `want`, asercję interfejsu i
sprawdzanie pól rekordu.

### S10: gettery `xxxOf(st state, n *Node)` — 8 funkcji + ~20 kopii inline (✓)

`causes.go:87-92`, `links.go:58-63`, `tiles.go:65-70`, `lifecycle.go:71-76`, `wizard.go:89-94`,
`comments.go:84-89`, `diff.go:188-193`, `measurements.go:114-119` — wszystkie to to samo:

```go
if rt, ok := st.(*Runtime); ok {
    return rt.bound[n.Key].ext.(*Causes)
}
return &Causes{}
```

plus te same dwa wiersze inline (files.go:142/189, viewer.go:131/213, checklist.go:228/332, calendar.go:274/393,
signature.go:130/199, transfer.go:150/197, sortlist.go:173/242, matrix.go:262/350, history.go:65/170…).
Generyczny `func of[T any](st state, n *Node) T` zastąpi 8 funkcji i większość inline-ów (semantyka zera dla
typów wskaźnikowych: `var z T; return z` — do sprawdzenia przy zmianie).

### S11: jednowierszowe `bind:` — 35 wystąpień w 33 plikach (✓)

Dwa kształty: `&binding{ctl: &field.(*X).Control}` i `&binding{ctl: &p.Control, ext: p}`. Generyczny
`bindControl[T any](field any) *binding` (ewentualnie dwa: z `ext` i bez) skraca rejestracje do
`bind: bindControl[Tile]`; własne bindy (check, note, edit, date, number) zostają.

### S12: wołanie procedury z atrybutu zdarzenia — 5 kopii mimo kanonicznego `callOn` (✓)

Kanoniczny `callOn` (parts.go:41-47); kopie: `sortlist.go:84-88` (`rt.changed`, to samo zadanie 1:1),
`lookup.go:246-250` (domknięcie `changed`), `calendar.go:198-202` (`call` z argumentami), `tree.go:337-341`
(`call` z wierszem), `grid_edit.go:206-215` (`gridCall` z wierszem). Wariadyczny `callOn(rt, n, attr, args …)`
plus ewentualnie `rowOn` dla procedur z numerem wiersza.

### S13: `inputChoice` — checkbox i radio, dwa ciała po ~25 wierszy (✓)

`choice.go:174-201` kontra `:202-225`: ta sama obudowa `sf-radios`, ta sama pętla, ten sam blok podpowiedzi;
różnią się `type`/`name`/`data-sf-multi`/źródłem zaznaczenia/`required`. Blok `sf-item-hint` stoi w 4 miejscach
(choice.go:192-196 i :216-220, sortlist.go:220-224, matrix.go:293-297). Jedno `renderChecks(…, radio bool,
checked func(Item) bool)` i `r.itemHint(it)`.

### S14: internowanie typów w `data_schema.go` — 4 kopie (✓)

`data_schema.go:123-132` (`named`), `:232-246` (`enumText`), `:264-274` (`record`), `:277-294` (`rows`):
ten sam wzorzec `g.seen[key]` → `g.n++` → `fmt.Sprintf("t%d", g.n)`. Jedno `func (g *dataSchema) intern(key
string) (name string, fresh bool)`; różnice zostają tylko w wypisywanym XML.

### S15: data.go — blok „field given twice” zdublowany 1:1 (✓)

`data.go:355-361` (`value`) i `:380-386` (`rowOf`): identyczna piątka wierszy. Jedno
`r.field(v *DataValue, seen map[string]bool, line int)`.

### S16: warianty kopiuj-wklej w jednym pliku (✓)

- `grid_browse.go:493-494` i `:497-498`: dwie linie `desc := …; st.sort, st.page, st.loaded = …` w obu
  gałęziach `case "sort"` — `setSort(rest, desc)`,
- `grid_edit.go:402-407`: dwa kolejne warunki `if`, z których drugi ponawia sprawdzenie `readonly/enabled`
  już w `e.allowed` i przelicza `gridEditors(...)` — scalić w jeden,
- `signature.go:169-174` i `:221-226`: identyczna pętla zbierania zmienionych pól — `changedFields(changes)`.

### S17: wiersz komunikatu tabeli `sf-error`/`sf-empty` — 3 kopie (✓)

`grid_browse.go:728-732` i `:733-737`, `tree.go:399-403`: `tr` + `td colspan` + klasa + `esc` + zamknięcie.
`r.messageRow(class, colspan, text)` obok istniejącego `partNone` (parts.go:26-30), który robi to samo dla div.

### S18: snippety HTTP (✓)

- „the form is busy” ×4: `runtime.go:949`, `:1015`, `:1249`, `app.go:662` — `busy(w)`,
- `Content-Type: application/json` + `json.NewEncoder(w).Encode(x)` ×5: `runtime.go:1165-1166`, `:1189-1190`,
  `:1224-1225`, `app.go:589-590`, `:615-616` — `writeJSON(w, v)`,
- serwowanie arkusza dwiema odmianami (✓): `runtime.go:904-909` (`Stylesheet()`; `app.CSS` tylko gdy `rt.app
  != nil`, przez `fmt.Fprint(w, "\n", …)`) kontra `appbar.go:243-246` (`Stylesheet() + "\n" + a.CSS` zawsze) —
  jedno `serveStylesheet(w, css)`.

### S19: cmd/sform — blok `-o` zdublowany (✓)

`cmd/sform/main.go:56-63` i `:117-124`: identyczne 7 wierszy `os.Create` + `defer f.Close()` + `out = f`.
Jedno `openOutput(path)` wołane raz przed przełącznikiem.

### S20: cmd/sformdemo (demo — najniższy priorytet)

- pętla szukania „lowercase substring” ×3: `invoice.go:33-42`, `:124-133`, `nonconformity.go:108-115` —
  generyczny `findByText[T]`,
- ten sam XML formularza parsowany 3× przy starcie: `play.go:50`, `play.go:293`, `main.go:48-56` — parsować
  raz w `playSample` i dzielić,
- straż indeksu próbki ×2: `play.go:350-355`, `:360-365`,
- budowniczowie `<option>` ×2: `play.go:274-284`, `fonts.go:46-53`.

---

## 4. Drobiazgi

### S21: martwy warunek w `where()` (✓ znalezisko recenzenta)

`text.go:673-677`:

```go
key := "caption"
if x == n {
    key = "caption"
}
```

Warunek niczego nie zmienia — zostałość wcześniejszej wersji. Zostawić samo `key := "caption"` albo
przywrócić zamierzoną różnicę dla pierwszego elementu ścieżki.

### S22: dwa sanityzery znaków sterujących (✓)

`sform/text.go:256-263` (`clean`: sterujące → spacja, `\r\n` → `\n`) kontra
`internal/mdedit/mdedit.go:146-161` (`clean`: sterujące usuwane, naprawa UTF-8, flaga tabulatorów).
To samo zadanie, różne semantyki — dziś celowe (mdedit nie zna sform i ma być osobną biblioteką), więc
tylko notatka: przy wydzielaniu biblioteki jedna funkcja, nie dwie.

---

## Co celowo bym nie ruszał

- Dwie implementacje grupowania tysięcy (`controls.go:114`, `decimal.go:43`) — działają na różnych formatach.
- Nagłówki stron `writePage`/`Form.Page`/`messagePage` — różne dokumenty, wspólne tylko drobiazgi.
- Granica mdedit ⊥ sform („Nie zna sform: kandydat na osobną bibliotekę”) — S8/S22 to nie łamią, tylko
  odnotowują przyszły punkt zbieżny.
- Rejestr elementów i słownik (element.go) — architektura dobra, nic tu nie zmieniać.
- `xsdcheck` — czysty (schemat kompilowany raz przez `sync.Once`, słownik cache’owany); brak uwag.

## Podsumowanie

Priorytet: **S1–S3** (własności bezpieczeństwa i obudowa elementów — jedno miejsce prawdy zanim dojdą
kolejne elementy), potem **S5–S7** (dwie władze, protokół strony), **S4** (trywialne i bezryzykowne).
Pozostałe to spokojne porządki, które da się robić partiami. Szacunkowo 300–400 linii mniej i przede
wszystkim jedno miejsce prawdy tam, gdzie dziś dryf już zaczął się dziać (S1, S5, S6). Weryfikacja:

```
go vet ./...
go test ./...
```

---

## Odpowiedzi autorki

| Punkt | Decyzja (adoptować / odrzucić / odłożyć) | Uzasadnienie / uwagi |
|-------|------------------------------------------|----------------------|
| S1 | adoptować | Sprawdzone: 34 wywołania `strconv.Atoi` w rdzeniu, część to indeksy zdarzeń. Jeden `eventIndex(s, count) (int, bool)` na parserze cyfr z `actArg` (bez znaku i bez `+`, czego `Atoi` nie odrzuca), `actArg` przejdzie na niego. Strony tabeli zostają z własną granicą, ale z tym samym odczytem. |
| S2 | adoptować | Jedno `r.clickable(n, c) (visible, enabled bool)`, które zapisuje `snap.clickable`; `partOpen` stoi na nim. Odmiany z `readonly` (`usable`) dostają je jawnie jako drugi warunek, nie kopię. |
| S3 | adoptować | Z flagą „bez zdarzeń”, jak w recenzji, i nazwą dla czytnika jako parametrem (viewer: nazwa pliku). Zamiana bez flagi otwierałaby zdarzenia elementom, które ich nie mają. |
| S4 | adoptować | Trywialne. Zamiennik jako zmienna pakietu, `ahead(start)` raz. |
| S5 | adoptować | Potwierdzone: komunikaty już się różnią. Jedno `checkRaw(as, raw) (want string)`; pusty ciąg dla `number`/`date` przy `Control.Set` jest celowy (czyści atrybut), więc zostaje jawną gałęzią po stronie `Set`, nie różnicą dwóch kopii. Komunikat dłuższy, z parsera. |
| S6 | adoptować | Rozstrzyga specyfikacja CommonMark: etykieta odnośnika nie może zawierać nieucieczonych nawiasów kwadratowych, więc rację ma `definition`. Wspólny wzorzec etykiety plus przypadek ze specyfikacji w testach. |
| S7 | adoptować | To kontrakt strony z programem; `decodeSent` po stronie odbioru i `r.collectAttrs` po stronie rysowania, z jednym testem kontraktu. |
| S8 | adoptować częściowo | Poprawka opisu: w `text.go` samotny `\r` nie skleja wierszy, tylko staje się spacją (`clean` zamienia znaki sterujące); w `note.go` (`dedent`) zostaje. W rdzeniu jedno `normalizeEOL` (z samotnym `\r`) dla `text.go` i `note.go`; mdedit zostaje z własnym, bo nie zna sform (ta sama granica co S22), zbieżność przy wydzieleniu biblioteki. |
| S9 | adoptować | Komunikaty „missing field” to interfejs dla programisty, więc jeden pomocnik i jeden kształt komunikatu; wzorce komunikatów w testach zmienią się raz, świadomie. |
| S10 | adoptować | Generyczny `of[T any](st, n) *T`, poza oknem `new(T)` (dziś też pusta wartość, nie nil, więc semantyka bez zmian). |
| S11 | adoptować | Wykonalne bez refleksji: metoda `control()` na `Control` przechodzi przez osadzenie na każdy typ kontrolki, więc `bindControl[T]` z ograniczeniem `interface{ *T; control() *Control }`. Własne bindy zostają. |
| S12 | adoptować częściowo | `sortlist` i `lookup` przechodzą na `callOn` (zadanie 1:1). Wywołania z argumentami (`calendar`, `tree`, `grid_edit`) odkładam do `rowOn`, gdy dojdzie czwarty taki element: dziś każde ma inną listę argumentów. |
| S13 | adoptować | `renderChecks(…, radio bool, checked)` i `r.itemHint(it)` dla czterech miejsc. |
| S14 | adoptować | `g.intern(key) (name, fresh)`; różny XML zostaje przy wywołujących. Schemat danych sprawdza test w `xsdcheck`, więc zmiana jest pod kontrolą. |
| S15 | adoptować | Jedno `r.field(…)`. |
| S16 | adoptować | Potwierdzone w `grid_edit.go`: drugi warunek powtarza `readonly`/`enabled` i liczy `gridEditors` drugi raz. Scalić; `setSort` i `changedFields` jak w recenzji. |
| S17 | adoptować | `r.messageRow(class, colspan, text)` obok `partNone`. |
| S18 | adoptować | `busy(w)`, `writeJSON(w, v)` i jedno `serveStylesheet`; dwie odmiany arkusza mają tę samą treść (arkusz biblioteki i `App.CSS`, gdy jest App), więc różnica to tylko sposób zapisu. |
| S19 | adoptować | `openOutput(path)` raz przed przełącznikiem. |
| S20 | odłożyć | Demo to nie biblioteka; porządki zrobię przy najbliższej zmianie tych plików (parsowanie raz w `playSample` w pierwszej kolejności, bo daje też szybszy start). |
| S21 | adoptować | Potwierdzone: zostałość po zastąpieniu `label` przez `caption` (commit 805fdb6). Zostaje samo `key := "caption"`, a właściwie wprost `t.text(x, "caption")`. |
| S22 | odłożyć | Zgoda z recenzją: dziś różne semantyki są celowe (mdedit nie zna sform); jedna funkcja przy wydzieleniu mdedit w osobną bibliotekę. |

Odpowiedziała sesja SFORM, 2026-12-23. Każdy punkt sprawdzony w kodzie przed decyzją. Plan wykonania, partiami,
każda z pełnymi testami (rdzeń, `cmd/sformdemo`, `xsdcheck`, `tools/schemacheck`): A — S21, S4, S15, S16, S17, S18,
S19 (mechaniczne); B — S1, S2, S3, S7 (kontrakt strony z programem, z testami kontraktu); C — S5, S6, S8 (dwie
władze); D — S9–S14. Wykonanie po zgodzie Michała, bo recenzja nie jest jego zleceniem.

**Wykonanie (2026-12-23, po zgodzie Michała):** partia A w 03a0dad, B w f1118bf, C w 9ab0470, D w commicie
następującym po tym wpisie; każda z pełnymi testami. Odstępstwa od planu: w S2 `menu.go` i `wizard.go` zostały
bez zmian (menu liczy oba atrybuty raz dla wszystkich rodzajów pozycji, kreator nie ma `visible`); w S10
`matrix.go`, `sortlist.go`, `viewer.go`, `calendar.go` i `progress.go` też, bo poza programem mają inną wartość
domyślną niż pusta albo odczyt ze skutkiem ubocznym; w S12 na `callOn` przeszły też `files` (onchange)
i `grid_edit` (oncancel); S19 otwiera plik wyjścia raz przed przełącznikiem także dla `render` i `text`
(wcześniej po odczycie formularza), tak jak `data` i `dataschema`.

---

## Sprostowania recenzenta (2026-12-23, po weryfikacji odpowiedzi autorki)

- **S8**: opis recenzji był nieprecyzyjny co do `text.go`. Samotny `\r` tam **nie** skleja wierszy: `clean`
  (text.go:254-264) po zamianie `\r\n` mapuje znaki sterujące na spacje, więc `\r` staje się spacją. Problem
  dotyczy tylko `dedent` w `note.go:121` (Split po ReplaceAll, bez clean). Wniosek o jedno `normalizeEOL`
  w rdzeniu pozostaje słuszny; mdedit zostaje przy własnym.
- **S6**: rozstrzyga specyfikacja CommonMark: etykieta odnośnika nie może zawierać nieucieczonych nawiasów
  kwadratowych. Rację ma `definition` (blocks.go), a `defStart`/`defAnywhere` (parse.go) są zbyt pobłażliwe
  i to one idą do poprawy, ze przypadkiem ze specyfikacji w testach.
- Pozostałe decyzje autorki (w tym pusty ciąg jako celowa gałąź `Control.Set` w S5 i `bindControl` bez
  refleksji przez `interface{ *T; control() *Control }` w S11) — zweryfikowane, bez zastrzeżeń recenzenta.
