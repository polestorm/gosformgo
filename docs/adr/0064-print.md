# 0064 Wydruk: trzeci odbiorca formularza i PDF przez gopdfgo jako moduł opt-out (propozycja)

Status: **propozycja [P]** · 2026-12-22. Zlecenie Michała: „Zaproponuj [wydruk]. Żeby np. można było wykorzystać nasz
*pdf (kompilować opcjonalnie, żeby było jako opt-out); jak by to wyglądało w programach, jaka kontrolka lub feature
(printable="yes"? output="print"?)”. Potem kontrolki raportowe (do oglądania, nie do wprowadzania).

## Kontekst

QMS.Studio potrzebuje wydruku każdego zapisu (ADR 0010 i 0029 tam): „karta” (jeden zapis), „arkusz” (wiele zapisów
jako wiersze, odpowiednik papierowego rejestru) i „pusty formularz” (z numerem i wydaniem, do wypełnienia na hali),
do PDF z nagłówkiem (numer, wersja, stan, podpisy). Sform nie ma dziś żadnego kanału wydruku. Ma za to dwóch
odbiorców z jednym układem (`arrange.go`): HTML i tekst (ADR 0035), więc wydruk jest trzecim odbiorcą, a nie
osobnym mechanizmem.

`gopdfgo` (`htmlpdf.Render`) drukuje HTML + CSS do PDF w czystym Go, ten sam wejściowy plik daje ten sam PDF co do
bajta, obsługuje `@page`, marginesy, nagłówki i stopki stron, „strona X z Y”, PDF/A i PDF/UA. Fontów nie czyta sam:
podaje je wywołujący.

## Propozycja

### 1. Wydruk to odbiorca, nie atrybut

Każdy formularz da się wydrukować bez żadnego atrybutu: biblioteka rysuje go trzecim odbiorcą, **HTML do druku**
(strony A4, CSS Paged Media), z tego samego układu co ekran. Kontrolki nie drukują się jako pola do wpisania, tylko
jako wartość: pole tekstowe to podpis i tekst, wybór to podpis pozycji, `<check>` to „tak/nie”, tabela to tabela
ze wszystkimi wierszami, `<signature>` to kto, kiedy i w jakim znaczeniu, `<history>` to lista zmian. Przyciski, menu,
paski narzędzi i stopka kreatora nie drukują się wcale.

Każdy element daje zaczep `drawPrint` w rejestrze (jak `drawText`, ADR 0035), a test pilnuje, że ma go każdy element
(`TestPrintDrawsEveryElement`). Wzorce wydruku całej galerii leżą w `sform/testdata/print` (K2: ten sam plik
i wartości dają ten sam HTML do druku).

Dlatego **bez `printable="yes"`**: drukowalność jest cechą rodzaju kontrolki (rejestr), a nie opcją w pliku.
Atrybut `output="print"` też odpada, bo kanał wybiera program w chwili wydruku, a nie plik.

### 2. Jeden atrybut w pliku: `print`

Opt-in, tylko gdy domyślne zachowanie nie pasuje, z wartością z listy (zamiar, nie wygląd):

| Wartość | Znaczenie | Przykład |
|---|---|---|
| `hide` | na ekranie tak, na wydruku nie | pole pomocnicze, filtr listy, podgląd pliku |
| `only` | tylko na wydruku | miejsce na podpis odręczny, pouczenie na pustym formularzu |

Dziedziczony w dół przez kontenery (ADR 0034, tryb `down`), więc `print="hide"` na grupie chowa całą grupę.

### 3. Trzy tryby wydruku (QMS.Studio: card, blank, sheet)

| Tryb | Co drukuje | Skąd dane |
|---|---|---|
| `card` (domyślny) | wartości okna | stan okna |
| `blank` | formularz bez wartości, z miejscem do wpisania (linie, kratki wyboru, puste wiersze tabeli) | żadne |
| `sheet` | wiele zapisów tego samego formularza jako wiersze jednej tabeli | lista dokumentów danych (`[]*Data`, ADR 0061) |

`sheet` korzysta z danych w XML: program podaje zapisy jako dokumenty danych, a biblioteka składa z nich arkusz;
kolumny to kontrolki z wartością w kolejności pliku, `print="hide"` je pomija.

### 4. Jak to wygląda w programie

W pliku formularza: czynność standardowa (ADR 0041), bez kodu w programie.

```xml
<toolbar>
  <tool caption="Drukuj" icon="print" type="print"/>
  <tool caption="Pusty formularz" icon="print" type="printblank"/>
</toolbar>
<note print="only">Wypełnić długopisem. Poprawki skreślać jedną linią z podpisem i datą.</note>
```

