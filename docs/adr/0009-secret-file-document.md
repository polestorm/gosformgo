# 0009 Hasło, wybór pliku i dłuższy tekst

Status: **propozycja wykonana w prototypie** · 2026-12-15 (krok 3 planu z ADR 0001; szczegóły zaproponował
Claude, właściciel ich jeszcze nie potwierdził)

Trzy z pięciu rzeczy, których potrzebują ekrany ustawień i certyfikatu ksefbridge. Przejścia między
formularzami i postęp długiej operacji czekają na decyzję (`open-questions.md`).

## Decyzje

1. **[P] Hasło to opcja pola `edit`:** `<edit secret="true">`, nie osobny element (ADR 0004: opcja, która
   zmienia zachowanie, jest atrybutem). Po stronie programu zwykły `sform.Edit`.
2. **[P] Hasło nie wraca na stronę.** Odbiorca nigdy nie wypisuje wartości takiego pola; gdy program jakąś ma,
   pole dostaje znacznik i kropki w podpowiedzi. Strona nie przysyła pustego pola ze znacznikiem, więc podmiana
   elementu niczego nie kasuje; gdy użytkownik ruszy pole, liczy się to, co wpisał (także pusty tekst).
3. **[P] Wybór pliku to element `<file>`** z opcjonalnym `accept="crt,cer,pem"` (rozszerzenia bez kropek).
   Po stronie programu `sform.File` z polami `Name` (sama nazwa, bez ścieżki) i `Data` oraz `Clear()` i `Empty()`.
4. **[P] Plik idzie do programu od razu po wybraniu**, w tym samym żądaniu co zdarzenie zmiany, i woła
   `onchange`. Biblioteka niczego nie zapisuje na dysk. Limit to `sform.MaxUpload` (32 MiB).
5. **[P] Listę rozszerzeń sprawdza program**, nie tylko okno wyboru przeglądarki: plik innego typu nie jest
   przyjmowany, a kontrolka dostaje komunikat biblioteki. Kontrolka ukryta, wyłączona albo tylko do odczytu
   pliku nie przyjmie. `<file>` nie może stać w kolumnie tabeli.
6. **[P] Dłuższy tekst to `<note as="document">`:** zachowuje podział na wiersze i wcięcia (wspólne wcięcie
   z pliku formularza jest zdejmowane), przewija się w swoim polu i jest osiągalny z klawiatury. Treść może
   podać program (`Note.Text`). Bez znaczników: to tekst, nie HTML.
7. **[P] Skrypt strony ma fragmenty elementów**, tak jak arkusz: rdzeń udostępnia `window.sform` (`send`,
   punkty zaczepienia `values` i `applied`), a tabela i plik mają własne pliki. Zamyka to wyjątek od K7.

## Czego to nie obejmuje

- Nie ma paska postępu wysyłania pliku ani wyboru wielu plików.
- `<note as="document">` nie zna nagłówków, list ani odnośników.
- Hasło jest w pamięci programu zwykłym tekstem (`Edit.Value`); gdzie je trzymać dalej, decyduje program.
