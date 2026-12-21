# 0061. Dane formularza w XML

Data: 2026-12-22. Stan: zapis przyjęty [U] (Michał, 2026-12-22); szczegóły i wdrożenie do ustalenia.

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
3. **[P] Dane nie powtarzają szablonu.** Dokument danych zna nazwy i wartości; rodzaj kontrolki i typ wartości bierze
   z formularza, jedynego źródła tego, co jest.
4. **[P] Zasady wartości**: kwoty i liczby jako tekst dziesiętny z kropką (`1250.00`, ADR 0008); data i czas w ISO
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
   **[P]** Adres przestrzeni: `urn:polestorm:sform:data` (nazwa, nie adres w sieci, niezależna od domeny).
7. **[P] Pola tabeli, drzewa i wyboru zapisu** jako `<field name="…">`, z tego samego powodu co `<value name>`:
   kolumny z obcych baz mają nazwy, które nie są nazwami elementów XML.

## Do ustalenia

- kształt danych każdej kontrolki w rejestrze, z którego wynikają czytanie, zapis i schemat;
- pierwszy krok: dane przykładów z galerii przeniesione z zaczepów `preview` w Go do plików danych.
