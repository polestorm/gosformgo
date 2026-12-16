# 0031 Macierz

Status: kontrolka przyjęta (Michał, 2026-12-16), szczegóły [P]

## Kontekst

Ocena ryzyka, priorytetu albo wagi niezgodności bierze się z dwóch skal naraz, np. prawdopodobieństwa i skutku. Dwie osobne
listy nie pokazują, co z takiej pary wynika, a procedura zwykle podaje to właśnie jako kolorową siatkę.

## Decyzja

1. **[P] Element `<matrix>`**, w programie `sform.Matrix` z polami `Row` i `Column`. Wybór jednego pola ustawia obie wartości.
2. **[P] Skale mają własne węzły**: `<columns label>` i `<rows label>`, w nich stopnie `<step value label hint>`. Inaczej niż
   w `<choice>` czy `<checklist>` węzeł grupujący coś tu znaczy: niesie nazwę skali. Kolejność stopni jest kolejnością z pliku.
   (`<row>` i `<column>` są zajęte: układ i tabela.)
3. **[P] Co wynika z pary, opisuje plik**: `<level value label tone>` nazywa poziom i jego znaczenie, a `levels` na stopniu wiersza
   podaje poziomy kolejnych kolumn. Liczba poziomów musi się zgadzać z liczbą kolumn. Bez `<level>` macierz tylko zbiera parę.
4. **[P] Poziom wylicza biblioteka** (`Matrix.Level()`), program nie powtarza tabeli u siebie i nie trzyma go jako osobnej wartości.
5. **[P] Znaczenia nie niesie sam kolor**: pole ma nazwę poziomu, wybrane pole ptaszek, a pod siatką stoi całe zdanie, np. „Duże
   (Prawdopodobieństwo: Częste, Skutek: Poważny)”. Ten sam tekst czyta czytnik ekranu i trafia do historii zmian.
6. **[P] Klawiatura**: strzałki chodzą po siatce w obu kierunkach, Delete i × cofają wybór.

## Czego to nie obejmuje

- Macierzy ustalanej przez program (np. z konfiguracji firmy): na razie siatka jest w pliku formularza.
- Pokazania wielu ryzyk naraz na jednej siatce: to wykres, nie pole.
