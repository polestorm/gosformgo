# 0058. Logowanie własnym oknem programu

Data: 2026-12-21. Stan: przyjęte jako [P] (zlecenie SLOGIC na podstawie decyzji Michała dla slogic, ADR 0001
pkt 150 slogic: `login [Okno];` w `app.slogic`, polecenia `login`/`logout` w skrypcie).

## Kontekst

Dotąd właściciela okien wskazywał wyłącznie `App.Owner`, a żądanie bez właściciela szło pod `App.Login`, czyli na
adres poza sform. Program, który loguje osobę **własnym formularzem** (okno logowania jest zwykłym formularzem
aplikacji, a hasło sprawdza skrypt), potrzebuje:

- egzemplarzy dla gościa (okno logowania),
- ustawień, które idą za osobą, a nie za sesją przeglądarki,
- strażnika, który bez znajomości układu adresów sform mówi „tego okna nie wolno, idź tam”,
- przejścia „zamknij wszystko i zacznij od początku” wołanego z procedury, po zalogowaniu i po wylogowaniu.

## Decyzja

1. **[P] Właściciel to sesja przeglądarki.** Program z własnym oknem logowania odpowiada w `App.Owner` zawsze
   `ok == true`: kluczem jest jego sesja (np. z ciasteczka), wartością ta sesja, gość albo osoba. Model sform się
   nie zmienia: egzemplarze należą do klucza, więc wylogowanie w jednej przeglądarce nie zamyka okien tej samej
   osoby w drugiej. `App.Login` zostaje dla programów, które logują poza sform.
2. **[P] `App.Guard func(owner any, form string) (instead string)`.** Pusty wynik wpuszcza, nazwa formularza
   prowadzi do niego zamiast żądanego. Pytany przy otwarciu formularza z adresu (także `/` przez formularz główny)
   i przy każdym żądaniu otwartego okna: strona przechodzi przekierowaniem, zdarzenie dostaje przejście (`go`),
   a zasoby strony (arkusz, skrypt) idą bez pytania. Wynik równy nazwie żądanego formularza albo nieznany jest
   traktowany jak zgoda, żeby błąd programu nie zapętlił przekierowań. Okien otwieranych przez procedurę (`Open`,
   `ShowModal`) strażnik nie sprawdza: o nich decyduje program.
3. **[P] `App.SettingsOwner func(owner any) string`.** Klucz ustawień (`App.Settings`, wybrany styl, pytania
   „nie pytaj więcej”) dla wartości właściciela; pytany przy każdym odczycie i zapisie, więc zmiana gościa
   w osobę działa od razu. Pusty wynik albo brak funkcji: klucz z `App.Owner`, jak dotąd.
4. **[P] `Window.Restart()`.** Zamyka wszystkie okna właściciela tego okna, razem z nim, i prowadzi przeglądarkę
   na początek aplikacji, gdzie decyduje `Guard`: po zalogowaniu formularz główny, po wylogowaniu okno logowania.
   To jedno wywołanie obsługuje oba przypadki. Z `App.QuitCloses` przejście idzie przez `location.replace` jak
   każde inne.
4a. **[P] `Window.Owner()`** daje wartość z `App.Owner` dla właściciela okna, jak `Create.Owner` w konstruktorze
   (nil bez właścicieli): program bez struktury Go (`App.AddProgram`) dochodzi przez nią do swojej sesji
   (zlecenie SLOGIC).
5. **[P] Session fixation.** Identyfikator egzemplarza jest losowy (96 bitów) i odpowiada tylko swojemu kluczowi
   właściciela, a `Restart` zamyka wszystkie egzemplarze sprzed zmiany. Wymiana klucza sesji przy logowaniu należy
   do programu (ciasteczko jest jego); sform nie musi niczego wymieniać sam.
6. Nazwę osoby w `<appbar>` daje jak dotąd `App.User(owner)`; po `Restart` strona wczytuje się od nowa, więc
   pasek pokazuje już nową nazwę.

## Wymaganie

APP-018, test `TestSignInWithOwnWindow`.
