# 0056 Kontrolki dla QMS.Studio: najpierw te, które wynikają wprost z normy (rozeznanie)

Status: **rozeznanie** · 2026-12-21 (prośba Michała w sesji SFORM). Nic tu nie jest postanowione; wszystkie punkty
to **[P]**. Nazwy elementów są robocze i nazywają znaczenie, nie wygląd (ADR 0002).

## Kontekst

Michał (2026-12-21): „Zaproponuj kontrolki, które przydałyby się, gdybyśmy projektowali QMS.Studio”, a potem:
zapisać w ADR część „Najpierw: wynikają wprost z normy”. Źródła: `QMS.Studio/README.md` (QMS według ISO 13485
i MDR), `docs/scope-modules.md` (moduły DOC, ORG, TRN, EQP, VAL, SUP, PRD, NC, CMP, CAPA, CHG, AUD, MRV, RSK, RPT,
CFG) i `docs/building-blocks.md` (goauditgo, gosigngo, goworkflowgo, godiffgo, goformgo, gochartgo, gobarcodego).

sform ma już sporo pod jakość: `<history>` (zmiany z wartością przed i po) i `<signature>` (ADR 0030), `<matrix>`
(ADR 0031), `<stages>` (ADR 0028), `<checklist>` (ADR 0029), `<viewer>` (ADR 0032), pytania z powodem (`Ask`,
ADR 0011), `<calendar>` (ADR 0016) i `<grid>` z filtrami (ADR 0012). Poniżej to, czego brakuje i co pojawia się
w prawie każdym module, a z obecnych kontrolek nie da się tego dobrze złożyć.

## Najpierw: wynikają wprost z normy

1. **`<links>` — powiązania zapisów.** Lista zapisów połączonych z bieżącym: rodzaj, numer, tytuł i stan, każdy
   z odnośnikiem do otwarcia. Dodawanie przez `<lookup>` z rodzajem powiązania („przyczyna”, „działanie”,
   „zmiana”). Moduły: NC→CAPA→CHG, CMP→NC, RSK↔CHG, DOC↔TRN; śledzenie według ISO 13485 pkt 4.1.4, 8.3 i 8.5.
   Dziś każde okno składa to od nowa z tabeli i przycisków.
2. **`<lifecycle>` — obieg zapisu.** Bieżący stan, dozwolone przejścia jako przyciski („Do zatwierdzenia”,
   „Zamknij”) i pod spodem kto, kiedy i z jakim powodem zmienił stan. Przejścia podaje program (np. z goworkflowgo);
   kontrolka nie zna reguł obiegu, tylko je pokazuje. Łączy w jedno to, co dziś rozkłada się na `<stages>`
   (tylko pokazuje etap), `confirm` i `<history>`.
3. **`<measurements>` — tabela pomiarów z granicami.** Wiersz to cecha, wartość nominalna, granice, jednostka
   i wynik; ocena „w granicach” albo „poza” liczy się sama, z tonem i komunikatem przy komórce. Moduły: przyjęcie
   dostawy (SUP, 7.4.3), kontrola w produkcji (PRD, 8.2.6), wzorcowanie (EQP, 7.6). goformgo w `building-blocks.md`
   ma to jako osobny typ pola („tabela pomiarów”).
4. **`<diff>` — różnice dwóch wersji.** Tekst (Markdown dokumentu) albo pola zapisu: wstawione i usunięte
   fragmenty, w wierszu albo obok siebie. Moduły: DOC (4.2.4, identyfikacja zmian w dokumencie), CHG, przegląd przed
   zatwierdzeniem. Różnice liczy program (godiffgo), kontrolka je pokazuje, jak `App.Markdown` przy notatce.
5. **Termin na dacie.** Data z tym, ile zostało („za 3 dni”, „po terminie 12 dni”), i tonem: ostrzeżenie przed
   terminem, błąd po nim. Moduły: przegląd okresowy dokumentu, wzorcowanie, ważność szkolenia, termin CAPA.
   Pewnie wystarczy atrybut na `<date>` i na kolumnie tabeli (np. `due="14"`: ostrzeżenie na 14 dni przed) zamiast
   nowego elementu.

Te pięć warto zrobić pierwsze: pojawiają się w większości modułów QMS i wynikają z wymagań normy (śledzenie,
nadzór nad zmianami, kryteria przyjęcia, identyfikacja zmian, terminy).

## Dalej (z tego samego rozeznania, poza zakresem tego ADR)

- Duża wygoda w kilku modułach: macierz kompetencji (osoby × procedury; raczej `<grid>` z kolumnami z danych niż
  `<matrix>`), plan roczny (`<plan>`: obiekty × miesiące), analiza przyczyn (`<causes>`: 5 × dlaczego, Ishikawa),
  wskaźniki na pulpicie (`<tiles>`), wykresy i karty kontrolne (`<chart>`, rysunek od programu przez zaczep `App`,
  gochartgo).
- Pojedyncze moduły albo atrybut istniejącej kontrolki: uwagi przeglądających (`<comments>`), pole skanera
  (`<scan>`, UDI i GS1 przez gobarcodego), oznaczenia kopii w `<viewer>` („kopia niekontrolowana”, wersja, data
  wejścia w życie), potwierdzenie zapoznania się z dokumentem jako znaczenie podpisu w `<signature>`.
- Macierz kompetencji, plan roczny i wskaźniki potrzebują kolumn albo elementów tworzonych z danych w czasie
  działania; to ten sam brak w rdzeniu co ramki (ADR 0054, luka A).

## Pytania otwarte

- Czy `<lifecycle>` ma wołać goworkflowgo przez program (jak dziś `App.Markdown`), czy dostawać listę przejść
  z wartością pola w klamrach?
- Czy termin to atrybut (`due`) na `<date>` i kolumnie, czy osobny element?
- Kolejność: zacząć od `<links>` i terminu (małe, w każdym module), czy od `<measurements>` (karta przyjęcia
  dostawy jako próba, jak karta niezgodności w K9)?
