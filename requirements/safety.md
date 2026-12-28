# Wymagania: bezpieczeństwo

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SAFE-001 | Moduł zależy wyłącznie od biblioteki standardowej Go i od modułów rodziny go*go z wydanego tagu (ADR 0067), i buduje się z `CGO_ENABLED=0` (K8). |
| SAFE-002 | Serwer zdarzeń odpowiada tylko na adres lokalny, a zdarzenie wymaga żetonu ze strony (K5). |
| SAFE-004 | Podgląd z `Preview.Guarded` (dostępu pilnuje wywołujący, ADR 0062) odpowiada także pod nazwą publiczną, a zdarzenie nadal wymaga żetonu; bez tej opcji nazwa publiczna dostaje odmowę. |

Status: szkic

| Id | Wymaganie |
|---|---|
| SAFE-003 | Wrogie wejście (plik sform, dokument danych `*.sdata.xml`, treść zdarzenia) kończy się kodem błędu bez paniki; są limity rozmiaru i zagnieżdżenia; każdy fuzzer biegł co najmniej 24 h rdzenia (K6). |
