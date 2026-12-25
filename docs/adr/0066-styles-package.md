# 0066 Style jako całość w pakiecie `sform/styles`

Status: **[U] przyjęty** (Michał, 2026-12-25: „moim zdaniem style powinny być jako całość, w jednym miejscu, znaczy
CSS/czcionki i ew. ikony … możemy wszystkie style i ich elementy dołączać np. do naszego runnera”; potem „tak, jeden
pakiet sform/styles”); szczegóły niżej **[P]**.

## Kontekst

Do 2026-12-25 kolory pięciu styli nazwanych (`coffee`, `rainy-day`, `storm`, `graphite`, `laboratory`) leżały
w rdzeniu (`sform/assets/themes.css`, ADR 0052), a kroje, które trzy z nich wskazują, tylko w demo
(`cmd/sformdemo/fonts`). Program bez demo dostawał więc styl bez jego kroju, a krój spadał na systemowy. Właściciel
chce dalszych styli (red herring, white elephant, silver lining, blue-sky thinking, rose-coloured, red tape, smoke
and mirrors), także z innymi krojami i ikonami.

## Decyzje

1. **[U] Jeden pakiet `sform/styles`, styl jako całość.** Styl to jeden wpis w `sform/styles/looks.go`: nazwa,
   podpisy po angielsku i polsku, czy jest ciemny, kroje z pakietu i zmienne `--sf-*`. Kroje leżą raz
   w `sform/styles/fonts` (woff2, licencje OFL, `SOURCES.tsv` z adresem i sumą) i są wspólne dla styli. Program
   włącza wszystkie jednym wywołaniem `styles.Install(app)`; podgląd bez `App` dostaje je przez
   `rt.Styles = styles.All()`.
2. **[P] Rdzeń ma tylko wygląd podstawowy**: systemowy (pusta nazwa), `light` i `dark`, bez krojów do pobrania.
   Program, który nie chce styli (np. mała usługa), nie płaci za nie. Rdzeń nie zna pakietu (pakiet zależy od
   rdzenia, nie odwrotnie).
3. **[P] Mechanizm w rdzeniu: `sform.Style` i `App.Styles`.** `Style{Name, Captions, Dark, CSS, Files}`; arkusz
   strony to arkusz biblioteki, potem `CSS` każdego stylu, na końcu `App.CSS` programu (może je zmienić). Każda
   strona podaje pliki stylów pod `style/` (np. `style/inter-latin.woff2`), więc adres w arkuszu jest względny
   i działa także pod przedrostkiem (podgląd w Studio, `/play/run/1/`). Bez `App.Themes` użytkownik wybiera spośród
   wyglądów wbudowanych i wszystkich `App.Styles`; podpis stylu bierze się z `Captions` w języku programu.
   `sform.Themes(lang, styles...)` zwraca tę listę z podpisami. `Runtime.Styles` dostaje style z `App` jak
   `Markdown`.
4. **[P] Strona dostaje `@font-face` tylko krojów swojego stylu**, a przeglądarka pobiera plik dopiero przy użyciu
   kroju, raz (pamięć podręczna dobę). Pliki nie wychodzą poza program (żadnego adresu zewnętrznego, test).
5. **[P] Czytelność sprawdza test**: każdy styl ma kontrast według WCAG 2.2 co najmniej 4,5:1 dla tekstu, tekstu
   pomocniczego, błędu, powodzenia, ostrzeżenia i informacji na tle pola, tekstu na tle strony i tekstu na
   akcencie, oraz 3:1 dla akcentu na tle pola (`TestContrast`). Przy przenosinach `rainy-day` nie spełniał tego dla
   powodzenia (4,46:1): `--sf-ok` zmieniony z `#15803d` na `#14773a`. `rainy-day` dostał też Noto Sans z pakietu
   po krojach systemowych (Optima, Candara), żeby system bez nich miał krój z programu.
6. **[P] Siedem nowych styli** (2026-12-25), nazwy z angielskich idiomów, znaczenie w kolorze, kroje z tych, które
   pakiet już ma (żaden plik nie został pobrany):

   | Nazwa | Podpis pl | Pomysł | Krój |
   |---|---|---|---|
   | `red-herring` | Fałszywy trop | srebrzysta łuska, czerwony akcent | Figtree |
   | `white-elephant` | Biały słoń | kość słoniowa, duże zaokrąglenia | Nunito Sans |
   | `silver-lining` | Srebrna podszewka | ciemny grafit, srebrny akcent | Inter |
   | `blue-sky` | Błękitne myślenie | jasne niebo, zaokrąglony krój | Rubik |
   | `rose-coloured` | Różowe okulary | pudrowy róż, łagodny kontrast | Lato |
   | `red-tape` | Czerwona taśma | urzędowy papier, czerwony akcent, ostre narożniki | Public Sans |
   | `smoke-and-mirrors` | Dym i lustra | dymny fiolet, połyskliwy akcent | Source Sans 3 |

   `red-tape` miał mieć krój maszynowy; pakiet takiego nie ma, a pobranie nowego kroju (np. Courier Prime, OFL) to
   osobny krok.
7. **[P] Ikony stylu: kolejny krok.** Zestaw ikon będzie częścią stylu tak samo jak krój (Hugeicons Free albo
   Phosphor, MIT, rozpoznane w proxime.chat, `docs/icons_v0_1.md` tam), przez istniejący zaczep `App.Icons`
   rozszerzony o wybór według stylu. Do ustalenia razem z wyborem zestawu i przypisaniem 62 znaczeń.

## Koszt (pomiar 2026-12-25)

CSS dwunastu styli: ok. 6 KB. Kroje: 14 rodzin, 30 plików woff2, 1,1 MB (te same, które miało demo; teraz w każdym
programie, który importuje `sform/styles`). Rdzeń bez pakietu: o ok. 2,7 KB CSS mniej niż przed zmianą.

## Konsekwencje

- Program, który używał nazw `coffee` … `laboratory` z samego rdzenia, musi dopisać `styles.Install(app)`;
  bez tego nazwa zostaje atrybutem strony bez reguł (wygląd podstawowy). Dotyczy `slrun` (goslogicgo, SLOGIC)
  i Studio (gostudiogo, STUDIO): obie sesje dostały wiadomość.
- Demo bierze kroje z pakietu (`styles.Fonts`, `styles.FontFaces`), także dla strony porównania krojów.
- Wymaganie APP-019, testy `sform/styles` (`TestFonts`, `TestStyles`, `TestInstall`, `TestContrast`).
