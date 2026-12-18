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

## Konsekwencje

- slogic dostanie czynność przez przyszłe API wiązania celu, który nie jest strukturą Go (ADR 0036 pkt 7); SLOGIC
  woli jedno wejście egzemplarza formularza dla zdarzeń i czynności.
- **[U] Zdarzenia w pliku zostają dla programów w Go** (wariant A, Michał, 2026-12-18). W programie ze slogic plik
  nie deklaruje zdarzeń (goslogicgo ADR 0001 pkt 38: `on click in [Calculate]` w skrypcie). Atrybuty `on…`
  i `events="by-name"` (ADR 0004 pkt 18) zostają w formacie, bo dla programu w Go są kontraktem sprawdzanym przy
  starcie. Program slogic dostanie zdarzenia (kontrolka, zdarzenie, argumenty) przez przyszłe wejście celu, który
  nie jest strukturą Go, razem z wystawioną listą zdarzeń, właściwości i czynności każdego elementu z rejestru.
- Przycisk `type="cancel"` nie jest przez to przyciskiem Esc; to nadal `cancel="true"`.
