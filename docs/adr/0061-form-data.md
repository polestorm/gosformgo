# 0061. Dane formularza w XML

Data: 2026-12-22. Stan: zapis przyjęty [U] (Michał, 2026-12-22); krok 1 wdrożony, punkty 9–15 przyjęte [U] (Michał, 2026-12-22); punkty 3, 4, 6 i 7 też przyjęte; punkty 16 (`<data>` w `<form>`) i 17 przyjęte i wdrożone.

## Kontekst

Plik formularza opisuje szablon: kontrolki, układ, nazwy, procedury. Wartości trzyma program w strukturze Go, a na
`/play/` podstawiają je zaczepy `preview` zapisane w Go w kodzie kontrolek. Michał zauważył, że w przykładach widać
co innego niż w pliku: dane są gdzie indziej i nie mają żadnego zapisu poza typami Go.

Rozróżnienie, które z tego wyszło:

1. **dane kontrolek, które mają miejsce w szablonie**: pole `Title`, data `Due`, tabela `Actions`;
2. **dane dynamiczne bez miejsca w szablonie**: zestaw kafelków `<tiles>`, pozycje `<links>`, które daje program
   w całości.

## Do czego potrzebny jest zapis danych

- przykłady, które pokazują programistom, co i jak formularz przechowuje;
- programy bez bazy danych;
- tymczasowe przechowanie stanu formularza (szkic, powrót do pracy);
- wymiana danych, gdyby była potrzebna;
- ogólnie: zobaczenie w jednym miejscu wszystkiego, czego formularz potrzebuje do narysowania i wypełnienia.

## Decyzja

1. **[U] Zapis to XML**, nie JSON, YAML, TOML ani INI. Powody Michała:
   - dane zwykle pisze i czyta automat, więc wygoda ręcznego pisania nie jest kluczowa;
   - XML sprawdzamy już schematami XSD (`xsdcheck`, goxsdgo), a dane w programach o wysokim poziomie zaufania też
     warto sprawdzać; nie trzeba szukać walidatora JSON;
   - XML jest opisowy: widać, co jest czym, bez niedomówień i miejsca na własne interpretacje;
   - szablon i dane mogą kiedyś stać w jednym pliku (np. w przykładach, jako opcja), a wspólny zapis to ułatwia.
   Dodatkowo: schemat danych da się wygenerować z formularza, więc każda wartość jest sprawdzana w swoim typie
   (`xs:date`, `xs:decimal`, wartości pozycji wyboru); biblioteka standardowa Go czyta XML (K8).
2. **[U] Szablon i dane osobno.** Docelowo dane to osobny plik. Opcja na później: element `<data>` w pliku formularza,
   który zawiera dokument danych, żeby w przykładzie wszystko było w jednym miejscu. Wartości nie wpisujemy w atrybuty
   szablonu (`value`): element stały i wpisywany mają być rozdzielone, jak na dłoni.
3. **[U] Dane nie powtarzają szablonu** (Michał, 2026-12-22). Dokument danych zna nazwy i wartości; rodzaj kontrolki i typ wartości bierze
   z formularza, jedynego źródła tego, co jest.
4. **[U] Zasady wartości** (Michał, 2026-12-22): kwoty i liczby jako tekst dziesiętny z kropką (`1250.00`, ADR 0008); data i czas w ISO
   8601; wybór jako `value` pozycji, nie podpis; pusta wartość to brak wpisu, nie zero; tabela to wiersze z polami
   kolumn, drzewo to wiersze z wierszami w środku; wybór zapisu (`<lookup>`) to zapis z polami kolumn.

5. **[U] Element ogólny `<value name="…">`** (Michał, 2026-12-22), nie element nazwany jak pole (`<Title>`). Zmiana
   nazwy pola (np. `LastName` na `FamilyName`) zmienia wtedy wartość atrybutu, a nie strukturę dokumentu i jego
   schematu; nazwy z obcych baz danych, które nie są poprawnymi nazwami elementów XML (spacje, kropki, cyfra na
   początku), są poprawną wartością atrybutu. Typ każdej wartości sprawdza XSD 1.1 przez przypisanie typu według
   warunku (`xs:alternative` z testem `@name = '…'`), które obsługuje goxsdgo z goxpath3go.

