# 0054 Aplikacje w sform i edytor napisany w sform (rozeznanie)

Status: **rozeznanie** · 2026-12-21 (prośba Michała w sesji SFORM). Nic tu nie jest postanowione; wszystkie punkty
to **[P]**. Pytania po stronie języka zadane sesji PASCAL; jej odpowiedź jest w sekcji „Strona Pascala”.

## Kontekst

Michał (2026-12-21): chciałby kiedyś rozwinąć sform poza formularze, żeby budować aplikacje webowe. W sesji STUDIO
padło pytanie, czy edytor slogic studio (`gostudiogo`) ma być napisany w sform i slogic, „jak Delphi napisane
w Delphi”; Michał chce tego, ale dziś ani slogic, ani opis interfejsu nie mają potrzebnych narzędzi i kontrolek
(gostudiogo ADR 0001 pyt. 6: „raczej użyjemy *pas”). Pytanie: co zmienić w gopasgo i w sform, żeby współpracowały
jak dziś slogic, czy najpierw potrzebne są obiekty w Pascalu, i czy opis interfejsu ma zostać w tej składni, czy
iść w stronę `.dfm`.

Punkt wyjścia: gosformgo ADR 0036 (most sform–gopasgo, pkt 1–8, którego los pkt 15 zostawił otwarty) i ADR 0047
(program bez struktury Go: `App.AddProgram`, `Program.Handle`, `Window.Get`/`Set`). Na tym drugim stoi dziś slogic;
most do Pascala stanąłby na nim tak samo, więc sform nie potrzebuje niczego pascalowego (ADR 0036 pkt 7).

## Co edytor robi dziś i co z tego sform już ma

Edytor `gostudiogo` to strona z własnym skryptem (ok. 1300 wierszy JS) i serwer w Go. Jego części i odpowiedniki
w sform:

| Część edytora | sform dziś | Brak |
|---|---|---|
| układ: panele z rozdzielaczami, chowanie paneli | `<split>`, `<status>`, `<menu>`, `<toolbar>`, `<appbar>` | chowanie panelu przez użytkownika |
| drzewo plików projektu | `<tree>` | menu kontekstowe, przeciąganie |
| karta na każdy otwarty plik | `<tabs>` ze stałymi kartami z pliku | **kontrolki tworzone w czasie działania** (A) |
| edytor kodu: kolory, numery wierszy, błędy przy wierszu, cofanie | `<edit lines>`, kolory przez program jak `App.Markdown` | **kontrolka kodu** (B) |
| podgląd formularza na żywo, zaznaczanie elementu, wstawianie z palety | `sform.Preview` (bez trybu projektowania) | **osadzony formularz w trybie projektu** (C) |
| lista właściwości znacznika pod kursorem | `<grid>` z edytorem na kolumnę | **edytor na wiersz** (D) |
| błędy podczas pisania, dziennik działającego programu | zdarzenie po zmianie, strumień `~presence` (ADR 0053) | **częste zdarzenia i wysyłka od programu** (E) |
| działający program w panelu | — | ramka z adresem innej aplikacji (F) |
| okno bazy: tabela tabel, edytor kolumn, podgląd wierszy | `<grid>` edytowalny, `GridProgram` | nic istotnego |
| okna modalne, pytania, potwierdzenia | `ShowModal`, `Confirm`, `confirm` | nic |
| program biurkowy: okno `--app`, koniec z oknem | `LastPageClosed`, `QuitCloses` | nic |

Szkielet okna już jest. Brakuje sześciu rzeczy; każda przyda się też zwykłym aplikacjom, nie tylko edytorowi.

## Braki w sform, od najważniejszego

A. **Fragmenty tworzone w czasie działania (ramki, jak `TFrame`).** Dziś drzewo formularza jest stałe: plik mówi,
   ile jest kart i pól. Edytor ma tyle kart, ile otwartych plików. Propozycja bez języka szablonów (ADR 0002
   odrzucił mustache i XPath): fragment to osobny plik `EditorFrame.sform.xml` z korzeniem `<frame>`, a kontener
   w formularzu mówi tylko, jakie fragmenty przyjmuje (`<tabs name="Files" of="EditorFrame"/>`). Program dodaje
   i usuwa egzemplarze (`Window.AddFrame("Files", key, arg)`, `RemoveFrame`), a klucz kontrolki w egzemplarzu
   to `Files[key].Code`. To największa zmiana w rdzeniu: klucze, stan, `Get`/`Set`, zdarzenia i odbiorca tekstowy
   muszą znać egzemplarz. Ten sam mechanizm daje ponowne użycie (wspólny blok adresu w wielu formularzach, DRY)
   i listy kart w aplikacjach webowych.
