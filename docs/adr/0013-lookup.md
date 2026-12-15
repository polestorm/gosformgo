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
   a nie nazwą w pliku, tak jak `Table.Source`.
4. **[P] `display`** nazywa pole pokazywane w polu po wyborze; domyślnie pierwsza kolumna.
5. **[P] Najwyżej 20 zapisów naraz**; resztę zawęża dalsze pisanie. Strona może wybrać tylko zapis z listy,
   którą program właśnie pokazał (numer na liście, nie klucz), więc nie wskaże zapisu, którego nie widziała.
6. **[P] Zachowanie:** szukanie 200 ms po ostatnim znaku; strzałka w dół otwiera listę także przy pustym polu;
   strzałki chodzą po liście, Enter wybiera (jedyny wynik także bez wskazania), Esc zamyka i zostawia
   dotychczasowy wybór; wyjście z pustego pola zdejmuje wybór. Wybór i zdjęcie wyboru wołają `onchange`.

## Czego nie ma

- przycisku otwierającego wskazany zapis ani dodawania nowego zapisu z pola;
- `<lookup>` jako edytora kolumny tabeli;
- sprawdzenia przy starcie, że zapis ma pole nazwane przez `display` (brak pola daje pusty tekst);
- wyróżnienia w wynikach fragmentu, który pasuje do wpisanego tekstu.
