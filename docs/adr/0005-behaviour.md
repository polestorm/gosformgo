# 0005 Zachowanie: zapis zwrotny, walidacja, opóźnienie, własny skrypt

Status: **przyjęty** · 2026-12-14, uzupełniany do 2026-12-15 (rozmowa właściciela z Claude'em, sesja „GUI”)

Oznaczenia: **[U]** ustalone z właścicielem, **[P]** propozycja Claude'a bez wyraźnego potwierdzenia,
**[O]** otwarte. Numery punktów są wspólne dla ADR 0002–0006 i pochodzą z pierwotnego zapisu ustaleń
(`docs/adr/README.md`); odwołanie „pkt 19” znaczy to samo w każdym pliku.

## Decyzje

23. **[U] Wiązanie zwrotne bez zdarzeń.** Kontrolka edytowalna sama oddaje wartość do Go. Zdarzenie `onchange`
    odpala się w tym samym momencie, po zapisaniu wartości; potem program ponownie wylicza właściwości w klamrach.
24. **[U] Dwa tryby aktualizacji:** `commit` (domyślny: Enter albo opuszczenie pola tekstowego, od razu przy
    polu wyboru, liście, dacie z kalendarza) i `typing` (opt-in: przy każdej zmianie, z krótkim opóźnieniem
    odbiorcy; wyszukiwarka, filtr). Atrybut `update` na `form` jako wartość domyślna, na kontrolce jako wyjątek.
    Wzorce: `UpdateSourceTrigger` w WPF, `incremental` w XForms.
25. **[U] Bez trybu „po Wyślij”.** Zastępuje go kopia robocza: wartości trafiają do struktury formularza,
    a do modelu przenosi je dopiero procedura „Zapisz”; „Anuluj” je porzuca.
26. **[U] Walidacja.** Ograniczenia deklaratywne w sform (`required`, `min`, `max`, `maxlength`, `format`, `mask`)
    są danymi, nie wyrażeniami. Komunikaty do nich pochodzą z jednego katalogu biblioteki, nie z formularza.
    Reguły między polami i biznesowe to metody w Go zwracające błąd dla pola o danej nazwie. Bez `onerror`
    i bez warunków w pliku. Rozstrzyga zawsze Go; odbiorca może sprawdzić coś wcześniej dla wygody.
27. **[U] Opóźnienie odpowiedzi.** Nie wyłączamy wszystkich kontrolek na czas odpowiedzi; blokada w oknie nie
    jest zabezpieczeniem, niedopuszczalne zmiany odrzuca Go. Zdarzenia jednego formularza obsługiwane po kolei,
    każde z numerem stanu, na którym powstało. Blokowany jest tylko przycisk, który uruchomił akcję.
    Wskaźnik pracy dopiero po ok. 0,2–0,3 s. Szczegóły wyjdą w pracy, zwłaszcza zdalnej.

27a. **[U] Własny skrypt strony, bez HTMX** (decyzja z 2026-12-14). Odbiorca przeglądarkowy odświeża zmienione
    kontrolki własnym małym skryptem (`assets/sform.js`), który niczego nie rysuje, tylko wstawia HTML z Go.
    Powody: brak zależności, reguły specyficzne dla sform (numer stanu, niepodmienianie pola, w którym użytkownik
    pisze, Enter na przycisk domyślny), jedno miejsce prawdy w Go. HTMX może działać na tej samej stronie poza
    formularzem; wewnątrz formularza atrybutów `hx-*` nie ma, bo słownik jest zamknięty, a stan ma jednego
    właściciela. Sposób odświeżania to wewnętrzna sprawa odbiorcy i nie dotyczy pliku formularza ani kodu procedur.
