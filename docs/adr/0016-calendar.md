# 0016 Plan miesiąca: `<calendar>`

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

Terminy audytów, przeglądów i wzorcowań ogląda się w układzie miesiąca. Samą datę wybiera już `<date>`.

## Decyzja

1. **[U] `<calendar>` to plan miesiąca**: siatka dni z wpisami, a nie pole wyboru daty.

   ```xml
   <calendar name="Plan" caption="Plan audytów" onselect="PlanSelect" ondayopen="AddClick">
     <column field="Kind"/>
     <column field="Unit"/>
   </calendar>
   ```

   ```go
   type PlanEntry struct {
       From  time.Time `sform:"date"`
       Until time.Time `sform:"until"` // opcjonalne: ostatni dzień
       Kind, Unit string
   }
   Plan sform.Calendar[PlanEntry]
   ```

2. **[P] Pola dat wskazuje program** znacznikami, jak klucz w tabeli i drzewie. Wpis z `until` widać w każdym
   dniu zakresu. Zapis bez daty nie jest pokazywany; koniec przed początkiem się nie liczy.
3. **[P] Tekst wpisu to kolumny** z pliku po kolei, a przed nimi godzina, gdy data ma godzinę inną niż północ.
   Bez kolumn widać pierwsze pole, które nie jest datą wpisu.
4. **[P] Zdarzenia.** O wpisie, z numerem w `Rows`: `onselect`, `onopen` (dwuklik, Enter). O dniu i miesiącu,
   bez numeru: `onday` (wskazano inny dzień), `ondayopen` (dwuklik, Enter na dniu; zwykle dodaje wpis),
   `onmonth` (zmienił się miesiąc; tu program może wczytać jego wpisy). Dzień i miesiąc są w `Plan.Day`
   i `Plan.Month`. Metody: `Select`, `Current`, `GoTo`, `OnDay`.
5. **[U] Tydzień zaczyna się w poniedziałek** (Michał, 2026-12-18), w każdym języku: ten sam plik daje ten sam układ; siatka ma tyle tygodni, ile potrzeba, razem z dniami sąsiednich
   miesięcy. Klawisze: strzałki, Home i End (tydzień), PageUp i PageDown (miesiąc), Enter, spacja.
6. **[P] Podgląd pliku bez programu pokazuje zawsze styczeń 2026**, żeby ten sam plik dawał ten sam HTML (K2).

## Czego nie ma

- widoku tygodnia i dnia, przeciągania wpisów, świąt;
- koloru wpisu zależnego od stanu (np. po terminie): należy do formatowania warunkowego, odłożonego;
- zwijania wielu wpisów w jednym dniu: dzień rośnie razem z liczbą wpisów.