W Go, gdy program chce sam (np. wydruk do archiwum albo arkusz z bazy):

```go
doc, err := w.Print(sform.PrintOptions{
    Mode:      sform.PrintCard,              // PrintCard, PrintBlank, PrintSheet
    Title:     "Karta niezgodności NC/2026/014",
    Reference: "F-31 wyd. 3",                // w nagłówku każdej strony
    Marks:     []string{"Kopia niekontrolowana"},
    Footer:    "Wydrukował: Jan Nowak, 2026-12-22 14:05",
})
// doc.HTML zawsze; doc.PDF, gdy program włączył PDF (pkt 5)
```

Czynność `type="print"` woła to samo z danymi z `App` (`App.PrintHeader func(w *Window) PrintOptions`, żeby numer
i wydanie formularza oraz osoba szły z programu) i wysyła wynik do przeglądarki: PDF do nowej karty, a bez PDF
stronę HTML do druku, którą przeglądarka drukuje sama (Ctrl+P). Odbiorca tekstowy dostaje ten sam wydruk jako tekst.

Nagłówek i stopka strony to marginesy `@page` (gopdfgo i przeglądarki je znają): tytuł, numer i wydanie formularza,
„strona X z Y”, oznaczenia, kto i kiedy drukował. Wygląd (fonty, kolory, logo) daje motyw (ADR 0052), nie plik.

### 5. PDF: moduł `gosformgo/pdf`, w programach domyślnie włączony (opt-out)

Rdzeń zostaje przy bibliotece standardowej (K8): rysuje HTML do druku i ma zaczep `App.PDF func(html []byte)
([]byte, error)`, jak `App.Markdown`. Zaczep wypełnia **osobny moduł `gosformgo/pdf`** (własny `go.mod`, jak
`xsdcheck`), zależny od `gopdfgo` tylko w wydanym, podpisanym tagu (reguła „I” rodziny):

```go
import sformpdf "github.com/polestorm/gosformgo/pdf"

sformpdf.Use(app)                          // fonty wbudowane w moduł
sformpdf.Use(app, sformpdf.Fonts(myFonts)) // albo własne
```

**Opt-out** dotyczy programów, nie biblioteki: szablon programu (`cmd/sformdemo`, przykłady, generator STUDIO)
włącza PDF w osobnym pliku

```go
//go:build !nopdf

package main

import sformpdf "github.com/polestorm/gosformgo/pdf"

func init() { enablePDF = sformpdf.Use }
```

więc zwykłe `go build` daje program z PDF, a `go build -tags nopdf` program bez gopdfgo (mniejsza binarka, wydruk
jako HTML do druku przez przeglądarkę). Biblioteka `sform` niczego nie importuje, więc program, który nie chce PDF,
nie musi nic wyłączać.

Moduł wbudowuje jeden font z polskimi znakami na licencji pozwalającej na osadzanie (wpis w `NOTICE`); program
może podać własne. PDF/A-2b jako opcja (`sformpdf.Archive()`), bo zapisy QMS idą do archiwum.

### 5a. Co drukuje QMS.Studio: cały zapis i wybrane części

Z dokumentów QMS.Studio (ADR 0010 tam, `scope-modules.md` pkt 0) wynikają dwa różne rodzaje wydruku:

1. **Cały zapis, zwykle bez klikania.** Kopią zapisu i dokumentu jest PDF: powstaje sam przy podpisie, przy wydaniu
   dokumentu i do archiwum, a jego hash trafia do ścieżki audytu; użytkownik drukuje go też ręcznie albo wysyła e-mailem.
   To dotyczy **każdego formularza zapisu** i woła go program (`Window.Print` w `onsign`), nie przycisk na stronie.
   Wymóg QMS: kopię da się odtworzyć co do bajta z tej samej wersji zapisu i programu, więc odbiorca wydruku musi być
   deterministyczny (K2) i gopdfgo też jest.
2. **Wybrane części strony**: listy („każdy zapis i lista do PDF i CSV”), zestawienia, wskaźniki, protokół przeglądu
   zarządzania. Tu pasuje wzór z xml.pro (niżej).

**Wzór z xml.pro** (`@pdfExport` w templ i `internal/server/pdfexport.js`): owija dowolną sekcję strony, dokłada przy
niej ikonę PDF, a kliknięcie oddaje plik PDF z samej tej sekcji (z nazwą z szablonu `%pagetitle% %date%`, za oknem
„trwa…”). Serwer w chwili rysowania strony odkłada HTML sekcji do magazynu z żetonem (12 h), a PDF robi z niego
headless Chrome. Używane przy raportach: statystyki, protokoły, porównania, listy źródeł; nie przy formularzach do
wpisywania.

