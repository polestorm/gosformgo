# 0021 Markdown w notatce

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

Instrukcja nad formularzem albo opis procedury potrzebuje list, wyróżnień i odnośników. `<note as="document">`
(ADR 0009) pokazuje tylko czysty tekst. Markdown nazywa rolę tekstu, a nie wygląd, więc nie kłóci się z ADR 0002.

## Decyzja

1. **[U] Opcja notatki, nie nowy element**: `<note format="markdown">`. Działa też z `as="document"` (pole
   z przewijaniem) i z `tone`, ale nie ze znaczkiem `as="badge"`.
2. **[U] Konwerter podłącza program**: `app.Markdown = markdown.Render` (gomdgo). `sform` nadal korzysta tylko
   z biblioteki standardowej (K8), a program bez markdown nie rośnie. BBCode i własny parser odrzucone.
3. **[P] Brak konwertera to błąd przy dodawaniu formularza**, więc `App.Markdown` ustawia się przed nim. Przy samym
   `Bind` i w `sform render` notatka pokazuje źródło jako zwykły tekst.
4. **[P] Za bezpieczny HTML odpowiada podłączona funkcja**: wynik idzie na stronę bez zmian. gomdgo domyślnie
   wypisuje surowy HTML jako tekst i sprawdza adresy. Polityka strony (`default-src 'self'`) nie pozwala też na
   skrypty w treści ani na obrazy z obcych serwerów.
5. **[P] Tekst od programu** (`Note.Text`) też jest markdown. Gdy zawiera dane wpisane przez użytkownika, ich znaki
   `*` i `_` zadziałają jako wyróżnienia.
6. **[P] Odnośnik otwiera nową kartę**, żeby wypełniany formularz nie zniknął.
7. **[P] Etykiety, podpowiedzi i komunikaty zostają zwykłym tekstem.**
8. **[U] Diagramy Mermaid przez konwerter programu** (Michał, 2026-12-23: „Diagramy mermaid tak, mamy nasz mermaid
   (gomermaidgo)”). Rdzeń nie dostaje kontrolki diagramu ani zależności: blok ```` ```mermaid ```` w notatce
   markdown rysuje funkcja, którą program podaje gomdgo (`Config.CodeBlocks`), a ta woła gomermaidgo. Demo robi to
   w `cmd/sformdemo/diagram.go` z gomermaidgo v0.3.3 (podpisany tag) i pokazuje przykład „Diagram”. SVG
   z gomermaidgo ma tylko atrybuty prezentacji, więc przechodzi przez CSP strony bez zmian; tło jest białe, bo
   kreski są czarne, a motywy bywają ciemne. Diagram z błędem zostaje kodem z komunikatem. Odbiorca tekstowy
   pokazuje źródło diagramu.
9. **[U] Sam diagram: `<note format="mermaid">`** (Michał, 2026-12-24: „zrób 1 i 2”, po propozycji, żeby diagram
   bez otoczki markdown był kolejną wartością `format`, a nie elementem `<mermaid>`, `<external type>` ani
   `<code syntax>`). **[P]** Szczegóły:
   - treść notatki to źródło diagramu; biblioteka zdejmuje wcięcie pliku i oddaje je konwerterowi programu
     (`App.Markdown`) jako blok ```` ```mermaid ````, z płotem dłuższym niż najdłuższy ciąg znaków ` w tekście.
     Osobnego zaczepu diagramu nie ma: program, który rysuje bloki mermaid w markdown, rysuje i ten format, a bez
     konwertera formularz nie przejdzie `App.Add` (jak markdown). Tekst od programu (`Note.Text`) też jest źródłem
     diagramu, więc diagram może zmieniać się z danymi;
   - sam plik bez programu i odbiorca tekstowy pokazują źródło;
   - kolejny język diagramu (np. PlantUML) to kolejna wartość `format` i blok z tym językiem, bez zmiany rdzenia.
   Diagram z kontrolkami w blokach (v2) odrzucony jako sprzeczny z K7 i ADR 0046; zamiast niego do rozważenia
   diagram reagujący na kliknięcie bloku (open-questions). Podgląd (`Preview`) nie dostaje osobnego pola: program
   podgląda z konwerterem, ustawiając `Runtime.Markdown` po `Preview.Run`, jak `/play/` w demo; tak ma zrobić
   Studio (sesja STUDIO). Wymaganie CTL-075, test `TestMermaidNote`, przykład „Diagram” w `/play/`.

## Koszt

Najmniejszy program z formularzem, macOS arm64, `-trimpath -ldflags="-s -w"`, 2026-12-15: 9,2 MB; z gomdgo
o 0,14 MB więcej, z gomdgo i gomermaidgo o 4,6 MB więcej.
