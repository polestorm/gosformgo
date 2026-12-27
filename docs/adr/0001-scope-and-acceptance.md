# 0001 Zakres, plan i kryteria gotowości MVP

Status: **przyjęty** · 2026-12-15 (Michał: „zgoda, załóż repozytorium gosformgo i zacznij od kroku 1”)

## Cel

Projektować interfejsy programów w Go podobnie jak w Delphi: z gotowych kontrolek, w pliku formularza
niezależnym od kodu, z procedurami zdarzeń podpinanymi po nazwie, docelowo także w kreatorze graficznym.
Rozważania nie dotyczą obecnych projektów (ksefbridge itd.).

Dopisek z 2026-12-15: po MVP pierwszą próbą na prawdziwym programie ma być ksefbridge, na osobnej gałęzi,
bez dotykania `main` (pkt 5 planu).

## Decyzje

1. **Nazwy.** Format nazywa się sform (StormForm) i nie jest związany z Go (ADR 0002 pkt 3). Jego implementacja
   w Go to repozytorium `gosformgo`, moduł `github.com/polestorm/gosformgo`, w rodzinie go*go: Apache 2.0,
   przeznaczone do publikacji, reguły wspólne z `~/.claude/CLAUDE.md`. Biblioteka leży w pakiecie `sform`
   (katalog główny mieści tylko cztery pliki).
2. **Zależności:** wyłącznie biblioteka standardowa Go, bez cgo.
3. **Bez mierzonego porównania z konkurencją** (reguła rodziny z 2026-12-07): nie ma biblioteki robiącej to samo,
   a pomiar czasu rysowania formularza nic nie mówi. README ma tabelę cech bez medali i liczb;
   `docs/methodology.md` mówi dlaczego.
4. **MVP** to stan, w którym karta niezgodności według QMS przechodzi wszystkie etapy bez obejść (decyzja Michała
   z 2026-12-16; wcześniej: przepisanie ekranów ustawień i certyfikatu ksefbridge, próba zarzucona 2026-12-15).
5. **Plan** (kolejność zaproponowana przez Claude'a 2026-12-15 i przyjęta):
   1. repozytorium w układzie rodziny, ustalenia jako ADR-y, wymagania z testem pokrycia;
   2. przebudowa na kontrolki w osobnych obszarach (ADR 0004 pkt 19a) razem z typami liczby i daty;
   3. kontrolki potrzebne ksefbridge: hasło, wybór pliku, dłuższy tekst, przejścia między formularzami,
      postęp długiej operacji;
   4. komponent tabeli, zakres pierwszy: przeglądanie z akcjami w wierszu (ADR 0004 pkt 19, ADR 0007);
   5. próba na karcie niezgodności według QMS (do 2026-12-15: na ksefbridge, zarzucona).
   Drugi odbiorca (terminal) i kreator (ADR 0006) dopiero po próbie.

## Kryteria gotowości MVP

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | plik sform sprawdzony bez programu: błąd ma stały kod i numer wiersza | testy | R |
| K2 | ten sam plik i te same wartości dają ten sam HTML co do bajta | testy wzorców | D |
| K3 | niezgodność programu z formularzem wykryta przy starcie, wszystkie braki naraz | testy | R |
| K4 | o stanie decyduje program: strona nie zmieni kontrolki ukrytej, wyłączonej ani tylko do odczytu | testy | I |
| K5 | serwer zdarzeń odpowiada tylko lokalnie i tylko stronie z żetonem | testy | I |
| K6 | wrogie wejście (plik sform, zdarzenie): kod błędu, bez paniki, limity; fuzzing ≥ 24 h rdzenia na fuzzer | testy, stacje fuzzingu | I |
| K7 | każda kontrolka w swoim obszarze; dodanie kontrolki nie zmienia cudzych plików | przegląd, test układu | E |
| K8 | zależności: tylko biblioteka standardowa i moduły go*go z wydanego tagu (od ADR 0067: `godecimalgo`), `CGO_ENABLED=0` | `TestDependencies`, CI | I |
| K9 | karta niezgodności według QMS przechodzi wszystkie etapy bez obejść | `sformdemo` (plan, krok 4e) | O |
| K10 | README i dokumentacja według reguł rodziny | przegląd | O |

Stan kryteriów: `docs/roadmap.md`.
