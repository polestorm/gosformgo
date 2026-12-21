# 0060. Treść poza widokiem: stały pasek i cień przy krawędzi

Data: 2026-12-21. Stan: przyjęte [U] (Michał, 2026-12-21).

## Kontekst

Michał zmniejszył okno kreatora: część kroku (koniec listy, przycisk „←” pod „→”) nie mieściła się, a nic tego nie
mówiło, bo macOS (i za nim Chrome) chowa paski przewijania do czasu przewijania. W programie, w którym ukryta treść
jest ryzykiem, obszar przewijany musi to pokazać.

Program (serwer) nie wie, co się zmieściło: o tym decyduje przeglądarka przy układaniu strony (rozmiar okna,
czcionka, powiększenie). Wysyłanie tej wiedzy serwerowi uzależniłoby HTML od okna i złamało K2, więc znak daje sama
strona, w CSS.

## Decyzja

1. **[U] Pasek zawsze widoczny, globalnie.** Arkusz rdzenia opisuje wygląd paska przez `::-webkit-scrollbar`
   dla każdego elementu strony sform i dla samej strony; Chrome, Edge i Safari pokazują wtedy pasek stały w kolorach
   stylu. Arkusz nie używa `scrollbar-color` ani `scrollbar-width`: Chrome od wersji 121 pomija wtedy
   `::-webkit-scrollbar` i wraca do paska nakładanego (pilnuje tego `TestSteadyScrollbars`). Firefox na macOS nie
   pozwala utrwalić paska.
2. **[U] Wyłącznik `App.SystemScrollbars`**: strona dostaje `data-sf-scrollbars="system"` i paski rysuje system.
   Domyślnie paski są stałe.
3. **[U] Cień przy krawędzi, za którą jest jeszcze treść**, w przewijanych w pionie obszarach rdzenia: środek
   kreatora, dokument, listy (`<sortlist>`, `<transfer>`), lista wyboru zapisu, dziennik, pisanie w gotowym tekście.
   - Chrome, Edge, Safari: cień leży nad treścią (przyklejone `::before` i `::after`), a jego widoczność steruje
     animacja związana z przewijaniem (`animation-timeline: scroll()`): górny pojawia się po pierwszych 2 rem,
     dolny znika na ostatnich 2 rem; obszar bez przewijania nie ma osi czasu, więc nie ma cienia. Przyklejony
     element liczy się od krawędzi wewnętrznego odstępu obszaru, stąd `--sf-scroll-pad`.
   - Inne przeglądarki (Firefox): cień w tle obszaru, który tło przewijane razem z treścią zasłania na końcu; pola
     z własnym tłem przy krawędzi mogą go zasłonić.
   - Pole pisania w gotowym tekście zostaje przy cieniu w tle, bo jego `::before` to podpowiedź pustego pola.
   - Ramka tabeli przewijana w bok ma od dawna własny cień i strzałki (`scroll.css`).
4. Nowy przewijany obszar dopisuje się do listy w `sform.css`; gdy ma inne tło niż `--sf-surface` albo wewnętrzny
   odstęp, ustawia `--sf-scroll-bg` i `--sf-scroll-pad`. Bez nowego skryptu.

## Sprawdzone

Chrome (macOS, paski nakładane), kreator „Import bazy” w ramce 430 px: pasek widoczny stale; dolny cień nad listami
przy krawędzi; po przewinięciu do końca tylko górny cień.

## Wymaganie

HTML-006, test `TestSteadyScrollbars`.
