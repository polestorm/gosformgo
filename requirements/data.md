# Dane formularza (DATA)

Dokument danych `*.sdata.xml` według ADR 0061: wartości formularza osobno od szablonu.

Status: przyjęte

| ID | Wymaganie |
|---|---|
| DATA-001 | Każdy przykład galerii ma plik danych; dane wczytane do podglądu wracają z okna (`Window.Data`) co do bajta. |
| DATA-002 | `ReadData` odrzuca dokument bez `<data>` w przestrzeni `urn:polestorm:sform:data`, z nieznanym elementem albo atrybutem, z wartością bez nazwy albo podaną dwa razy, z mieszanką `<field>`, `<row>` i `<item>`, uszkodzony XML i zbyt głęboki, a przy treści plików (`<content id>` na końcu, odsyłacz `contentref` z `size`): odsyłacz bez treści, treść bez odsyłacza, `id` dwa razy, rozmiar niezgodny z treścią i treść, która nie jest base64; każdy błąd ma stały kod i wiersz. |
| DATA-003 | Wartości trafiają do kontrolek według formularza: tekst, liczba z kropką, data ISO 8601, tak/nie, pozycja wyboru, wiersze tabeli, drzewo z zagnieżdżenia. Nazwa, której formularz nie ma, pole wiersza, którego zapis nie ma, wartość niepasująca do typu i wartość spoza pozycji zapisanych w pliku formularza (jak w schemacie danych) dają błąd z kodem i wierszem dokumentu; dane innego formularza są odrzucane. |
| DATA-005 | `DataSchema` daje dla formularza schemat XSD 1.1 jego danych: każda wartość i każde pole zapisu ma typ swojej nazwy (`xs:alternative`), wybór z pozycji w pliku tylko ich wartości; nieznana nazwa, powtórzona wartość i odsyłacz do treści pliku, której nie ma, są błędem. Schemat przyjmuje dane każdego przykładu galerii (sprawdza goxsdgo w module `xsdcheck`). |
| DATA-006 | Polecenie `sform`: `data` wypisuje dane, które wymyśla podgląd, `check FORM DATA` sprawdza dokument danych według formularza z kodem i wierszem, `dataschema` wypisuje schemat danych. |
| DATA-004 | Strona `/play/` pokazuje plik formularza i plik danych przykładu w dwóch kartach edytora; podgląd bierze wartości z danych, a błąd w danych wskazuje dokument danych i jego wiersz. |
| DATA-007 | Podgląd bez dokumentu danych rysuje z danych przykładowych `Preview.SampleData`: dane okna zaraz po starcie są tymi danymi co do bajta, a ten sam formularz z tymi danymi podanymi jawnie daje tę samą stronę. |
| DATA-008 | Dokument danych może stać w pliku formularza jako ostatni element `<form>` (`<data xmlns="urn:polestorm:sform:data">`, bez atrybutu `form`): czyta go ten sam czytnik co osobny plik, błędy mają wiersze pliku formularza, podgląd rysuje z niego, a dane podane do podglądu obok niego to `sform.conflict`; `<data>` nie na końcu albo poza `<form>` jest odrzucane przez parser i schemat. |
