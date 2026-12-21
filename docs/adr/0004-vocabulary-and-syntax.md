# 0004 Słownik i składnia; kontrolki jako podprojekty; tabela; panele

Status: **przyjęty** · 2026-12-14, uzupełniany do 2026-12-15 (rozmowa właściciela z Claude'em, sesja „GUI”)

Oznaczenia: **[U]** ustalone z właścicielem, **[P]** propozycja Claude'a bez wyraźnego potwierdzenia,
**[O]** otwarte. Numery punktów są wspólne dla ADR 0002–0006 i pochodzą z pierwotnego zapisu ustaleń
(`docs/adr/README.md`); odwołanie „pkt 19” znaczy to samo w każdym pliku.

## Decyzje

13. **[U] Element czy atrybut.** Nazwa elementu oznacza typ kontrolki po stronie Go (rodzaj wartości, pola
    stanu, zdarzenia); atrybut to opcja w ramach tego samego typu. Przykłady: maska, hasło, wiele wierszy
    to atrybuty `edit`; data i liczba to osobne elementy `date` i `number`; wybór wielu pozycji to osobny
    element. Odrzucone: `<control type="edit">` (schemat nie zwaliduje atrybutów zależnych od typu)
    i `<maskedit>` (opcje się łączą, elementy nie).
14. **[U] Elementy nazywają zamiar, nie kontrolkę.** Wybór jednej pozycji to `choice`, niezależnie od tego,
    czy odbiorca pokaże listę rozwijaną, przyciski radiowe czy listę. Wskazówka opt-in: `as="dropdown|radio|list"`,
    którą odbiorca może pominąć. Wzorzec i możliwe źródło słownika: W3C XForms (`select1`, `select`, `appearance`).
15. **[U] Pozycje wyboru jako elementy potomne `<item value="…" label="…"/>`,** jedna postać kanoniczna.
    Wybrana pozycja to `value` na kontrolce, nie `default` na pozycji. Pozycje z programu: `source="Countries"`.
16. **[U] Atrybuty logiczne z wartością:** `required="true"` (sam atrybut bez wartości nie jest poprawnym XML).
17. **Słownik użyty w przykładach:** `form`, `tabs`/`tab`, `fields`, `group`, `row`, `split`, `buttons`,
    `edit`, `number`, `date`, `check`, `choice`, `button`, `note`, `output`, `grid`/`column`,
    `actions`/`action`, `menu`/`submenu`/`menuitem`, `toolbar`, `separator`, `status`.
    Wskazówki układu, które wystarczyły w trzech przykładach: `as`, `width`, `grow`, `columns`, `lines` (`grow` to od 2026-12-21 `width="fill"`, ADR 0046 pkt 6).
    Rozstrzygnięcia Michała z 2026-12-17: **[U] menu tak, przed v0.1.0** (`menu`/`submenu`/`menuitem`, `separator`;
    wykonane, ADR 0037), **[U] pasek narzędzi `toolbar`** zaraz po menu (wykonane, ADR 0038); **[U] `split` i `status`** przed v0.1.0
    (wykonane, ADR 0039); `output` bez decyzji (dziś zastępują go `readonly` i komunikaty).
18. **[U] Bez akcji jak `TActionList`, na razie i być może wcale** (decyzja Michała z 2026-12-17; propozycja: podpis,
    skrót i dostępność raz w `actions`, użyte w menu i na pasku przez `action="…"`). Pozycja menu i przycisk mają
    więc własne `onclick`, podpis, skrót i dostępność, jak `TMenuItem` bez akcji; to samo polecenie w dwóch
    miejscach program obsługuje osobno.
    **[U] Bez domyślnych nazw procedur** (decyzja Michała z 2026-12-17): element bez `onclick` niczego nie woła;
    nazwa procedury stoi w pliku jawnie, jak `OnClick = NewClick` w `.dfm`. Domyślne `{Name}Click` tylko wtedy,
    gdy metoda istnieje, ukryłoby literówkę (`SaevClick` wygląda na inną metodę, więc niezgodności nie da się
    wykryć). Nazwę podpowiadają narzędzia: `sform skeleton`, później kreator.
    **[U] Opt-in `<form events="by-name">`** (decyzja Michała z 2026-12-17, na razie tylko kliknięcie): nazwany przycisk,
    pozycja menu i przycisk paska bez `onclick` wołają `{Name}Click`, **jeśli program ją ma** (doprecyzowanie
    Michała z 2026-12-17: program rozwija się metoda po metodzie, a brak kolejnych to etap przejściowy). Reguła stoi
    w pliku, więc brak takiej metody nie jest niezgodnością (K3): program startuje, kliknięcie nic nie woła, a brak
    trafia do ostrzeżeń (`Runtime.Warnings`, dziennik przy dodaniu formularza do `App`) jako lista rzeczy do napisania.
    Metoda o tej nazwie z inną sygnaturą jest błędem. Jawne `onclick="…"` bez metody dalej zatrzymuje start: ktoś
    wpisał tę nazwę w plik, więc to pomyłka. Użytkownik końcowy nie widzi komunikatu o braku. Wyjątki: przycisk z samym `result`
    i elementy w wierszu tabeli (tam procedura dostaje numer wiersza). Inne zdarzenia (`onchange` → `{Name}Change`)
    później, osobną decyzją.
    [U] Od 2026-12-19 (ADR 0045) `events="by-name"` obejmuje też zdarzenia wspólne: `{Name}Click` pola czy notatki,
    `{Name}Enter`, `{Name}Exit`, `{Name}Hover`; ich brak nie trafia do ostrzeżeń, bo program słucha tylko tego, co ma.
19. **[U] Tabela to osobny komponent i osobny projekt** (decyzja właściciela z 2026-12-15): jest o rząd wielkości
    trudniejsza niż każda inna kontrolka i nie traktujemy jej jak kolejnego pola edycji. Formularz tylko ją
    osadza (nazwa, ewentualnie kolumny), resztą zajmuje się wyspecjalizowany komponent. Komponent edytuje
    i przegląda (ADR 0012); GoGridGo zostaje osobnym projektem, a przeglądanie robi `<grid>` (ADR 0007; do 2026-12-19 `<table>`, ADR 0044).

    **[U] Kolumny są opt-in, jak w TDBGrid** (decyzja z 2026-12-15):
    - bez kolumn (`<grid name="Salaries"/>`) tabela pokazuje wszystko, co daje źródło, w jego kolejności
      i z jego tytułami;
    - z kolumnami formularz wymienia je po nazwie i podaje tylko prezentację: kolejność, tytuł, szerokość,
      widoczność (`<column name="Id" label="Nr" width="narrow"/>`);
    - **formularz ma rację co do prezentacji, źródło co do danych.** Typu kolumny w formularzu nie zapisujemy,
      bo zna go źródło, a zapis w dwóch miejscach prowadzi do rozjazdu;
    - kolumna wymieniona w formularzu, której źródło nie ma: błąd ze stałym kodem przy wiązaniu formularza
      z programem (nie pusta kolumna u użytkownika). Gdy źródło poznaje kolumny dopiero po wykonaniu
      zapytania, błąd pojawia się przy pierwszym załadowaniu danych;
    - kolumna źródła niewymieniona w formularzu: nie jest pokazywana i nie jest to błąd;
    - odpowiednik delphiowego design time: polecenie w rodzaju `sform columns`, które pyta źródło i wypisuje
      gotowe elementy `<column>`; później to samo robi kreator;
    - zmiany użytkownika końcowego w działającym programie (szerokości, kolejność) to ustawienia użytkownika,
      nie formularza, i nie trafiają do pliku sform.

20. **[U] Data:** `min` i `max` jak przy `number`, literały zawsze w ISO (`2026-01-01`). Format wyświetlania
    nie jest atrybutem kontrolki, tylko ustawieniem całej aplikacji (potwierdzone 2026-12-14).
    **[P]** Dokładność jako cecha znaczeniowa, np. `precision="month"`.
21. **[U] Nazwane formaty zamiast masek znakowych** (potwierdzone 2026-12-14) tam, gdzie się da: `format="nip"`, `format="iban"`;
    walidacja w Go, jednakowa w każdym odbiorcy. Atrybut `mask` pozostaje możliwy.
22. **[U] Schemat XSD wyprowadzony z rejestru** (decyzja Michała z 2026-12-17, wariant 1 z trzech: XSD z rejestru /
    XSD jako źródło / bez XSD). Źródłem listy elementów, atrybutów i zagnieżdżeń zostaje rejestr w Go; `sform schema`
    wypisuje z niego `sform.xsd`, trzymany w repozytorium, a test pilnuje, że jest aktualny i że przykłady z galerii
    przechodzą przez `goxsdgo`. Schemat służy podpowiedziom w edytorach XML, a później palecie i inspektorowi
    kreatora; reguł, których XSD nie wyrazi (np. „kolumny albo węzły”, unikalność), pilnuje dalej tylko parser.
    Pierwotna propozycja (XSD jako jedno źródło) odrzucona: dwa miejsca do utrzymania. Wykonane 2026-12-18 (ADR 0042):
    `schema/sform.xsd`, sprawdzany przez `goxsdgo` w osobnym module `tools/schemacheck`.

19b. **[U] Panele: grupy obok siebie albo pod sobą** **[U] Zastąpione przez ADR 0046 (2026-12-20):** `<panels>` zniknął,
    grupy stoją obok siebie same w trybie `layout="auto"`; poniżej stan sprzed zmiany. (życzenie właściciela z 2026-12-15; odpowiednik TPanel
    i TGroupBox). Grupa z tytułem to istniejący `<group caption="…">`. **[P]** Nowy kontener `<panels>`
    zawiera wyłącznie grupy i mówi tylko, że należą do siebie; plik nie podaje liczby kolumn ani szerokości.
    Odbiorca HTML układa je obok siebie, gdy okno jest dość szerokie (ok. 18 rem na grupę), a inaczej jedną
    pod drugą; odbiorca terminalowy może zawsze układać je pionowo. W prototypie od 2026-12-15; nazwa
    `panels` jest propozycją.

19a. **[U] Każda kontrolka to osobny podprojekt w jednym repozytorium** (decyzja właściciela z 2026-12-15).
    Kontrolkę rozwija się tylko w jej obszarze, bez dotykania pozostałych; tabela jest pierwszym takim
    podprojektem. Możliwości przybywają jak właściwości w Delphi: jako atrybuty opt-in, które niczego nie
    zmieniają, dopóki się ich nie użyje (np. pole liczbowe z przyciskami góra/dół).
    Zgodność z pkt 1 i wskazówkami układu: nowy atrybut nazywa **funkcję albo zamiar** wartością z nazwanej
    listy, a nie wygląd. Dopuszczalne: `as="spinner"`, `step="1"`, `<note tone="warning">`. Niedopuszczalne:
    `color="#c00"`, `font-size="14"`; kolor i krój dla danego zamiaru wybiera wspólny arkusz stylów odbiorcy.
    **[P] Kształt w kodzie:** obszar kontrolki zawiera jej wpis w słowniku, reguły sprawdzania, typ po stronie
    Go, rysowanie w każdym odbiorcy oraz własny fragment stylu i skryptu; rdzeń zna tylko wspólny interfejs
    i rejestr kontrolek. Prototyp tak nie wygląda (słownik i odbiorca HTML są wspólnymi plikami); przebudowa
    jest osobnym zadaniem.

19b. **[U] Podpowiedź pod polem i pozycja wyłączona z powodem** (decyzja Michała z 2026-12-15, po przeglądzie
    ekranu ustawień ksefbridge, gdzie 10 pól ma tekst pomocy, a kilka opcji dopisek „wkrótce”). `hint` na
    kontrolce z wartością i na `<group>` to tekst pomocy (literał albo `{Nazwa}`); `<item enabled="false"
    hint="wkrótce">` pokazuje pozycję, której nie da się wybrać. [P] Pozycja ze źródła programu ma te same
    możliwości w `Item.Disabled` i `Item.Hint`. Strona nie może wybrać pozycji wyłączonej, program może ją
    ustawić (wartość zapisana wcześniej). W liście rozwijanej powód stoi w nawiasie za nazwą pozycji, bo
    pozycja nie ma miejsca na osobny element. Kolumna tabeli nie ma `hint`: komórka nie ma na nią miejsca.

19c. **[U] Dodatki do istniejących kontrolek** (ustalone z Michałem 2026-12-15 przy ocenie QMS jako konsumenta):
    - `<date as="datetime|time">`: data z godziną albo sama godzina, do minuty. [P] Bez `precision`; `min`
      i `max` ma tylko data z godziną, a granicą jest cały dzień; sama godzina leży w `time.Time` na dacie zerowej.
    - `unit` na `<number>`: stały napis jednostki za polem („kg”). Jednostka do wyboru to `<number>` i `<choice>`
      w jednym `<row>`, bez nowego atrybutu.
    - [P] `<form width="wide">`: formularz z szeroką tabelą dostaje więcej miejsca (karta niezgodności).
    - `<choice multiple="true">`: lista pól wyboru (w Delphi `TCheckListBox`); po stronie programu
      `Choice.Values`. [P] Bez `as`, `value` i `required`. Tabela z `multiselect` zostaje dla pozycji o kilku
      kolumnach.
    - `<group collapsible="true">` z opcjonalnym `collapsed="true"` (stan początkowy; uzupełnienie Michała).
      [P] Zwijanie robi przeglądarka (`details`/`summary`), a co użytkownik
      zostawił otwarte, pamięta egzemplarz (ADR 0023).
    - `tone` na `<note>` (`neutral`, `info`, `success`, `warning`, `danger`; literał albo `{Nazwa}`) oraz
      `as="badge"`, czyli znaczek stanu w formularzu. Kolor wybiera motyw. **Znaczek w kolumnie tabeli nie
      powstaje tą drogą**: Michał wskazał, że w tabeli właściwym miejscem jest formatowanie warunkowe albo
      procedura rysowania komórki (jak `OnCustomDrawCell`, np. zamiana liczby na SVG); oba są w pytaniach
      otwartych.
    - `<number as="spinner" step="0.5">`: strzałki góra/dół przy liczbie (w Delphi `TSpinEdit`), według przykładu
      z pkt 19a. To postać liczby, a nie osobny element ani rodzaj kolumny, więc w tabeli pisze się
      `type="number" as="spinner"`. [P] Krok domyślny to 1; klik, przytrzymanie i klawisze góra/dół nie wychodzą
      poza `min` i `max`; program dostaje jedną zmianę, po puszczeniu. Pole nadal przyjmuje wpisany tekst.
    Osobne kontrolki, jeszcze nie zrobione: `<lookup>` (jak `TDBLookupComboBox`), `<files>`, `<tree>` (wiersze
    z kluczem i rodzicem, po przeczytaniu `gotreego`), kalendarz.
