# Wymagania: repozytorium i układ kodu

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie ma test, a każde odwołanie `REQ:` wskazuje istniejące wymaganie. |
| API-002 | Katalog główny mieści najwyżej `LICENSE`, `NOTICE`, `README.md` i `go.mod`; szkielet `docs/` i `requirements/` jest na miejscu; licencja to Apache 2.0. |
| API-003 | Każdy `go.mod` ma `go 1.26`; CI testuje na 1.26 i bieżącym wydaniu. |
| API-004 | Każdy element formatu opisuje się sam w swoim pliku i wpisuje do rejestru: atrybuty i reguły, typ po stronie programu, rysowanie w HTML, fragment arkusza i skryptu. Rdzeń (parser, odbiorca, wiązanie, szkielet) nie wymienia żadnego elementu z nazwy poza `<form>` (pkt 19a, K7). Przyjęte 2026-12-15. |
| API-007 | `Vocabulary` opisuje każdy element: atrybuty z typem, listą wartości i warunkiem (`When`), stałe zawsze (`Fixed`), wartość domyślną, czy przyjmują klamrę (`Program`), atrybut `var` z listą dozwolonych nazw, dzieci, treść tekstową, zdarzenia z nazwą i numerem wiersza, element główny (ADR 0042, 0043). Kontrakt podaje zmienne atrybuty każdej nazwanej kontrolki. |
| API-008 | `Vocabulary` opisuje elementy, atrybuty i wartości z listy po angielsku (`Doc`, `ValueDocs`), a schemat XSD wypisuje te opisy jako `xs:documentation`; opis atrybutu wspólnego stoi raz, element może go doprecyzować; każdy element ma opis swój i każdego atrybutu. |
| API-009 | `Vocabulary` podaje grupę palety edytora (`Category`, ADR 0042 pkt 8) z listy `Categories` (`fields`, `layout`, `actions`, `views`, `records`, `window`) dla każdego elementu, który stoi sam w formularzu; części innych elementów i formularz mają ją pustą. |
| API-006 | `Window.Snapshot` i `Window.Changes` podają zmiany wartości formularza słowami użytkownika: etykieta pola i nazwy pozycji, a z tekstów i tabel tylko różne wiersze. Migawka przetrwa zapis do JSON, a hasła w niej nie ma. |

Status: szkic

| Id | Wymaganie |
|---|---|
| API-005 | Nowy atrybut kontrolki jest opt-in i nazywa funkcję albo zamiar wartością z nazwanej listy, nie wygląd (pkt 19a). |
