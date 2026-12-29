# 0042 Publiczny opis słownika i schemat XSD

Status: przyjęta [U] · 2026-12-18

## Kontekst

ADR 0004 pkt 22 zapowiedział schemat XSD wyprowadzony z rejestru, do zrobienia przed v0.1.0. Sesja SLOGIC
(kompilator języka skryptowego dla formularzy) poprosiła o listę zdarzeń, właściwości i czynności każdego
elementu, żeby nie trzymać drugiej kopii słownika. Oba cele potrzebują tego samego: opisu rejestru wystawionego na
zewnątrz. Michał wybrał tę pracę 2026-12-18 („rób 1”).

## Decyzja

1. **[U] Jedno źródło: `sform.Vocabulary()`.** Istniejący opis (atrybuty, dzieci; korzysta z niego strona kontrolek)
   dostaje: `Text` (element z treścią), `Control`, `Clickable`, `RowScope`, `Root`, listę zdarzeń `Events`
   (atrybut, nazwa zdarzenia bez `on`, czy procedura dostaje numer wiersza) oraz `When` przy atrybucie, który
   dopuszcza dopiero wartość innego (opcje edytora na kolumnie: `decimals` przy `type=number`). Atrybut
   z `Program` (wartość w klamrach) to właściwość, którą program może zmieniać w czasie pracy.
2. **[U] `sform schema` wypisuje XSD 1.0 z tego opisu**, trzymany w `schema/sform.xsd`; test w `sform` pilnuje, że
   plik jest aktualny (`-update` go odtwarza). Każdy element ma własny typ złożony, więc ten sam atrybut może znaczyć
   co innego w dwóch elementach (`type` na kolumnie i na przycisku, ADR 0041). Globalny jest tylko `<form>`: plik
   nie może zaczynać się od innego elementu. Dzieci w dowolnej kolejności i liczbie (`xs:choice`); wartość
   `{Nazwa}` jako unia z typem atrybutu.
3. **[U] Schemat przyjmuje wszystko, co przyjmuje parser, ale sprawdza mniej.** Poza XSD 1.0 zostają: atrybut
   zależny od innego (`When`), `type` razem z `onclick`, unikalność nazw, jedno menu i jeden pasek stanu, kolejność
   `@top` i `@bottom`, reguły elementów (`check`). Pełnym sprawdzeniem jest `sform check`.
4. **[U] Element główny może wskazać schemat**: `xmlns:xsi` i `xsi:noNamespaceSchemaLocation` na `<form>` parser
   pomija (wskazówka dla edytora, nie część formularza); na innych elementach to dalej błąd.
5. **[U] Sprawdzenie walidatorem w osobnym module `tools/schemacheck`** z `goxsdgo` v0.7.1 (podpisany tag, moduł
   rodziny, reguła „I”): każdy plik `*.sform.xml` repozytorium, który przyjmuje parser, jest poprawny według
   schematu, a pliki z nieznanym elementem, atrybutem, wartością spoza listy, bez wymaganej nazwy albo nie od
   `<form>` są odrzucane. Biblioteka zostaje bez zależności (K8).
6. **[U] `sform vocabulary`** wypisuje opis jako JSON dla narzędzi spoza Go.
7. **[P] Opisy elementów, atrybutów i wartości w słowniku** (2026-12-22, prośba Michała przez STUDIO: podpowiedź
   w edytorze „jak w popularnych edytorach”). Jedno źródło zostaje w Go, schemat powstaje z niego automatem:
   - `ElementInfo.Doc`, `AttributeInfo.Doc` i `AttributeInfo.ValueDocs` (wartość → opis, tylko tam, gdzie znaczenie
     nie jest oczywiste); po angielsku, jedno–dwa zdania, bez znaczników;
   - opis atrybutu wspólnego (`caption`, `hint`, `enabled`, `update` …) stoi raz, w `sform/docs.go`; element
     doprecyzowuje go albo opisuje własne atrybuty polem `docs` przy swoim `register` (klucz `atrybut` albo
     `atrybut=wartość`), a siebie polem `doc`. Opis siedzi więc tam, gdzie element (reguła „każdy element w swoim
     pliku”), a nie w osobnym pliku danych, który łatwo rozjechałby się z rejestrem;
   - `Schema` i `Schema11` wypisują opisy jako `<xs:annotation><xs:documentation xml:lang="en">` przy typie
     elementu, atrybucie i wartości z listy, więc pokazują je też zewnętrzne edytory XML;
   - `Default` podaje też wartość domyślną atrybutu z listy (`as="field"`, `editing="row"`, `layout="auto"`), gdy
     zachowanie jej nie zależy od kontenera; atrybut dziedziczony ma ją tylko na `<form>`;
   - test `TestVocabularyDocs` pilnuje stylu, literówek w kluczach i tego, że każdy element i każdy jego atrybut
     ma opis, więc nowy element bez opisu nie przejdzie. Opisy powstały 2026-12-22 w czterech partiach w kolejności
     STUDIO (najczęstsze kontrolki; elementy każdego okna; menu, paski, podział, kreator, drzewo, kalendarz; reszta).
