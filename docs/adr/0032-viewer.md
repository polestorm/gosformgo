# 0032 Podgląd pliku

Status: kierunek przyjęty (Michał, 2026-12-16), szczegóły [P]

## Kontekst

Załączniki (ADR 0014) otwierają się w nowej karcie. Przy ocenie dowodów albo przepisywaniu ze skanu plik i pola mają być widoczne
razem.

## Decyzja

1. **[U] Osobny element `<viewer>`**, a nie opcja `<files>`: twórca formularza decyduje, gdzie podgląd stoi. Z `from="Nazwa"`
   pokazuje plik z `<files>` albo `<file>`, bez `from` plik podaje program w `Viewer.File`.
2. **[U] PDF rysuje przeglądarka** w ramce na stronie (element `object`). Własny podgląd znaczyłby dużą cudzą bibliotekę albo własny
   interpreter PDF. Cena: pasek narzędzi wygląda inaczej w każdej przeglądarce i nie idzie za motywem, a program nie wie, którą
   stronę ktoś czyta. Przeglądarka bez podglądu PDF pokazuje zdanie zastępcze; przyciski „Otwórz” i „Pobierz” są zawsze.
3. **[P] Obraz pokazuje kontrolka**: dopasowany do pola, w pełnym rozmiarze z przewijaniem i z obrotem co 90°. Obrót nie zmienia pliku.
   Tekst jest w ramce `iframe` z `sandbox`. Inne pliki, także HTML, które mogą zawierać skrypt, można tylko pobrać.
   **SVG** (od 2026-12-27, na prośbę SLOGIC) pokazuje się jak obraz, w `<img>`, gdzie skrypt z pliku nie działa.
   Otwarty wprost pod swoim adresem dostaje nagłówek `Content-Security-Policy: default-src 'none'; style-src
   'unsafe-inline'; sandbox`: bez skryptu, bez zasobów z zewnątrz, w osobnym pochodzeniu. PDF tego nagłówka nie
   dostaje, bo `sandbox` zatrzymałby przeglądarkę PDF.
4. **[P] Kliknięcie nazwy na liście pokazuje plik obok.** Z Ctrl, Cmd albo Shift, a także gdy podgląd jest w zamkniętej zakładce, otwiera się
   karta jak dotąd. Na początku widać pierwszy plik; gdy pokazany plik zniknie z listy, wraca pierwszy.
5. **[P] Adres pliku ma numer, który rośnie razem ze zmianą pliku.** Zmiana innego pola nie przeładowuje podglądu, a stary adres nie
   odda innego pliku. Pliki z `Load` rozróżnia nazwa i rozmiar.

## Czego to nie obejmuje

- Zaznaczania i notatek na dokumencie, miniatur, porównywania plików, dokumentów Worda.
- Własnego rysowania PDF. Gdyby kiedyś było potrzebne, pytanie leży w `open-questions.md`.
