# 0049 Liczba w kolumnie bez `type`: `format` i `decimals`

Status: przyjęta [U] · 2026-12-20

## Kontekst

W przykładzie slogic „Produkty” kolumny Netto i Brutto pokazywały 12,5 zamiast 12,50: kolumna bez `type` nie mówiła
nic o liczbie, więc siatka pokazywała wartość tak, jak przyszła z bazy. Dało się to zapisać już wcześniej jako
`type="number" format="money"`, ale `type` na kolumnie wybiera edytor i czyta się jak zapowiedź edycji. Michał
zaproponował wzorzec w rodzaju `format="#.#0"`; wzorzec opisuje wygląd, a nie znaczenie (ustalenia, pkt 4),
a separator w nim nie pasuje do języka strony.

## Decyzja

1. **[U] Kolumna bez `type` przyjmuje `format="money|quantity"` i `decimals="N"`** (Michał, 2026-12-20), te same
   co `<number>` i z tym samym skutkiem: kwota ma zawsze dwa miejsca po przecinku i separator tysięcy, ilość nie ma
   zer na końcu, `decimals` podaje liczbę miejsc. Zapis liczby wynika z języka okna. Podsumowanie kolumny
   (`summary`) pokazuje się tak samo. Kolumna z `type` bierze te opcje jak dotąd z edytora.
2. **[U] Bez wzorców wyglądu** (`#,##0.00`): zostaje słownictwo znaczeń.
3. **[U] Taka kolumna wymaga liczby.** Kontrakt ma przy kolumnie `Field.Number`; program w Go dostaje przy starcie
   brak pola z opisem `Netto (number)`, gdy pole wiersza nie jest liczbą, a program bez struktury Go (ADR 0047)
   błąd, gdy `Columns` nie daje `int` ani `decimal`. Szkielet programu pisze `sform.Decimal`, podgląd daje liczby.
4. **[P] Słownik:** `format` na kolumnie ma różne reguły zależnie od `type` (kwota przy braku `type`, NIP przy
   `type="edit"`), więc `Vocabulary` i schemat podają go jako tekst; dokładne reguły sprawdza parser. Ta sama zasada
   obowiązuje odtąd każdy atrybut, który kolumna bez `type` i edytor mają z innymi regułami.

## Skutki

`numberShown`, `showsNumber`, `markNumbers` w `sform/grid.go`, `columnText` w `grid_browse.go`; wymaganie CTL-052;
galeria `40-grid-browse` pokazuje zapis bez `type`. Przykład slogic „Produkty” poprawia sesja SLOGIC we własnym
repozytorium.
