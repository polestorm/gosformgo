# Decyzje

Ustalenia z rozmowy właściciela z Claude'em (sesja „GUI”, 2026-12-14 i 2026-12-15) były najpierw jednym plikiem
z punktami numerowanymi od 1 do 29. Przy zakładaniu repozytorium (2026-12-15) plik rozbito na ADR-y bez zmiany
treści; numery punktów zostały, bo odwołują się do nich kod, testy i same decyzje.

| ADR | Temat | Punkty |
|---|---|---|
| [0001](0001-scope-and-acceptance.md) | zakres, plan, kryteria gotowości MVP | — |
| [0002](0002-format.md) | format: własny XML bez wyglądu, nazwa | 1–5 |
| [0003](0003-form-and-program.md) | formularz a program: nazwy jako kontrakt | 6–13a |
| [0004](0004-vocabulary-and-syntax.md) | słownik i składnia; tabela (19), kontrolki jako podprojekty (19a), panele (19b) | 14–22 |
| [0005](0005-behaviour.md) | zapis zwrotny, walidacja, opóźnienie, własny skrypt | 23–27a |
| [0006](0006-designer.md) | kreator graficzny | 28–29 |
| [0007](0007-gogridgo.md) | GoGridGo a tabela sform | — |
| [0008](0008-decimal-and-time.md) | liczba dziesiętna i data po stronie programu | — |
| [0009](0009-secret-file-document.md) | hasło, wybór pliku, dłuższy tekst; fragmenty skryptu | — |
| [0010](0010-app-windows-progress-themes.md) | program z wieloma formularzami, okna modalne (opt-in `App.ModalOverForm`: okno nad obrazem formularza), postęp, motywy | — |
| [0011](0011-sessions.md) | egzemplarze formularzy z identyfikatorem; wielu użytkowników, `Ask`, „od nowa” | — |
| [0012](0012-grid-component.md) | komponent tabeli: zapis, nazwy atrybutów, kontrakt, etapy | 19 |
| [0013](0013-lookup.md) | wybór zapisu `<lookup>`: kolumny listy w pliku, `Lookup[R]`, zachowanie | 6 |
| [0014](0014-files.md) | załączniki `<files>`: lista plików, otwieranie, usuwanie | 6 |
| [0015](0015-tree.md) | drzewo `<tree>`: klucz i rodzic, `Tree[R]`, błędne dane | 6 |
| [0016](0016-calendar.md) | plan miesiąca `<calendar>`: wpisy w dniach, `Calendar[R]`, zdarzenia dnia i wpisu | 6 |
| [0017](0017-focus-and-preview.md) | kursor po otwarciu (`focus`, `SetFocus`), podgląd bez programu, strona kontrolek | 6 |
| [0018](0018-icons.md) | ikony podawane znaczeniem, rysunki z zestawu Lucide | 6 |
| [0019](0019-validation.md) | sprawdzanie wartości: kiedy, formaty, komunikaty, przycisk domyślny i anulowanie | 9 |
| [0020](0020-lists.md) | lista do ułożenia `<sortlist>` i dwa panele `<transfer>` | 8 |
| [0021](0021-markdown-note.md) | markdown w notatce, konwerter podłącza program; diagram `format="mermaid"` przez ten sam konwerter (pkt 9) | 7 |
| [0022](0022-dialogs.md) | okna dialogowe `RegisterDialog`, `result` na przycisku | 6 |
| [0023](0023-opened-parts.md) | otwarta zakładka i zwinięta grupa: pamięć egzemplarza i pinezka | 6 |
| [0024](0024-number-meaning.md) | znaczenie liczby: `format="money"` i `format="quantity"` | 6 |
| [0025](0025-markdown-field.md) | pole tekstowe z formatowaniem: pasek i podgląd markdown | 8 |
| [0026](0026-date-picker.md) | własne okienko daty i godziny, włączane przez program | 8 |
| [0027](0027-rich-text.md) | pisanie w gotowym tekście, źródło na życzenie (prototyp) | 8 |
| [0028](0028-slider-and-stages.md) | suwak `as="slider"` i przebieg etapów `<stages>` | 8 |
| [0029](0029-checklist.md) | lista kontrolna `<checklist>`: odpowiedzi i komentarze | 8 |
| [0030](0030-history-and-signature.md) | historia zapisu, zmiany wartości (`Snapshot`, `Changes`) i podpis | 8 |
| [0031](0031-matrix.md) | macierz `<matrix>`: ocena z dwóch skal, poziomy i ich znaczenie | 6 |
| [0032](0032-viewer.md) | podgląd pliku `<viewer>`: PDF, obraz, tekst | 5 |
| [0033](0033-spelling.md) | sprawdzanie pisowni przez przeglądarkę, opt-in, przełącznik użytkownika | 7 |
| [0034](0034-inherited-attributes.md) | atrybuty dziedziczone przez kontenery: opcje w dół, stan zamyka | 5 |
| [0035](0035-text-renderer.md) | odbiorca tekstowy: ASCII i Unicode, układ responsywny, kopiowanie (etapy) | 10 |
| [0036](0036-pascal-procedures.md) | procedury formularza w Pascalu (gopasgo): dwa pliki jak w Delphi, rekordy gospodarza; propozycja | 7 |
| [0037](0037-menu.md) | menu okna `<menu>`/`<submenu>`/`<menuitem>`, skróty jak w Delphi (Ctrl to ⌘ na Macu), zakazane skróty, próba `/play/keys` | 9 |
| [0038](0038-toolbar.md) | pasek narzędzi `<toolbar>`/`<tool>`: same ikony, zawijanie, tylko na górze, przycisk przełączany | 8 |
| [0039](0039-split-and-status.md) | podział okna `<split>` z przesuwaną granicą i pasek stanu `<status>`/`<cell>` | 7 |
| [0040](0040-confirm.md) | pytanie przed czynnością: `confirm` na przycisku, pozycji menu i paska, `confirmdelete` na liście plików i tabeli; jedno wywołanie pytania w programie `Window.Ask(Question)` (pkt 24), pytanie o usunięcie `Kind: "delete"` z `Subject` (pkt 25) | 7 |
| [0041](0041-standard-actions.md) | czynności standardowe: `type="save|delete|new|cancel|first|prior|next|last"` na przycisku, pozycji menu i paska, metoda `Action` | 3, 7 |
| [0042](0042-vocabulary-and-schema.md) | publiczny opis słownika `Vocabulary` (zdarzenia, warunki atrybutów, grupa palety `Category`, pkt 8) i schemat XSD `schema/sform.xsd` | 1, 8 |
| [0043](0043-var.md) | jedna reguła dla atrybutów: stałe, chyba że `var="…"` albo klamra | 1, 3, 4 |
| [0044](0044-grid.md) | `<grid>` zamiast `<table>`: jedno słowo dla tabeli na ekranie, `table` zostaje dla bazy | 19 |
| [0045](0045-shared-events.md) | zdarzenia wspólne `onclick`, `onenter`, `onexit`, `onhover`; strona wysyła tylko słuchane, kontener w kontrakcie | 18 |
| [0046](0046-layout.md) | układ: `layout`, `fixed`, `captions`, `<group as="family\|area">`; `caption` zamiast `label`; bez `panels`, `tabs`, `fields` | 2, 4, 19b |
| [0047](0047-dynamic-program.md) | program bez struktury Go (slogic, *pas): `App.AddProgram`, `Program.Listens`/`Handle`, stan okna w sform, `Window.Get`/`Set`, okna w dwóch krokach, siatki (`GridProgram`), wybór zapisu, klamry, listy, `UserError.Element`, `destroy` | 13, 45 |
| [0048](0048-field-tools.md) | narzędzia pola `tools="copy clear"`: kopiowanie i czyszczenie wykonuje biblioteka, dziedziczone przez kontenery i `<form>` | 4, 34 |
| [0049](0049-column-number-format.md) | liczba w kolumnie bez `type`: `format="money\|quantity"` i `decimals`, bez wzorców wyglądu; kolumna wymaga liczby | 4, 24 |
| [0050](0050-empty-cells.md) | puste komórki liczby i daty: wskaźnik w wierszu, `nil` to pusto; program bez struktury Go dostaje i podaje `nil` | 12, 47 |
| [0051](0051-debug-log.md) | dziennik debugowania `<debug lines>`: tylko przy `App.Debug`, wiersze przez `Window.Debug` | 4, 17 |
| [0052](0052-appbar-themes.md) | pasek aplikacji `<appbar>` (nazwa, wersja, `<user>`, `<themes>`, `<close>`), style wbudowane w bibliotekę (od ADR 0066 w pakiecie `sform/styles`) | 4, 17 |
| [0053](0053-last-page-closed.md) | `App.LastPageClosed`: program dowiaduje się, że zamknięto ostatnią stronę aplikacji | 17 |
| [0054](0054-apps-and-studio.md) | rozeznanie: aplikacje w sform i edytor napisany w sform z Pascalem (ramki, kod, podgląd, lista właściwości) | — |
| [0055](0055-xsd11-schema-check.md) | schemat XSD 1.1 z regułami parsera (`schema/sform11.xsd`) i sprawdzanie nim jako opt-in w osobnym module `xsdcheck` | 1, 8 |
| [0056](0056-qms-controls.md) | kontrolki dla QMS.Studio: termin `due`, `<links>`, `<lifecycle>`, `<diff>` (do zatwierdzenia); dalej pomiary | 1 |
| [0057](0057-wizard.md) | kreator `<wizard>` z krokami `<page>`: jedyna treść okna na szarym tle, postęp, stopka z `App.HelpLink`; zatwierdzone 2026-12-22 | 1 |
| [0058](0058-sign-in-window.md) | logowanie własnym oknem programu: `App.Guard`, `App.SettingsOwner`, `Window.Restart`; zlecenie SLOGIC | 1 |
| [0059](0059-domain-controls.md) | kontrolki dziedzinowe: pole `domain` i test granicy teraz, moduły, API rozszerzeń i przestrzenie nazw po spełnieniu warunku | 1 |
| [0060](0060-hidden-content.md) | treść poza widokiem: pasek przewijania stale widoczny (`App.SystemScrollbars` wyłącza) i cień przy krawędzi | 1 |
| [0061](0061-form-data.md) | dane formularza w XML (`*.sdata.xml`, `<value name>`), osobno od szablonu; krok 1: czytanie, zapis, podgląd i galeria | 1 |
| [0062](0062-guarded-preview.md) | `Preview.Guarded`: podgląd pod nazwą publiczną, gdy dostępu pilnuje wywołujący (wyjątek od K5, tylko podgląd) | 1 |
| [0063](0063-file-browser.md) | własne okno wyboru pliku i katalogu z adapterami `io/fs.FS`; rozeznanie, odłożone | 1 |
| [0064](0064-print.md) | wydruk jako trzeci odbiorca (HTML do druku), atrybut `print`, tryby card/blank/sheet, PDF przez moduł `gosformgo/pdf` (gopdfgo), opt-out w programach; propozycja | 1 |
| [0065](0065-chart.md) | wykres `<chart>`: wartości jak w `<grid>` z `*.sdata.xml`, wykres z wierszy tabeli (`source`, do oceny), rysunek przez `App.Chart`, bez niego tabela; przyjęty, krok 1 wdrożony | 1 |
| [0066](0066-styles-package.md) | style jako całość w pakiecie `sform/styles` (kolory, kroje, ikony), `styles.Install`, `sform.Style` i `App.Styles`; rdzeń z wyglądem podstawowym; 7 nowych styli | 1 |
| [0067](0067-godecimalgo.md) | `sform.Decimal` to typ z `godecimalgo` v0.1.1 (do 200 cyfr, `Quo`/`Round` ze sposobem zaokrąglenia, bez `==`), pierwsza zależność rdzenia; wynik programu zaokrąglany do miejsc pola | 1 |

Pytania bez decyzji: [open-questions.md](open-questions.md). Przykłady formularzy: [../examples.md](../examples.md).
