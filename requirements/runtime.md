# Wymagania: wiązanie i zdarzenia

Status: przyjęte

| Id | Wymaganie |
|---|---|
| RUN-001 | `Bind` sprawdza przy starcie, czy struktura programu ma pole dla każdej nazwy, metodę dla każdej procedury, wartości i źródła, także pola wiersza tabeli; wszystkie braki zgłasza naraz (K3). |
| RUN-002 | Strona pokazuje stan początkowy ustawiony przez plik i procedurę `onshow`. |
| RUN-003 | Zmiana kontrolki woła jej `onchange`; program odsyła HTML tylko tych elementów, które się zmieniły, i nie odsyła kontrolce jej własnej wartości (ADR 0005 pkt 27a). |
| RUN-004 | Wartości w klamrach są liczone po każdym zdarzeniu; atrybut wskazujący pole zaznaczenia podąża za nim (pkt 13a). |
| RUN-005 | Program odrzuca zmianę kontrolki i komórki ukrytej, wyłączonej, tylko do odczytu oraz pozycję spoza listy (K4). |
| RUN-006 | Kliknięcie przycisku woła `onclick` po przyjęciu bieżących wartości; przycisk niedostępny nie działa. |
| RUN-007 | Nieaktualny numer stanu i awaria procedury kończą się przysłaniem całego formularza; awaria jest zgłaszana stronie. |
| RUN-008 | `Contract.Skeleton` drukuje strukturę Go i puste metody, które wiążą się z formularzem bez poprawek. |
| RUN-009 | Tabela tymczasowa (pkt 19): procedura tabeli dostaje numer wiersza, strona zgłasza wskazany wiersz, program dodaje i usuwa wiersze oraz pokazuje błąd w komórce. |
| RUN-010 | Kursor (ADR 0017): `<form focus="Nazwa">` wskazuje kontrolkę, w której stoi kursor po otwarciu; nazwa, która nie jest kontrolką zdolną go przyjąć, jest błędem pliku. `SetFocus()` w programie przenosi kursor po zakończeniu procedury; wygrywa ostatnie wywołanie, a prośba działa raz. |
| RUN-011 | Podgląd bez programu (ADR 0017): `Preview` uruchamia każdy poprawny formularz z danymi przykładowymi, a wywołania procedur zgłasza zamiast wykonywać; wartości w klamrach podaje wywołujący. `Vocabulary` opisuje wszystkie elementy i atrybuty. |
| RUN-012 | Zdarzenia wspólne (ADR 0045): każdy nazwany element, który dostaje kursor, ma `onclick`, `onenter`, `onexit` i `onhover`; element bez kursora (notatka, postęp) ma `onclick` i `onhover`; kontener ma `onenter` i `onexit`; menu, paski i akcje wiersza mają tylko zdarzenia własne, a w wierszu siatki ich nie ma. Strona wysyła zdarzenie tylko do elementu, którego program słucha (atrybut albo metoda `{Name}Enter` itp. przy `events="by-name"`, której brak nie jest ostrzeżeniem). Wartość zmieniona przed wyjściem dociera przed `onexit`; kliknięcie, wejście i najechanie wymagają elementu widocznego i dostępnego. `Vocabulary` wymienia te zdarzenia, a kontrakt podaje kontener każdej kontrolki (`Field.Parent`). |
