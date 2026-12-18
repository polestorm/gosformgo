# 0014 Załączniki: `<files>`

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

`<file>` (ADR 0009) przyjmuje jeden plik. Zapisy QMS (niezgodność, reklamacja, certyfikat) mają listę plików,
które trzeba dokładać, otwierać i usuwać.

## Decyzja

1. **[U] Osobna kontrolka `<files>`**, obok `<file>`:

   ```xml
   <files name="Attachments" label="Załączniki" accept="pdf,png,jpg" onchange="AttachmentsChange"/>
   ```

2. **[P] Po stronie programu `sform.Files`** z listą `Items []Attachment`. Plik dodany przez użytkownika ma
   treść w `Data`. Plik trzymany gdzie indziej program opisuje przez `Name`, `Size` i `Load`; treść czytamy
   dopiero wtedy, gdy użytkownik go otwiera. Biblioteka niczego nie zapisuje na dysk.
3. **[P] Kilka plików naraz**, wysyłanych po jednym; limit `MaxUpload` dotyczy każdego z osobna. Plik złego
   rodzaju nie przeszkadza pozostałym, a powód odmowy zostaje do następnego wyboru. `onchange` woła się po
   każdym przyjętym i każdym usuniętym pliku.
4. **[P] Otwieranie** w nowej karcie: PDF, obrazy rastrowe i czysty tekst pokazuje przeglądarka, każdy inny
   plik (także HTML i SVG, które mogą zawierać skrypt) jest pobierany. Adres `file?name=…&i=…` działa tylko dla
   listy, którą formularz właśnie pokazuje. Nie wymaga żetonu, tak jak sama strona formularza: niczego nie
   zmienia, a obca strona nie odczyta odpowiedzi.
5. **[P] Tylko do odczytu** (`readonly`): pliki można otwierać, nie można dokładać ani usuwać.
6. **[U] Usuwanie bez pytania** (Michał, 2026-12-18). Strona podaje numer i nazwę pliku, więc gdy program zmienił listę
   w międzyczasie, nie zniknie inny plik. Usunięcie dotyczy listy w pamięci programu; o magazynie (dysk, baza)
   decyduje program przy zapisie formularza. Pytanie przed usunięciem włącza `confirmdelete="…"` (ADR 0040).

## Czego nie ma

- przeciągania plików na formularz, miniatur, opisu i kolejności plików;
- atrybutu `required` (ile plików potrzeba, sprawdza program);
- limitu łącznej wielkości listy: pliki dodane przez użytkownika leżą w pamięci programu.
