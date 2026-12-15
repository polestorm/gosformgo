# 0007 GoGridGo a tabela sform

Status: **przyjęty** (stan faktyczny i propozycja) · 2026-12-14

Sprawdzone 2026-12-14 (`Projects/controls/gogridgo`, port PHP w `common/phpgrid7`). **Nie integruje się** z sform
i w prototypie nie jest używane. To inna kontrolka niż `<table>`:

| | `<table>` w sform | GoGridGo |
|---|---|---|
| Dane | wiersze w strukturze formularza | zapytanie SQL (`database/sql`); dane z Go przez tabelę tymczasową |
| Rola | edycja kilku, kilkudziesięciu pozycji | przeglądanie dużych zbiorów: filtry, sortowanie, stronicowanie, eksport |
| Komórki | kontrolki z wartością, błędem, zdarzeniem | tekst, formatowanie warunkowe, akcje wiersza |
| Odświeżanie | własny skrypt sform, stan w Go | HTMX i parametry adresu |
| Zależności | brak | excelize (eksport), własne CSS i JS, ikony Lucide |

Miejsce styku to lista tylko do odczytu, jak w przykładzie 9.3. **[P]** Zamiast rozbudowywać `<table>` o filtry
i stronicowanie, sform mógłby mieć osobny element (np. `<grid>`), którego odbiorca HTML oddaje rysowanie GoGridGo,
a formularz dostaje tylko wskazany wiersz i zdarzenie aktywacji. Do rozstrzygnięcia: HTMX wewnątrz formularza
(pkt 27a tego nie przewiduje), źródło SQL wobec zasady, że stan należy do struktury formularza, oraz to, że
inne odbiorniki (TUI, Fyne) nie mają GoGridGo.
