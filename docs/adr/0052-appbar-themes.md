# 0052 Pasek aplikacji `<appbar>` i style do wyboru

Status: przyjęta [U] · 2026-12-20

## Kontekst

Aplikacje na sform (demo, programy slogic) mają wyglądać jednakowo: nazwa i wersja aplikacji, zalogowana osoba,
wybór stylu i zamknięcie aplikacji zawsze w tym samym miejscu. Style istniały dotąd tylko w demo
(`cmd/sformdemo/themes.css`), a wybierało się je listą na stronie `/play`. SLOGIC prosiła o przełącznik stylów.

## Decyzja

1. **[U] Element `<appbar>`** (Michał, 2026-12-20; odrzucone `titlebar`, który opisuje wygląd i myli się z paskiem
   okna systemu, oraz `systembar`, który myli się z paskiem systemu operacyjnego). Stoi na samej górze formularza
   (grupa `@top`, jak `<menu>` i `<toolbar>`), najwyżej raz, zwykle w oknie głównym.
2. **[U] Nazwa i wersja zawsze, po lewej, bez zapisu w pliku:** `App.Name`, `App.Version` i skrót commitu, który
   `go build` zapisuje w binarce (z `+`, gdy drzewo miało zmiany poza commitem; `go run` go nie zapisuje).
   Zapis „Faktury 1.0 [af35]”: commit w nawiasie kwadratowym, 4 znaki, `+` wewnątrz nawiasu (Michał przez SLOGIC,
   2026-12-20; wcześniej 7 znaków po kropce). Commity wychodzą częściej niż wersje, stąd skrót przy wersji.
   Odrzucone: osobne elementy `<appname/>`, `<appversion/>` (pasek bez nazwy nie ma sensu).
3. **[U] Po prawej elementy wpisane przez autora**, w jego kolejności, każdy najwyżej raz:
   - `<user/>`: osoba według `App.User(owner)`; bez niej element niczego nie pokazuje;
   - `<themes/>`: wybór stylu;
   - `<close/>`: zamknięcie aplikacji.
4. **[U] Style w bibliotece** (`assets/themes.css`, część `Stylesheet`): jasny, ciemny, kawowy, deszczowy, burza,
   grafit, laboratorium, a pusta nazwa to wygląd domyślny za ustawieniem systemu. `Themes(lang)` podaje nazwy
   z podpisami. Kroje, których nie ma w systemie, program dołącza przez `App.CSS` (demo ma je w `fonts/`).
5. **[U] Wybór stylu jest w `<themes/>`**, a nie w nagłówku każdego okna. To zmienia wcześniej ustalony wariant A:
   jedno miejsce we wszystkich aplikacjach. `App.Themes` ogranicza listę (pusta: wszystkie wbudowane i style
   programu z `App.CSS` po nazwie), `App.Theme` jest domyślny i zawsze na liście.
6. **[P] Wybór obowiązuje we wszystkich oknach użytkownika:** strona przełącza się od razu, program tylko go
   zapamiętuje (`App` w pamięci, a przy `App.Settings` pod kluczem `~app`, więc także po ponownym uruchomieniu).
   Styl spoza listy jest pomijany.
6a. **[U] Cyfry równej szerokości w tabelach w każdym stylu** (Michał, 2026-12-20): komórki liczb i dat mają
   `tabular-nums` i krój z `--sf-figures` (domyślnie krój stylu). Pomiar w Chrome na macOS (szerokość
   „1111111111” i „8888888888” przy 16 px): równe w stylach systemowym, jasnym, ciemnym, burzy, grafit,
   laboratorium i deszczowym (Optima); nierówne w kawowym (Georgia: 68,8 i 95,4 px, cyfry nautyczne). Kawowy
   dostaje więc cyfry kroju systemu, a deszczowy po Optimie Segoe UI zamiast Candary, której cyfr nie da się
   sprawdzić na Macu. Tekst w tabelach zostaje w kroju stylu.
6b. **[U] Pasek przyklejony do samej góry strony, na całą jej szerokość** (Michał przez SLOGIC, 2026-12-20),
   także w oknie modalnym: tam stoi nad szarym tłem, a nie w okienku. Strona robi mu miejsce u góry
   (`position: fixed`, `--sf-appbar-height`).
7. **[P] Zamknięcie** zamyka wszystkie okna użytkownika (`CloseOwner`), woła `App.Quit(owner)` we własnej
   gorutynie (program na maszynie użytkownika może np. zatrzymać serwer) i prowadzi na stronę `~closed/`
   z komunikatem i przyciskiem, który otwiera aplikację od nowa. Bez pytania o niezapisane dane (na później).
8. **[P] Zamknięcie razem z oknem: `App.QuitCloses`** (zlecenie SLOGIC po próbie Michała w trybie okna, 2026-12-21).
   W programie biurkowym (okno `--app`, proces kończy się po zamknięciu) strona `~closed/` z przyciskiem powrotu
   prowadzi do programu, którego za chwilę nie będzie. Z opcją odpowiedź na `quit` nie wskazuje adresu, tylko każe
   stronie zamknąć okno (`window.close()`); gdy po 300 ms okno dalej jest, strona pokazuje zamiast formularza
   nazwę aplikacji i tekst „Aplikacja została zamknięta. Możesz zamknąć to okno.”, bez przycisku i bez dalszych
   żądań (arkusz już ma), więc program może skończyć zaraz po odpowiedzi. Przeglądarka pozwala skryptowi zamknąć
   tylko okno z jednym wpisem w historii (Chrome `--app`: po trzech przejściach `window.close()` nie zadziałało),
   dlatego przy tej opcji strona przechodzi między formularzami przez `location.replace` (`data-sf-replace`).
   Bez opcji nic się nie zmienia. Odrzucone: osobna strona zamknięcia ze skryptem (drugie żądanie do kończącego
   się programu).
9. **[P] Pytanie przed zamknięciem** (zlecenie Michała przez SLOGIC, 2026-12-21; zamyka „bez pytania o niezapisane
   dane” z pkt 7 tylko w tym sensie, że autor może zapytać): `<close>` przyjmuje `confirm`, `confirmskip`,
   `confirmanswers`, `confirmyes`, `confirmno` jak przycisk (ADR 0040), z tym samym oknem i domyślną odmową.
   Zgoda zamyka aplikację jeszcze w zdarzeniu odpowiedzi okna pytania (zaczep `answered` okna biblioteki), więc
   odpowiedź z przejściem na `~closed/` albo z zamknięciem okna (`QuitCloses`) dostaje strona okna pytania,
   a formularz, który pytał, już się nie ładuje (inaczej jego strona ścigałaby się z zamknięciem okien). Zgodę
   na stałe zapisujemy przed `App.Quit`. Klucz zgody nie zawiera nazwy formularza (`~appbar…`): pasek stoi
   w wielu formularzach, a zamyka się jedna aplikacja.

## Skutki

`sform/appbar.go`, `sform/theme.go`, `assets/appbar.*`, `assets/themes.css`; pola `App.Name`, `Version`, `User`,
`Quit`, `QuitCloses`, `Themes`; `Themes(lang)`; wymaganie CTL-055; galeria `21-menu` i okno główne demo. Demo bierze listę stylów
z biblioteki.
