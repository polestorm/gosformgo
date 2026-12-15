# Pomiary

Datowane, z commitem i sposobem pomiaru. Wpisy dopisujemy.

## 2026-12-14: tło wyboru drogi (przed założeniem repozytorium)

- Pomiar narzutu binarki, 2026-12-14, Go 1.26.6, darwin/arm64, `-trimpath -ldflags="-s -w"`, minimalne okno
  z jedną etykietą: „hello world” 1,64 MB, Gio v0.10.3 6,20 MB (+4,56 MB), Fyne v2.8.4 22,74 MB (+21,10 MB).
  Gio na windows/amd64 bez cgo: 6,72 MB. Fyne nie buduje się skrośnie bez cgo. Źródła pomiaru były
  w katalogu tymczasowym sesji i nie są zachowane.
- Gio i Fyne nie wymagają przeglądarki; Wails wymaga systemowego WebView.
- ksefbridge używa lokalnego serwera i przeglądarki w trybie aplikacji (`--app=`), stron z `html/template`
  i kilku kilobajtów zwykłego JS; buduje się bez cgo na trzy systemy (ok. 15 MB).
- W Go nie ma dojrzałego projektanta formularzy na poziomie Delphi.
- Odrzucone drogi: własna biblioteka natywnych kontrolek w stylu LCL (za droga), Lazarus jako projektant
  z plikami `.lfm` (układ w pikselach, kontrolki spoza listy, wydmuszka `.pas`), czysty HTML jako format
  (nie daje typowanego drzewa kontrolek ani wymienialnego odbiorcy).

## 2026-12-15: stan testów przy założeniu repozytorium

Go 1.26.6, darwin/arm64, drzewo robocze przed pierwszym commitem. `gofmt -l .` bez wyników, `go vet ./...` czysto,
`go test -race -count=1 ./...` przechodzi. Formularze kontrahenta i faktury sprawdzone ręcznie w Chromie przez
`cmd/sformdemo` (przebieg opisany w `docs/roadmap.md`). Panele sprawdzone na zrzutach przy szerokościach 1300,
800 i 520 px.

## 2026-12-15: przebudowa na elementy w osobnych plikach (krok 2)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie 6eba435. Wzorce HTML formularzy kontrahenta i faktury
bez zmian co do bajta (test bez `-update`); arkusz po podziale na fragmenty ma te same reguły (porównanie
posortowanych wierszy z wersją z 6eba435). `go test -race -count=1 ./...` przechodzi; 23 wymagania przyjęte.
