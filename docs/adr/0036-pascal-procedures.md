# 0036 Procedury formularza w Pascalu (gopasgo)

Status: **propozycja** · 2026-12-17 (Michał wybrał drogę „spisać w ADR i ustalić wspólnie z sesją PASCAL”;
kształt uzgodniony z sesją PASCAL tego samego dnia; trzy decyzje po stronie gopasgo Michał podjął tego samego dnia;
punkty 1–7 czekają na potwierdzenie przy pierwszej próbie)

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
7. **[U] Most to osobny projekt, a sform i gopasgo zostają od siebie niezależne** (decyzja Michała z 2026-12-17:
   „sform mógł działać z samym Go bez podłączania *pas, oraz *pas mógł działać sam, np. jako programy w terminalu,
   czyli to byłby osobny projekt łączący oba”). Żaden z dwóch projektów nie zależy od drugiego ani nie zna jego
   typów; sform nie ma w API niczego dla Pascala, a gopasgo niczego dla sform: most korzysta tylko z ich
   publicznego API. Gdy most będzie potrzebował w sform wiązania celu, którego pola i procedury nie są strukturą
   Go, sform dostanie ogólny mechanizm, nie pascalowy. Most to osobne repozytorium (nie moduł w gosformgo),
   zależne od wydanych, podpisanych tagów `gosformgo` i `gopasgo` (reguła „I” rodziny). Prace po v0.1.0 sform;
   gopasgo potrzebuje do tego pierwszego wydania.
8. **[U] Pliki tylko z wyznaczonego katalogu** (decyzja Michała z 2026-12-17 w sesji PASCAL: „uruchamiamy kompilator
   interpreter w jakimś katalogu i poza niego nie może wyjść, albo jako parametr”, dotyczy też mostu). Most otwiera
   jeden katalog przez `os.OpenRoot(dir).FS()` (ani `..`, ani dowiązanie nie wyjdą poza niego) i czyta z niego
   zarówno `*.pas`, jak i `*.sform.xml`; katalogiem jest katalog programu albo podany parametrem; można też podać
   `embed.FS`. Biblioteka `sform` niczego z dysku nie czyta (`Parse` dostaje `io.Reader`), więc ta zasada dotyczy
   mostu, nie sform; gopasgo opisuje to w swoim ADR 0007 pkt 2.

## Decyzje po stronie gopasgo (Michał, przekazane sesji PASCAL)

- **[U] pliki `unit` z procedurami wołanymi z Go (pkt 3), teraz** (decyzja Michała z 2026-12-17, przekazana sesji
  PASCAL): „jeśli będzie wiele form i każda będzie miała swój *.pas, to widać, że bez unit i uses się nie obejdzie”;
  także `uses` między modułami skryptu (wspólny moduł pomocniczy kilku formularzy);
  po stronie gopasgo opisuje to ich ADR 0007 (`unit … interface … implementation … initialization … finalization`,
  źródła modułów daje gospodarz funkcją nazwa→tekst, egzemplarz trzyma zmienne globalne i woła procedury
  z interfejsu modułu głównego; nazwy API sesja PASCAL poda, zanim most zacznie od nich zależeć);
- **[U] krok 2 ADR 0006 gopasgo: `property` (pkt 2), po pozostałych pracach** (decyzja Michała z 2026-12-17,
  przekazana sesji PASCAL): do tego czasu `Day.SetValue(…)` i `Day.Value`; po `property` oba zapisy działają;
- **[U] kolejność prac w gopasgo** (decyzja Michała z 2026-12-17, przekazana sesji PASCAL): rekordy i tablice
  gospodarza (pkt 2, 6), potem `unit` z wołaniem procedur z Go (pkt 3), potem daty i `Currency` (pkt 5), potem
  `property`. Pierwsza próba mostu po dwóch pierwszych krokach, na polach tekstowych i przyciskach.

## Czego nie ma

- kodu w pliku sform (`<script>`): plik nie zawiera logiki;
- selektorów w napisach (`E('.Day')`): nazwy są deklaracjami, sprawdza je kompilator skryptu;
- obiektów i klas: gopasgo ich nie ma i nie planuje.
