# 0024 Znaczenie liczby: kwota i ilość

Status: kierunek przyjęty (Michał, 2026-12-16: formularz podaje zamiar, a nie wygląd), szczegóły [P]

## Kontekst

Suma `156786,55` źle się czyta, a liczba groszy zależała od tego, jaką liczbę podał program. Separator tysięcy jako
osobny atrybut byłby opisem wyglądu, sprzecznym z ADR 0002.

## Decyzja

1. **[U] `format` na `<number>` mówi, czym jest liczba**, tak jak `format="phone"` na `<edit>`. Zapis dobiera biblioteka.
   Atrybutów takich jak „separator” czy „wyrównanie” nie ma.
2. **[U] `format="money"`**: dwa miejsca po przecinku i separator tysięcy. **`format="quantity"`**: separator tysięcy
   i tyle miejsc, ile ma wartość, bez zer na końcu. Bez `format` separatora nie ma, bo liczba może być rokiem albo numerem.
3. **[U] `decimals` zostaje dostrojeniem**: to dokładność danych (do niej zaokrągla się wpisaną wartość), a nie wygląd.
   Cena jednostkowa to `format="money" decimals="4"`.
4. **[P] Ten sam zapis wszędzie**: pole, komórka, podsumowanie, filtr kolumny, komunikat o granicy.
5. **[P] Znaki wynikają z języka okna.** Spacja w zapisie jest nierozdzielająca. Przy czytaniu separator tysięcy języka
   okna jest rozpoznawany po układzie cyfr: `1,234` to po angielsku 1234, po polsku 1,234.
6. **[P] `money`, nie `currency`**: atrybut nie mówi, jaka to waluta. Podaje ją `unit`, także `{Nazwa}`, albo osobna kolumna.

## Czego to nie obejmuje

- Procentów: nie ustalono, czy 23% to w programie 23, czy 0,23.
- Kolumn listy w `<lookup>`, kolumn `<tree>` i wpisów `<calendar>`: nie mają `type`, więc nie mają też znaczenia.
- Tekstów składanych przez program (`Note.Text`): biblioteka nie daje jeszcze funkcji, która zapisze liczbę po ludzku.
