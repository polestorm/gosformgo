# Wymagania: kontrolki do MVP i komponent tabeli

Status: szkic

Spisane 2026-12-15 z przeglądu interfejsu ksefbridge (ADR 0001 pkt 5); każdy krok planu zaczyna od ich przeglądu.

| Id | Wymaganie |
|---|---|
| CTL-001 | Liczba i data mają po stronie Go własne typy zamiast tekstu; `decimals` formatuje wartość. |
| CTL-002 | Pole hasła: wartość nie wraca na stronę i nie trafia do dzienników (dziś jest tylko `secret="true"` zmieniające rodzaj pola). |
| CTL-003 | Wybór pliku z listą dozwolonych rodzajów; program dostaje nazwę i treść. |
| CTL-004 | Dłuższy tekst tylko do czytania (przewodnik, licencja). |
| CTL-005 | Przejście z formularza do formularza i kilka formularzy w jednym programie. |
| CTL-006 | Długa operacja pokazuje postęp i daje się przerwać. |
| CTL-007 | Komponent tabeli, zakres pierwszy: przeglądanie wierszy ze źródła z akcjami w wierszu; kolumny opt-in według pkt 19. |
