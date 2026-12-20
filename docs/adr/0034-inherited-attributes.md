# 0034 Atrybuty dziedziczone przez kontenery

Status: kierunek przyjęty (Michał, 2026-12-17: „mechanizm, który pozwoli na dziedziczenie w dół; własny parametr kontrolki
wygrywa”), szczegóły [P]

## Kontekst

Wyłączenie albo zablokowanie części formularza wymagało atrybutu na każdej kontrolce. Zapis `<group enabled="{Production.Enabled}">`
jest krótszy i czytelniejszy, a przełączenie panelu przez program (`Production.Enabled = false`) ma działać od razu na wszystko,
co w nim stoi. To samo dotyczy opcji, które dziś są na formularzu i na kontrolce (`update`).

## Decyzja

1. **[U] Jeden mechanizm w słowniku elementów** (`inherit.go`), a nie obsługa wybranych atrybutów. Atrybut w opisie elementu
   ma tryb dziedziczenia; każdy kontener (`form`, `group`, `tabs`, `tab`, `panels`, `fields`, `row`, `buttons`) przyjmuje wtedy
   *(Od ADR 0046, 2026-12-20, kontenery to `form`, `group`, `row`, `buttons` i `split`; dochodzą dziedziczone `fixed`
   i `captions`.)*
   ten atrybut sam, z tymi samymi regułami wartości. Ten sam atrybut musi mieć wszędzie te same reguły (sprawdza to biblioteka).
   Element, który atrybutu nie ma, nie przyjmuje go i niczego nie dziedziczy (np. `update` na `<note>` to nadal błąd).
2. **[U] Tryb „down” (opcje): wygrywa najbliższa zadeklarowana wartość** – własna kontrolki, potem najbliższego kontenera, na końcu
   formularza. Parser wpisuje ją elementom po sprawdzeniu pliku, więc reszta biblioteki czyta atrybut jak zawsze. Pierwszy taki
   atrybut: `update`.
3. **[P] Tryb „lock” (stan: `enabled`, `readonly`): zamknięty kontener zamyka wszystko w środku**, także gdy zamknie go program
   przez `Panel`, i kontrolka sama go nie otworzy. Odstępstwo od „własny wygrywa” jest celowe: kontrolka związana z programem ma
   zawsze własne `Enabled = true`, więc wygrywałaby z panelem i wyłączenie panelu nic by nie dawało. Tak działa też Delphi.
   Własny stan kontrolki (`Control.Enabled`) się nie zmienia; po otwarciu kontenera kontrolka wraca do niego. Serwer nie
   przyjmuje zmian ani kliknięć w zamkniętym kontenerze (K4), bo liczy to ta sama funkcja co strona.
3a. **[U] Tylko do odczytu chroni wartości, nie działania** (Michał, 2026-12-17). Przyciski w grupie tylko do odczytu działają
   (zapis, zamknięcie). Wybór i usuwanie plików w `<file>` i `<files>` są wyłączone, bo zmieniają wartość pola; plik
   przysłany mimo to serwer odrzuca. Wyłączona grupa (`enabled="false"`) wyłącza także przyciski.
4. **[P] Wartość w klamrach na kontenerze ma pierwszeństwo przed stanem `Panel`**, jak na każdej kontrolce.
5. **[P] `spelling` zostaje poza mechanizmem**: jego wartość na formularzu znaczy co innego (stan przełącznika użytkownika,
   ADR 0033) niż na polu (wyłączenie). Kandydaci na później: `required` (kłopot: pole zaznaczenia w grupie stałoby się
   obowiązkowe), `spelling="false"` na kontenerze.

## Czego to nie obejmuje

- Wyglądu zamkniętego kontenera: blednie jego zawartość, ramka i tytuł zostają.
- Dziedziczenia `visible`: ukryty kontener i tak ukrywa wszystko w środku.
