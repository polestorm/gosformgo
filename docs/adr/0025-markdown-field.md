# 0025 Pole tekstowe z formatowaniem

Status: kierunek przyjęty (Michał, 2026-12-16), szczegóły [P]

## Kontekst

Opis niezgodności albo procedury potrzebuje list, wyróżnień i odnośników. `<note format="markdown">` (ADR 0021) już je
pokazuje, brakowało pisania.

## Decyzja

1. **[U] Opcja pola, nie nowy element**: `<edit lines="8" format="markdown">`. Program dostaje źródło markdown, czyli
   zwykły tekst. Ten sam tekst pokaże `<note format="markdown">`.
2. **[U] Etap 1 to pole ze źródłem, paskiem i podglądem.** Edycja od razu w sformatowanym tekście to etap 2 i osobna
   biblioteka (propozycja nazwy: `gomdeditgo`). Plik formularza i zapisane dane się wtedy nie zmienią.
3. **[U] Bez podkreślenia i wyrównania**: markdown nie ma na nie zapisu, a to wygląd, nie znaczenie.
4. **[P] Pasek**: nagłówek (dwa poziomy), pogrubienie, kursywa, przekreślenie, trzy rodzaje list, cytat, kod, odnośnik.
   Drugie naciśnięcie zdejmuje znacznik. Skróty Ctrl/⌘ B, I i K. Enter ciągnie listę i cytat, a na pustym punkcie je kończy.
   Cofnij działa jak przy zwykłym pisaniu. Tab przechodzi do następnej kontrolki, więc wcięć nie robi.
5. **[P] Podgląd rysuje program**, konwerterem z `App.Markdown`, więc wygląda dokładnie tak, jak notatka. Włączony podgląd
   pamięta egzemplarz formularza, jak otwartą zakładkę (ADR 0023), ale bez pinezki.
6. **[P] Pole tylko do odczytu pokazuje gotowy tekst**, bez paska.
7. **[P] Tylko w polu na kilka wierszy**: pole jednowierszowe, tajne i komórka tabeli to błąd pliku.
8. **[P] Rysunki paska są własne** (`markdown.go`) i nie należą do znaczeń atrybutu `icon`, bo nikt nie nazywa nimi
   przycisków formularza.

## Czego to nie obejmuje

- Przycisku tabeli, obrazów i wklejania z zachowaniem formatowania (wklejony tekst jest zwykłym tekstem).
- `maxlength` liczy znaki źródła, razem ze znacznikami.