B. **Kontrolka kodu `<code>`.** Pole wielowierszowe z kolorami składni, numerami wierszy, wcięciem Tab
   i znacznikami błędów przy wierszach. Kolory liczy program przez zaczep `App` (jak `App.Markdown`; w rodzinie
   `gohighlightgo`), bo sform nie zna języków. Wartość to tekst; osobno pozycja kursora i lista problemów
   `(wiersz, kolumna, tekst, waga)` od programu. Podejście z edytora (przezroczyste pole nad kolorowanym tekstem)
   da się przenieść.
C. **Osadzony formularz w trybie projektu.** Kontrolka, której wartością jest tekst innego formularza sform,
   a strona rysuje go jak `Preview`; kliknięcie elementu daje zdarzenie z jego kluczem i wierszem w pliku,
   upuszczenie z palety daje miejsce wstawienia. Pliku nie zmienia sform, tylko program (zasada edytora: tekst jest
   jedynym źródłem prawdy). Tego potrzebuje głównie edytor; zwykła aplikacja nie.
D. **Edytor na wiersz w tabeli (lista właściwości).** Dziś edytor ma kolumna. Lista właściwości to dwie kolumny,
   nazwa i wartość, a rodzaj edytora (tak/nie, lista, liczba, tekst) zależy od wiersza. Albo `type` z pola wiersza
   w `<grid>`, albo osobny element `<properties>`.
E. **Częste zdarzenia i wysyłka od programu.** Błędy podczas pisania wymagają zdarzenia w trakcie pisania (z
   odczekaniem, np. 300 ms bez klawisza), a dziennik działającego programu wymaga, żeby program wysłał zmianę bez
   zdarzenia strony. Strumień zdarzeń z ADR 0053 można uogólnić na wysyłkę zmian do strony. Druga strona tego
   punktu: strona wysyła dziś przy każdym zdarzeniu wartości wszystkich pól; przy kilku plikach po kilka tysięcy
   wierszy trzeba wysyłać tylko zmienione.
F. **Ramka z innym adresem** (działający program w panelu). Prosta: element z adresem od programu, tylko lokalny
   albo z tego samego źródła.

Później, nie dla pierwszej wersji: przeciąganie między kontrolkami w ogóle, menu kontekstowe, chowanie i dokowanie
paneli, dziedziczenie formularzy (jak dziedziczenie wizualne w Delphi).

## Składnia: XML czy coś jak `.dfm`

Propozycja: **zostaje XML**, a ramki (A) biorą z `.dfm` to, co w nim naprawdę potrzebne. Powody:

- `.dfm` opisuje obiekty z właściwościami i współrzędnymi (`Left`, `Top`, `Width`); sform celowo nie ma wyglądu
  ani współrzędnych (ADR 0002, 0046), więc zostałaby z `.dfm` sama składnia `object … end`.
- XML ma schemat (`schema/sform.xsd`, ADR 0042), który sprawdza plik w każdym edytorze, a edytor zmienia tekst
  z zachowaniem komentarzy (gostudiogo ADR 0001 pkt 1); obie rzeczy działają dziś.
- Gdy formularze pisze edytor, składnia pliku waży mniej niż przy pisaniu ręcznym.
- Krótszy zapis da się dodać kiedyś jako drugą składnię tego samego drzewa (parser i rejestr są wspólne), jeśli
  XML okaże się uciążliwy. Nie ma potrzeby robić tego teraz.

## Strona Pascala (gopasgo)

Stan według repozytorium (2026-12-21): są rekordy z metodami i właściwościami (ADR 0006, 0009), moduły gospodarza
z metodami w Go i `Call.Self`, `unit` z wołaniem procedur z Go (`CompileUnit`, `Module.New`, `Instance.Call`,
ADR 0007), daty i `Currency`. Czyli to, czego ADR 0036 pkt 2–5 wymagał od gopasgo do mostu, już jest. Poza zakresem
są klasy, wskaźniki, typy proceduralne i warianty.

Ocena sesji SFORM (do porównania z odpowiedzią PASCAL niżej):

- **Obiekty nie są potrzebne na start.** W Delphi edytor w Delphi potrzebował klas, bo kontrolki VCL to klasy
  dziedziczone przez program. U nas kontrolki są w sform (Go), a skrypt dostaje je jako rekordy gospodarza
  z uchwytem. Stan edytora (lista otwartych plików, szkice, historia cofania) da się trzymać w tablicach
  dynamicznych rekordów. Słownik i lista napisów lepiej jako moduł gospodarza niż w języku.
- **Typy proceduralne nie są potrzebne,** bo zdarzenia wiążą się po nazwie (`FilesChange`). Egzemplarz ramki (A)
  dochodzi jako argument (`procedure CodeChange(const Key: string)`).
- **Ciężką pracę robią moduły gospodarza w Go:** parsowanie sform, kolorowanie, sprawdzanie programu, pliki
  projektu. Skrypt w Pascalu jest wtedy klejem interfejsu, tak jak w Delphi IDE kompilator był osobną biblioteką.
  Edytor „w Pascalu” znaczy więc: logika okien w Pascalu, usługi w Go.
