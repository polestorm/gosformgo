# 0013 Wybór zapisu: `<lookup>`

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

Formularze kartotekowe (ocena QMS jako konsumenta, 2026-12-15) w prawie każdym zapisie wskazują inny zapis:
dostawcę, urządzenie, osobę. `<choice>` wysyła na stronę całą listę, co przy setkach i tysiącach zapisów nie
ma sensu. W Delphi robi to `TDBLookupComboBox` (`ListSource`, `KeyField`, `ListField`).

## Decyzja

1. **[U] Osobna kontrolka `<lookup>`**: pole tekstowe z listą podpowiedzi. Użytkownik pisze, program szuka
   i oddaje pasujące zapisy; strona nigdy nie dostaje całej listy.
2. **[U] Kolumny listy definiuje plik** (uwaga Michała: w wersji rozszerzonej więcej niż jedna wartość to
   osobne kolumny, które można zdefiniować):

   ```xml
   <lookup name="Customer" label="Nabywca" required="true">
     <column field="Name" label="Nazwa"/>
     <column field="NIP" label="NIP"/>
     <column field="City" label="Miasto"/>
   </lookup>
   ```

   Kolumna ma tylko `field` i `label`. Bez kolumn lista pokazuje jedno pole, nazwane przez `display`.
3. **[P] Po stronie programu `sform.Lookup[R]`**, gdzie `R` to zapis (struktura z polem dla każdej kolumny):
   `Row` (wybrany zapis), `Chosen` (czy coś wybrano), `Find func(text string) []R`, `Set`, `Clear`. Program
   ma cały wybrany zapis, więc nie potrzeba osobnej procedury „klucz → nazwa”. Szukanie jest polem `Find`,
   a nie nazwą w pliku, tak jak `Grid.Source`.
4. **[P] `display`** nazywa pole pokazywane w polu po wyborze; domyślnie pierwsza kolumna.
5. **[U] Najwyżej 20 zapisów naraz** (decyzja Michała z 2026-12-18, razem z pkt 9); resztę zawęża dalsze pisanie. Strona może wybrać tylko zapis z listy,
   którą program właśnie pokazał (numer na liście, nie klucz), więc nie wskaże zapisu, którego nie widziała.
6. **[P] Zachowanie:** szukanie 200 ms po ostatnim znaku; strzałka w dół otwiera listę także przy pustym polu;
   strzałki chodzą po liście, Enter wybiera (jedyny wynik także bez wskazania), Esc zamyka i zostawia
   dotychczasowy wybór; wyjście z pustego pola zdejmuje wybór. Wybór i zdjęcie wyboru wołają `onchange`.
   **[U]** (zgłoszenie Michała z 2026-12-15) Wyjście z pola z wpisanym tekstem, który wskazuje jeden zapis (jedyny
   znaleziony albo jedyny o dokładnie takiej nazwie), wybiera go; inny tekst znika i wraca poprzedni wybór.
   [P] Strzałka w polu pokazuje, że to wybór z listy, i otwiera ją bez zawężania.

7. **[U] `<lookup>` jako edytor kolumny tabeli** (2026-12-15), w zapisie C: `type="lookup"` na kolumnie,
   a kolumny listy w środku:

   ```xml
   <column field="Product" label="Towar" type="lookup" source="FindProducts">
     <column field="Code" label="Kod"/>
     <column field="Name" label="Nazwa"/>
   </column>
   ```

   **[P]** Pole wiersza jest całym zapisem (strukturą), a komórka pokazuje wynik jego metody `String()`.
   `source` nazywa metodę programu `func(text string) []T`; jej typ i pola kolumn sprawdza start programu.
8. **[P] `source` działa też w samodzielnym `<lookup>`**, zamiast przypisania `Find`.
9. **[U] Przeglądanie w oknie, opt-in `browse="dialog"`** (propozycja Michała, przyjęta 2026-12-18). Rozwijana
   lista zostaje, jak jest; gdy program znalazł więcej niż 20 zapisów, na jej końcu stoi „Pokaż wszystkie (N)…”.
   **[U]** (Michał, 2026-12-18, zmiana tego samego dnia) Strzałka w polu zawsze rozwija listę, jak w każdym polu
   wyboru; okno otwiera osobny przycisk „…” obok niej (jak w Delphi), widoczny zawsze, gdy pole jest dostępne do
   edycji, a z klawiatury Ctrl+Enter (na Macu także ⌘+Enter). Okno dostaje to, co wpisano. Okno jest modalne: tabela przeglądowa
   (ADR 0012) z kolumnami listy, sortowaniem, filtrami kolumn i stronami po 15 wierszy, oraz „Wybierz” i „Anuluj”;
   dwuklik albo Enter w wierszu wybiera od razu, a wybór woła `onchange` jak wybór z listy. Okno dostaje wszystko,
   co `Find` (albo `source`) oddał dla wpisanego tekstu; strona nadal nie dostaje całej kartoteki, tylko stronę
   tabeli. Progu w pliku nie ma: liczbę zapisów zna program, nie formularz.
   [P] Szczegóły: okno to formularz z `RegisterDialog` (jak `Ask`), który element rejestruje sam przy dodaniu
   formularza do `App` (zaczep `dialogs` w rejestrze); kolumna z brakującym polem zapisu zatrzymuje `App.Add` (K3).
   Podpis kolumny w klamrach należy do programu formularza, więc w oknie kolumna nosi nazwę pola. Bez `App`
   (podgląd, samo `Bind`) pole działa jak bez `browse`. W komórce tabeli okna nie ma.
   **[U]** (uwagi Michała z 2026-12-18) Przyciski okna mają ikony znaczeń `cancel` i `confirm`. Wybrany już zapis jest
   w oknie wskazany, a tabela otwiera się na jego stronie; lista otwarta bez pisania też go podświetla i przewija do
   niego (gdy jest wśród pierwszych 20). Zapis porównujemy całością.
   **[U]** (Michał, 2026-12-18) W polu nieobowiązkowym z wybranym zapisem okno ma „Wyczyść wybór”: zdejmuje wybór,
   zamyka okno i woła `onchange`, jak skasowanie tekstu w polu. Obowiązkowość pole sprawdza w chwili otwarcia okna.
   Przycisk ma ikonę nowego znaczenia `clear` (gumka z Lucide 1.92.0; kosz znaczyłby usunięcie zapisu, a krzyżyk ma
   „Anuluj”).
10. **[U] Kolumna siatki `type="lookup"` może nie mieć `source`** (Michał, 2026-12-20, na prośbę SLOGIC po slogic ADR 0001
    pkt 117: listę daje klucz obcy ze schematu bazy). Plik przechodzi `sform check`; kontrakt wymienia takiego findera
    z pustą nazwą, z siatką, polem i kolumnami. Program w Go nie ma innej drogi niż `source`, więc brak zgłasza start
    (K3, „missing source”) zamiast sprawdzenia pliku (K1). Program spoza Go poda findera wejściem, którego jeszcze nie
    ma (to samo, które poda słuchane zdarzenia z ADR 0045); podgląd podstawia przykładowe zapisy. `source` zawsze
    nazywa findera, a nie tabelę: co za nim stoi, decyduje program (slogic buduje go z tabeli).

## Czego nie ma

- przycisku otwierającego wskazany zapis ani dodawania nowego zapisu z pola;
- sprawdzenia przy starcie pola nazwanego przez `display`, gdy szuka pole `Find`, a nie `source` (brak pola
  daje pusty tekst);
- wyróżnienia w wynikach fragmentu, który pasuje do wpisanego tekstu.
