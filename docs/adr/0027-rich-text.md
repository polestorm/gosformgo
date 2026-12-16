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
11. **[U] Wklejanie z Worda, arkusza i stron zachowuje budowę** (Michał, 2026-12-16): nagłówki (głębsze niż 6 jako 6), listy
    z poziomami, wyróżnienia, odnośniki `http`, `https` i `mailto`, tabele. Kolory, kroje i podkreślenia znikają bez
    komunikatu, a o pominiętych obrazkach i komentarzach oraz zmienionej numeracji edytor mówi w miejscu z pkt 10. Reguły są te
    same co w `godocxgo`, kod nie: schowek niesie HTML, a nie DOCX. Ctrl+Shift+V wkleja sam tekst.
    [P] HTML czyta skrypt (`richpaste.js`) w dokumencie, który nie uruchamia skryptów; na stronę trafiają tylko bloki
    edytora. Tabela to osobny rodzaj bloku (`table`), bo na markdown zamienia ją Go (pkt 4); po odczycie ze źródła jest
    ramką jak każda inna. Tabela z jednym polem albo z tabelą w środku to układ strony i zostaje z niej treść. Tekst usunięty
    w zmianach śledzonych Worda nie wchodzi.
12. **[U] Biblioteka edytora, gdy powstanie, nazwie się `gomdeditgo`** (Michał, 2026-12-16).
13. **[U] Odnośniki zakłada się w okienku** (Michał, 2026-12-16): przycisk albo Ctrl+K, pola „Tekst” i „Adres”, na istniejącym
    odnośniku także „Usuń”. Adres wklejony na zaznaczony tekst robi z niego odnośnik. [P] Bez zaznaczenia bierze słowo
    pod kursorem, a w odnośniku cały odnośnik. Brakujące `https://` i `mailto:` edytor dopisuje; przyjmuje tylko `http`,
    `https` i `mailto`, a przy innych podaje powód. Adres względny ze źródła zostaje, dopóki nikt go nie zmieni, a tytuł
    odnośnika zostaje zawsze. Odnośnik nie wychodzi poza jeden akapit.
14. **[U] Bloki rozpoznaje algorytm ze specyfikacji CommonMark** (Michał, 2026-12-16), zamiast reguł zgadujących koniec
    listy. [P] Dwa kroki: `blocks.go` czyta wiersz po wierszu z listą otwartych bloków i daje drzewo z zakresami wierszy,
    a `parse.go` rozstrzyga, co z tego edytor umie zmieniać. Niezmieniane zostają też bloki, które da się przeczytać, ale
    których sąsiedztwa nie dałoby się zapisać: lista przed wciętym blokiem, dwie listy rozdzielone tylko zmianą znaku,
    akapit tuż nad tabelą. Definicji przypisu nie rozwijamy, bo nie każdy czytający ją zna. Dokument zagnieżdżony głębiej
    niż 100 poziomów zostaje w całości nietknięty.

## Czego prototyp nie obejmuje

- Zakładania cytatu, bloku kodu wewnątrz punktu listy, wklejania obrazków i upuszczania plików DOCX.
- Kolorowania bloków kodu (odłożone, rzadka potrzeba; kolory podłączałby program, jak konwerter).
- Przeciągania tekstu myszą, przeniesienia kursora przy przejściu do źródła, klawiatur ekranowych (niesprawdzone).
- Dwie listy tego samego rodzaju rozdzielone tylko pustym akapitem łączą się po zapisie w jedną, a pustego zadania
  markdown nie zna.

## Co rozstrzygnie o dalszym ciągu

Ocena Michała, czy klawisze zachowują się pewnie. Safari nie jest warunkiem; główni odbiorcy to prawdopodobnie
użytkownicy Windows. Jeśli próba wypadnie źle, zostaje pole z ADR 0025.
