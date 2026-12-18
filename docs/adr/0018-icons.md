# 0018 Ikony podawane znaczeniem

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

Michał chce ikon w różnych elementach, np. na zakładkach „Dane” i „Kontakt”, z podawaniem znaczenia zamiast
rysunku. Plik formularza nie zawiera wyglądu (ADR 0002), więc nazwa pliku graficznego nie wchodzi w grę.

## Decyzja

1. **[U] Atrybut `icon` podaje znaczenie**: `<tab caption="Kontakt" icon="contact">`. Lista znaczeń jest zamknięta;
   nazwa spoza niej jest błędem pliku z listą dozwolonych.
2. **[U] Rysunki pochodzą z zestawu Lucide** (wydanie 1.92.0, licencja ISC, część rysunków MIT za projektem Feather;
   `NOTICE`). Leżą w `sform/assets/icons.txt`: znaczenie, nazwa w Lucide, rysunek bez zmian.
3. **[P] Na początek 56 znaczeń** (55 rysunków: `cancel` i `close` mają wspólny), a nie 128: nazwę trudno potem zmienić, a dodać nową łatwo.
   (2026-12-18: doszło `clear`, gumka `eraser` z tej samej wersji Lucide, dla „Wyczyść wybór” w oknie przeglądania listy, ADR 0013 pkt 9; Michał wybrał zostanie przy Lucide.) Nazwa to jedno
   angielskie słowo, które mówi, czego dotyczy element albo co robi, nie co widać (`delete`, nie `trash`).
4. **[P] Elementy z ikoną**: zakładka, przycisk, grupa (tylko z podpisem) i akcja w tabeli. Ikona stoi przed
   podpisem, nigdy zamiast niego, i nie ma nazwy dla czytnika ekranu. Przyciski wiersza tabeli (ADR 0012)
   biorą rysunki z tego samego zestawu.
5. **[P] Program może podmienić rysunki**: `App.Icons`, mapa znaczenie → treść elementu `svg`. Formularzy to
   nie zmienia. Nowych znaczeń tak się nie dodaje, bo plik formularza przestałby być sprawdzalny bez programu.
6. **[P] Ikona nie może przyjść od programu** (`icon="{…}"`); gdy zajdzie potrzeba, dojdzie osobno.

## Czego nie ma

- ikon w polach, drzewie, komórkach tabeli i planie miesiąca.
