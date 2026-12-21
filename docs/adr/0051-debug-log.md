# 0051 Dziennik debugowania: `<debug>`

Status: przyjęta [U] · 2026-12-20

## Kontekst

Michał chce wskazać w formularzu miejsce, w które program (przede wszystkim slogic) dopisuje wiersze debugowania
w wersji deweloperskiej, z wyglądem ekranu terminala.

## Decyzja

1. **[U] Element `<debug lines="N"/>`** (Michał, 2026-12-20): nazywa funkcję, nie wygląd; `lines` to wysokość
   w wierszach tekstu, jak `lines` pola tekstowego (domyślnie 8). Najwyżej jeden w formularzu, bez nazwy
   i bez wartości dla programu.
2. **[U] Widoczny tylko przy włączonym debugowaniu** (wariant A): `App.Debug = true` w programie, a w podglądzie
   (`Preview`) zawsze. Bez tego elementu nie ma na stronie i nie zajmuje miejsca, więc ten sam plik służy wersji
   deweloperskiej i produkcyjnej. Odrzucone: zawsze widoczny (trzeba by usuwać go przed wydaniem) i panel
   dokładany sam do okien bez `<debug>` (wygląd, o który okno nie prosiło).
3. **[U] Program pisze przez `Window.Debug(text)`**: każdy wiersz tekstu to wiersz dziennika, okno trzyma 500
   ostatnich; przy wyłączonym debugowaniu nic się nie dzieje. Dziennik ma własną blokadę, więc można pisać także
   poza zdarzeniem; wiersze pokazują się z odpowiedzią na następne zdarzenie.
4. **[P] Wygląd odbiorcy HTML:** ciemne tło, zielone pismo o stałej szerokości, jednakowe w każdym motywie, żeby
   dziennik nie mylił się z treścią; przewijanie do ostatniego wiersza; `role="log"`. Odbiorca tekstowy rysuje
   nagłówek i ostatnie wiersze. Podgląd zapisuje w dzienniku wywołania procedur.

5. **[U] Zwijany do jednego wiersza** (Michał, 2026-12-20): nagłówek „Dziennik debugowania” zwija i rozwija
   dziennik jak zwijaną grupę (`<details>`, mechanizm `open`, ADR 0023); zwinięty to jeden wiersz z ostatnim
   wpisem. Okno pamięta stan przy następnych zdarzeniach; na starcie dziennik jest rozwinięty.

## Skutki

`sform/debug.go`, `assets/debug.css`, `assets/debug.js`; `App.Debug`, `Window.Debug`; wymaganie CTL-054; galeria
`34-events`.
