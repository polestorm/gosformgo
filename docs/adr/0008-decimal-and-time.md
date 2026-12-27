# 0008 Liczba dziesiętna i data po stronie programu

Status: **przyjęty** · 2026-12-15 (Michał: „zgoda, typ dziesiętny dla liczb i time.Time dla dat”)

Rozstrzyga sprawę otwartą „typ liczby i daty po stronie Go” (ADR 0003 pkt 8). Decyzje 1 i 2 są właściciela;
pozostałe to szczegóły wykonania zaproponowane przez Claude'a (**[P]**).

## Decyzje

1. **[U] Liczba to własny typ dziesiętny `sform.Decimal`**, nie `float64` i nie tekst: w programach rodziny
   liczby to głównie kwoty, a `float64` gubi grosze.
2. **[U] Data to `time.Time`**; wartość zerowa znaczy puste pole.
3. **[P] `Decimal`** trzyma współczynnik `int64` i liczbę miejsc po przecinku (do 18 cyfr znaczących). Działania:
   `Add`, `Sub`, `Mul`, `Quo(e, miejsca)`, `Round(miejsca)`, `Neg`, `Cmp`, `IsZero`, `Sign`, `Float64`, `String`;
   `NewDecimal(1999, 2)` i `ParseDecimal("1 234,50")`. Zaokrąglanie połówek od zera. Wynik dłuższy niż 18 cyfr
   traci końcowe miejsca po przecinku; panika jest tylko wtedy, gdy nie mieści się część całkowita, i przy
   dzieleniu przez zero. Bez zależności: tylko `math/big` w obliczeniach pośrednich.
   **Od 2026-12-27 zastąpione przez ADR 0067:** `Decimal` to typ z `godecimalgo`, do 200 cyfr, z dokładnym
   mnożeniem i sposobem zaokrąglenia w `Quo` i `Round`.
4. **[P] `Number`** ma `Value Decimal` i `Empty bool`. Pole jest puste, gdy `Empty` i wartość zero; wystarczy
   ustawić niezerową wartość, żeby ją pokazać, `Clear()` czyści pole, a zwykłe zero wymaga `Empty = false`.
5. **[P] Zapis na stronie:** `decimals` z pliku ustala liczbę miejsc przy pokazywaniu i zaokrągla to, co wpisał
   użytkownik; znak dziesiętny zależy od języka okna (przecinek m.in. dla `pl`), a odczyt przyjmuje i kropkę,
   i przecinek, i spacje grupujące. Gdy program przyjął inny zapis niż wpisany („1500,5” → „1500,50”), strona
   dostaje pole z powrotem.
6. **[P] Tekst, którego nie da się odczytać jako liczby:** wartość zostaje poprzednia, procedura `onchange` nie
   jest wołana, pole zachowuje wpisany tekst i dostaje komunikat biblioteki („Wpisz liczbę”, pierwszy wpis
   katalogu komunikatów z ADR 0005 pkt 26). Komunikat znika po poprawnej wartości; komunikatu ustawionego przez
   program biblioteka nie rusza.
7. **[P] Komórki tabeli:** pole wiersza dla `<number>` to `sform.Decimal`, dla `<date>` `time.Time`. Komórka
   nie ma stanu „puste”: zero pokazuje się jako zero. Nieczytelny tekst w komórce wraca do wartości programu
   i dostaje ten sam komunikat.
8. **[P] Wartość w klamrach** dla liczby może zwracać `sform.Decimal` (albo jak dotąd `float64`, `int`, tekst).

## Czego to nie obejmuje

- `min` i `max` nadal nie są sprawdzane przez bibliotekę.
- Język okna wybierał tylko znak dziesiętny; separator tysięcy doszedł w ADR 0024, zapis daty w `App.DateFormat`.
- `Decimal` nie ma zapisu zależnego od języka dla własnych tekstów programu (`String` daje kropkę).
