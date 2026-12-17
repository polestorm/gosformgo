# 0003 Formularz a program: nazwy jako kontrakt

Status: **przyjęty** · 2026-12-14, uzupełniany do 2026-12-15 (rozmowa właściciela z Claude'em, sesja „GUI”)

Oznaczenia: **[U]** ustalone z właścicielem, **[P]** propozycja Claude'a bez wyraźnego potwierdzenia,
**[O]** otwarte. Numery punktów są wspólne dla ADR 0002–0006 i pochodzą z pierwotnego zapisu ustaleń
(`docs/adr/README.md`); odwołanie „pkt 19” znaczy to samo w każdym pliku.

## Decyzje

6. **[U] sform nie zna Go; Go dostosowuje się do sform.** Formularz jest pierwszy i niezależny. Nazwy w sform to
   deklaracje tego, czego formularz wymaga od programu, a nie odwołania do istniejącego kodu. Okno da się
   zaprojektować i wyświetlić bez wiersza kodu Go (puste dane, stany domyślne).
7. **[U] Jeden atrybut `name` zamiast `id` i `bind`.** Na poziomie formularza `name` to pole formularza,
   w wierszu tabeli to pole wiersza (zakresem nazw jest tabela). Nazwy są po angielsku, w pisowni Go
   (`IssueDate`); po polsku są `label` i `caption`.
8. **[U] Wartość podawana przez program: nazwa w klamrach,** np. `visible="{IsForeignCurrency}"`,
   `max="{MaxDate}"`, `value="{Selected.Address}"`. W klamrach tylko nazwa, ewentualnie z kropką.
   Bez klamer wartość jest literałem. Atrybuty, które zawsze są nazwami (`name`, zdarzenia, `source`,
   `action`), klamer nie potrzebują. Odrzucony zapis `Go:Nazwa`, bo wpisuje do formularza technologię odbiorcy.
   **[P]** (2026-12-17) Kontrolka z `name` nie ma `value` w klamrach: jej wartość to pole formularza, a druga wartość
   od programu nadpisywałaby wpis użytkownika przy każdym rysowaniu. Parser zgłasza `sform.conflict`. Wartość
   w klamrach jest dla kontrolki bez nazwy, która tylko pokazuje. Wcześniej taki plik przechodził sprawdzenie,
   a strona wywracała się przy otwarciu (znalazł to test losowych formularzy).
9. **[U] Bez warstwy tłumaczącej nazwy.** `{MaxDate}` w formularzu to metoda `MaxDate` w Go, pisana raz.
10. **[U] Wiązanie przez refleksję przy starcie, bez generatora** (decyzja Michała z 2026-12-17, wariant 1 z trzech:
    refleksja / generator obok niej / sam generator). `Bind` porównuje strukturę programu z plikiem i przy starcie
    podaje wszystkie braki; `sform skeleton` drukuje szkielet do skopiowania. Pierwotna propozycja (plik
    generowany w całości, interfejs metod, literówka jako błąd kompilacji) zostaje możliwa później jako dodatek
    obok refleksji, bez łamania zgodności; na v0.1.0 jej nie robimy.
11. **[U] Kopiowanie wartości tylko wtedy, gdy istnieje osobny model danych.** Gdy modelu nie ma, struktura
    formularza jest danymi programu. Gdy model ma te same nazwy, **[U]** generator daje funkcje kopiujące
    (jedno wywołanie przy otwarciu, jedno przy zapisie), **po v0.1.0, razem z pkt 12** (decyzja Michała
    z 2026-12-17): oba czytają strukturę Go, więc robi je jedno narzędzie. sform nie sięga wprost do pól modelu dziedzinowego.
12. **[U] Start od logiki, po v0.1.0** (decyzja Michała z 2026-12-17): narzędzie może jednorazowo utworzyć wstępny
    sform z istniejącej struktury Go; potem źródłem jest sform. Nie przed wydaniem: potrzebę sprawdzimy na pierwszym
    prawdziwym programie, a kreator może ją zastąpić.

13a. **[U] Odwołanie do pola tego samego formularza** (decyzja z 2026-12-14). `visible="{Active}"`, gdzie `Active`
    to pole wyboru z tego formularza, znaczy „idź za tym polem”; program niczego nie dostarcza. Dopuszczone
    tylko dla pola wyboru i tylko w atrybutach logicznych (`visible`, `enabled`, `readonly`, wartość innego pola
    wyboru). Bez negacji i porównań: to już logika, czyli metoda w Go. Zmiana idzie przez serwer tym samym
    kanałem co każda inna (jeden stan, potrzebny m.in. walidacji; TUI i Fyne nie mają JS). Przełączanie od razu
    po stronie przeglądarki może dojść później jako przyspieszenie.
