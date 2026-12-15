# Wymagania: repozytorium i układ kodu

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie ma test, a każde odwołanie `REQ:` wskazuje istniejące wymaganie. |
| API-002 | Katalog główny mieści najwyżej `LICENSE`, `NOTICE`, `README.md` i `go.mod`; szkielet `docs/` i `requirements/` jest na miejscu; licencja to Apache 2.0. |
| API-003 | Każdy `go.mod` ma `go 1.26`; CI testuje na 1.26 i bieżącym wydaniu. |

Status: szkic

| Id | Wymaganie |
|---|---|
| API-004 | Każda kontrolka leży w swoim obszarze: wpis w słowniku, reguły sprawdzania, typ po stronie Go, rysowanie w każdym odbiorcy, własny fragment stylu i skryptu; rdzeń zna tylko wspólny interfejs i rejestr (pkt 19a, K7). |
| API-005 | Nowy atrybut kontrolki jest opt-in i nazywa funkcję albo zamiar wartością z nazwanej listy, nie wygląd (pkt 19a). |
