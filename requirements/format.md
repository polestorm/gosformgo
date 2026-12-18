# Wymagania: plik sform

Status: przyjęte

| Id | Wymaganie |
|---|---|
| FMT-001 | `Parse` zwraca drzewo formularza i kontrakt: pola zadeklarowane przez formularz, procedury zdarzeń, wartości i źródła wymagane od programu oraz pola wierszy tabel (ADR 0003). |
| FMT-002 | Każdy błąd w pliku ma stały kod (`docs/errors.md`) i numer wiersza; element i atrybut spoza słownika, brak wymaganego atrybutu, zła wartość, powtórzona nazwa i element w złym miejscu są odrzucane (K1). |
| FMT-003 | Nazwa w klamrach wskazująca kontrolkę tego samego formularza jest dozwolona tylko dla pola zaznaczenia w atrybucie logicznym (ADR 0003 pkt 13a). |
| FMT-004 | `<panels>` zawiera wyłącznie grupy i daje się ukryć jak każdy kontener (ADR 0004 pkt 19b). |
| FMT-006 | Schemat XSD 1.0 formatu (`sform schema`, `schema/sform.xsd`, ADR 0042) powstaje z rejestru i jest aktualny; przyjmuje każdy plik repozytorium, który przyjmuje parser, a odrzuca nieznany element i atrybut, wartość spoza listy, brak wymaganego atrybutu i plik, który nie zaczyna się od `<form>`. Element główny może wskazać schemat (`xsi:noNamespaceSchemaLocation`), inne nie. |
| FMT-007 | Jedna reguła dla atrybutów (ADR 0043): atrybut w pliku jest stały, chyba że stoi w `var` (lista nazw rozdzielonych spacjami albo `all`; na elemencie albo kontenerze nad nim, w dół, bez cofania) albo w klamrach (tylko ten atrybut). `name`, `type` i `multiple` są stałe zawsze. `sform check` odrzuca nazwę, której element ani nic w kontenerze nie ma, powtórzenie, `all` z innymi nazwami, atrybut stały zawsze w `var` i klamrę na nim albo na nazwie procedury. Program zmienia atrybut z `var` przez `Set`, czyta przez `Get`; atrybut spoza `var`, z klamrą albo zła wartość dają błąd z kodem i brak zmiany. Zmiana `Visible`, `Enabled`, `ReadOnly` spoza `var` jest cofana i trafia do `Warnings` (`sform.not-variable`). Wartości żyją w oknie: drugie okno tego samego formularza ich nie widzi. |
| FMT-005 | `<form events="by-name">` (opt-in, ADR 0004 pkt 18): nazwany przycisk, pozycja menu i przycisk paska bez `onclick` wołają `{Name}Click`, jeśli program ją ma; jej brak to ostrzeżenie (`Runtime.Warnings`), a kliknięcie nic nie woła. Jawne `onclick` bez metody dalej jest błędem przy starcie. Nie dotyczy przycisku z samym `result` ani elementów w wierszu tabeli. Bez opcji element bez `onclick` niczego nie woła. |
