# 0050 Puste komórki liczby i daty

Status: przyjęta [U] · 2026-12-20

## Kontekst

SLOGIC (2026-12-20) zgłosiła, że komórka liczbowa siatki programu bez struktury Go (ADR 0047) nie umie być pusta:
pusta przychodzi jako 0, a `nil` w `SetRow` daje 0,00, więc skrypt nie odróżnia pustej ceny od zera, a kolumna
`required="true"` przepuszcza pustą liczbę. `sform.Decimal` nie ma stanu „pusto”, tak samo jak `int64`; data jest
pusta jako zerowy `time.Time`, ale do programu wracała jako `time.Time{}`. Michał zlecił sprawę sesji SFORM, a SLOGIC
potwierdziła plan.

## Decyzja

1. **[U] Pole wiersza siatki może być wskaźnikiem na liczbę albo datę** (`*sform.Decimal`, `*int64`, `*int`,
   `*float64`, `*time.Time` itd.); `nil` to pusta komórka. To idiom Go, więc nie dodajemy stanu „pusto” do
   `Decimal`. Zwykłe pola działają jak dotąd (pusta liczba to 0).
2. **[U] Pusta komórka:** nie ma tekstu (także w odbiorcy tekstowym), w porządku rosnącym stoi po wypełnionych,
   nie liczy się do sumy, najmniejszej i największej wartości, spełnia tylko warunek filtra „pusta”. Edytor
   liczby albo daty w takiej komórce zamienia wyczyszczone pole na `nil`; wymagana kolumna (`required`) z pustą
   komórką nie przechodzi zatwierdzenia wiersza, bo sprawdzenie patrzy na tekst komórki.
3. **[U] Program bez struktury Go** dostaje wiersz z takich pól dla typów `int`, `decimal`, `date` i `datetime`
   (także w kolumnie z edytorem liczby albo daty i w zapisach finderów): `Rows`, `SetRow` i `SetCell` przyjmują
   `nil`, a `args["values"]` i wiersze w zdarzeniach oddają `nil` dla pustej liczby i daty. Tekst pusty to dalej
   `""`, a tak/nie to `false`.
   Komórka zmieniona przez program (`SetCell`, `SetRow`) jest od razu sprawdzana na nowo: komunikat biblioteki,
   który przestał być prawdą (np. „Wypełnij to pole”), znika jak po zmianie przez użytkownika (SLOGIC, 2026-12-20).
4. **[P] Filtr liczby nie dostał na razie warunków „pusta/niepusta”**; dopiszemy je, gdy będą potrzebne.

## Skutki

`sform/grid_empty.go` (`emptiable`, `valueType`, `filled`, `showCell`, `readCell`); zmiany w `showable`,
`fieldKind`, `showField`, `compareField`, `matches`, podsumowaniu, `inferEditor`, zapisie komórki, `assign`
i `programRow`; wymaganie CTL-053.
