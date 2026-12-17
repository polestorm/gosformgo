# 0033 Sprawdzanie pisowni

Status: kierunek przyjęty (Michał, 2026-12-17: wariant przeglądarkowy, opt-in, przełącznik dla użytkownika), szczegóły [P]

## Kontekst

Pola z tekstem (jedno- i wielowierszowe, pole z formatowaniem) mają podkreślać błędy pisowni. Własny słownik (Hunspell w Go,
podpowiedzi, podkreślenia rysowane na stronie) to tygodnie pracy, a przeglądarka robi to sama: Chrome na Windows słownikiem
systemu, gdzie indziej pobranym słownikiem Hunspell, w języku z atrybutu `lang` strony (`App` go ustawia).

## Decyzja

1. **[U] Pisownię sprawdza przeglądarka.** Biblioteka nie ma słownika ani podpowiedzi; mówi tylko, gdzie sprawdzać (`spellcheck`).
2. **[U] Opt-in.** Bez atrybutu formularz jest niesprawdzany (`spellcheck="false"` na `<form>`, dziedziczą go pola). Do tej pory
   przeglądarka sprawdzała pola wielowierszowe sama; teraz robi to tylko na życzenie.
3. **[P] Dwa atrybuty na `<form>`:** `spelling="true"` włącza sprawdzanie, `spellingswitch="true"` daje użytkownikowi przełącznik
   w nagłówku okna („Sprawdzaj pisownię”, obok pinezki). `spelling` mówi wtedy, jaki jest stan, zanim użytkownik coś wybierze.
   Michał proponował nazwy `checkspelling` i `checkspellingswitchvisible`; skrócone, bo `visible` mówi o wyglądzie, a chodzi
   o to, czy użytkownik może zmieniać ustawienie. Jeden atrybut z listą (np. `on|off|user-on|user-off`) odrzucony: dwa niezależne
   tak/nie czyta się łatwiej, a wszystkie cztery połączenia mają sens.
4. **[P] Pole się wyłącza, nie włącza:** `<edit spelling="false">` (kod wyrobu, symbol). Pole z formatem (NIP, e-mail, kod
   pocztowy…), hasło oraz pola wyszukiwania (lista wyboru, filtr tabeli, dwa panele) nie są sprawdzane nigdy.
5. **[P] Pole z formatowaniem ma własny przełącznik na pasku**, gdy formularz daje przełącznik. Wybór pola ma pierwszeństwo przed
   wyborem dla formularza; pole bez własnego wyboru idzie za formularzem.
6. **[P] Wybór pamięta egzemplarz, a z magazynem ustawień (`App.Settings`) także następne otwarcia**, bez pinezki: to ustawienie
   użytkownika, nie widok. Przełącza strona, od razu i bez rysowania od nowa (jak zakładki, ADR 0023); program tylko zapisuje.
   Zdarzenie `spelling` niczego nie wywołuje i nie zmienia wersji strony.
7. **[P] Ograniczenie przeglądarki:** po wyłączeniu podkreślenia znikają od razu (strona zmienia atrybut samego pola, bo Chrome nie
   reaguje na zmianę u przodka). Po włączeniu Chrome podkreśla tekst dopiero wtedy, gdy użytkownik coś w nim zmieni; wymusić
   tego strona nie umie bez psucia historii cofania.

8. **[U] Edytor gotowego tekstu (`App.RichText`) ma przycisk, ale nie podkreśla błędów** (stan na 2026-12-17). Edytor sam wstawia
   każdy znak i rysuje akapit od nowa, a Chrome sprawdza tylko tekst wpisany przez siebie. Zmianę odłożono; opis w
   `open-questions.md`.

## Czego to nie obejmuje

- Własnego słownika, słownika firmowego (nazwy wyrobów, terminy QMS) i sprawdzania przy zapisie po stronie programu. Gdyby były
  potrzebne, potrzebny jest Hunspell napisany z opisu formatu (czysty rodowód) i słownik z licencją do sprawdzenia (SJP.PL).
- Wyboru języka sprawdzania innego niż język okna.
