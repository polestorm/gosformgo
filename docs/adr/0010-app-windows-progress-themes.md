# 0010 Program z wieloma formularzami, okna modalne, postęp i motywy

Status: **przyjęte co do kierunku** · 2026-12-15 (Michał: przejścia tak, okna modalne też, bo biblioteka nie jest
pisana pod ksefbridge; postęp tak; szczegóły poniżej zaproponował Claude)

## Decyzje

1. **[U] Program ma listę formularzy** (`sform.App`, odpowiednik `Application.CreateForm`): `app.Add(form,
   target)`; pierwszy dodany formularz jest główny. Każdy formularz powstaje raz i trzyma swój stan.
   `app.Handler()` wystawia formularze pod ich nazwami.
2. **[P] Dostęp do okna daje pole typu `sform.Window`** w strukturze formularza (wypełnia je `Bind`):
   `Open(nazwa)` jak `Show`, `ShowModal(nazwa) string`, `Close()`, `CloseWith(wynik)`. Plik formularza o tym
   nie wie: otwieranie okien to logika programu, nie opis formularza.
3. **[U] Okno modalne jest w MVP.** `ShowModal` wstrzymuje procedurę do zamknięcia okna i zwraca jego wynik,
   jak w Delphi. Formularz pod spodem jest w tym czasie niedostępny: jego adres prowadzi do okna modalnego,
   a zdarzenia są odrzucane. [P] Wynik to tekst (`"yes"`), nie stała liczbowa.
4. **[U] Okno modalne to osobna strona** (decyzja Michała z 2026-12-18: zostaje, bo ta sama karta, prostszy
   i bezpieczniejszy kod) w wyglądzie karty na przyciemnionym tle, nie nakładka nad formularzem.
   Powód: jedna zasada (jeden formularz = jedna strona), bez drugiego drzewa w dokumencie. Nakładka może
   zastąpić to później bez zmiany API.
5. **[U] Postęp to element `<progress name="…" label="…">`** i typ `sform.Progress`: `Start(max, tekst)`,
   `Report(wartość, tekst)`, `Done()`, `Cancelled()`. Strona pyta program o stan pośredni co 0,3 s, dopóki
   zdarzenie trwa; „Przerwij” ustawia znacznik, a o przerwaniu decyduje procedura.
6. **[P] Strona otwarta w trakcie procedury** (np. po zamknięciu okna modalnego, gdy procedura pracuje dalej)
   dostaje stan pośredni od razu i sama zgłasza się po końcowy.
7. **[P] Motywy: jeden zestaw zmiennych, żadnych klas motywu na kontrolkach.** Wszystko, co rysuje odbiorca,
   ma klasy z przedrostkiem `sf-` i bierze kolory, promienie, odstępy i krój ze zmiennych `--sf-*`.
   `App.Theme` staje się atrybutem `data-sf-theme` strony, a `App.CSS` dokleja arkusz programu, w którym motyw
   nadpisuje zmienne (`[data-sf-theme="coffee"] { --sf-accent: … }`). Plik formularza nadal nie zna wyglądu.
8. **[U] Kroje pisma są wbudowane w program, nigdy pobierane z serwerów Google** (2026-12-16): strona nie dopuszcza
   zasobów z zewnątrz, a program ma działać bez sieci. Biblioteka nie zawiera krojów; podaje je program przez `App.CSS`
   i własny adres. Demonstracja ma 13 krojów do wyboru (`cmd/sformdemo/fonts.go`, `/play/fonts/`). Od 2026-12-25
   kroje leżą w pakiecie `sform/styles` razem ze stylami, które ich używają (ADR 0066); rdzeń nadal ich nie zawiera. [P] Styl domyślny
   zostaje przy czcionce systemowej.
9. **[U] Wyłączone musi być widać w każdym motywie** (Michał, 2026-12-16). [P] Blednie całe pole razem z etykietą, a kontrolka
    traci tło; kolor liczy się z motywu (`--sf-off`, `--sf-off-line`), więc motyw nie musi go podawać. „Tylko do odczytu” to inny
    stan: tekst jest zwykły, bo po to jest pole, zmienia się tylko tło. Podpowiedź (`hint`) nie blednie, bo często mówi, dlaczego
    pole jest wyłączone.

10. **[U] Okno nad obrazem formularza jako opt-in w programie** (Michał, 2026-12-23: „może chciałbym to jako
    opt-in? w programie”). `App.ModalOverForm = true` stawia okno modalne nad nieruchomym obrazem formularza, który
    je otworzył, pod lekkim cieniem, jak okna STUDIO; domyślnie zostaje szara strona z pkt 4. Przełącznik jest
    w programie, nie w pliku sform, bo to wygląd całej aplikacji (ADR 0002). [P] Szczegóły wykonania:
    - zasada z pkt 4 zostaje: żywy jest tylko formularz okna. Obraz to osobny dokument (`<iframe src="backdrop">`
      z `inert`, bez skryptu, `script-src 'none'`), więc nazwy i pola dwóch formularzy się nie mieszają;
    - obraz pokazuje stan z chwili otwarcia okna, z tym, co użytkownik wpisał (ten sam stan, który dostaje strona
      po zamknięciu okna, gdy procedura pracuje dalej, pkt 6). Zmiany, które procedura robi w formularzu przy
      otwartym oknie, widać dopiero po jego zamknięciu; przewinięcie strony pod spodem nie jest przenoszone;
    - bez przeglądarkowego `<dialog>`: Esc, fokus i zamknięcie zostają przy programie, bo `<dialog>` zamyka się
      sam (przy kilku Esc z rzędu Chrome omija przechwycenie), sam stawia kursor i zasłania okienka kontrolek
      doklejane do strony (okienko daty);
    - siłę cienia ustawia motyw zmienną `--sf-modal-shade` (domyślnie 0,35); odbiorca tekstowy i wydruk
      przełącznik pomijają. Okno otwarte z okna ma pod sobą obraz tego okna jako karty.
    Wymaganie CTL-072, test `TestModalOverForm`; w `cmd/sformdemo` włączone, flaga `-modal-over-form=false`
    przywraca szarą stronę do porównania.

11. **[U] Strona bez skryptu mówi o tym** (Michał, 2026-12-23, po próbie z NoScript w Firefoxie: „pewne funkcje nie
    działają”). Bez skryptu formularz się rysuje, ale żadne zdarzenie nie dochodzi do programu, więc przyciski nic
    nie robią bez słowa. [P] Strona przychodzi z oznaczeniem `data-sf-noscript` na `<html>`, a `sform.js` zdejmuje je
    jako pierwszą czynność; dopóki jest, arkusz pokazuje pasek z komunikatem `no-script` i blednie formularz. Zamiast
    `<noscript>`, bo obejmuje też skrypt dozwolony, ale niewczytany, i nie wymaga stylu w treści strony, którego nie
    przepuszcza polityka `default-src 'self'`. Wymaganie CTL-073, test `TestNoScriptNotice`.

## Czego to nie obejmuje

- Kilku użytkowników naraz: stan formularza jest jeden na proces (pytanie otwarte „sesje”).
- Kilku okien modalnych jedno na drugim nie sprawdzano.
- Motyw nie zmienia układu; zmiana motywu w trakcie pracy wymaga odświeżenia strony.
