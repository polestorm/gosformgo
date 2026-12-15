# 0002 Format: własny XML bez wyglądu

Status: **przyjęty** · 2026-12-14, uzupełniany do 2026-12-15 (rozmowa właściciela z Claude'em, sesja „GUI”)

Oznaczenia: **[U]** ustalone z właścicielem, **[P]** propozycja Claude'a bez wyraźnego potwierdzenia,
**[O]** otwarte. Numery punktów są wspólne dla ADR 0002–0006 i pochodzą z pierwotnego zapisu ustaleń
(`docs/adr/README.md`); odwołanie „pkt 19” znaczy to samo w każdym pliku.

## Decyzje

1. **[U] Format to własny XML, nie HTML.** Element to kontrolka albo kontener, atrybut to właściwość,
   zagnieżdżenie to zawieranie, kolejność to kolejność. Plik nie zawiera wyglądu: rozmiarów, kolorów, czcionek.
2. **[U] Wymienialny odbiorca (renderer):** przeglądarka, biblioteka komponentów (np. Fyne), TUI.
   **[P]** Pierwszym rendererem jest HTML w oknie lokalnym; kolejne dopiero przy realnej potrzebie.
3. **[U] Nazwa formatu: StormForm, skrót sform; pliki `*.sform.xml`** (np. `customer.sform.xml`; decyzja
   właściciela z 2026-12-14). Podwójne rozszerzenie, żeby edytory widziały XML; tożsamość formatu daje
   przestrzeń nazw XML i element główny. Odrzucone: robocze „gfm (GoForm)” (skrót koliduje z GitHub Flavored
   Markdown, a format nie ma być na stałe związany z Go), `form.xml` (zbyt pospolite, nie wskazuje własnego
   formatu), `gui.xml`, `ui`, `uid`, `cls`, `ximl`, `xlml`, `layout.xml`, `render.xml`, `lay.xml`, `frmlay.xml`.
4. **[U] Wygląd pochodzi wyłącznie ze wspólnego arkusza** renderera, więc aplikacje wyglądają jednakowo.
   Atrybuty układu są opt-in i przyjmują tylko nazwane wartości z zamkniętej listy, nigdy piksele.
5. **[U] Żadnych wyrażeń w pliku.** W atrybucie wolno podać literał albo nazwę, nigdy warunek ani pętlę.
   Cała logika jest w Go. Powód: uniknąć zamiany formatu w język szablonów (mustache, XPath w XForms).
