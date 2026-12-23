# 0056 Kontrolki dla QMS.Studio: najpierw te, które wynikają wprost z normy (rozeznanie)

Status: **rozeznanie, kroki 1–9 wdrożone do zatwierdzenia** · 2026-12-21 (prośba Michała w sesji SFORM). Wszystkie
punkty to **[P]**, dopóki Michał nie zatwierdzi przykładów. Nazwy elementów są robocze i nazywają znaczenie, nie wygląd (ADR 0002).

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
   z odnośnikiem do otwarcia. Dodawanie z rodzajem powiązania („przyczyna”, „działanie”, „zmiana”); zapis
   do dodania wybiera program (rozstrzygnięcie przy wdrożeniu, niżej). Moduły: NC→CAPA→CHG, CMP→NC, RSK↔CHG, DOC↔TRN; śledzenie według ISO 13485 pkt 4.1.4, 8.3 i 8.5.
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

## Plan wdrożenia (2026-12-21)

Michał (2026-12-21): „opracuj plan wdrożenia kilku pierwszych, wdroż i daj mi do zatwierdzenia w przykładach”.
Kolejność od najmniejszego do największego; każdy krok kończy się przykładem na `/play/` w grupie „QMS: do
zatwierdzenia” (pliki `cmd/sformdemo/gallery/qms-*.sform.xml`), testem z wymaganiem i wzorcem tekstowym.

| Krok | Co | Stan | Wymaganie |
|---|---|---|---|
| 1 | termin: atrybut `duedays="N"` na `<date>` (`due.go`) | zrobione, czeka na zatwierdzenie | CTL-060 |
| 2 | `<links>` (`links.go`) | zrobione, czeka na zatwierdzenie | CTL-061 |
| 3 | `<lifecycle>` (`lifecycle.go`, etapy wspólne z `<stages>`) | zrobione, czeka na zatwierdzenie | CTL-062 |
| 4 | `<diff>` (`diff.go`) | zrobione, czeka na zatwierdzenie | CTL-063 |
| 5 | `<measurements>` (`measurements.go`) | zrobione, czeka na zatwierdzenie | CTL-064 |
| 6 | `duedays` na kolumnie `type="date"` w `<grid>` (`due.go`, `cellDue`) | zrobione, czeka na zatwierdzenie | CTL-060 |
| 7 | `<tiles>`, wskaźniki (`tiles.go`) | zrobione, czeka na zatwierdzenie | CTL-065 |
| 8 | `<comments>`, uwagi przeglądających (`comments.go`) | zrobione, czeka na zatwierdzenie | CTL-066 |
| 9 | `<causes>`, 5 × dlaczego (`causes.go`) | zrobione, czeka na zatwierdzenie; Ishikawa później | CTL-067 |

Rozstrzygnięcia przyjęte przy wdrożeniu (**[P]**, do zatwierdzenia razem z przykładami):

- **Termin** to atrybut, nie element: `duedays="N"` (dni ostrzeżenia, 0 = tylko po terminie; do 2026-12-21 `due="N"`, przemianowany decyzją Michała [U], bo z samego `due` nie widać, że jednostką są dni; `due="7d"` odrzucone: osobna mała składnia, a okna ostrzeżeń w QMS liczy się w dniach). Napis stoi za polem jak
  jednostka i czytnik czyta go razem z polem; ton: zwykły, ostrzeżenie w oknie N dni (także „dziś”), błąd po
  terminie. Nie idzie z `as="time"` ani z `precision`. Dzień liczy zegar biblioteki, więc podgląd w testach jest
  stały, a w demo przykład „starzeje się” z dniami.
- **`<links>`** dostaje listę od programu (`Links.Items`: rodzaj, numer, tytuł, stan, ton). Otwarcie zapisu woła
  `onopen` z pozycją zapisu na liście w `Links.Chosen` (indeks w `Links.Items` od 0; numer zapisu to
  `Items[Chosen].Number`; bez numeru wiersza w procedurze, żeby nie wiązać elementu z zasięgiem
  wiersza tabeli); „Dodaj powiązanie” woła `onadd`, a wybór zapisu robi program (okno, lista wyboru).
- **`<lifecycle>`**: etapy z pliku (`<item>`) albo od programu (`source`), bieżący w `Lifecycle.State`, przejścia
  dozwolone teraz w `Lifecycle.Moves`. Kliknięcie przejścia, którego program nie dopuszcza, nic nie robi. Powód
  zmiany i wpis do historii robi program (`Window.Ask`, `<history>`); w przykładzie historia stoi pod obiegiem.
  Odpowiedź na pytanie otwarte nr 1: przejścia daje program, jak `Moves`, a nie usługa wołana przez bibliotekę.
- **`<diff>`** liczy różnice w bibliotece (najdłuższy wspólny podciąg słów, przy iloczynie długości ponad
  4 mln wiersz po wierszu, a dalej cały tekst jako zamiana), zamiast wołać godiffgo: biblioteka nie ma
  zależności (K8). `as="inline"` albo `as="split"`.
- **`<measurements>`** to osobny element, nie opcja `<grid>`: wiersze (cecha, nominał, granice, jednostka) daje
  program, wynik wpisuje użytkownik, ocenę liczy biblioteka na serwerze po każdej zmianie (jedno miejsce reguły,
  bez kopii w JavaScripcie). Wynik poza granicami nie jest błędem pola, tylko zapisem niezgodności
  (`Measurements.Out`); błędem jest wpis, który nie jest liczbą, a przy `required` brak wyniku (wytyka przycisk
  domyślny, jak `<checklist>`). Pola zbiera wspólne `data-sf-collect`/`data-sf-part` w `sform.js`.
- **Termin w kolumnie** tabeli: `duedays` na kolumnie `type="date"`, napis w komórce za datą, ta sama funkcja co
  w polu (`dueText`).
- **`<tiles>`**: wartość przychodzi od programu już jako tekst (program wie, jak ją zaokrąglić i czy to procent),
  ton i kierunek zmiany (`up`, `down`) też; kliknięcie woła `onopen` z pozycją kafelka w `Tiles.Chosen` (indeks w `Tiles.Items` od 0).
- **`<comments>`**: szkic nowej uwagi w `Comments.Draft`; „Dodaj uwagę” woła `onadd` tylko z niepustym szkicem,
  zapis uwagi (autor, czas) robi program. „Oznacz jako załatwioną” woła `onresolve` z pozycją uwagi w `Comments.Chosen` (indeks od 0).
  Odpowiedzi na uwagi (wątki) na razie nie ma.
- **`<causes>`** to tylko 5 × dlaczego: problem od programu, kolejne pytanie po odpowiedzi, `steps` od 2 do 20,
  ostatnia odpowiedź to przyczyna źródłowa (`Causes.Root`). Diagram Ishikawy (przyczyny w kategoriach) to osobny
  element, gdy będzie potrzebny. Znane: po odpowiedzi i Tab nowe pole pojawia się, ale kursor nie trafia do niego.
- **DRY**: obudowa z tytułem, napis pustej listy, przycisk zdarzenia elementu i wywołanie procedury z atrybutu są
  w `parts.go` (`partOpen`, `partNone`, `actButton`, `callOn`, `actArg`); `<links>`, `<tiles>` i `<comments>` się
  na nich składają. Liczenie różnic zostaje w `diff.go`, dopóki nie pojawi się drugi użytkownik poza sform.
- Przycisk w środku elementu woła zdarzenie elementu przez wspólne `data-sf-act` i `data-sf-arg` w `sform.js`
  (zamiast osobnego skryptu na każdy element).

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
