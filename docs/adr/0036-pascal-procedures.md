# 0036 Procedury formularza w Pascalu (gopasgo)

Status: **propozycja** · 2026-12-17 (Michał wybrał drogę „spisać w ADR i ustalić wspólnie z sesją PASCAL”;
kształt uzgodniony z sesją PASCAL tego samego dnia; trzy decyzje po stronie gopasgo czekają na Michała)

## Kontekst

Michał chce pisać program okna jak w Delphi: plik `*.sform.xml` w roli `.dfm` i kod w Pascalu w roli `.pas`,
wykonywany przez `gopasgo` (interpreter Pascala w czystym Go, bez obiektów; sesja PASCAL). Format sform nie jest
związany z Go (ADR 0002), a plik nie zawiera logiki, więc kod nie trafia do `<script>` w XML.

Stan `gopasgo` (2026-12-17, według sesji PASCAL): moduł gospodarza `pascal.NewUnit(nazwa, tekst interfejsu)`
z procedurami wiązanymi w Go (`u.Bind`), parametry skalarne i wyliczeniowe, `var`/`out`; rekordy z metodami
(ADR 0006 gopasgo, krok 1). Nie ma jeszcze: zmiennych w module gospodarza, rekordów gospodarza z metodami w Go,
wielokrotnego wołania procedur skryptu z Go, `property`, dat i `Currency`.

## Propozycja

1. **[P] Dwa pliki, jak w Delphi:** `DateForm.sform.xml` i `DateForm.pas`. Plik Pascala to `unit` bez programu
   głównego, z procedurami o nazwach z pliku sform (`procedure SaveClick;`, `procedure UnitSelect(Row: Integer);`).
2. **[P] Kontrolki po nazwie, bez obiektów, jako rekordy gospodarza.** Most buduje z kontraktu formularza tekst
   modułu gospodarza, np. `type TDateControl = record strict private FHandle: Int64; public function Value:
   string; procedure SetValue(const V: string); ... end; var Day, Moment: TDateControl;`. Treść metod daje Go
   (`u.Bind("TDateControl.Value", …)`), a uchwyt kontrolki jest polem `strict private`, którego skrypt nie widzi.
   Literówka w nazwie kontrolki albo metody to błąd kompilacji skryptu (gopasgo kompiluje przed uruchomieniem),
   czyli więcej niż sprawdzanie przy starcie w Go (ADR 0003 pkt 10). Do czasu `property` zapis to `Day.SetValue(…)`,
   odczyt `Day.Value` (funkcja bez nawiasów); po `property` `Day.Value := …`. Uwaga: `Day := Moment` kopiuje
   uchwyt, jak każde przypisanie rekordu w Delphi; zakaz można dodać później.
3. **[P] Formularz żyje dłużej niż zdarzenie:** skrypt kompiluje się raz, a każde zdarzenie woła jego procedurę
   w tym samym egzemplarzu (zmienne globalne skryptu trwają). Szkic API po stronie gopasgo: `prog.NewInstance`,
   `inst.Call(ctx, "SaveClick")`, `inst.Call(ctx, "UnitSelect", 3)`. Egzemplarz nie jest bezpieczny dla wielu
   gorutyn, ale zdarzenia jednego formularza i tak idą po kolei (jedna blokada). Limit kroków liczy się na jedno
   wywołanie.
4. **[P] Okno modalne i pytania** (`Ask`, `ShowModal`) to wywołania gospodarza, które czekają na użytkownika;
   gopasgo już to dopuszcza, a kod Go słucha `ctx.Done()`.
5. **[P] Daty i kwoty:** `TDateTime` (Double, jak w Delphi), `Now` z czasu gospodarza. Kwota `sform.Decimal`
   przechodzi jako `Currency`, gdy ma najwyżej 4 miejsca i mieści się w zakresie; utrata cyfr to błąd, nie ciche
   zaokrąglenie; większa dokładność przechodzi jako `string`. Nowego typu dziesiętnego w Pascalu nie tworzymy.
6. **[P] Wiersze tabel i drzew** później, jako tablice rekordów gospodarza (mechanizm wspólny z pkt 2).
7. **[P] Most to osobny moduł** (np. `gosformgo/pascal` z własnym `go.mod` albo osobne repozytorium), bo biblioteka
   `sform` zależy tylko od biblioteki standardowej (K8). Zależy od wydanych, podpisanych tagów `gosformgo`
   i `gopasgo` (reguła „I” rodziny). Prace po v0.1.0 sform; gopasgo potrzebuje do tego pierwszego wydania.

## Decyzje po stronie gopasgo (dla Michała, przez sesję PASCAL)

- pliki `unit` z procedurami wołanymi z Go (pkt 3) zamiast „własne moduły później”;
- krok 2 ADR 0006 gopasgo: `property` (pkt 2);
- kolejność prac w gopasgo; propozycja sesji PASCAL: rekordy i tablice gospodarza (pkt 2, 6), potem egzemplarz
  i wołanie procedur (pkt 3), potem daty i `Currency` (pkt 5), potem `property`.

## Czego nie ma

- kodu w pliku sform (`<script>`): plik nie zawiera logiki;
- selektorów w napisach (`E('.Day')`): nazwy są deklaracjami, sprawdza je kompilator skryptu;
- obiektów i klas: gopasgo ich nie ma i nie planuje.
