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
7. **[P] Zamknięcie** zamyka wszystkie okna użytkownika (`CloseOwner`), woła `App.Quit(owner)` we własnej
   gorutynie (program na maszynie użytkownika może np. zatrzymać serwer) i prowadzi na stronę `~closed/`
   z komunikatem i przyciskiem, który otwiera aplikację od nowa. Bez pytania o niezapisane dane (na później).

## Skutki

`sform/appbar.go`, `sform/theme.go`, `assets/appbar.*`, `assets/themes.css`; pola `App.Name`, `Version`, `User`,
`Quit`, `Themes`; `Themes(lang)`; wymaganie CTL-055; galeria `21-menu` i okno główne demo. Demo bierze listę stylów
z biblioteki.
