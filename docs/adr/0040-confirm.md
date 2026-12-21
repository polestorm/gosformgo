# 0040 Pytanie przed czynnością: `confirm` i `confirmdelete`

Status: przyjęta [U] · 2026-12-18

## Kontekst

Przy przeglądzie ADR 0014 pkt 6 (lista plików usuwa bez pytania) Michał zapytał, czy zamiast procedury programu
(`ondelete` jak w tabeli) nie wystarczy atrybut: „chodzi o to, żeby rzeczy popularne uprościć”. Pytanie
„Na pewno?” przed czynnością to częsta potrzeba, która nie wymaga logiki: zamiar zapisany w pliku zastępuje kod
w programie, w Go i w języku skryptowym (slogic, ADR 0036 pkt 15).

## Decyzja

1. **[U] Atrybut z tekstem pytania, opt-in** (Michał, 2026-12-18). Nazwa mówi, przed którą czynnością pytać:
   - `confirm="…"` na tym, co się klika: `<button>`, `<menuitem>`, `<tool>`; pytanie pada przed hakiem `press`
     (przycisk przełączany), `onclick` i zamknięciem okna przez `result`;
   - `confirmdelete="…"` na kontrolkach, które usuwają część swojej wartości: `<files>` (plik) i `<grid>` (wiersz;
     tylko z `deletable="true"`). Atrybut jest przypięty do całej kontrolki, więc nazwa musi mówić, przy której
     czynności pytać (lista plików także dodaje).
2. **[U] Wartość to tekst pytania** (`confirmdelete="Usunąć ten plik?"`), a nie `"true"` z ogólnym „Czy na pewno?”:
   konkretne pytanie się czyta, ogólne zatwierdza się odruchowo. Tekst w klamrach pochodzi od programu, jak każdy
   podpis (np. nazwa usuwanego wiersza).
3. **[U] Odpowiedzi „Tak” i „Nie” z języka programu, domyślne „Nie”**, żeby Enter nie potwierdzał odruchowo. Okno to
   `Ask` (ADR 0022), nie okno przeglądarki. Pyta biblioteka, zanim zawoła cokolwiek z programu.
4. **[U] Bez `App`** (podgląd w /play, samo `Bind`) okna modalnego nie ma: czynność idzie bez pytania, jak bez
   atrybutu.
5. **[P] Pytanie o niezatwierdzony, nowy wiersz tabeli nie pada**: znika bez pytania, jak dotąd bez `ondelete`.
6. **[U] „Nie pokazuj więcej tego komunikatu”: `confirmskip="true"`, opt-in** (Michał przez SLOGIC, 2026-12-21; nazwę
   wybrała Claude). Atrybut stoi obok `confirm`/`confirmdelete` na tych samych elementach i mówi zamiar: użytkownik
   może pominąć to pytanie na przyszłość. Bez pytania jest błędem (`conflict`). Okno `Ask` dostaje pole wyboru
   z tekstem z języka programu. Nazwa `skippable` odrzucona: na przycisku czytałaby się jak „przycisk do pominięcia”.
7. **[U] Pamiętana jest tylko zgoda.** Zaznaczone pole i „Tak” znaczą, że czynność idzie odtąd bez pytania;
   „Nie” niczego nie zapisuje, także z zaznaczonym polem.
8. **[P] Klucz pytania: formularz, nazwa elementu, rodzaj pytania (`confirm`/`confirmdelete`) i zapis pytania w pliku.**
   Tekst w klamrach to nazwa pola programu, więc zgoda nie zależy od tego, co program wstawia (np. nazwy wiersza);
   zmiana stałego tekstu w pliku to inne pytanie i pada od nowa. Element bez nazwy stoi pod pustą nazwą, więc dwa
   takie z tym samym pytaniem w jednym formularzu dzielą zgodę (to to samo pytanie).
9. **[P] Pamięć: ustawienia aplikacji właściciela** (`App.Settings`, ten sam wpis `~app` co styl, ADR 0052), czyli
   na użytkownika, także po ponownym uruchomieniu. Bez `App.Settings` zgoda żyje tyle co program, jak wybrany styl
   i układ tabel (ADR 0012 pkt 18): pole pokazuje się zawsze, gdy plik na nie pozwala.
10. **[P] Powrót pytań: czynność standardowa `type="askagain"`** (ADR 0041) na przycisku, pozycji menu albo przycisku
    paska oraz `App.AskAgain(owner)` i `Window.AskAgain()` w Go. Tę czynność wykonuje sama biblioteka: program nie
    dostaje jej w `Action` i nie potrzebuje tej metody, gdy plik nie używa innych czynności. Przywraca wszystkie
    pominięte pytania właściciela naraz.
11. **[U] Bez `App`** (podgląd, samo `Bind`, odbiorca tekstowy formularza) pytania nie ma, więc i pola; `askagain`
    nic nie robi.

## Konsekwencje

- Przycisk z własną procedurą może pytać sam (`Ask` w `onclick`), np. inaczej zależnie od stanu; atrybut jest dla
  zwykłego przypadku. Osobnego `beforeclick` nie ma: `onclick` jest już procedurą programu.
- `ondelete` na `<files>` (program decyduje, czy usunąć) nie powstał; dojdzie, gdy prawdziwy program będzie go
  potrzebował. ADR 0014 pkt 6: usuwanie bez pytania zostaje domyślne.
