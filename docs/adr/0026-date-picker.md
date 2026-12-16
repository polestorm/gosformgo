# 0026 Własne okienko daty i godziny

Status: kierunek przyjęty (Michał, 2026-12-16), szczegóły [P]

## Kontekst

Okienko wyboru daty rysuje przeglądarka: w każdej wygląda inaczej i nie da się go zmienić. W Chrome nie widać od razu, że
kolumny obok kalendarza to godziny i minuty i że się przewijają.

## Decyzja

1. **[U] Komponent ogólny, który może zastąpić okienko przeglądarki**, a nie jedyne wyjście: użytkownik może znać
   standardowe. [P] Włącza go program (`App.DatePicker`), bo to wygląd, a nie treść formularza. Domyślnie jest wyłączony.
2. **[P] Pole zostaje polem przeglądarki** (`date`, `time`, `datetime-local`, `month`). Pisze się w nim jak dotąd,
   a okienko tylko czyta i wpisuje jego wartość. Działa tak samo w komórce tabeli i w filtrze kolumny.
3. **[U] Układ zegara**: godziny i minuty zaczynają się na wysokości dni tygodnia i kończą na ostatnim wierszu dni; wybrana
   wartość jest na środku; nad i pod kolumną są szerokie trójkąty. [P] Dalsze wartości bledną, a nad kolumnami stoją
   podpisy „godz.” i „min”.
4. **[P] „Teraz” w polu z godziną, „Dziś” w polu z samą datą.** Oba wybierają i zamykają okienko.
5. **[U] Minuty co jedną; rozdzielczość zmienia `step`** (dzielnik godziny, od 1 do 30). [P] Dotyczy podpowiedzi: wpisanej
   ręcznie innej minuty biblioteka nie odrzuca. Okienko przeglądarki dostaje ten sam krok.
6. **[P] Program dostaje jedną zmianę, po zamknięciu okienka.** Esc przywraca poprzednią wartość, kliknięcie obok zostawia
   wybraną. Dni spoza `min` i `max` są niedostępne.
7. **[P] Klawiatura**: Alt i strzałka w dół albo F4 otwiera, strzałki chodzą po dniach i zmieniają godzinę, PageUp i PageDown
   zmieniają miesiąc, Enter wybiera.
8. **[P] Na ekranie dotykowym zostaje okienko systemu.**

## Czego to nie obejmuje

- Zapisu daty w samym polu: dalej należy do przeglądarki i jej języka, a nie do `App.DateFormat`.
- Pierwszego dnia tygodnia innego niż poniedziałek (tak samo jak w `<calendar>`).
