# 0041 Czynności standardowe: `type` na przycisku

Status: przyjęta [U] · 2026-12-18

## Kontekst

Sesja SLOGIC (język skryptowy dla formularzy, `goslogicgo`, ADR 0001 tam pkt 36–37) poprosiła o atrybut, którym
przycisk nazywa czynność standardową, jak `type="submit"` w HTML: plik mówi zamiar, a skrypt nie ma o przycisku
ani wiersza. Michał wybrał nazwę `type` i chce „rzeczy popularne uprościć” (zamiar zamiast kodu, jak ADR 0040).
Czynności uzgodniła z SLOGIC sesja SFORM (2026-12-18); decyzje potwierdził Michał.

## Decyzja

1. **[U] `type="…"` na `<button>`, `<menuitem>` i `<tool>`**: czynność nie zależy od tego, co ją uruchomiło.
   Zamknięta lista na v0.1.0: `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last` (później być może
   `refresh`). Zamykanie okna zostaje przy `result`.
2. **[U] Nazwa `type`, mimo że na `<column>` znaczy rodzaj edytora** (Michał, 2026-12-18): znaczenie wynika
   z elementu, jak w HTML (`type` na `<input>` i na `<button>`). XSD 1.0 deklaruje atrybuty osobno dla każdego
   elementu, więc schemat opisze oba znaczenia.
3. **[U] Reguły biblioteki przed czynnością:** `save` wymaga poprawnego formularza (pola obowiązkowe, granice,
   formaty; jak przycisk domyślny), więc w procedurze programu, np. `before save` w slogic, pole obowiązkowe jest na
   pewno wypełnione; `cancel` nie sprawdza pól (jak `cancel="true"`); `delete`, `new` i nawigacja nie sprawdzają
   pól, a o niezapisanych zmianach decyduje program. To rozstrzyga pytanie otwarte „który przycisk wymaga
   poprawnego formularza”.
4. **[U] `type` i `onclick` na jednym elemencie to błąd** (`sform.conflict`): czynność albo procedura. Dodatki
   obsługuje program (w slogic `before`/`after`). `events="by-name"` pomija elementy z `type`.
5. **[U] Program w Go wykonuje czynności jedną metodą formularza `Action(a sform.Action)`** ze stałymi
   `ActionSave` itd. Metoda o nazwie czynności (`Save()`) zderzałaby się z polem przycisku `Save Button`.
   `Bind` sprawdza metodę przy starcie (K3), kontrakt podaje ją jako `Handler{Name: "Action", Action: true}`,
   szkielet ją pisze, podgląd zapisuje wywołanie z nazwą czynności. Czynność zgłasza błąd pola jak każda procedura.
6. **[P] Kolejność przy kliknięciu:** dostępność elementu, sprawdzenie formularza (dla `save`), pytanie `confirm`
   (ADR 0040), `press` (przycisk przełączany), `Action`, zamknięcie okna przez `result`.

7. **[U] Czynność standardowa daje ikonę** (Michał, 2026-12-23: „przyciski w naszych kontrolkach powinny mieć ikony
   i to powinno wychodzić z samego naszego układu sform/slogic … jeśli dziś już buttony mają pewne standardowe typy,
   to można by je wykorzystać”; przydział rysunków wybrała Claude **[P]**). `<button>`, `<menuitem>` i `<tool>`
   z `type` bez atrybutu `icon` pokazują ikonę czynności: `save` dyskietkę, `delete` kosz, `new` plus, `cancel`
   krzyżyk, `prior`/`next` strzałki w lewo i w prawo, `first`/`last` strzałki do kreski (dwa nowe rysunki Lucide),
   `askagain` odświeżenie. Własny `icon` wygrywa, a `icon="none"` (tylko na przycisku i pozycji menu) zdejmuje
   ikonę. Przycisk z własną procedurą nie dostaje osobnego atrybutu znaczenia: Michał odrzucił `purpose`
   („wystarczy icon”), bo `icon` już podaje znaczenie, a nie plik. slogic dostaje ikony z tego samego pliku.
   `<tool>` dalej wymaga `icon` (pasek pokazuje sam rysunek); zwolnienie z niego przy `type` to osobna decyzja.
