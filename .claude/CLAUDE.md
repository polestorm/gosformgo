# gosformgo — instrukcje dla Claude Code

Projekt: interfejsy programów w Go projektowane jak formularze Delphi. Formularz opisuje własny format XML
**sform** (StormForm, pliki `*.sform.xml`): kontrolki, zagnieżdżenie, kolejność, nazwy i procedury zdarzeń, bez
wyglądu i bez logiki. `gosformgo` to implementacja w Go: parser z kontraktem, odbiorca HTML, wiązanie ze
strukturą programu po nazwach i serwer zdarzeń dla okna lokalnego. Czyste Go: biblioteka standardowa i jeden moduł rodziny, `godecimalgo` (ADR 0067).

Repozytorium założone 2026-12-15 (decyzja Michała). **Stan: prototyp, kroki 1 i 2 planu wykonane** (układ rodziny,
ADR-y, wymagania; każdy element w swoim pliku z wpisem w rejestrze, `docs/roadmap.md`). liczba to `sform.Decimal`, alias typu z `godecimalgo` (ADR 0067: 200 cyfr, `Quo`/`Round` z `HalfAway`, bez `==`, wynik programu zaokrąglany do miejsc pola zaczepem `fit`), data to `time.Time` (ADR 0008).
Krok 3 (hasło, plik, dłuższy tekst; ADR 0009) wykonany;
krok 3a (`App`, okna modalne, postęp, motywy; ADR 0010) i 3b (egzemplarze formularzy, właściciel, `Ask`; ADR 0011) też.
Krok 4a (tabela przeglądowa, ADR 0012) wykonany.
Krok 4b wykonany: filtr kolumn, magazyn ustawień `App.Settings`, układ kolumn użytkownika, pinezka (ADR 0012
pkt 16–20).
`cmd/sformdemo` to osobny moduł (zależy od `gohighlightgo`): `go run -C cmd/sformdemo .`, a testy i `go vet` trzeba
puścić także w nim, bo `./...` z katalogu głównego go nie obejmuje.
Strona kontrolek: `sformdemo`, adres `/play/` (działający podgląd przez `sform.Preview`, ADR 0017); nowy element
musi mieć przykład w `cmd/sformdemo/gallery/` (pilnuje tego test) i, gdy ma własny typ pola, hak `preview`.
Krok 4c (edycja w tabeli, ADR 0012 pkt 21–28) wykonany; edytor kolumny w zapisie C (`type` na kolumnie, pkt 27).
Krok 4d (podsumowanie i zaznaczanie wielu wierszy, pkt 29–30) wykonany; eksport CSV odłożony.
Próba na ksefbridge zarzucona 2026-12-15 (program stron, nie formularzy; ustawienia ma ze schematu); zastąpiła ją
karta niezgodności według QMS (`cmd/sformdemo/nonconformity.*`, krok 4e, nowe K9). Dodane: `hint`, pozycje wyłączone, data z godziną, `unit`, `multiple`,
zwijana grupa, znaczek stanu (ADR 0004 pkt 19b–19c), `<lookup>`, także jako edytor kolumny (ADR 0013; okno przeglądania `browse="dialog"` w `lookup_browse.go`, rejestrowane zaczepem `dialogs`),
`<files>` (ADR 0014), `<tree>` (ADR 0015). `<calendar>` (plan miesiąca, ADR 0016). Ikony przez znaczenie: `icon`,
lista w `sform/assets/icons.txt`, rysunki z Lucide (ADR 0018); nowe znaczenie dopisz też do galerii (`22-icons`).
Sprawdzanie pól (ADR 0019): `formats.go`, `validate.go`; nowy element z wartością daje hak `problem` albo `empty`.
`<sortlist>` i `<transfer>` (ADR 0020). `<note format="markdown">`: konwerter daje program (ADR 0021); `format="mermaid"` to sam diagram, oddawany temu konwerterowi jako blok mermaid (pkt 9).
Okna dialogowe: `RegisterDialog` i `result` na przycisku (ADR 0022); `Ask` stoi na nich.
Otwarta zakładka i zwinięta grupa: `open.go`, haki `opens` i `reveal` (ADR 0023).
Układ bez współrzędnych (ADR 0046): `arrange.go` dzieli dzieci kontenera na odcinki (pola w kolumnie tytułów, grupy w rzędzie, karty) tak samo dla HTML i tekstu; atrybuty `layout`, `fixed`, `captions`, `<group as="family|area">`; tekst nazywający element to zawsze `caption` (`label` nie istnieje); nie ma `fields`, `panels`, `tabs`, `tab`.
Liczby: `format="money|quantity"` nazywa znaczenie, zapis i czytanie według języka w `controls.go` (ADR 0024).
Pole z formatowaniem: `<edit lines format="markdown">`, `markdown.go` (ADR 0025). Narzędzia pola `tools="copy clear"` (`tools.go`, ADR 0048): atrybut z listą słów (`kindList`, w słowniku `names`), dziedziczony w dół. Kolumna bez `type` z `format`/`decimals` pokazuje liczbę (ADR 0049, `Field.Number`). Pusta komórka liczby i daty to wskaźnik `nil` w wierszu (`grid_empty.go`, ADR 0050). Dziennik `<debug>` (`debug.go`, ADR 0051) tylko przy `App.Debug`. Pasek aplikacji `<appbar>` i style (`appbar.go`, `theme.go`, ADR 0052): rdzeń ma tylko wygląd podstawowy (`assets/themes.css`), style nazwane jako całość (kolory, kroje) są w pakiecie `sform/styles` (`looks.go`, `fonts/`), włączane `styles.Install(app)`, mechanizm `sform.Style`/`App.Styles` w `style.go` (ADR 0066); nowy styl przechodzi `TestContrast`.
Okienko daty i godziny: `picker.go`, włącza program przez `App.DatePicker` (ADR 0026).
Pisanie w gotowym tekście (prototyp): `rich.go`, `internal/mdedit`, włącza program przez `App.RichText` (ADR 0027).
Suwak `as="slider"` (`slider.go`, wspólny dla `<number>` i `<choice>`) i `<stages>` (ADR 0028). Lista kontrolna `<checklist>` (ADR 0029). Macierz `<matrix>` (ADR 0031).
Pisownia sprawdzana przez przeglądarkę, opt-in (`spelling`, `spellingswitch`, `spelling.go`, ADR 0033).
Atrybuty dziedziczone przez kontenery (`inherit.go`, ADR 0034): tryb `down` (opcje) albo `lock` (stan) przy atrybucie w słowniku;
nowy kontener dostaje `container: true`, a stan czyta się przez `boolProp` (z kontenerami), nie `ownBool`.
Program bez struktury Go (`program.go`, ADR 0047): `App.AddProgram`, `Program.Listens`/`Handle`, stan okna w sform, `Window.Get`/`Set`, okna w dwóch krokach (`Create`, `Show`, `ShowAndWait`, `CloseWithValue`, wynik okna modalnego przez `closing`), `Validate`, siatki (`program_grid.go`: `GridProgram`, wiersz z ukrytym kluczem `Key_`, `programGrid` jak siatka podglądu, `SetRow`/`SetCell`/`Refresh`), wybór zapisu, klamry i listy (`program_find.go`: `FinderProgram`, `ValueProgram`, `ItemProgram`, `programLookup`), `UserError.Element`, `destroy`; okno dostaje strukturę z kontraktu jak podgląd, a słuchane zdarzenia procedury `~klucz~zdarzenie` w kopii drzewa klasy. Odbiorca tekstowy (`text.go`, `layout.go`, ADR 0035): element rysuje się zaczepem `drawText` albo `drawTextInput` (wymagany od
każdego elementu, `TestTextDrawsEveryElement`), wzorce całej galerii w `sform/testdata/text`; liczby układu wspólne z arkuszem są w `layout.go`. Podgląd pliku `<viewer>` (ADR 0032); `refTo` w rejestrze mówi, na jakie elementy wolno wskazać w `refs`.
Menu okna `<menu>` (`menu.go`, ADR 0037): grupa `@top` w rejestrze, skróty jak w Delphi, zakazane w `reservedShortcuts`, próba na `/play/keys`. Pasek narzędzi `<toolbar>` (`toolbar.go`, ADR 0038), hak `press` przed `onclick`. Zdarzenia wspólne `onclick`/`onenter`/`onexit`/`onhover` dopisuje rejestr (`events.go`, ADR 0045); strona wysyła tylko słuchane (`data-sf-on`). Tabela na ekranie to `<grid>` i `Grid[R]` (pliki `grid*.go`, ADR 0044; `table` zostaje dla bazy, znacznik HTML w wyniku to nadal `<table>`). Jedna reguła dla atrybutów (`var.go`, ADR 0043): stałe, chyba że `var` albo klamra; okno zmieniające atrybuty ma własną kopię drzewa (`Form.clone`), `Control.Set`/`Get`, pilnowanie stanu w `settle` przed rysowaniem. Opisy elementów i atrybutów po angielsku (`doc`/`docs` przy `register`, wspólne w `docs.go`, `TestVocabularyDocs`, ADR 0042 pkt 7): nowy element dostaje opis. Opis słownika `Vocabulary` i schemat `schema/sform.xsd` (`vocabulary.go`, `schema.go`, ADR 0042; po zmianie rejestru `go test ./sform -run TestSchemaIsCurrent -update`, walidacja w osobnym module `tools/schemacheck`). Schemat XSD 1.1 z regułami (`assert.go`, pola `asserts`/`formAsserts` w `register`, `schema/sform11.xsd`) i sprawdzanie nim opt-in w osobnym module `xsdcheck` (`Enable`, zaczep `UseSchemaChecker`, ADR 0055); nowa reguła parsera dostaje asercję i przypadek w `xsdcheck`, a testy i `go vet` trzeba puścić też w `xsdcheck`. Czynności standardowe `type` (`action.go`, metoda `Action`, ADR 0041). Pytanie przed czynnością `confirm`/`confirmdelete`: `confirm.go`, `Runtime.confirmed` (ADR 0040); `confirmskip` (pole „Nie pokazuj więcej”, zgoda w ustawieniach aplikacji `~app`, `theme.go`) i czynność biblioteki `type="askagain"`; odpowiedzi `confirmanswers`, `confirmyes`, `confirmno`; to samo z programu jednym wywołaniem `Window.Ask(Question) Response` (pkt 24: zestawy `Answers`, własne `Choices`, pole `Reason`, `Skip`; bezpieczna odpowiedź ostatnia, domyślna i pod Esc; `Kind: "delete"` z `Subject` i tekstami biblioteki, pkt 25). Zamknięcie ostatniej strony: `App.LastPageClosed`, strumień obecności `~presence` (`presence.go`, jedno połączenie na przeglądarkę przez Web Locks w `window.js`, ADR 0053). `App.QuitCloses`: `quit` zamyka okno przeglądarki (`close` w odpowiedzi, przejścia przez `location.replace`, ADR 0052 pkt 8); `<close confirm>` pyta, a zgoda zamyka w zdarzeniu odpowiedzi okna pytania (zaczep `answered`, `askThen`, pkt 9). Podgląd pod nazwą publiczną tylko z jawnym `Preview.Guarded` (dostępu pilnuje wywołujący, wyjątek od K5, ADR 0062). Logowanie własnym oknem programu: `App.Guard`, `App.SettingsOwner`, `Window.Restart` (ADR 0058). Podział `<split>` (`split.go`, miejsce granicy przez mechanizm `open`) i pasek stanu `<status>` (`status.go`, grupa `@bottom`), ADR 0039.
Kontrolki QMS (ADR 0056, do zatwierdzenia): termin `due` na `<date>` (`due.go`), `<links>`, `<lifecycle>` (etapy wspólne z `<stages>`: `stageList`, `stagePath`), `<diff>` (różnice słowo po słowie w bibliotece), `<measurements>` (ocena wyniku na serwerze, `rt.force` po zmianie), `due` na kolumnie daty, `<tiles>`, `<comments>`, `<causes>` (części wspólne list z przyciskami zdarzeń w `parts.go`); kreator `<wizard>`/`<page>` (`wizard.go`, ADR 0057, zatwierdzony: jedyna treść okna przez `window` w rejestrze, kroki przełączane widocznością, nagłówek i stopka kroku jako części podmieniane osobno `renderer.part`, `closeWith`, Anuluj przy wpisanych danych najpierw pyta); przykłady `cmd/sformdemo/gallery/qms-*` w osobnej grupie `/play/`; przycisk w elemencie woła jego zdarzenie przez `data-sf-act`/`data-sf-arg`, element z kilku pól składa wartość przez `data-sf-collect`/`data-sf-part`. Dane podglądu piszemy w ASCII (`TestRandomForms`). Przewijany obszar ma stały pasek i cień przy krawędzi (ADR 0060, koniec `sform.css`): nowy obszar dopisz do listy tam, bez `scrollbar-color`/`scrollbar-width`. Kontrolki dziedzinowe (`<measurements>`, `<causes>`) mają w rejestrze `domain: "qms"`, siedzą we własnym pliku i sięgają do rdzenia tylko przez spis `sform/testdata/domain-api.txt` (`TestDomainBoundary`, ADR 0059); nowa kontrolka dziedzinowa też dostaje `domain`.
Dane formularza `*.sdata.xml` (`data.go`, `data_window.go`, ADR 0061): `<data xmlns="urn:polestorm:sform:data" at>` z `<value name>`, treść plików na końcu w `<content id>` z odsyłaczem `contentref` i `size`; kształt wartości wynika z pola Go kontrolki (wybór zapisu, wiersze, jedna wartość albo pola małymi literami), więc nowa kontrolka nie potrzebuje niczego; każdy przykład galerii ma plik `.sdata.xml` (pilnuje `TestGalleryDataRoundTrip`: dane wracają co do bajta; punkt wyjścia z podglądu: `go run ./cmd/sform data PLIK.sform.xml`); podgląd bez danych rysuje z `Preview.SampleData` (zaczepy `preview` wymyślają dane jako dokument, pkt 17), `/play/` pokazuje go w karcie „Dane”; schemat danych z formularza `DataSchema` (`data_schema.go`, test w `xsdcheck`). Wykres `<chart>` (`chart.go`, ADR 0065): kolumny jak w `<calendar>` (pierwsza etykiety, reszta serie liczb, `Number` ustawia `checkChart`), wartość jak w tabeli przez `rowsValue`; krok 1 to tabela zastępcza, zaczep `App.Chart` dopiero w kroku 3.
`<history>`, `<signature>` i zmiany wartości (`snapshot.go`, ADR 0030): nowa kontrolka, której wartość nie jest zwykłym
tekstem, daje hak `said`. Części wspólne elementów w `parts.go` (po recenzji DRY, `docs/external/code-review-dry-2026-12-23.md`): numer ze strony tylko przez `eventIndex`, zapis „zdarzenia przyjmowane” przez `r.clickable`/`partOpen`, obudowa z tytułem `partBox`, stan pól składanych `sentOpen`/`decodeSent`, wartość kontrolki `of[T]`, wiązanie `bindCtl[T]`/`bindExt[T]` (`controls.go`), pole z wierszami `boundField` i `missingField`. Zacznij od `docs/adr/README.md`,
`docs/adr/0001-scope-and-acceptance.md`, `docs/roadmap.md`, `docs/examples.md`, `docs/adr/open-questions.md`.

