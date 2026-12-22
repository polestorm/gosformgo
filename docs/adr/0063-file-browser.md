# 0063 Własne okno wyboru pliku i katalogu (rozeznanie, odłożone)

Status: **odłożone** (Michał, 2026-12-22: „zapisz ADR i jeżeli nam to nie potrzeba dziś, to odłóżmy”). Rozeznanie
Claude'a, całość **[P]**; wracamy, gdy program będzie potrzebował wybierać pliki, które sam udostępnia (np. STUDIO
w wersji hostowanej, program na komputerze pracujący na dysku).

## Kontekst

Michał (2026-12-22): czy warto mieć okno wyboru pliku i katalogu niezależne od systemu i od tego, czy program działa
na serwerze, czy na komputerze, coś między Finderem a Eksploratorem Windows, z adapterami do systemów i środowisk,
żeby aplikacje miały je jednolite i powtarzalne.

## Dwa różne przypadki

1. **Plik z komputera użytkownika w przeglądarce.** Przeglądarka pozwala wybrać plik z dysku użytkownika tylko oknem
   systemowym (`<input type="file">`, w Chrome także File System Access API, też przez okno systemu). To zabezpieczenie
   przeglądarki, którego nie da się zastąpić. Tu zostaje dzisiejsze `<file>` i `<files>` (ADR 0009, 0014).
2. **Pliki, które udostępnia program**: katalog projektu na serwerze, załączniki w bazie, archiwum zip, a w wersji
   na komputer zwykły dysk (serwer to ta sama maszyna). Tu własne okno ma sens i tego dotyczy ten ADR.

## Propozycja

- **Okno biblioteki**, rysowane jak każde okno dialogowe (ADR 0022, wzór: `lookup_browse.go`): ścieżka okruszkowa,
  lista albo kafelki, sortowanie po nazwie, dacie i rozmiarze, filtr typów (`accept` jak w `<file>`), podgląd
  zaznaczonego pliku przez `<viewer>` (ADR 0032), klawiatura jak w Eksploratorze (strzałki, Enter wchodzi do katalogu,
  Backspace wraca, pisanie skacze do nazwy). To samo w HTML i w odbiorcy tekstowym, ten sam wynik co do bajta (K2).
- **Włączanie atrybutem** na `<file>` i `<files>`, np. `browse="program"` (nazwa do ustalenia); bez niego okno
  systemowe jak dziś. Wariant tylko na katalog: osobna wartość albo atrybut (`pick="folder"`).
- **Adaptery do czytania to `io/fs.FS`** z biblioteki standardowej, więc rdzeń zostaje bez zależności (K8): dysk przez
  `os.DirFS` z granicą `os.Root` (bez wyjścia poza wskazany katalog), pliki wbudowane (`embed`), zip
  (`zip.Reader`). Program podaje źródło przez `App` albo pole kontrolki (np. `File.Source fs.FS`).
- **Zapis** („Zapisz jako”, nowy katalog, zmiana nazwy) wymaga własnego małego interfejsu obok `fs.FS`; adaptery
  bazy danych i chmury pisze program, nie rdzeń.
- **Bezpieczeństwo**: w wersji hostowanej użytkownik widzi tylko to, co program mu daje (np. swój projekt), a nie dysk
  serwera; ścieżki z przeglądarki są tylko nazwami wewnątrz źródła, sprawdzanymi przez `fs.ValidPath` i `os.Root`.

## Do ustalenia, gdy wrócimy

1. Czy okno tylko wybiera, czy także zapisuje (nazwa nowego pliku, nadpisanie z pytaniem, ADR 0040).
2. Jedno okno dla plików i katalogów czy dwa tryby.
3. Nazwa atrybutu przełączającego z okna systemowego na okno programu.
4. Czy wynik to nazwa w źródle (ścieżka), czy od razu treść pliku jak w dzisiejszym `<file>`.

## Koszt

Duża kontrolka, porównywalna z `<grid>` i `<tree>` razem; część (lista, kolumny, klawiatura) można wziąć z istniejących
kontrolek.
