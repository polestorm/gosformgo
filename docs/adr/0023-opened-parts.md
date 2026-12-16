# 0023 Otwarta zakładka i zwinięta grupa

Status: kierunek przyjęty (Michał, 2026-12-16; pinezka według ADR 0011 pkt 16 [U]), szczegóły [P]

## Kontekst

Co jest otwarte, wiedziała tylko strona. Okno modalne to osobna strona (ADR 0010 pkt 4), więc po każdym `Ask` formularz
wracał na pierwszą zakładkę i rozwijał zwinięte grupy. To samo robiło odświeżenie.

## Decyzja

1. **[P] Przełącza strona, pamięta egzemplarz.** Kliknięcie działa od razu, a strona wysyła krótkie zdarzenie `open`.
   Nie jest ono zmianą danych: nie woła procedur i nie zmienia numeru stanu.
2. **[P] Jeden mechanizm dla wszystkich takich elementów** (`open.go`): element podaje tylko, jakie stany są możliwe
   (`opens`) i w jakim widać dane dziecko (`reveal`). Dziś korzystają z niego `<tabs>` i `<group collapsible>`.
3. **[U] Pinezka przenosi ten stan do następnego otwarcia** formularza, a „ustawienia domyślne” go zapominają. [P] Pinezkę
   dostaje przez to każdy formularz z zakładkami albo zwijaną grupą, gdy program ma magazyn ustawień.
4. **[P] Program otwiera zakładkę przez `SetFocus`** na kontrolce, która w niej stoi. Osobnej metody nie ma.
5. **[P] `focus` z pliku nie odciąga od widoku użytkownika**: gdy kontrolka stoi w innej zakładce niż wybrana, kursor
   nie idzie nigdzie.
6. **[P] Gdy otwarta zakładka znika, otwiera się pierwsza widoczna.**

## Ograniczenie

Element bez `name` zapamiętuje się według miejsca w pliku. Po zmianie pliku formularza pinezka może otworzyć inną
zakładkę niż przedtem; `name` temu zapobiega.
