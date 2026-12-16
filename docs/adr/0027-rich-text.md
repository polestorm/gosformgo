# 0027 Pisanie w gotowym tekście

Status: kierunek przyjęty (Michał, 2026-12-16), prototyp, szczegóły [P]

## Kontekst

Pole z ADR 0025 pokazuje źródło markdown, a podgląd tylko do czytania. Formatowanie w podglądzie wymagałoby tabeli
położeń kursora w źródle i w wyniku, uzgadnianej po każdej zmianie.

## Decyzja

1. **[U] Druga kontrolka obok obecnej**: domyślnie widać sformatowany tekst, a źródło (i jego edycja) jest na życzenie.
   Obecne pole zostaje bez zmian.
2. **[P] Edytor wybiera program** (`App.RichText`, domyślnie wyłączone), a nie plik. `format="markdown"` mówi, jaki to
   tekst, i w obu przypadkach program dostaje markdown.
3. **[P] Prawdą jest dokument, a nie źródło.** Strona trzyma listę bloków i znaków z wyróżnieniami, klawisze zmieniają ją,
   a widok jest z niej rysowany. Dzięki temu tabela położeń nie jest potrzebna, zachowanie nie zależy od przeglądarki,
   a Cofnij to poprzednia lista.
4. **[P] Zamiana w obie strony jest tylko w Go** (`internal/mdedit`, bez zależności od sform, kandydat na osobną
   bibliotekę). Strona dostaje i odsyła dokument.
5. **[P] Nietknięty blok wraca co do znaku**, bo niesie swoje źródło. Zmieniona lista zapisuje się w całości. Zmieniony
   blok zapisuje się jednolicie: `**`, `*`, `~~`, `-`, `#`.
6. **[P] Czego edytor nie umie, tego nie rusza**: tabela, cytat, blok kodu z samego wcięcia, HTML, przypis, obraz, odnośnik z definicją
   i akapit dłuższy niż 20 000 znaków to ramka, którą można przenieść przez źródło albo usunąć dwoma naciśnięciami.
7. **[P] Zapis jest sprawdzany odczytem.** Gdy żaden sposób zapisu nie oddaje zbitki wyróżnień, przepada wyróżnienie,
   nigdy tekst.
8. **[P] Skróty przy pisaniu**: `- `, `1. `, `[] ` i `# ` na początku akapitu; Tab i Shift+Tab zmieniają poziom listy,
   a poza listą przechodzą do sąsiedniego pola.
9. **[U] Zaznaczenie kilku wierszy i „Kod” daje jeden blok** (Michał, 2026-12-16), a w jednym wierszu zwykłe wyróżnienie.
   [P] W bloku nie ma wyróżnień, Enter powtarza wcięcie, Tab wcina, a Enter w pustym ostatnim wierszu wychodzi. Opis po
   znakach płotu (język) zostaje; zmienia się go w źródle. Blok zaczyna też ```` ```go ```` i Enter.
10. **[U] Odmowa ma powód** (Michał, 2026-12-16): gdy przycisk nic nie może zrobić, edytor mówi dlaczego i podświetla ramkę,
    która przeszkadza. [P] Powód stoi na dolnej krawędzi pola, żeby tekst nie skakał, i znika przy następnym ruchu.

## Czego prototyp nie obejmuje

- Zakładania odnośników i cytatu, bloku kodu wewnątrz punktu listy oraz formatowania przy wklejaniu z Worda i stron (wchodzi sam tekst).
- Przeciągania tekstu myszą, przeniesienia kursora przy przejściu do źródła, klawiatur ekranowych (niesprawdzone).
- Dwie listy tego samego rodzaju rozdzielone tylko pustym akapitem łączą się po zapisie w jedną, a pustego zadania
  markdown nie zna.

## Co rozstrzygnie o dalszym ciągu

Ocena Michała, czy klawisze zachowują się pewnie. Safari nie jest warunkiem; główni odbiorcy to prawdopodobnie
użytkownicy Windows. Jeśli próba wypadnie źle, zostaje pole z ADR 0025.
