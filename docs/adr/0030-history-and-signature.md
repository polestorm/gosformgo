# 0030 Historia zapisu, zmiany wartości i podpis

Status: kierunek przyjęty (Michał, 2026-12-16), szczegóły [P]

## Kontekst

Zapis jakości ma mieć ślad: kto, kiedy i co zmienił, z wartością przed i po, oraz podpis pod decyzją. Karta niezgodności
miała tabelę z trzema kolumnami i okno z hasłem, po którym nie zostawał widoczny podpis. Program musiałby sam porównywać
pola i tłumaczyć je na słowa, które zna użytkownik, a biblioteka te słowa już ma.

## Decyzja: zmiany

1. **[P] `Window.Snapshot()` zapamiętuje wartości formularza, a `Window.Changes(migawka)` mówi, co się zmieniło**: etykieta
   pola, wartość przed i po, tak jak widzi je użytkownik („Waga: Mała → Duża”). Porównuje się wartości programu, więc zmiana
   języka okna ani nazwy pozycji nie jest zmianą.
2. **[P] Z tekstu wielowierszowego, tabeli, listy plików i listy kontrolnej zostają tylko różne wiersze.** Zmieniony wiersz
   tabeli widać jako stary i nowy.
3. **[P] Kontrolka ukryta też się liczy**, bo jej wartość zostaje w programie. Hasła nigdy nie ma w migawce.

## Decyzja: historia

4. **[P] `<history>` z polem `sform.History`**: wpis ma czas, osobę, opis, powód, znaczenie i listę zmian. Program dopisuje na
   końcu, a strona pokazuje najnowsze na górze, dzień po dniu; widać 20 ostatnich, starsze są zwinięte.

## Decyzja: podpis

5. **[P] `<signature>` to miejsce na jeden podpis**: oświadczenie (`meaning`), osoba, stanowisko i czas. Oświadczenie zostaje
   w podpisie takie, jakie było przy podpisywaniu.
6. **[P] Osobę sprawdza program** w procedurze `onsign`, na przykład oknem z hasłem, i woła `Sign`. Biblioteka najpierw
   sprawdza pola, tak jak przy przycisku domyślnym; brak innego podpisu nie przeszkadza.
7. **[P] `covers` wymienia części formularza, pod którymi stoi podpis.** Gdy ich treść się zmieni, podpis jest nieważny,
   strona mówi, co zmieniono, i pozwala podpisać ponownie. Po powrocie tej samej treści znowu jest ważny. Bez `covers` podpis
   stwierdza tylko samo oświadczenie.
8. **[P] Tabeli ze źródłem podpis nie obejmie**: formularz ma tylko jej stronę, więc `Sign` zgłasza błąd, zamiast pominąć
   resztę.

## Czego to nie obejmuje

- Podpisu elektronicznego w rozumieniu przepisów i zgodności z 21 CFR Part 11. Tożsamość, zapis, ochrona przed zmianą
  i kopia treści należą do programu.
- Podpisu odręcznego na ekranie.
- Treści plików: porównuje się nazwę i rozmiar. Drzewa i planu miesiąca nie ma w migawce.
