# Wymagania: bezpieczeństwo

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SAFE-001 | Moduł zależy wyłącznie od biblioteki standardowej Go i buduje się z `CGO_ENABLED=0` (K8). |
| SAFE-002 | Serwer zdarzeń odpowiada tylko na adres lokalny, a zdarzenie wymaga żetonu ze strony (K5). |

Status: szkic

| Id | Wymaganie |
|---|---|
| SAFE-003 | Wrogie wejście (plik sform, treść zdarzenia) kończy się kodem błędu bez paniki; są limity rozmiaru i zagnieżdżenia; każdy fuzzer biegł co najmniej 24 h rdzenia (K6). |
