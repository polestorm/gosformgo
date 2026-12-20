# Wymagania: program z wieloma formularzami i egzemplarze

Status: przyjęte

Z ADR 0011; przyjęte 2026-12-15 razem z wykonaniem.

| Id | Wymaganie |
|---|---|
| APP-001 | Formularz zarejestrowany jako klasa otwiera się za każdym razem jako osobny egzemplarz z własnym stanem i adresem; niezgodność struktury programu z formularzem jest zgłaszana przy rejestracji. |
| APP-002 | Formularz jednoegzemplarzowy ma jeden egzemplarz na właściciela; adres główny programu prowadzi do formularza głównego. |
| APP-003 | Egzemplarz odpowiada tylko swojemu właścicielowi, którego podaje program; bez właściciela żądanie jest odsyłane do logowania; program bez `App.Owner` obsługuje tylko maszynę lokalną; konstruktor może odmówić, a `CloseOwner` zamyka egzemplarze właściciela. |
| APP-004 | `Open` tworzy egzemplarz i przekazuje konstruktorowi argument; `Close` usuwa egzemplarz i wraca do otwierającego; adres zamkniętego egzemplarza prowadzi tam, dokąd prowadziło zamknięcie. |
| APP-005 | Egzemplarz nieużywany dłużej niż ustawiony czas wygasa; jego adres daje komunikat i drogę do formularza głównego, a nie goły błąd; czas da się przedłużyć; po przekroczeniu limitu egzemplarzy użytkownik dostaje komunikat i nic nie jest usuwane po cichu. |
| APP-006 | Ten sam egzemplarz załadowany w drugim oknie: aktywny jest widok załadowany jako ostatni, zdarzenia wcześniejszego są odrzucane. |
| APP-007 | `Ask` pokazuje pytanie w oknie modalnym i zwraca wybraną odpowiedź; okna pytania nie da się otworzyć z adresu. |
| APP-008 | Formularz z `startover="true"` da się utworzyć od nowa pod tym samym adresem, tym samym konstruktorem i z tym samym argumentem; po zmianach wymaga to potwierdzenia. |
| APP-010 | `Window.AskReason` (ADR 0022 pkt 6) pokazuje pytanie z wymaganym polem „Powód”: „OK” bez powodu nie zamyka okna, a z powodem zwraca go (bez spacji na brzegach) z `ok`; „Anuluj” zwraca pusty powód i `false`. |
| APP-011 | Program bez struktury Go (ADR 0047, krok 1): `App.AddProgram` dodaje formularze obsługiwane przez jeden `Program`. Słuchane zdarzenia (pary element i zdarzenie, `Listens`) przychodzą do jednego wejścia `Handle`, czynności standardowe zawsze jako `action`; strona wysyła tylko słuchane zdarzenia wspólne. Stan okna trzyma sform: `Window.Get` i `Window.Set` czytają i zmieniają wartości w ich typach i właściwości (te ostatnie według `var`), z błędem ze stałym kodem; przypisanie nie woła `change`. `UserError` pokazuje się użytkownikowi wprost, inny błąd swoim tekstem, okno zostaje; błąd przy otwarciu zatrzymuje otwarcie. Niezgodność z plikiem (nieznany element albo zdarzenie, zdarzenie nazwane w pliku, którego program nie słucha) i to, czego program bez struktury jeszcze nie poda (klamry, źródła list, siatki, wybór zapisu, drzewa, kalendarze), zgłasza dodanie formularza. |
| APP-012 | Okna programu bez struktury Go (ADR 0047, krok 2): `Window.Create` tworzy okno bez pokazywania (zdarzenie `create` z argumentem od razu), program ustawia jego pola, `Show` pokazuje je zamiast bieżącego, a `ShowAndWait` modalnie i oddaje wynik w jego typie: wartość z `CloseWithValue`, tekst `result` przycisku albo `nil` przy `Close`; `show` przychodzi dopiero przy pokazaniu. Okno, które zniknęło bez decyzji użytkownika, daje błąd `sform.window-gone`. `Window.Validate` sprawdza pola jak przed `type="save"`. |
| APP-009 | Okno dialogowe (ADR 0022): procedura podaje własną strukturę formularza z `RegisterDialog`, czeka na zamknięcie okna i czyta z niej wpisane wartości. Przycisk z `result` zamyka formularz z tym wynikiem; domyślny dopiero po sprawdzeniu pól, a komunikat ustawiony przez program zostawia okno otwarte. Anulowanie zamyka zawsze. Okna nie da się otworzyć z adresu. |