6. **[U] Plik danych to `*.sdata.xml`** (Michał, 2026-12-22). **[U] Przestrzeń nazw obejmuje tylko dane**: kontener
   `<data>` deklaruje ją jako domyślną, więc należą do niej `<value>` i to, co w środku (`<field>`, `<row>`), a nic
   poza nim; ten sam zapis w osobnym pliku i jako element w pliku formularza, gdzie elementy szablonu zostają bez
   przestrzeni nazw, a walidator sprawdza każdą część jej schematem. Atrybut `form` na `<data>` ma tylko osobny plik.
   **[U]** (Michał, 2026-12-22) Adres przestrzeni: `urn:polestorm:sform:data` (nazwa, nie adres w sieci, niezależna od domeny).
7. **[U] Pola tabeli, drzewa i wyboru zapisu** (Michał, 2026-12-22) jako `<field name="…">`, z tego samego powodu co `<value name>`:
   kolumny z obcych baz mają nazwy, które nie są nazwami elementów XML.

8. **[U] Pierwszy krok: dane przykładów galerii w osobnych plikach `*.sdata.xml`** (Michał, 2026-12-22), a strona
   `/play/` pokazuje oba pliki: formularz i dane, w dwóch kartach edytora.

## Wdrożenie, krok 1 (2026-12-22, Claude pod nieobecność Michała; punkty 9–15 przyjęte tego samego dnia)

Decyzje podjęte przy pisaniu kodu, do przeglądu:

9. **[U] Kształt wartości bez opisu w rejestrze** (przyjęty przez Michała 2026-12-22). Wynika z pola kontrolki w Go, jednakowo dla każdej kontrolki
   (`sform/data_window.go`), więc nowa kontrolka nie potrzebuje niczego, żeby mieć dane:
   - wybór zapisu (`<lookup>`): pola wybranego zapisu (`<field>`), brak wpisu, gdy nic nie wybrano;
   - tabela i kalendarz: wiersze (`<row>`) z polami kolumn; drzewo: wiersze z wierszami dzieci w środku, bez pola
     rodzica (wynika z zagnieżdżenia), a klucz zapisu tylko wtedy, gdy jest polem programu, nie służbowym;
   - kontrolka z jedną wartością (`Value`, `Values`, `Text`): tekst albo lista `<item>`;
   - każda inna (`<tiles>`, `<links>`, `<causes>`, `<progress>`, `<matrix>` …): swoje pola jako `<field>`, nazwane
     małymi literami jak atrybuty (`items`, `state`, `problem`); lista zapisów w polu to `<row>`, lista tekstów
     `<item>`, mapa (`<checklist>`) pola nazwane kluczami. Przykład: `<value name="Quality"><field name="items">
     <row>…</row></field></value>`. Dłuższe niż przy tabeli, ale bez niedomówień: nazwa pola mówi, co to jest.
   Opis w rejestrze (pierwotnie „do ustalenia”) okazał się niepotrzebny do czytania i zapisu; wróci, gdy powstanie
   schemat danych generowany z formularza (pkt 15).
10. **[U] Wartości od programu w tym samym dokumencie** (przyjęte przez Michała 2026-12-22): wartości w klamrach i listy `source` to też `<value name>`,
    bo nazwy formularza są jednym zbiorem (kolizję odrzuca parser, `sform.name-conflict`). Lista to wiersze z polami
    `value`, `caption`, `disabled`, `hint`; zapisy, które znajduje wybór zapisu, to wiersze pod nazwą jego źródła.
    Zapisy wyszukiwania noszą nazwę źródła (`source`), a w kolumnie tabeli bez źródła `Tabela.Kolumna`; wybór zapisu
    bez źródła nie ma ich w danych, bo jego nazwę nosi wybrany zapis. `Window.Data` ich nie zwraca: program podaje
    je na żądanie, dla wpisanego tekstu, więc nie da się ich wyliczyć.
    Dzięki temu jeden plik niesie wszystko, czego formularz potrzebuje do narysowania (rozróżnienie z kontekstu:
    dane kontrolek i dane bez miejsca w szablonie). Działający program podaje te wartości sam, więc
    `Window.LoadData` je pomija; korzysta z nich podgląd.