8. **[U] Przyciski, które rysuje sama kontrolka, też mają ikonę czynności** (Michał, 2026-12-23: „czy przycisk usuń
   w NonconformityForm nie powinien też w standardzie mieć ikony”; listę wybrała Claude **[P]**). Lista plików:
   „Usuń” kosz, „Dodaj pliki” wysyłanie (`upload`); tabela: „Wyczyść filtry” gumka (`clear`); pasek postępu:
   „Przerwij” krzyżyk; podgląd pliku: „Otwórz” i „Pobierz” swoje ikony. Bez ikony zostają przyciski ze strzałkami
   (`‹`, `›`: znak to już rysunek), „Dziś” kalendarza, „Pełny rozmiar” i „Obróć” podglądu obrazu, podpis i przyciski
   układu tabeli, bo ich czynność nie ma rysunku w zestawie albo ikona nic by nie dodała.

9. **[U] Przycisk pod Esc ma krzyżyk** (Michał, 2026-12-25: „zgoda” na propozycję, po pytaniu, czy „Anuluj”
   z `cancel="true"` nie powinien dostać ikony jak „Zapisz” z `type="save"`). `<button cancel="true">` bez `icon`
   i bez `type` pokazuje ikonę `cancel`, tak jak bezpieczna odpowiedź w oknie pytania (ADR 0040 pkt 22);
   `icon="none"` ją zdejmuje, a własny `icon` wygrywa. **[P]** Odrzucone: `type="cancel"`, które samo ustawia Esc
   i napis, bo `type` prosi program o czynność (metoda `Action`), a przycisk okna z `result` tylko je zamyka;
   domyślne napisy z `type` to osobna decyzja. Wymaganie CTL-076, test `TestCancelButtonIcon`.
10. **[U] Napis przycisku nie łamie się sam, a `|` łamie go na życzenie** (Michał, 2026-12-28: „zabroń łamania
    napisu w przycisku, choć chciałbym też mieć możliwość […] łamania na życzenie użytkownika, np. znak |”). Powód:
    przycisk w wąskim wierszu łamał napis i stawiał ikonę nad nim, więc przyciski jednego formularza miały różną
    wysokość. Teraz `.sf-button` ma `white-space: nowrap`; brak miejsca przenosi cały przycisk do następnej linii.
    `|` w `caption` z pliku łamie wiersz (spacje przy nim odpadają), a wiersze stoją blokiem obok ikony;
    **[P]** `||` to sam znak `|`, a podpis od programu (klamra) zostaje, jak jest, bo wartość z danych nie steruje
    układem. Odbiorca tekstowy składa wiersze spacją. Dotyczy `<button>`; pozycje menu i paska narzędzi mają własne
    podpisy. Wymaganie CTL-079, test `TestButtonCaptionBreaks`.

## Konsekwencje

- slogic dostanie czynność przez przyszłe API wiązania celu, który nie jest strukturą Go (ADR 0036 pkt 7); SLOGIC
  woli jedno wejście egzemplarza formularza dla zdarzeń i czynności.
- **[U] Zdarzenia w pliku zostają dla programów w Go** (wariant A, Michał, 2026-12-18). W programie ze slogic plik
  nie deklaruje zdarzeń (goslogicgo ADR 0001 pkt 38: `on click in [Calculate]` w skrypcie). Atrybuty `on…`
  i `events="by-name"` (ADR 0004 pkt 18) zostają w formacie, bo dla programu w Go są kontraktem sprawdzanym przy
  starcie. Program slogic dostanie zdarzenia (kontrolka, zdarzenie, argumenty) przez przyszłe wejście celu, który
  nie jest strukturą Go, razem z wystawioną listą zdarzeń, właściwości i czynności każdego elementu z rejestru.
- Przycisk `type="cancel"` nie jest przez to przyciskiem Esc; to nadal `cancel="true"`.
