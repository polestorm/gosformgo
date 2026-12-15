# 0019 Sprawdzanie wartości

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

ADR 0005 pkt 26 ustala, że ograniczenia z pliku formularza sprawdza biblioteka, a rozstrzyga Go. Do tej pory
`required` działało tylko w tabeli, `min` i `max` tylko przy strzałkach, a formaty wcale.

## Decyzja

1. **[U] Pisania nie blokujemy.** „526-025-02-74”, „526 025 02 74” i „PL5260250274” znaczą to samo. Po wyjściu
   z pola tekst dostaje jednolity zapis, a program wartość bez kresek i odstępów: `5260250274`.
2. **[U] Formaty**: `nip`, `pesel`, `regon`, `iban` (z cyfrą kontrolną; PESEL także z datą urodzenia), `phone`,
   `postal-code-pl`, `email`. Telefon to 7–15 cyfr, odstępy, minusy, nawiasy i `+` na początku; program dostaje
   `+48601234567` albo same cyfry, gdy numeru kraju nie wpisano. Niczego nie dopisujemy, także „PL” do rachunku.
3. **[U] Przycisk domyślny** (`default`) najpierw sprawdza cały formularz razem z tabelami. Gdy coś nie pasuje,
   procedura nie rusza, a kursor idzie do pierwszego takiego pola. **Przycisk anulowania** (`cancel`) działa
   zawsze: niczego nie sprawdza i nie zatwierdza wiersza.
4. **[P] Pozostałe przyciski nie sprawdzają pól**; jak dotąd wstrzymuje je tylko wiersz tabeli z błędem.
5. **[P] Pole puste i nietknięte nie ma błędu** do kliknięcia przycisku domyślnego. Przy `update="typing"` błąd
   pojawia się dopiero po wyjściu z pola, ale znika od razu, gdy wartość jest już dobra.
6. **[P] Kontrolka ukryta, wyłączona i tylko do odczytu nie jest sprawdzana**, bo użytkownik nie ma jak jej poprawić.
7. **[P] Komunikat jest w `Error` tej samej kontrolki**, więc procedura `onchange` go widzi. Komunikatu programu
   biblioteka nie zastępuje ani nie zdejmuje. Program, który sam zapisuje dane bez przycisku domyślnego,
   sprawdza `Error` u siebie.
8. **[P] Wartość niepoprawna trafia do programu tak, jak ją wpisano**; tylko liczba, której nie da się odczytać,
   zostawia poprzednią wartość (ADR 0008).
9. **[U] W kolumnach tabeli** te same atrybuty działają tak samo; pola wymagane sprawdza zatwierdzenie wiersza.

## Czego nie ma

- `mask` dla własnych kodów (`AA-9999`): osobny krok;
- stacjonarnych numerów dzielonych według numeru kierunkowego i krajów innych niż Polska (numer zostaje bez odstępów);
- sprawdzania, czy NIP, rachunek albo adres istnieje.
