# 0022 Okna dialogowe i wynik przycisku

Status: kierunek przyjęty (Michał, 2026-12-16: „coś uniwersalnego, do użycia w wielu sytuacjach”), szczegóły [P]

## Kontekst

Karta niezgodności potrzebuje zatwierdzenia z powodem i hasłem. `Ask` zwraca tylko wybraną odpowiedź. Własny formularz
modalny był możliwy, ale wymagał konstruktora, przekazania argumentu, procedury na każdy przycisk i drogi powrotnej
dla wpisanych wartości.

## Decyzja

1. **[P] `result` na `<button>`**, odpowiednik `ModalResult`: po kliknięciu formularz zamyka się z tym wynikiem.
   Wartość to tekst albo `{Nazwa}`. Działa w każdym formularzu, więc „Zamknij” nie potrzebuje procedury.
2. **[P] Kolejność jak przy `onclick`**: przycisk domyślny najpierw sprawdza pola (ADR 0019), potem rusza `onclick`,
   na końcu formularz się zamyka. Gdy program ustawił komunikat przy polu albo w komórce, formularz zostaje otwarty,
   a kursor idzie do tego pola. Przycisk anulowania zamyka zawsze.
3. **[P] `RegisterDialog[T]`**: formularz bez konstruktora. Procedura tworzy `*T`, wpisuje wartości początkowe, woła
   `ShowModal(nazwa, d)` i czyta z `d` to, co wpisał użytkownik. Wartość zerowa zaczyna od tej z pliku. `Visible`,
   `Enabled` i `ReadOnly` daje plik, więc o widoczności decyduje `{Nazwa}`.
   Tak samo konstruktor `Register` (od 2026-12-21, po zgłoszeniu STUDIO): niezerowa wartość, którą wpisał w kontrolkę,
   ma pierwszeństwo przed plikiem; wcześniej plik ją nadpisywał i program musiał ją ustawiać w `oncreate`.
4. **[P] Czekająca procedura rusza po końcu zdarzenia, które zamknęło okno**, więc czyta gotowe wartości.
5. **[P] `Ask` stoi na tych samych klockach** i nie ma własnych procedur.
6. **[U] Biblioteka ma gotowe okno na powód, a na hasło nie** (Michał, 2026-12-18). `Window.AskReason(pytanie)`
   pokazuje pytanie i wymagane pole „Powód” z „OK” i „Anuluj” (jak `Ask`, na tych samych klockach) i zwraca
   wpisany powód oraz `ok`. Okno na hasło (pole, limity, sprawdzenie) zostaje programowi, bo to osobna
   odpowiedzialność. Wzór do skopiowania: `cmd/sformdemo/approval.*`, jedno okno dla wszystkich formularzy programu.

## Odrzucone

- Okno budowane w Go z listy pól (jak `InputQuery`): drugi, uboższy opis formularza obok pliku.
- Okno jako element wewnątrz formularza: nie da się go użyć z kilku formularzy.

## Czego to nie daje

Podpisu elektronicznego w rozumieniu przepisów: okno zbiera powód i hasło, a tożsamość, limit prób i zapis śladu
należą do programu.
