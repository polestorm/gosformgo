# 0029 Lista kontrolna

Status: kierunek przyjęty (Michał, 2026-12-16), szczegóły [P]

## Kontekst

Audyt, odbiór dostawy, przegląd urządzenia i sprzątanie to lista pytań z tym samym zestawem odpowiedzi. Z osobnych pól
`<choice>` i `<edit>` program musiałby mieć dwa pola na każde pytanie, a pytania często pochodzą z bazy.

## Decyzja

1. **[P] Jeden element `<checklist>`**, a w programie jedno pole `sform.Checklist`: `Answers` to mapa od wartości pytania do
   odpowiedzi i komentarza. Pytania to `<item>` w pliku albo `source` od programu.
2. **[P] Odpowiedzi opisuje plik: `<answer value label tone comment>`.** `tone` to znaczenie z tej samej listy co w `<note>`.
   Bez `<answer>` są „Tak”, „Nie” i „Nie dotyczy” w języku okna.
3. **[P] `comment` mówi, czy odpowiedź ma komentarz**: `none` (domyślnie), `optional` albo `required`. Napisany komentarz
   zostaje widoczny po zmianie odpowiedzi, więc nic nie ginie ani nie trafia do zapisu niezauważone.
4. **[P] Braki pokazuje dopiero przycisk domyślny**: liczbę w komunikacie, kreskę przy każdym takim pytaniu i kursor w pierwszym.
   Potem komunikat zmienia się na bieżąco. `required` żąda odpowiedzi na wszystkie pytania; wymagany komentarz obowiązuje
   zawsze.
5. **[P] Pytanie wyłączone jest pominięte**: widać je, ale nie liczy się i nie czeka na odpowiedź.
6. **[P] Odpowiedź można cofnąć** przez × albo Delete, bo pomyłka o wiersz nie może zostawić odpowiedzi, której nikt nie dał.
7. **[U] Ikony przy odpowiedziach na życzenie (`icons="true"`), dobrane ze znaczenia** (`tone`), bez podawania nazwy ikony.
   [P] Ikona zastępuje kółko, a wybraną odpowiedź wypełnia kolor znaczenia. Odpowiedź bez `tone` zostaje przy kółku. Program
   może podmienić rysunek w `App.Icons`.
8. **[U] Zapis jest płaski, a kolejność w pliku obowiązuje na stronie** (Michał, 2026-12-16): pytania w kolejności `<item>`,
   odpowiedzi w kolejności `<answer>`. `<item>` i `<answer>` mogą stać przemieszane, bez węzłów grupujących.

## Czego to nie obejmuje

- Działów listy: kilka list w grupach albo zakładkach.
- Załączników i terminów przy pytaniu. Niezgodność z audytu to osobna karta.
- Punktów i wyniku: liczy je program.
