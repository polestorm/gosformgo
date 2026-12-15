# Wymagania: kontrolki do MVP i komponent tabeli

Status: przyjęte

| Id | Wymaganie |
|---|---|
| CTL-001 | Liczba jest po stronie programu dokładną liczbą dziesiętną (`sform.Decimal`), data to `time.Time`, także w komórkach tabeli; `decimals` ustala zapis i zaokrąglenie, znak dziesiętny zależy od języka okna; tekst, którego nie da się odczytać, nie zmienia wartości i daje komunikat biblioteki (ADR 0008). |
| CTL-002 | Pole hasła (`<edit secret="true">`): wartość nigdy nie jest wypisywana na stronę; pole pokazuje tylko, że program ją ma, a puste pole z takim znacznikiem nie kasuje wartości (ADR 0009). || CTL-002 | Pole hasła (`<edit secret="true">`): wartość nigdy nie jest wypisywana na stronę; pole pokazuje tylko, że program ją ma, a puste pole z takim znacznikiem nie kasuje wartości (ADR 0009). |
| CTL-003 | Wybór pliku (`<file>`): program dostaje nazwę bez ścieżki i treść razem ze zdarzeniem zmiany; rozszerzenia z `accept` sprawdza program; plik za duży, innego typu albo dla kontrolki, której nie wolno zmienić, nie jest przyjmowany (ADR 0009). |
| CTL-004 | Dłuższy tekst do czytania (`<note as="document">`) zachowuje podział na wiersze i jest escapowany; treść może podać program (ADR 0009). |
| CTL-005 | Program ma kilka formularzy (`App`); procedura otwiera inny formularz, zamyka swój i pokazuje okno modalne, na którego wynik czeka; formularz pod oknem modalnym jest niedostępny (ADR 0010). |
| CTL-006 | Długa procedura pokazuje postęp w trakcie pracy (`<progress>`) i dowiaduje się o prośbie o przerwanie; prośba wymaga żetonu (ADR 0010). |

Status: szkic

Spisane 2026-12-15 z przeglądu interfejsu ksefbridge (ADR 0001 pkt 5); każdy krok planu zaczyna od ich przeglądu.

| Id | Wymaganie |
|---|---|
| CTL-007 | Komponent tabeli, zakres pierwszy: przeglądanie wierszy ze źródła z akcjami w wierszu; kolumny opt-in według pkt 19. |
