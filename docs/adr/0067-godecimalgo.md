# 0067 Liczba z modułu `godecimalgo`

Status: **[U] przyjęty** (Michał, 2026-12-27: „tak, potwierdzam przejście na godecimalgo po v0.1.0”; wcześniej
zgoda na wspólny moduł liczb rodziny: „jeżeli to pomoże w spełnieniu DRY oraz zmniejszy podatność na błędy to tak,
wprowadź”). Szczegóły niżej **[P]**.

## Kontekst

Do 2026-12-27 `sform.Decimal` był własnym typem rdzenia ze współczynnikiem `int64`, czyli najwyżej 18 cyframi
(ADR 0008 pkt 3). Własny typ dziesiętny mają też `goslogicgo` (do 200 cyfr), `goeinvoicego` i `gonbpratesgo` (po 18).
Reguła slogic dzieląca 10000000000 przez 7 dawała 1428571428,5714285714, czyli 20 cyfr. Wynik nie mieścił się w polu,
a zdarzenie stawało. Każde przejście liczby między dwoma typami to miejsce na błąd, a ta sama arytmetyka istniała
w rodzinie cztery razy. Sesja SLOGIC założyła wspólny moduł `github.com/polestorm/godecimalgo`
(pakiet `decimal`, czyste Go, bez zależności). Wersja v0.1.0 ma podpisany tag i 24 h rdzenia fuzzingu na każdy
z dwóch fuzzerów, bez znalezisk.

## Decyzja

1. **[U] `sform.Decimal` to alias `decimal.Decimal`** z `godecimalgo` (od 2026-12-29 v0.1.1; wcześniej v0.1.0). Rdzeń zależy od tego jednego modułu
   rodziny, od wydanego, podpisanego tagu. To wyjątek od K8 („tylko biblioteka standardowa”), dopuszczony przez
   literę „I” ROADIE dla modułów go*go. `TestDependencies` pilnuje listy dozwolonych modułów i tego, że wersja jest
   tagiem, nie pseudo-wersją. `go.sum` leży w katalogu głównym.
2. **[P] Rdzeń importuje moduł tylko w `decimal.go`.** Zostają tam `NewDecimal` i `ParseDecimal` (przecinek,
   odstępy grupujące i limit długości to reguły formularza), a także `Rounding` z `HalfAway`, `HalfEven`
   i `Truncate`, żeby program nie musiał importować modułu.
3. **[P] Granica 200 cyfr (`MaxDigits`)** obejmuje cyfry przed kropką i po niej razem, tak jak w goslogicgo. Tekst
   dłuższy niż znak, kropka i 200 cyfr nie jest czytany. Pole przyjmuje więc każdy wynik reguły slogic. Atrybut
   `decimals` ma najwyżej tyle miejsc.
4. **[P] `Quo` i `Round` dostają sposób zaokrąglenia:** `d.Round(2, sform.HalfAway)`. `HalfAway` daje to, co
   dawny typ. To zmiana łamiąca dla programów.
5. **[P] `==` na `Decimal` się nie kompiluje** (pole `[0]func()` w module). Dawniej 1.5 i 1.50 były przez `==`
   różne bez ostrzeżenia. Teraz porównuje się przez `Equal` albo `Cmp`. Struktury z polem `Decimal` też przestają
   być porównywalne. Klucz tabeli (`sform:"key"`, ADR 0012) i drzewa (ADR 0015) i tak musi być tekstem albo
   liczbą całkowitą.
6. **[U] Wynik programu zaokrągla się do miejsc pola** (warunek Michała; decyzja 114 goslogicgo: przy wejściu
   wartości do pola). `Window.Set` zaokrągla od razu, więc `Get`, reguły i zapis w tym samym zdarzeniu widzą
   wartość pola. Dla programów w Go, które piszą wprost do `Number.Value`, robi to samo `settle` przed rysowaniem
   (zaczep `fit` wiązania). Wartość od programu zastępuje też tekst, którego nie dało się odczytać. W obu
   przypadkach `Number.Value` z większą liczbą miejsc niż pole (`decimals`, a przy `format="money"` dwa)
   zaokrągla się połówkami od zera. Program czyta potem to, co widzi użytkownik. Pole bez liczby miejsc zachowuje
   wszystkie cyfry. Komórek tabeli to nie dotyczy: pokazują zaokrąglenie, a wiersz zostaje taki, jak dał program.
7. **[P] Mnożenie jest dokładne.** Dawniej wynik dłuższy niż 18 cyfr tracił końcowe miejsca, a część całkowita
   ponad 18 cyfr kończyła się paniką. Teraz panikę daje tylko dzielenie przez zero.
8. **[P] JSON:** `Decimal` zapisuje się jako tekst (`MarshalText`). Dawniej wychodził jako `{}`.

## Skutki

- Wymaganie CTL-077, test `TestProgramResultIsRoundedToTheFieldPlaces` i `TestDecimalTakesTheDigitsOfARule`.
- `NOTICE` wymienia moduł. Moduły `cmd/sformdemo`, `xsdcheck` i `tools/schemacheck` dostają go przez `go.sum`.
- ADR 0008 pkt 3 i K8 w ADR 0001 dostają odsyłacz tutaj.