## Kryteria gotowości MVP (skrót ADR 0001)

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | plik sprawdzony bez programu, błąd z kodem i wierszem | testy | R |
| K2 | ten sam plik i wartości dają ten sam HTML co do bajta | testy wzorców | D |
| K3 | niezgodność programu z formularzem wykryta przy starcie | testy | R |
| K4 | o stanie decyduje program, nie strona | testy | I |
| K5 | serwer zdarzeń tylko lokalnie i z żetonem | testy | I |
| K6 | wrogie wejście bez paniki, limity, fuzzing ≥ 24 h rdzenia na fuzzer | testy, stacje | I |
| K7 | każda kontrolka w swoim obszarze | przegląd, test układu | E |
| K8 | biblioteka standardowa i moduły go*go z tagu (ADR 0067), bez cgo | `TestDependencies`, CI | I |
| K9 | karta niezgodności według QMS przechodzi wszystkie etapy bez obejść | `sformdemo` | O |
| K10 | README i dokumentacja według reguł rodziny | przegląd | O |

Po każdym kroku dopisz pomiar do `docs/testing.md` i zaktualizuj `docs/roadmap.md`.

## Ustalenia z Michałem — nie zmieniać bez niego

Pełna treść w ADR 0002–0006; oznaczenie **[U]** to ustalenie, **[P]** propozycja Claude'a do potwierdzenia.
Najważniejsze:

