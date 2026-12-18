# 0039 Podział okna `<split>` i pasek stanu `<status>`

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-17

## Kontekst

ADR 0004 pkt 17 zostawił `split` i `status` bez decyzji (zastępowały je panele i komunikaty). Po menu (ADR 0037)
i pasku narzędzi (ADR 0038) Michał poprosił o oba (2026-12-17), żeby domknąć słownik okna.

## Decyzja

1. **[U] Oba elementy przed v0.1.0** (decyzja Michała z 2026-12-17).
2. **[P] `<split>`, jak `TSplitter`:** dokładnie dwie części obok siebie (dowolne elementy treści: grupa, tabela,
   drzewo, panele) i granica między nimi.

   ```xml
   <split name="Main" first="narrow">
     <tree name="Sections" caption="Ustawienia">…</tree>
     <group caption="Szczegóły">…</group>
   </split>
   ```

   `first="narrow|half|wide"` (30, 50, 70% szerokości dla pierwszej części) to miejsce startowe, nazwane zamiarem,
   a nie liczbą. Program: `sform.Panel` (ukrycie, wyłączenie całości).
3. **[P] Granicę przesuwa użytkownik:** mysz albo klawiatura (strzałki o 5%, Home i End do skrajnych miejsc;
   wzorzec ARIA „window splitter”), w zakresie 20–80%, co 5%. Strona zmienia tylko `data-sf-size`, a arkusz zna
   wszystkie dozwolone miejsca, bo CSP nie pozwala na styl w atrybucie.
4. **[P] Miejsce granicy pamięta egzemplarz** tym samym mechanizmem co otwartą zakładkę (ADR 0023, zdarzenie `open`):
   wraca po odświeżeniu i po oknie modalnym, a z pinezką i magazynem ustawień także przy następnym otwarciu. Program go
   nie ustawia.
5. **[P] W wąskim oknie** (do 48rem) części stoją jedna pod drugą, bez granicy; gdy jedna jest ukryta, druga zajmuje
   całość. Tekst: obok siebie w proporcji granicy, gdy obie mieszczą najmniejszą szerokość kolumny paneli.
6. **[P] `<status>`, jak `TStatusBar`:** stoi na samym końcu formularza (grupa `@bottom` w rejestrze, symetryczna do
   `@top`; po nim nic, najwyżej raz). W nim pola `<cell>`: z nazwą (program ustawia `Text` i `Tone` w
   `sform.StatusCell`; `text` i `tone` z pliku to stan początkowy) albo bez nazwy, ze stałym `text`. `tone` bierze
   znaczenia notatki (`neutral`, `info`, `success`, `warning`, `danger`).
7. **[P] Wygląd paska stanu:** pierwsze pole zajmuje resztę miejsca, pozostałe tyle, ile potrzebują, rozdzielone kreską.
   Przy długiej treści pasek trzyma się dołu okna; przy krótkiej stoi pod treścią (nie na dole pustego okna).
   **[U] Opt-in `anchor="window"`** (decyzja Michała z 2026-12-18): pasek należy do okna i stoi na jego dole także pod
   krótką treścią, jak w Delphi (formularz zajmuje wtedy co najmniej wysokość okna). Tekst bez zmian, bo nie ma okna.
   `role="status"`: czytnik ekranu odczytuje zmianę bez przenoszenia kursora. Tekst: kreska i pola w jednym wierszu.

## Konsekwencje

- Rdzeń ma dwie ogólne grupy pozycji: `@top` (menu, pasek narzędzi) i `@bottom` (pasek stanu); nie wymienia elementów.
- Podział tylko w poziomie. Podział w pionie (część nad częścią) wymaga stałej wysokości okna; jeśli będzie potrzebny,
  dojdzie jako opcja `<split>`.
