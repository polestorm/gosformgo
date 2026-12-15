# Wymagania: odbiorca HTML

Status: przyjęte

| Id | Wymaganie |
|---|---|
| HTML-001 | Ten sam plik i te same wartości dają ten sam HTML co do bajta; wzorce leżą w `sform/testdata`, a ich zmiana wymaga `-update` i przeglądu różnicy (K2). |
| HTML-002 | Bez wartości od programu powstaje podgląd: wszystko widoczne i dostępne (ADR 0003 pkt 6). |
| HTML-003 | Wartości podane przez program pod nazwami w klamrach sterują widocznością i dostępnością. |
| HTML-004 | Każdy tekst z pliku i z programu jest escapowany. |
| HTML-005 | Wygląd całego programu zmienia motyw: nazwa motywu jest atrybutem strony, a arkusz programu nadpisuje zmienne `--sf-*`; kontrolki nie dostają klas motywu (ADR 0010). |