- format to własny XML, nie HTML; plik nie zawiera wyglądu ani wyrażeń; wymienialny odbiorca;
- sform nie zna Go: nazwy w pliku są deklaracją, program się do nich dostosowuje; jedna nazwa (`name`),
  wartość od programu w klamrach;
- element to rodzaj kontrolki, atrybut to opcja; nowe atrybuty są opt-in i nazywają funkcję albo zamiar
  wartością z nazwanej listy, nigdy wygląd;
- o stanie decyduje program; strona tylko wstawia przysłany HTML; własny skrypt, bez HTMX;
- każda kontrolka to osobny podprojekt w tym repozytorium; tabela to osobny komponent (ADR 0012);
- format nie jest związany z Go; `gosformgo` to nazwa implementacji.

## Jak pracujemy

- nowy element to nowy plik z `register(...)`; rdzeń nie wymienia elementów z nazwy (`TestCoreNamesNoElement`);
- najpierw test, potem kod; każde przyjęte wymaganie z `requirements/` ma test z `REQ:`;
- repozytorium `github.com/polestorm/gosformgo` (prywatne od 2026-12-15); commit i push tylko na prośbę
  właściciela;
- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` i nie są tu powtarzane;
- bez mierzonego porównania z konkurencją (ADR 0001 pkt 3);
- wzorce HTML w `sform/testdata` zmieniamy przez `go test ./sform -update` i przegląd różnicy;
- próba na ksefbridge tylko w osobnym katalogu roboczym gita; `main` ksefbridge nie dotykamy;
- GoGridGo (`../controls/gogridgo`) i `gosettingsgo/form` czytamy, nie zmieniamy.
