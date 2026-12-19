# 0012 Komponent tabeli: zapis, kontrakt i etapy

Status: **przyjęte; etap 4a wykonany** · 2026-12-15 (nazwy atrybutów ustalone z Michałem; punkty 2 i 9–15,
zaproponowane przez Claude'a, Michał potwierdził tego samego dnia po wykonaniu 4a)

Rozwija ADR 0004 pkt 19 (tabela to osobny komponent, kolumny opt-in) i ADR 0011 pkt 15–16 (stan tabeli,
pinezka).

[U] Element nazywał się `<table>`, a typ programu `Table[R]`; od 2026-12-19 są to `<grid>` i `Grid[R]` (ADR 0044).

## Zapis w pliku

```xml
<grid name="Invoices" sortable="true" pagesize="50" onopen="InvoiceOpen" onselect="InvoiceSelect">
  <column field="Number" label="Numer"/>
  <column field="Issued" label="Data" sorted="desc"/>
  <column field="Gross"  label="Brutto" sortable="false"/>
  <action name="Send" caption="Wyślij" enabled="{CanSend}" onclick="SendClick"/>
</grid>
```

1. **[U] `<grid name="X"/>` bez kolumn** pokazuje wszystkie kolumny źródła w jego kolejności (jak `TDBGrid`
   bez zdefiniowanych kolumn). `<column field="…">` wybiera kolumnę źródła; formularz decyduje o prezentacji,
   źródło o danych; typu w pliku nie ma. Kolumna, której nie ma w źródle, to błąd wiązania.
2. **[U] Tytuł kolumny to `label`**, jak przy polach (tekst opisujący wartość); `caption` zostaje dla tabeli,
   przycisków i akcji. Bez `label` tytułem jest nazwa pola.
3. **[U] `<action>`** to akcja na wierszu, rysowana jako przycisk w wierszu.
4. **[U] Reguła nazw: możliwość użytkownika kończy się na `-able`, stan początkowy ma osobny atrybut.** Stan
   bez możliwości jest stały. Możliwość podana na `<grid>` jest domyślna dla kolumn, a kolumna może ją
   wyłączyć (`…="false"`). Brak atrybutu to stan domyślny; wartości `none` nie ma.

   | Poziom | Możliwości | Stan |
   |---|---|---|
   | tabela i kolumna | `sortable`, `filterable`, `resizable`, `hideable`, `movable`, `editable` | `sorted="asc\|desc"`, `width`, `visible`, `readonly` |
   | tylko tabela | `insertable`, `deletable`, `multiselect`, `dragselect`, `nextonenter` | `pagesize`, `enabled` |

5. **[U] Filtr początkowy nie jest zapisywany w pliku** (byłby wyrażeniem): ustawia go program albo samo
   źródło. W pliku jest tylko `filterable`.
6. **[U] `visible` należy do programu i pliku, ukrycie przez użytkownika jest jego ustawieniem.** Kolumny
   ukrytej przez program użytkownik nie pokaże, nawet przy `hideable`.
7. **[U] (Od 2026-12-18 przypadek ogólnej reguły z ADR 0043: możliwość jest stała, chyba że stoi w `var` albo w klamrach.)** `editable`, `insertable`, `deletable` mówią, co formularz dopuszcza; `readonly` i `enabled` to stan
   od programu**, który ma ostatnie słowo (`readonly="{Signed}"`). Dodanie i usunięcie wiersza wykonuje
   program (`oninsert`, `ondelete`). Rodzaj edytora wynika z typu pola; kontrolkę w kolumnie zapisuje się
   tylko, gdy trzeba ją dobrać. `focusable` nie ma: Tab chodzi po komórkach edytowalnych, strzałki po
   wszystkich.
8. **[U] Kilka kolumn z `sorted`:** pierwszeństwo ma kolejność kolumn w pliku.

## Strona programu

9. **[U] Rozwijamy istniejące `<grid>` i `sform.Grid[R]`**, zamiast pisać drugi element. W 4a tabela jest
   albo przeglądowa (kolumny z `field` albo bez kolumn), albo edytowalna po staremu (kontrolka w kolumnie);
   4c je łączy.
10. **[U] Pliki w pakiecie `sform` z przedrostkiem `grid`**, nie osobny pakiet Go; wydzielenie wymaga
    publicznego API rejestracji elementów i może przyjść później bez zmiany formatu.
11. **[U] Dwa źródła:** `Rows` w pamięci (tabela sama sortuje i stronicuje) albo `Source func(Query) ([]R, int,
    error)`, które oddaje jedną stronę i liczbę wszystkich wierszy. Przy `Source` w `Rows` jest bieżąca strona.
12. **[U] Klucz wiersza to pole ze znacznikiem `sform:"key"`**; po ponownym pobraniu strony wskazanie wraca na
    wiersz o tym samym kluczu. Bez klucza wskazanie po pobraniu znika.
13. **[U] Numerowane strony** (`pagesize`), nie „pokaż więcej”.
14. **[U] Zdarzenia tabeli i akcji dostają numer wiersza**, jak dotychczasowe `onchange`: `onopen(row int)`,
    `onselect(row int)`, `onclick(row int)` akcji. `Current()` to wiersz wskazany; `Row()` to wiersz, którego
    dotyczy właśnie rysowana albo wykonywana akcja (dla `enabled="{CanSend}"` liczonego osobno dla wiersza).
15. **[U] Sortowanie w pamięci porównuje teksty bez znajomości alfabetu** (biblioteka standardowa nie ma
    porządku języka); kto potrzebuje polskiej kolejności, sortuje w źródle.

## Etapy

| Etap | Zakres |
|---|---|
| 4a | przeglądanie: oba źródła, kolumny opt-in, format według typu, wskazanie, akcje, `onopen`, `onselect`, `pagesize`, `sortable`, `sorted` |
| 4b | `filterable`; magazyn ustawień; `resizable`, `hideable`, `movable`; pinezka i ustawienia domyślne (ADR 0011 pkt 15–16) |
| 4c | edycja: `editable`, `insertable`, `deletable`; zastępuje dzisiejszy zapis z obowiązkową kontrolką w kolumnie |
| 4d | `multiselect`, wiersz podsumowania, eksport CSV |

## Uzupełnienie 2026-12-15: filtr (etap 4b, część pierwsza)

16. **[U] Filtr kolumny.** `filterable` daje pod nagłówkami wiersz filtrów. Kolumna ma najwyżej jeden warunek;
    warunki różnych kolumn łączy „i”. Rodzaje warunków zależą od typu pola:

    | typ pola | warunki |
    |---|---|
    | tekst | zawiera, nie zawiera, równe, różne od, zaczyna się od, kończy się na, puste, niepuste |
    | liczba | równe, różne od, <, ≤, >, ≥, od–do |
    | data | jak liczba (liczą się dni), do tego puste i niepuste |
    | tak/nie | lista: wszystkie, tak, nie |

    Tekst porównujemy bez rozróżniania wielkości liter. Warunek idzie do programu po Enterze, wyjściu z pola
    albo zmianie rodzaju warunku; puste pole go zdejmuje. Wartość, której nie da się odczytać, daje komunikat
    przy polu, a poprzedni warunek zostaje. Źródło dostaje warunki w `Query.Filters` z wartością już w typie
    pola (`string`, `Decimal`, `time.Time`, `bool`) i samo przekłada je na zapytanie; wiersze z pamięci
    filtruje tabela. Program ma `SetFilter`, `ClearFilter`, `Filters`.
17. **[U] Czego z GoGridGo nie przenosimy teraz** (przejrzane 2026-12-15, tylko do odczytu): wyboru z listy
    wartości kolumny z licznikami (wymaga od źródła drugiego zapytania, o wartości unikatowe; kandydat na 4d),
    surowego LIKE ze znakami `%` i `_` (to składnia bazy, nie zamiar), filtra w adresie strony (stan trzyma
    egzemplarz formularza, ADR 0011) i budowania SQL (sform nie zna bazy; robi to źródło).

## Uzupełnienie 2026-12-15: układ kolumn i ustawienia użytkownika (etap 4b, część druga)

18. **[U] Magazyn ustawień to interfejs w `App.Settings`** (zgoda Michała z 2026-12-15): `Load(owner, form)`
    i `Save(owner, form, data)`; dane są dla programu nieprzezroczyste, puste znaczą „zapomnij”. Biblioteka
    daje `FileSettings(dir)`: katalog na właściciela (skrót jego klucza) i plik na formularz. Zapis w
    przeglądarce odrzucony: ustawienia nie szłyby za użytkownikiem, a o stanie decydowałaby strona.
19. **[U] Układ kolumn.** `resizable`: krawędź nagłówka da się przeciągnąć. `hideable` i `movable`: lista
    „Kolumny” nad tabelą (pole wyboru i strzałki, działa z klawiatury), a `movable` także przeciągnięcie
    nagłówka na inny. Ostatniej widocznej kolumny nie da się ukryć. O `visible` nadal decyduje program:
    kolumny, którą ukrył, użytkownik nie pokaże. Szerokość nadaje skrypt strony, bo strona nie dopuszcza
    stylów w atrybutach (CSP).
20. **[U] Co i kiedy jest zapisywane.** Układ (kolejność, ukryte kolumny, szerokości) zapisuje się po każdej
    zmianie. Stan widoku (porządek i filtr) tylko przy włączonej pinezce, też po każdej zmianie, a nie przy
    zamknięciu formularza: wynik jest ten sam, a nie ginie, gdy egzemplarz wygaśnie. Zapis odtwarzany jest
    przez te same sprawdzenia co zdarzenia strony, więc ustawienia z dawnej wersji formularza nie zrobią
    niczego, na co obecna nie pozwala. Odstępstwa od ADR 0011 pkt 15–16, potwierdzone przez Michała 2026-12-15: domyślne sortowanie
    należy do stanu widoku (pinezka), nie do układu; „Ustawienia domyślne” są widoczne zawsze, gdy jest
    pinezka, a nie tylko wtedy, gdy coś zapamiętano; opt-out to atrybut formularza `pin="false"`; rozmiar
    strony nie jest ustawieniem użytkownika.

## Uzupełnienie 2026-12-15: edycja w tabeli (etap 4c)

Kontrakt przedstawiony Michałowi i przyjęty 2026-12-15 („zgoda” na pięć decyzji: tryb domyślny, nazwy zdarzeń,
usuwanie, stary zapis, zatwierdzanie w trybie `always`).

21. **[U] Jeden zapis tabeli.** Kolumna zawsze wskazuje pole wiersza (`field` jest wymagane), a `editable`
    pozwala je zmieniać. Dawny zapis z nazwaną kontrolką w kolumnie (`<column><edit name="Name"/></column>`)
    jest usunięty.
22. **[U] Dwa tryby:** `editing="row"` (domyślny; jeden wiersz naraz zamienia się w pola, wejście przez F2,
    dwuklik, Enter albo przycisk „Edytuj”) i `editing="always"` (pola przez cały czas; bez `sortable`,
    `filterable` i `pagesize`).
23. **[U] Zdarzenia jak w zbiorze danych Delphi:** `onnewrow(row)`, `onchange(row)`, `onpost(row)`,
    `ondelete(row)`. Zatwierdzenie nie udaje się, gdy wymagana komórka jest pusta albo wiersz ma błąd po
    `onpost`. [P] `onpost` jest wołane dopiero wtedy, gdy pola wymagane są wypełnione.
24. **[U] Usuwanie:** bez `ondelete` tabela usuwa wiersz sama; z `ondelete` decyduje program (woła `Remove`
    albo nie, np. po `Ask`).
    Nowy, niezatwierdzony wiersz znika bez `ondelete`, bo program jeszcze go nie przyjął.
    **[U] Cofanie wiersza także przy `editing="always"`** (zgłoszenie Michała z 2026-12-15: z nowego wiersza
    z pustym polem wymaganym nie było wyjścia). Wiersz nowy albo zmieniony ma „Zatwierdź” i „Anuluj”
    zamiast „Usuń”; Esc też cofa. [P] Po cofnięciu tabela woła `oncancel` (bez numeru wiersza), żeby program przeliczył np. sumy.
    [P] Błąd w jednym wierszu nie wstrzymuje usunięcia innego. Na zatwierdzenie może czekać kilka wierszy naraz
    i przycisk formularza sprawdza wszystkie.
    **[U] Przejście w edycję niczego nie przesuwa** (Michał, 2026-12-15): kolumny, wiersze i przyciski zostają na
    miejscu. [P] Przyciski wiersza to ikony z podpowiedzią, w stałym miejscu na dwie: „Edytuj” zamienia się
    w „Zatwierdź”, a „Usuń” w „Anuluj”; akcje programu zostają przyciskami z tekstem i nie znikają w edycji.
    **[U] Wartość tak/nie wygląda w komórce jak pole zaznaczenia**, także poza edycją; słowo „tak” albo „nie”
    zostaje dla czytnika ekranu.
    **[U] Zapis daty w tekście** (komórki, podsumowania, listy zapisów; Michał, 2026-12-15) ustala program:
    `App.DateFormat`, układ z pakietu `time`, np. `02.01.2006`. [P] Bez ustawienia decyduje język okna, a dla
    języków spoza listy zapis ISO. Pole daty w edycji rysuje przeglądarka według ustawień użytkownika i strona
    nie ma na to wpływu. Formatu nie ma w pliku formularza, bo to zwyczaj całego programu.
25. **[U] Zatwierdzanie bez przycisku:** wyjście z wiersza i każdy przycisk formularza najpierw zatwierdzają
    wiersz; gdy ma błąd, przycisk nie działa, a wiersz zostaje wskazany. Tak samo inne zdarzenia tej tabeli
    (strona, porządek, filtr), poza zmianą układu kolumn.
26. **[U] `editable` jest domyślnie wyłączone** (rekomendacja Claude'a po pytaniu Michała, potwierdzona 2026-12-15):
    samo `<grid name="Lines"/>` działa i pokazuje wiersze, a zapomniany atrybut daje tabelę tylko do odczytu,
    nie tabelę, w której każdy może zmieniać dane. To ta sama reguła opt-in co przy `sortable` i `filterable`.
    Z `editable="true"` reszta ma wartości domyślne: tryb `row`, edytory z typów pól.
27. **[U] Edytor kolumny: zapis C** (decyzja Michała z 2026-12-15, po porównaniu trzech zapisów). Wszystko
    stoi na kolumnie jako atrybuty, bez elementu w środku:

    ```xml
    <column field="Name" label="Nazwa" required="true"/>
    <column field="Quantity" label="Ilość" type="number" decimals="3" min="0"/>
    <column field="Unit" label="J.m." type="choice" source="Units"/>
    ```

    `type` nazywa rodzaj edytora (`edit`, `number`, `date`, `check`, `choice`, `lookup`) i jest potrzebne tylko wtedy,
    gdy kolumna ma opcje zależne od rodzaju (`decimals`, `min`, `max`, `maxlength`, `format`, `source`…);
    parser sprawdza je regułami tej kontrolki, a szkielet zna typ pola. Bez `type` edytor wynika z typu pola
    w programie (tekst, `Decimal`, data, tak/nie; inne typy są tylko pokazywane), a z opcji edytora wolno
    napisać tylko `required`. Opcja bez wymaganego `type` to błąd pliku z podpowiedzią, którego rodzaju
    potrzebuje. Lista z pozycjami w pliku ma `<item>` wprost w kolumnie z `type="choice"`.

    Odrzucone: A (opcje na kolumnie bez `type`: parser nie wie, czy `min="0"` to liczba, czy błędna data,
    a szkielet nie zna typu pola) i B (kontrolka bez nazwy w środku kolumny: w pełni sprawdzalne nawet w XSD
    1.0, ale rozwlekłe i z atrybutami w dwóch miejscach). Znany koszt C: lista atrybutów kolumny zależy od
    wartości `type`, czego XSD 1.0 nie wyrazi (XSD 1.1 tak, przez `xs:alternative` albo `xs:assert`). Dziś
    plik sprawdza parser, nie schemat (ADR 0004 pkt 22 zostaje propozycją); przy powrocie do XSD trzeba
    sprawdzić, czy `goxsdgo` obsługuje te konstrukcje.
28. **[P] Pozostałe szczegóły wykonania.** (a) Pole ze znacznikiem `sform:"key"` nie jest edytowalne.
    (b) Wiersz w edycji jest widoczny także wtedy, gdy filtr albo strona by go schowały. (c) Enter i dwuklik
    otwierają wiersz, gdy tabela ma `onopen`, a w przeciwnym razie zaczynają edycję; F2 zawsze edytuje.

## Uzupełnienie 2026-12-15: podsumowanie i zaznaczanie wielu wierszy (etap 4d)

Zakres 4d ustalony z Michałem 2026-12-15: tylko te dwie rzeczy, obie opt-in. Eksport do CSV i wybór z listy
wartości w filtrze to cechy tabel wynikowych; czekają na próbę na ksefbridge.

29. **[U] Wiersz podsumowania:** `summary="sum|count|min|max|avg"` na kolumnie. [P] Tabela z wierszami
    w pamięci liczy podsumowanie sama ze wszystkich wierszy po filtrze (nie tylko z pokazanej strony). Tabela
    ze źródłem widzi jedną stronę, więc wartości podaje program w `Grid.Totals` (pole → wartość). Suma nie ma
    podpisu, pozostałe rodzaje mają („Liczba 5”). `min` i `max` działają też dla dat; `sum` i `avg` tylko dla
    liczb. Średnia ma tyle miejsc, ile `decimals` kolumny, a bez niego dwa.
30. **[U] Zaznaczanie wielu wierszy:** `multiselect="true"` na tabeli dodaje kolumnę pól wyboru z polem
    „wszystkie” w nagłówku. [P] Program czyta `Checked() []int` i ustawia `SetChecked(...)`; zmiana zaznaczenia
    idzie do programu od razu (zdarzenie `select`), żeby przyciski z `enabled="{HasChecked}"` reagowały.
    Akcje na zaznaczonych to zwykłe przyciski formularza. Zaznaczenie jest niezależne od wiersza wskazanego
    (`Selected`). „Wszystkie” dotyczy wierszy pokazanej strony; przy tabeli ze źródłem zaznaczenie znika po
    zmianie strony, bo numery wierszy dotyczą jednej strony.
31. **[U] Zaznaczanie przeciągnięciem:** `dragselect="true"` (tylko z `multiselect`) pozwala zaznaczyć albo odznaczyć
    kilka wierszy, przeciągając po nich wciśniętą myszą w dół lub w górę; o tym, czy zaznacza, decyduje pierwszy
    wiersz, a cofnięcie myszy przywraca wiersze, z których zeszła. Program dostaje jedno zdarzenie po puszczeniu.
    Dotyk zostawiamy przewijaniu. Wzór zachowania: `PullFocusing` w siatkach DevExpress.
32. **[U] Enter do następnej komórki:** `nextonenter="true"` przenosi Enterem do kolejnego pola wiersza, a w ostatnim
    zatwierdza wiersz. [P] Gdy pola są otwarte zawsze, kursor idzie potem do następnego wiersza; wiersz z błędem go
    nie puszcza. Enter na otwartej liście pola wyboru nadal wybiera z listy.
33. **[U] „Dodaj” to ikona w nagłówku kolumny przycisków**, nad ikonami wierszy, z podpowiedzią. [P] Kolumna
    przycisków stoi przy prawej krawędzi, gdy szeroką tabelę trzeba przewijać w bok; w oknie węższym niż 40 rem
    przewija się z resztą, bo zasłoniłaby dane.
34. **[P] Komórka poza edycją pokazuje to, co jej edytor** (2026-12-15, karta niezgodności): kolumna `type="choice"`
    etykietę pozycji, a `type="date"` sam dzień. W tabeli z wierszami w pamięci filtr i porządek takiej kolumny też
    dotyczą etykiet, także filtr ustawiony przez program. Tabela ze źródłem dostaje w `Query` tekst wpisany przez
    użytkownika, więc etykiety rozpoznaje program.
35. **[U] Widać, że kolumny się schowały** (Michał, 2026-12-16): pasek przewijania bywa niewidoczny (macOS) albo daleko na
    dole. [P] Brzeg, za którym są dalsze kolumny, ma cień na całej wysokości i strzałkę, która przewija, a w podpowiedzi
    wymienia schowane kolumny; przy przewijaniu strony strzałka zostaje na ekranie. Działa bez atrybutu, tak samo
    w `<tree>` i `<calendar>` (`scroll.go`). Przewinięcie zostaje po odpowiedzi programu, a „Kolumny” i pasek stron
    nie przewijają się z tabelą.
