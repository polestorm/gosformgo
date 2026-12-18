# 0028 Suwak i przebieg etapów

Status: kierunek przyjęty (Michał, 2026-12-16), szczegóły [P]

## Kontekst

Ocena w kilku stopniach (ryzyko, skuteczność) i wartość na skali są wygodniejsze na suwaku niż w polu. Karta w systemie
jakości przechodzi etapy, a znaczek stanu pokazuje tylko bieżący: nie widać, co już było i co zostało.

## Decyzja: suwak

1. **[U] Suwak jest poziomy albo pionowy, z podziałką lub bez, z liczbami albo z napisami.**
2. **[P] To postać dwóch istniejących kontrolek, a nie nowy element**: `as="slider"` na `<number>` (skala liczb) i na
   `<choice>` (nazwane stany). Typ po stronie programu, sprawdzanie i zdarzenia zostają te same.
3. **[P] Liczba wymaga `min` i `max`**; `step` to krok (domyślnie 1), a `ticks="25"` rysuje kreskę z liczbą co 25. Bez `ticks`
   jest sama linia. Kresek jest najwyżej 50, a przy więcej niż 11 liczby mają tylko końce.
4. **[P] Wybór ma od 2 do 12 pozycji**, każda z nazwą przy kresce; w nazwę można kliknąć. Pozycja wyłączona w pliku to błąd.
   Gdy takie pozycje poda program, kontrolka jest zwykłą listą.
5. **[P] `vertical="true"` ustawia suwak pionowo**, z początkiem skali na dole. To układ, o którym decyduje treść (poziom,
   temperatura), dlatego jest w pliku.
6. **[U] Suwak bez wartości jest pusty** (decyzja Michała z 2026-12-18, po doprecyzowaniu). Wartość początkowa od
   programu stoi na suwaku, a nietknięty suwak ją zostawia. Pusty jest tylko suwak, któremu nikt nie dał wartości (jak
   puste pole edycyjne): uchwyt jest pusty, obok stoi „nie wybrano”, program dostaje puste pole, a `required` wymaga
   ruchu. Inaczej ocena „małe” mogłaby trafić do zapisu bez niczyjej decyzji. Pierwsza strzałka albo
   kliknięcie początku skali wybiera początek. Pole nieobowiązkowe czyści × albo Delete.
7. **[P] Wartość od programu poza krokiem albo poza skalą** zostaje pokazana słowami, dopóki nikt nie ruszy suwaka.
8. **[P] W komórce tabeli suwaka nie ma**: w wierszu nie ma na niego miejsca.

## Decyzja: przebieg etapów

9. **[P] `<stages>` z pozycjami `<item>`** albo ze `source`; po stronie programu `sform.Stages`. `Value` to bieżący etap:
   wcześniejsze są zakończone, późniejsze czekają, a pusta wartość znaczy, że nic się nie zaczęło.
10. **[P] Etap zmienia tylko program.** To nie jest pole ani nawigacja; przejście robi przycisk formularza ze swoimi
    warunkami.
11. **[P] `hint` pozycji mówi, kto i kiedy zakończył etap**, a pozycja wyłączona (`enabled="false"`, `Item.Disabled`) to etap
    pominięty w tym zapisie.
12. **[P] `tone` nadaje znaczenie bieżącemu etapowi**, z tej samej listy co w `<note>`.
13. **[P] W wąskim oknie etapy stoją jeden pod drugim.** Stan etapu jest też tekstem dla czytnika ekranu.

## Czego to nie obejmuje

- Suwaka z dwoma uchwytami (od–do) i skali nieliniowej.
- Etapów równoległych i powrotów: przebieg jest jedną linią. Wcześniejsze przejścia pokazuje historia zapisu.