8. **[U] Grupa elementu w palecie edytora: `ElementInfo.Category`** (Michał, 2026-12-25: „dodaj Category
   z poprawkami”, na prośbę STUDIO, którego paleta dzieli się na podpisane grupy, a przydział trzymało we własnej
   tabeli). Wartości z listy `sform.Categories`, w stałej kolejności: `fields`, `layout`, `actions`, `views`,
   `records`, `window`. Kolejność grup na ekranie i elementów w grupie zostaje po stronie edytora. **[P]** Grupę
   podaje element przy rejestracji (`category`), nie lista w rdzeniu (`TestCoreNamesNoElement`); ma ją każdy
   element, który stoi sam w formularzu (w treści, na górze, na dole, jako całe okno), a części innych elementów
   (kolumna, pozycja, strona kreatora) i formularz jej nie mają (`TestElementCategories`, wymaganie API-009).
   Przydział z podziału STUDIO z dwiema poprawkami: `status` (pasek stanu) w `window`, a `button` i `buttons`
   we własnej grupie `actions` zamiast `layout`:
   - `fields`: edit number date check choice lookup file files signature;
   - `layout`: group row note split wizard;
   - `actions`: button buttons;
   - `views`: grid tree checklist calendar chart matrix tiles sortlist transfer viewer diff progress;
   - `records`: comments history links lifecycle stages causes measurements;
   - `window`: appbar toolbar menu debug status.
   Plik formularza i schemat się nie zmieniają: to opis dla narzędzi.
9. **[P] Górna granica liczb, które rysunek powtarza** (2026-12-29, po znalezisku `FuzzForm` na 312145b:
   `<edit lines="166660">` zajmował widok tekstowy na 1,6 s i 2 GB przydziałów, a czas rósł liniowo z liczbą).
   Atrybut całkowity może mieć w rejestrze górną granicę (`intUpTo`). Sprawdza ją `checkRaw`, więc obowiązuje
   plik (`sform.bad-value` z wierszem) i `Control.Set`. Słownik podaje ją w `AttributeInfo.Max`, a oba schematy
   jako `xs:maxInclusive`. Granice: `lines` w `<edit>` i `<debug>` najwyżej 100 (`maxLines`; wyższego pola
   i tak nie widać), `decimals` w `<number>`, w kolumnie tabeli i w `<measurements>` najwyżej 200 (`maxPlaces`,
   tyle cyfr ma liczba; średnia w podsumowaniu kolumny dzieliła dotąd do dowolnej liczby miejsc). Bez granicy
   zostają liczby, które niczego nie powtarzają: `maxlength`, `pagesize` (wiersze daje program), `duedays`;
   `step` daty i `steps` w `<causes>` miały granice już wcześniej.

## Konsekwencje

- Kompilator slogic może czytać `sform.Vocabulary()` (albo JSON) zamiast własnej listy. Czynności na danych
  (dodanie i usunięcie wiersza) oraz wejście celu, który nie jest strukturą Go, to osobna praca (ADR 0041,
  potrzeba SLOGIC nr 2).
- Nowy element trafia do schematu sam; zmiana rejestru wymaga `go test ./sform -run TestSchemaIsCurrent -update`
  i przeglądu różnicy w `schema/sform.xsd`.
