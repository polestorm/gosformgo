# Wymagania: kontrolki do MVP i komponent tabeli

Status: przyjęte

| Id | Wymaganie |
|---|---|
| CTL-001 | Liczba jest po stronie programu dokładną liczbą dziesiętną (`sform.Decimal`), data to `time.Time`, także w komórkach tabeli; `decimals` ustala zapis i zaokrąglenie, znak dziesiętny zależy od języka okna; tekst, którego nie da się odczytać, nie zmienia wartości i daje komunikat biblioteki (ADR 0008). |
| CTL-002 | Pole hasła (`<edit secret="true">`): wartość nigdy nie jest wypisywana na stronę; pole pokazuje tylko, że program ją ma, a puste pole z takim znacznikiem nie kasuje wartości (ADR 0009). || CTL-002 | Pole hasła (`<edit secret="true">`): wartość nigdy nie jest wypisywana na stronę; pole pokazuje tylko, że program ją ma, a puste pole z takim znacznikiem nie kasuje wartości (ADR 0009). |
| CTL-003 | Wybór pliku (`<file>`): program dostaje nazwę bez ścieżki i treść razem ze zdarzeniem zmiany; rozszerzenia z `accept` sprawdza program; plik za duży, innego typu albo dla kontrolki, której nie wolno zmienić, nie jest przyjmowany (ADR 0009). |
| CTL-004 | Dłuższy tekst do czytania (`<note as="document">`) zachowuje podział na wiersze i jest escapowany; treść może podać program (ADR 0009). |
| CTL-005 | Program ma kilka formularzy (`App`); procedura otwiera inny formularz, zamyka swój i pokazuje okno modalne, na którego wynik czeka; formularz pod oknem modalnym jest niedostępny (ADR 0010). |
| CTL-006 | Długa procedura pokazuje postęp w trakcie pracy (`<progress>`) i dowiaduje się o prośbie o przerwanie; prośba wymaga żetonu (ADR 0010). |
| CTL-007 | Tabela przeglądowa (ADR 0012, etap 4a): wiersze z pamięci albo ze źródła oddającego stronę; kolumny wybiera formularz, a bez kolumn widać wszystkie pola wiersza; komórki sformatowane według typu pola; wskazanie, `onselect`, `onopen` i akcje na wierszu liczone osobno dla wiersza; strony i sortowanie tylko tam, gdzie formularz pozwala; po ponownym pobraniu wskazanie wraca na rekord o tym samym kluczu; kolumna spoza wiersza to błąd wiązania. |
| CTL-008 | Filtr tabeli przeglądowej (ADR 0012 pkt 16): `filterable` na tabeli albo kolumnie daje wiersz filtrów; jeden warunek na kolumnę, rodzaje warunków według typu pola (tekst, liczba, data, tak/nie); wartość nie do odczytania daje komunikat przy polu i nie zmienia warunku; warunki trafiają do źródła z wartością w typie pola, a wiersze z pamięci filtruje tabela; program ustawia i czyta to samo; strona nie przefiltruje kolumny ani warunkiem, na które formularz nie pozwala. |
| CTL-010 | Układ tabeli i ustawienia użytkownika (ADR 0012 pkt 18–20, ADR 0011 pkt 15–16): `resizable`, `hideable`, `movable` na tabeli albo kolumnie pozwalają użytkownikowi zmienić szerokość, widoczność i kolejność kolumn; program odrzuca zmianę, na którą formularz nie pozwala, i ukrycie ostatniej kolumny. Z magazynem `App.Settings` układ wraca w następnym egzemplarzu tego samego właściciela; pinezka zapamiętuje także porządek i filtr; „Ustawienia domyślne” kasują wszystko zapamiętane. Bez magazynu albo z `pin="false"` przycisków nie ma, a układ żyje w egzemplarzu. `FileSettings` trzyma ustawienia w plikach pod wskazanym katalogiem. |
| CTL-009 | Edycja w tabeli (ADR 0012 pkt 21–27): kolumna wskazuje pole wiersza, `editable` pozwala je zmieniać, edytor wynika z typu pola albo z atrybutu `type` kolumny, który dopuszcza na niej opcje tej kontrolki; opcja bez pasującego `type` to błąd pliku. Tryb `row` (domyślny): pola ma tylko wiersz w edycji i tylko jego wartości program przyjmuje; tryb `always`: pola przez cały czas. Zatwierdzenie sprawdza pola wymagane, woła `onpost` i nie udaje się, gdy wiersz ma błąd; wyjście z wiersza i przycisk formularza zatwierdzają wiersz, a wiersz z błędem wstrzymuje przycisk. Anulowanie przywraca wiersz, a nowy niezatwierdzony usuwa. `insertable` i `deletable` dają dodawanie (`onnewrow`) i usuwanie (z `ondelete` decyduje program). Komórka zablokowana przez program i tabela `readonly` nie przyjmują zmian. |
| CTL-011 | Wiersz podsumowania (ADR 0012 pkt 29): kolumna z `summary` (`sum`, `count`, `min`, `max`, `avg`) dostaje wynik w stopce tabeli. Tabela z wierszami w pamięci liczy go sama ze wszystkich wierszy po filtrze, nie tylko z pokazanej strony; tabela ze źródłem pokazuje wartości podane przez program. Tabela bez takich kolumn nie ma stopki. |
| CTL-012 | Zaznaczanie wielu wierszy (ADR 0012 pkt 30): `multiselect` dodaje kolumnę pól wyboru; zaznaczone wiersze idą do programu z każdym zdarzeniem, program czyta je i ustawia, a strona rysuje je ze stanu programu. Tabela bez `multiselect` zaznaczeń nie przyjmuje; usunięcie wiersza przesuwa zaznaczenia. |

Status: szkic

Spisane 2026-12-15 z przeglądu interfejsu ksefbridge (ADR 0001 pkt 5); każdy krok planu zaczyna od ich przeglądu.

| Id | Wymaganie |
|---|---|
