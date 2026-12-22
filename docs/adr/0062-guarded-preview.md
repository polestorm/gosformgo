# 0062 Podgląd za strażnikiem wywołującego: `Preview.Guarded`

Status: **przyjęte [U]** (Michał, 2026-12-22: „ok” na propozycję tylko dla podglądu) · wdrożone 2026-12-22.

## Kontekst

K5 (ADR 0001): serwer zdarzeń odpowiada tylko lokalnie i tylko stronie z żetonem. `Runtime` bez `App` (podgląd,
`sform.Preview`) i `App` bez `Owner` sprawdzają nazwę hosta (`localRequest`) i pod nazwą publiczną odpowiadają 403.

Edytor `gostudiogo` w wersji hostowanej (`studio -serve`, docelowo pod nazwą publiczną) osadza podgląd formularza
pod `/preview/{id}/` za sesją konta edytora. Sform odmawiał, więc STUDIO tymczasowo podmieniało nazwę hosta na
`localhost` przed przekazaniem żądania (gostudiogo ADR 0002 pkt 9). Tak obchodzi się zabezpieczenie biblioteki;
STUDIO poprosiło o jawną opcję (zgłoszenie z 2026-12-22, wcześniej w `open-questions.md`).

## Decyzja

1. **[U] Pole `Guarded bool` w `sform.Preview`.** Wywołujący mówi wprost, że dostępu pilnuje sam; podgląd nie
   sprawdza wtedy nazwy hosta. Domyślnie (`false`) wszystko zostaje jak było.
2. **[U] Tylko podgląd.** `App` bez `Owner` dalej odpowiada wyłącznie lokalnie; program z kontami ma już
   `App.Owner`, który mówi, komu wolno. Wariant „także `App` bez kont” odrzucony jako szerszy, niż potrzeba.
3. **[U] Żeton zostaje** (Michał, 2026-12-22: „ok”). Każde zdarzenie dalej wymaga żetonu ze strony, więc obca strona nie wyśle zdarzenia
   cudzymi ciasteczkami. Nagłówka `Origin` sform nie sprawdza (ani przed, ani po tej zmianie); pliki mają
   `Cross-Origin-Resource-Policy: same-origin`.
4. **[U] Odpowiedzialność wywołującego** (Michał, 2026-12-22: „zrób wersję prostszą”) jest zapisana w komentarzu pola: kto ustawi `Guarded` i wystawi
   handler bez własnego logowania, pokazuje podgląd każdemu. Podgląd pokazuje wartości przykładowe albo z `Data`,
   a procedury programu w nim nie działają.
   Odrzucony wariant mocniejszy: zamiast `Guarded bool` funkcja, która dla każdego żądania mówi, czy wolno (jak
   `App.Owner`); programu nie dałoby się przez nieuwagę otworzyć dla wszystkich, ale to więcej kodu u wywołującego.

## Konsekwencje

- K5 ma jeden jawny wyjątek, wybierany przez wywołującego i sprawdzany testem (`TestPreviewGuarded`, SAFE-004);
  test `TestOnlyLocalHost` pilnuje zachowania domyślnego.
- STUDIO usuwa podmianę nazwy hosta i ustawia `Guarded` w podglądzie hostowanym.
- Odpowiednik w goslogicgo: `Program.EveryBrowser` (SLOGIC, `4d9ca2d`).
