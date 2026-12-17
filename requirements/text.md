# Wymagania: odbiorca tekstowy

Status: przyjęte

Odbiorca tekstowy (ADR 0035): ten sam formularz narysowany znakami, bez działania.

| Id | Wymaganie |
|---|---|
| TXT-001 | Ten sam plik, te same wartości i te same opcje dają ten sam tekst co do bajta; wzorce leżą w `sform/testdata/text`, a ich zmiana wymaga `-update` i przeglądu różnicy. |
| TXT-002 | Żaden wiersz wyniku nie jest szerszy niż zadana szerokość (liczona w znakach pisma o stałej szerokości), dla każdego formularza i każdej szerokości od 20 znaków. |
| TXT-003 | W zestawie ASCII ramki i znaczniki są wyłącznie znakami ASCII; znak spoza ASCII pochodzi tylko z tekstu formularza albo od programu. |
| TXT-004 | Układ zależy od szerokości jak strona: panele stoją obok siebie, gdy każdy dostanie najmniejszą szerokość kolumny z arkusza, inaczej jeden pod drugim; przy wąskim wyniku etykiety pól idą nad pola; wiersz najpierw zwęża pola bez stałej szerokości, a niżej przenosi tylko to, co się nie mieści. Liczby układu są wspólne dla arkusza i odbiorcy tekstowego. |
| TXT-005 | Stan bez koloru: pole tylko do odczytu to sama wartość bez ramki, pole wyłączone ma ramkę z kropek (ASCII) albo przerywaną (Unicode), a ukryty element nie jest rysowany. Kontener wyłączony albo tylko do odczytu (także przez kontener wyżej) ma ramkę przerywaną i znacznik `[off]` albo `[RO]` po prawej w górnej krawędzi, a zakładka ten sam znacznik za nazwą w pasku zakładek; wyłączenie wygrywa. |
| TXT-006 | Kształt formularza nie zależy od długości wartości: wartość, która nie mieści się w polu, kończy się wielokropkiem z numerem, a pełny tekst stoi w przypisie pod formularzem, ze ścieżką z podpisów widocznych dla użytkownika (tytuł formularza, podpisy kontenerów, etykieta pola). Ten sam element ma jeden przypis. |
| TXT-007 | Każdy element, który stoi w treści formularza albo jest kontrolką, rysuje się tekstem sam (zaczep `drawText` albo `drawTextInput`), z tego samego stanu co strona: tabela i drzewo jako siatka z kolumnami w układzie użytkownika, kalendarz jako miesiąc w równych kolumnach, zakładki jako pasek z otwartą zakładką w nawiasach i jej treścią pod nim. Okno z programem rysuje się tak samo jak plik z wartościami. |
| TXT-008 | Kolory ANSI są opcją (`TextOptions.Color`) dla terminala: tytuł i podpisy kontenerów pogrubione, błędy czerwone, wyłączone kontrolki i znaczniki stanu przygaszone. Kolory nie zmieniają układu: tekst bez kodów jest taki sam jak bez kolorów, a wiersz z kolorem kończy się powrotem do zwykłego pisma. Tekst dla strony i schowka nie ma kolorów. |
| TXT-009 | Obraz tekstowy jest dostępny poza biblioteką: okno oddaje go metodą `Runtime.Text` i pod adresem `text` (szerokość i zestaw znaków z adresu, szerokość ograniczona, tylko dla tej maszyny jak strona), a polecenie `sform text` rysuje plik z wartościami z JSON w szerokości z `-width` albo `$COLUMNS`. |
| TXT-010 | Atrybut `copyable="true"` na `form`, `group` i `tab` daje w żywym oknie przycisk kopiowania jako tekst (ikona po prawej w górnej krawędzi kontenera, przy formularzu obok tytułu). Tekst składa program z wartościami, które strona wysyła razem z prośbą: sam ten kontener z przypisami, w Unicode, w szerokości bloku na ekranie (najwyżej 120 znaków); cały formularz ma pasek zakładek z otwartą w nawiasach, a pod nim każdą zakładkę we własnej ramce z nazwą. Kontener bez `copyable` nie ma przycisku ani tekstu; strona bez programu nie ma przycisków. |