11. **[U] Atrybut `at` na `<data>`** (przyjęty przez Michała 2026-12-22): chwila, na którą wartości są aktualne (ISO 8601). Podgląd liczy od niej terminy
    (`duedays`) i pokazuje miesiąc kalendarza, więc przykład wygląda tak samo każdego dnia, a nie starzeje się
    (wcześniej dane podglądu liczyły się od dziś). `Window.Data` wpisuje dzisiejszą chwilę okna;
    `Window.LoadData` pomija `at`, bo działający program liczy terminy od prawdziwego dnia. Atrybut jest
    nieobowiązkowy: bez niego podgląd liczy od zegara.
12. **[U] Wartość pusta** (przyjęta przez Michała 2026-12-22): tekst pusty, fałsz, zero całkowite, pusta lista i nil nie trafiają do zapisu; kwota 0
    (`Decimal`) jest wartością i trafia. Brak wpisu w `LoadData` zostawia kontrolkę, jak jest; wpis pusty
    (`<value name="X"/>`) ją opróżnia. W podglądzie z danymi kontrolka bez wpisu jest pusta: przykład pokazuje
    dokładnie to, co w pliku.
13. **[U] Plik binarny** (`<file>`, `<files>`, `<viewer>`; przyjęte przez Michała 2026-12-22): treść w base64 po
    76 znaków w wierszu (RFC 2045), przy czytaniu odstępy się pomija. Tekst z końcami wierszy zapisuje się zwykłymi
    końcami wierszy, nie `&#xA;`.
    **[U] Treść pliku na końcu dokumentu** (wariant Michała nr 4 z odsyłaczem, 2026-12-22). W miejscu pliku stoi
    pusty element z odsyłaczem i rozmiarem, treść jest w `<content id>` po wszystkich `<value>`:

    ```xml
    <row><field name="name">sample.pdf</field><field name="data" contentref="c1" size="912"/></row>
    …
    <content id="c1">
      JVBERi0xLjQK…
    </content>
    ```

    Rozważane: tylko początek treści z wielokropkiem (nie da się odtworzyć danych), całość w polu jak wcześniej
    (pola po pliku giną w base64), osobny plik na treść (trzeba nosić kilka plików). Odsyłacz zostawia część
    czytaną przez człowieka zwartą, a dane pełne w jednym pliku. Szczegóły:
    - nazwa `contentref` (wybór Claude'a wśród propozycji Michała: `contentref`, `ref`, `dref`, `contentid`): łączy
      się z `<content id>` i nie myli z `refs` formularza;
    - `size` to liczba bajtów treści; przy czytaniu musi się zgadzać (kontrola uciętej treści), a osoba czytająca
      widzi rozmiar bez rozwijania base64;
    - ta sama treść jest zapisana raz, a wszystkie miejsca wskazują jeden `<content>`; numery `c1`, `c2`… w kolejności
      pierwszego użycia, więc zapis jest stały co do bajta (w przykładzie podglądu pliku 9 KB zamiast 15 KB);
    - przy czytaniu błędem jest: odsyłacz bez treści, treść bez odsyłacza, `id` dwa razy, `contentref` bez `size`
      albo odwrotnie, tekst w elemencie z odsyłaczem, `<value>` po `<content>`, rozmiar niezgodny z treścią;
    - schemat danych pilnuje tego samego: `xs:key` na `<content id>`, `xs:keyref` na `contentref`, asercja
      „oba albo żaden” na `contentref` i `size`;
    - limit dokumentu (8 MiB) zostaje, więc załączniki mieszczą się do ok. 6 MB łącznie; na większe pliki przyda się
      później `<content id href="…">` wskazujący plik obok (wariant 3) bez zmiany wartości formularza.
14. **[U] API** (przyjęte przez Michała 2026-12-22): `ReadData`, `Data.WriteTo` (stały układ: te same wartości dają te same bajty), `Window.Data`,
    `Window.LoadData`, `Preview.Data`; kody błędów `sform.data`, `sform.data-name`, `sform.data-value`,
    `sform.data-too-big`; limit 8 MiB i 32 poziomy zagnieżdżenia.

15. **[U] Schemat danych generowany z formularza** (przyjęty przez Michała 2026-12-22) (`DataSchema`, `sform dataschema`): XSD 1.1 w przestrzeni danych;
    `<value>` i `<field>` dostają typ według `@name` przez `xs:alternative`, ostatnia alternatywa to `xs:error`
    (nieznana nazwa), `xs:unique` pilnuje nazw wartości. Typy proste: `text`, `bool` (`true|false`), `integer`,
    `decimal` (cyfry z kropką), `moment` (data albo data z czasem ISO), `binary` (pusty element z `contentref`
    i `size`, oba albo żaden; treść w `<content id>` na końcu, `xs:key`/`xs:keyref` pilnują, że odsyłacz trafia
    w istniejącą treść, a identyfikator się nie powtarza; pkt 13); wybór z pozycjami w pliku
    zawęża wartość do nich. Typy wynikają z pól Go tak jak zapis (pkt 9), więc schemat i `Window.Data` mówią to
    samo; nazwy wartości i pól porównują dokładnie schemat i czytanie danych (`Window.LoadData`, `Preview.Data`):
    inna wielkość liter to błąd `sform.data-name` (Michał, 2026-12-22: „tak, dokładnie”; wcześniej czytanie
    przyjmowało różnicę wielkości liter i nazwę pola Go). Ogólny,
    stały schemat samej budowy dokumentu okazał się zbędny: generowany sprawdza więcej, a budowę i tak pilnuje
    `ReadData`. Sprawdzenie: test `TestDataSchema` w module `xsdcheck` (goxsdgo) na danych całej galerii.
    Polecenie `sform data` wypisuje dane wymyślone przez podgląd (punkt wyjścia nowego pliku), a `sform check
    FORMULARZ DANE` sprawdza dane według formularza.

## Do ustalenia

16. `<data>` wewnątrz `<form>` (pkt 2 i 6): **[U] tak** (Michał, 2026-12-22), wdrożone tego dnia.
    **[U] Jedno albo drugie** (Michał, 2026-12-22): formularz z własnym `<data>` i dane podane obok (osobny plik,
    `Preview.Data`) to błąd `sform.conflict` w wierszu `<data>`, bez wybierania, które wygrywa. Szczegóły **[P]**:
    `<data>` jest ostatnim elementem `<form>` (jak `<content>` na końcu danych), deklaruje swoją przestrzeń nazw
    sam (`xmlns="urn:polestorm:sform:data"`) i nie ma atrybutu `form`; czyta go `ReadData` z numerami wierszy pliku
    formularza; `Form.Data()` go zwraca, `Preview.Run` rysuje z niego, `sform check FORM` sprawdza go według
    formularza; schemat formularza dopuszcza go na końcu przez `xs:any` z `processContents="skip"` (wartości
    sprawdza schemat danych z `DataSchema`), a reguła „`<wizard>` jedyną treścią okna” go nie liczy. Galeria zostaje
    przy osobnych plikach (pkt 8). Testy: `TestInlineData`, `TestSchemaAcceptsInlineData` (DATA-008).
17. Zaczepy `preview` dla formularzy bez pliku danych (STUDIO, nowe formularze): **[U] wariant C** (Michał,
    2026-12-22). Wymyślanie zostaje, ale jako generator dokumentu danych: `Preview.SampleData` daje dane przykładowe,
    a `Preview.Run` bez `Data` najpierw je tworzy i rysuje z nich, więc podgląd ma jedną drogę, zawsze przez dane.
    To, co widać, jest dokumentem, który można zapisać jako pierwszy `*.sdata.xml` (tak robi `sform data`).
    Odrzucone: A (bez zmian, wymyślone wartości jako druga, ukryta droga) i B (bez wymyślania: nowy formularz pusty,
    `sform data` bez szkicu). Zaczepy dalej tworzą też pole właściwego typu. Zapisów wyboru zapisu (`<lookup>`)
    okno nie zwraca, więc w danych przykładowych ich nie ma, a podgląd bez danych bierze je z zaczepu jak dotąd.
    Test: `TestPreviewRunsOnSampleData` (DATA-007) na całej galerii.