- **Most** (ADR 0036 pkt 7: osobne repozytorium, zależne od wydanych tagów obu projektów) generuje moduł gospodarza
  z kontraktu formularza: rekord na kontrolkę, właściwości `Value`, `Visible`, `Enabled`, procedury `ShowModal`,
  `Confirm`, `Close`.

**Odpowiedź sesji PASCAL** (2026-12-21, stan gopasgo na 3c047f9, bez pomiarów) zgadza się z tą oceną. Taki
edytor się da napisać, jeśli Pascal jest klejem i obsługą zdarzeń, a tekst, drzewa, słowniki i historia cofania
żyją w Go za uchwytami. Jako „Delphi w Delphi” z całym stanem w skrypcie dziś za mało.

- Wystarczą tablice rekordów i indeksy. Słownik powinien być modułem gospodarza. Tekst plików i cofanie powinny
  być w kontrolce po stronie Go, bo napisy UTF-16 z semantyką wartości kosztują przy MB tekstu.
- Brak typów proceduralnych nie blokuje kontrolek tworzonych w czasie działania, jeśli zdarzenie dostaje
  identyfikator nadawcy (`TabClose(Handle)`). Odpadają porównywarki (sortuje Go) i wywołania zwrotne
  (zamiast nich nazwa procedury jako napis).
- **Obiektów PASCAL dziś nie rekomenduje.** Klasa bez dziedziczenia wnosi niewiele ponad rekordy z metodami
  i właściwościami. Pełne klasy wymagają zmiany ADR 0001 pkt 7 gopasgo, sterty z `nil`, `Create`/`Free`
  i wykrywaniem użycia po `Free`, `is`/`as`, a w praktyce także `try`/`finally`. To dużo prób na dcc64 (K3)
  i największy możliwy krok dla gopasgo.
- **Długo żyjąca instancja** jest przewidziana (`Module.New`, `Instance.Call`, `Steps` na wywołanie). Luki:
  `Memory` ogranicza pojedynczy przydział, a nie sumę instancji; nie ma testu wielogodzinnej sesji; błąd
  wykonania w zdarzeniu może zostawić stan zmieniony w połowie.
- **Braki do mostu poza ADR 0036:**
  - obsługa błędów gospodarza wzorcem `TryOpen(...): Boolean`, bez wyjątków (`try`/`except` dziś
    `syn.unsupported`);
  - brak wywołań Go→skrypt w trakcie wywołania (VM nie jest wielowejściowa), więc zdarzenia idą kolejką. sform
    i tak tak działa: zdarzenia jednego okna są po kolei, a `ShowModal` czeka w Go;
  - argumenty `Instance.Call` tylko skalarne;
  - przeładowanie kodu kończy się nową instancją ze stanem od zera;
  - debugera nie ma, a w edytorze napisanym w sobie samym prędzej czy później będzie potrzebny.

Każdy z tych braków wymaga decyzji Michała po stronie gopasgo. Do pierwszej próby (pkt 2–3 niżej) wystarczą:
limit pamięci instancji i, ewentualnie, rekord jako argument `Instance.Call`. Klucz ramki (A) przejdzie jako napis.

## Proponowana kolejność

1. **Decyzja Michała:** czy most do Pascala wraca jako druga droga obok slogic (ADR 0036 pkt 15 zostawił to
   otwarte). sform nie musi wybierać: oba języki stoją na `AddProgram`.
2. **Pierwsza próba mostu** na polach tekstowych i przyciskach (plan z ADR 0036), po v0.1.0 sform i pierwszym
   wydaniu gopasgo.
3. **sform: A, E i B**, w tej kolejności. Każdy z nich przyda się zwykłym aplikacjom, a razem wystarczą na mały
   program próbny: notatnik z drzewem plików, kartami z edytorem kodu i zapisem.
4. **sform: C, D i F** i edytor właściwy.
5. **Obiekty w Pascalu** tylko wtedy, gdy próba z pkt 3 pokaże stałe obejścia (np. równoległe tablice zamiast
   jednej struktury, ręczne liczniki uchwytów).

To samo (A i E, potem adresy stron i nawigacja między nimi) jest pierwszym krokiem do aplikacji webowych poza
formularzami.

## Decyzja Michała z 2026-12-21

- **[U] Edytor napisany w sform odkładamy na dalszą przyszłość** („przeniesienie slogic studio zostawię na dalszą
  przyszłość”).
- **[U] Sesja PASCAL oszacuje adaptery**, które pozwoliłyby przepisać programy demonstracyjne slogic na Pascala,
  i to, czego do tego dziś brakuje (prośbę przekazuje Michał).
- **[U] Sesja SFORM zostaje przy interfejsie.** Punkty A–F czekają tu jako lista możliwych prac, bez decyzji
  o kolejności i bez zlecenia.