**W sform** to samo, prościej: słowo `print` w atrybucie `tools` (ADR 0048, lista narzędzi, dziedziczona w dół)
na kontenerze, tabeli albo kontrolce raportowej:

```xml
<grid name="OpenCapas" tools="print"> … </grid>
<group caption="Wskaźniki miesiąca" tools="print"> … </group>
```

Przy elemencie pojawia się ikona drukarki; kliknięcie drukuje **tylko ten element i to, co w nim**, tym samym
odbiorcą wydruku (`card`, a tabela ze wszystkimi wierszami, nie tylko z bieżącej strony listy). Magazynu z żetonem nie
trzeba: stan okna i tak trzyma serwer (K4), więc wydruk powstaje z bieżących wartości w chwili kliknięcia. Bez modułu
PDF ta sama ikona otwiera stronę HTML do druku. Nazwa pliku: tytuł elementu, nazwa okna i data.

Podsumowanie: **cały formularz** drukuje się bez żadnego atrybutu (przycisk `type="print"` albo program),
**wybrane elementy** dostają `tools="print"`.

### 5b. Puste pola na wydruku wypełnionego zapisu

**[U] Pokazywane** (Michał, 2026-12-23: „B (A jako opcja, ale może być po prostu opcją w kodzie lub ustawieniach,
żebyśmy mogli kiedyś ją włączyć) a w samym programie może być arbitralnie B”). W trybie `card` pole bez wartości stoi
na wydruku z podpisem i kreską („—”), więc każda kopia formularza ma ten sam układ, a brak wartości widać wprost
(audytor odróżnia „nie wpisano” od „nie było pola”). Pominięcie pustych pól (wariant z ADR 0029 pkt 3 w QMS.Studio)
zostaje **tylko jako opcja w kodzie**: pole `PrintOptions.SkipEmpty` (domyślnie `false`), bez atrybutu w pliku
formularza i bez przełącznika dla użytkownika; programy, np. QMS.Studio, drukują z pustymi polami. Tryb `blank`
zawsze pokazuje wszystkie pola z miejscem do wpisania.

### 6. Kolejność

1. Odbiorca „HTML do druku” w rdzeniu: zaczep `drawPrint` dla każdego elementu, tryb `card`, wzorce galerii.
   Od razu działa w przeglądarce (Ctrl+P na stronie wydruku).
2. Czynność `type="print"`, `Window.Print`, `App.PrintHeader`, atrybut `print`, narzędzie `tools="print"` na elemencie.
3. Moduł `gosformgo/pdf` na gopdfgo `v0.2.0` (podpisany tag na `a6f8907`, wydany 2026-12-22 na prośbę SFORM; podpis
   sprawdzony `git tag -v`).
4. Tryby `blank` i `sheet`.
5. Kontrolki raportowe (niżej).

## Potem: kontrolki raportowe (do oglądania)

Gdy wydruk będzie działał, ten sam odbiorca obsłuży kontrolki, które tylko pokazują dane, na ekranie i na papierze
(osobny ADR). Kandydaci z potrzeb QMS.Studio (RPT, MRV, przeglądy, rejestry):

- **zestawienie** (`<report>`?): tabela tylko do odczytu z grupowaniem, sumami pośrednimi i podziałem na strony
  (nagłówek tabeli powtarzany na każdej stronie), dane od programu przez `Query` jak w `<grid>`;
- **wykres** (`<chart>`): trend, słupki, karta kontrolna z granicami; rysunek SVG od programu (gochartgo), który
  drukuje się tak samo jak na ekranie;
- **macierz z danych** (osoby × szkolenia, obiekty × miesiące): kolumny tworzone w czasie działania (luka A z ADR 0054);
- **wskaźniki** (`<tiles>` już jest) w wersji do druku.

## Do ustalenia

1. ~~Puste pola w trybie `card`~~ Rozstrzygnięte (niżej, „Puste pola”).
2. Nazwy: `print="hide|only"`, `type="print"`/`"printblank"`, `PrintOptions`.
3. Który font wbudować w `gosformgo/pdf` i czy PDF/A ma być domyślny.
4. Czy `sheet` dostaje dane jako `[]*Data` czy przez `Query` jak `<grid>` (dla tysięcy zapisów z bazy).
