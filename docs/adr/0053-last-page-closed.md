# 0053 Zamknięcie ostatniej strony aplikacji: `App.LastPageClosed`

Status: propozycja [P] · 2026-12-21 (zlecenie SLOGIC dla `runmode window;`, goslogicgo ADR 0001 pkt 147)

## Kontekst

Program slogic uruchomiony w oknie aplikacji Edge/Chrome (`--app=`) ma się zakończyć, gdy użytkownik zamknie to
okno, jak program biurkowy po zamknięciu ostatniego okna. Do tej pory program dowiadywał się o końcu tylko przez
`<close>` w pasku aplikacji (`App.Quit`, ADR 0052) albo po wygaśnięciu egzemplarzy (30 minut). Brakowało kanału od
strony do programu, który mówi „strona jeszcze jest” (ADR 0011: kanał od programu do strony czeka). Gospodarz nie
powinien wstrzykiwać własnego skryptu w strony sform.

## Decyzja

1. **`App.LastPageClosed func(owner any)`**, opt-in. Bez niej strony niczego nie otwierają, a adres strumienia nie
   istnieje (404): aplikacja serwerowa dla wielu użytkowników nic nie płaci. Funkcję woła się w osobnej gorutynie;
   sform niczego nie kończy, o tym decyduje gospodarz.
2. **Obecność przez otwarte żądanie.** Strona z funkcją dostaje `data-sf-presence` z adresem `~presence` (względem
   korzenia programu) i otwiera tam `EventSource`. Program liczy otwarte strumienie według klucza właściciela.
   Zamknięcie okna zrywa połączenie od razu, więc program wie o tym bez odpytywania. Odpytywanie co kilka sekund
   odrzucono: Chrome dławi zegary w ukrytych kartach i zminimalizowanych oknach (raz na minutę), więc zminimalizowany
   program uchodziłby za zamknięty.
3. **Zwłoka 5 sekund.** Gdy licznik właściciela spadnie do zera, program czeka 5 s; nowy strumień w tym czasie
   (przeładowanie, przejście do okna modalnego albo innego okna aplikacji, które w sform jest przejściem tej samej
   karty) odwołuje wywołanie. Strumień zaczyna się od `retry: 1000`, więc zerwane połączenie (np. po uśpieniu
   komputera albo z `WriteTimeout` serwera) wraca po sekundzie, w czasie zwłoki. Co 30 s idzie pusty komentarz dla
   pośredników. Wywołanie jest jedno na każde zejście do zera; po nim nowa strona liczy się od początku.
4. **Jedno połączenie na przeglądarkę.** Przeglądarka trzyma najwyżej 6 połączeń HTTP/1.1 do jednego serwera;
   strumień w każdej karcie zablokowałby program przy kilku oknach. Strony dzielą się więc blokadą Web Locks
   (nazwa z pełnym adresem strumienia): strumień otwiera tylko ta, która ją ma, a gdy zniknie, blokadę i strumień
   przejmuje następna. Bez Web Locks (strona poza bezpiecznym kontekstem; `localhost` i `127.0.0.1` nim są) łączy się
   każda strona.
5. **Strony bez skryptu formularza** (strona „aplikacja zamknięta”, komunikat o wygaśnięciu) nie liczą się. Po
   `<close>` program dostaje więc najpierw `App.Quit`, a po zwłoce także `LastPageClosed`.
6. **Bez stron od startu** nie ma wywołania: liczy się tylko zejście do zera. Gospodarz, który chce zakończyć
   program, gdy przeglądarka w ogóle się nie otworzyła, mierzy to sam.

## Skutki

- `Server.Shutdown` czeka na otwarte strumienie; gospodarz daje mu termin albo woła `Server.Close` (opis pola).
- Nie sprawdzono, jak zachowują się „usypiane karty” Edge i oszczędzanie pamięci Chrome przy długo ukrytym oknie:
  karta wyrzucona z pamięci zrywa strumień jak zamknięta. Okno aplikacji `--app=` jest oknem, nie kartą w tle, więc
  zwykle tego nie dotyczy.
- Strumień nie niesie dziś żadnych zdarzeń; może później posłużyć jako kanał od programu do strony (ADR 0011 pkt 13).
