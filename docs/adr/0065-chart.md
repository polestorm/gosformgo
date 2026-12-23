# 0065 Wykres `<chart>`: opis w formularzu, wartości jak w tabeli, rysunek od programu

Status: **[U] `<chart>` przyjęty** (Michał, 2026-12-23: „`<chart>` zgoda, chciałbym, żeby też przyjmowało dane
z `*.sdata.xml` (jak pozostałe kontrolki w Studio) i żeby potrafiło to też grid”); szczegóły niżej **[P]**.
Krok 1 wdrożony 2026-12-23 (Michał: „tak” na krok 1, `source` później).

## Kontekst

QMS.Studio potrzebuje wykresów w raportach i na pulpitach: trend wskaźnika, słupki z podziałem na okresy, karta
kontrolna z granicami (ADR 0056, „Dalej”; ADR 0064, „Potem: kontrolki raportowe”). Wykres tylko pokazuje dane, nie
służy do wpisywania. W rodzinie jest `controls/gochartgo` (Trend, BarsLine, Benford dla xml.pro, wynik SVG), ale
bez tagu i na zależności spoza rodziny (`go-analyze/charts`, `freetype`, `x/image`), więc rdzeń sform nie może od
niego zależeć (zasada „I”, ADR 0001 K8).

## Decyzje

1. **[U] Element `<chart>`** opisuje wykres: co pokazać i z jakich pól, bez wyglądu (kolory, rozmiar czcionek,
   położenie legendy daje rysujący). **[P]** Atrybuty:
   - `name`, `caption` jak w innych kontrolkach;
   - `kind` z nazwanej listy: `bars` (słupki), `line` (linia), `trend` (słupki z linią trendu), `control` (karta
     kontrolna: punkty, linia środkowa i granice);
   - dzieci `<column field caption format decimals>`: pierwsza kolumna daje etykiety osi poziomej (okres, data,
     nazwa), każda następna to jedna seria liczb; `format` i `decimals` jak w kolumnie tabeli (ADR 0024);
   - dla `kind="control"`: jedna seria oraz `center`, `lower`, `upper` (stałe albo w klamrach od programu, ADR 0043);
     punkt poza granicami wyróżnia się sam, z porównania z nimi.

   Przy wdrożeniu (krok 1) zamiast atrybutu `category` i dzieci `<series>` są kolumny jak w `<calendar>`: nazwa pola
   w kolumnie należy do wiersza (to samo, co robi parser dla tabeli), a atrybut `category` na `<chart>` byłby nazwą
   pola formularza. Z tego samego powodu odpadł atrybut `flag`: granice wystarczą, żeby wskazać punkt.
2. **[U] Wartości z `*.sdata.xml`, jak w pozostałych kontrolkach.** **[P]** Wartość wykresu ma ten sam kształt co
   wartość `<grid>`: wiersze `<row>` z polami `<field name>` (ADR 0061). Nie powstaje nowy zapis w schemacie danych,
   `DataSchema` opisuje wykres tak jak tabelę, a STUDIO wypełnia go tym samym edytorem wierszy. W programie pole Go
   to wycinek struktur (`[]R`), tak jak dane tabeli; nazwy pól wiersza wskazują kolumny wykresu (`sform.Chart[R]`).
3. **[U] Tabela też to potrafi**: Michał miał na myśli, że `<grid>` przyjmuje wartości z `*.sdata.xml` (2026-12-23).
   To już działa od kroku 1 ADR 0061: wartość tabeli to wiersze `<row>` z polami, w tym pola złożone (wybór zapisu
   w kolumnie), a dane wracają co do bajta (`TestGalleryDataRoundTrip`, przykłady `40-grid-browse`
   i `41-grid-edit`). Wykres dostaje ten sam zapis, więc nic tu nie dochodzi.
   **[P] Do oceny (Michał: „wart oceny”): wykres z wierszy tabeli.** `<chart source="Invoices">` wskazuje tabelę
   mechanizmem `refs`/`refTo` (jak `<viewer>`, ADR 0032). Wtedy wykres nie ma własnej wartości w danych: jedna
   wartość w `*.sdata.xml` zasila tabelę i wykres, więc obraz nie rozjedzie się z liczbami. Wykres bierze wiersze,
   które tabela pokazuje: po filtrze, w jej kolejności, a zmiana w tabeli przerysowuje wykres po stronie programu.
   Koszt: zależność między dwiema kontrolkami (kolejność odświeżania, tabela stronicowana pokazuje tylko stronę, więc
   wykres musiałby brać wszystkie wiersze po filtrze, a to przy `Source` z bazy znaczy osobne zapytanie). Bez `source`
   to samo osiąga program, który podaje te same wiersze obu polom.
4. **[P] Rysunek daje program przez zaczep `App.Chart`** (`func(ChartSpec) ([]byte, error)`, wynik SVG), tak jak
   konwerter Markdown (ADR 0021). `ChartSpec` niesie rodzaj, tytuł, kategorie, serie z wartościami i granice;
   wywołujący nie widzi drzewa formularza. Adapter do gochartgo to osobny moduł opt-in (`gosformgo/chart`), gdy
   gochartgo dostanie podpisany tag; karta kontrolna to nowy wykres po stronie gochartgo.
5. **[P] Bez zaczepu wykres pokazuje tabelę** z tymi samymi danymi (kategoria i serie jako kolumny, tylko do odczytu).
   Tak samo rysuje go odbiorca tekstowy (ADR 0035). Formularz działa więc w każdym programie i w podglądzie STUDIO,
   także bez modułu wykresów.
6. **[P] Wydruk** (ADR 0064): ten sam SVG co na ekranie, bez osobnej ścieżki.
7. **[P] Podgląd** (`Preview`, ADR 0017, pkt 17 ADR 0061): zaczep `preview` wymyśla kilka wierszy, więc
   `Preview.SampleData` daje od razu wykres z danymi, a w galerii powstaje przykład z plikiem `.sdata.xml`.

## Kroki

1. `<chart>` w rdzeniu: rejestr, opis po angielsku, schemat, wartość jak w tabeli, tabela zastępcza, odbiorca
   tekstowy, przykład w galerii, wymagania i testy. **Wykonany 2026-12-23**: `sform/chart.go`, `Chart[R]`,
   przykład `44-chart`, CTL-069 (`TestChartShowsTable`, `TestChartData`, `TestChartChecks`), reguły w schemacie
   XSD 1.1 z przypadkami w `xsdcheck`.
2. `source` wskazujący `<grid>`, jeśli Michał go przyjmie (pkt 3).
3. Zaczep `App.Chart` i prosty rysunek w `cmd/sformdemo`, żeby wykres było widać na `/play/`.
4. Moduł `gosformgo/chart` na gochartgo (po podpisanym tagu gochartgo).

## Do ustalenia

1. Czy przyjąć `source` (pkt 3, wykres z wierszy tabeli).
2. Czy zamiast tabeli zastępczej (pkt 5) rdzeń ma mieć własny prosty rysunek SVG (słupki i linia, tylko biblioteka
   standardowa). To więcej kodu w rdzeniu, ale wykres widać wszędzie bez modułu.
3. Lista `kind`: czy na start wystarczą `bars`, `line`, `trend`, `control`.
