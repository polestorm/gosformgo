# 0045 Zdarzenia wspólne: `onclick`, `onenter`, `onexit`, `onhover`

Status: przyjęta [U] · 2026-12-19

## Kontekst

Michał (2026-12-19, przez sesję SLOGIC): wszystkie kontrolki mają obsługiwać `onclick`, `onhover`, `onenter`
i `onexit`, w miarę możliwości, jak w Delphi, gdzie OnClick, OnEnter i OnExit ma prawie każda kontrolka. Do tej pory
kliknięcie zgłaszały tylko przycisk, pozycja menu, przycisk paska i akcja wiersza, pola miały `onchange`, a wejścia
i wyjścia kursora program nie widział wcale. slogic nie deklaruje zdarzeń w pliku (ADR 0041, decyzja A), więc listę
zdarzeń elementu bierze z `Vocabulary`, a zapis `on click in [Digits].* (b)` potrzebuje wiedzieć, co leży
w którym kontenerze.

## Decyzja

1. **[U] Nazwy jak w Delphi: `onenter` i `onexit`** (Michał, 2026-12-19), mimo `nextonenter` na siatce, gdzie
   „enter” to klawisz.
2. **[U] `onhover`: jedno zdarzenie, gdy mysz zatrzyma się na elemencie przez pół sekundy**, raz na każde wejście
   myszy, bez zdarzenia przy zejściu (Michał, 2026-12-19, wariant A). Mało komunikatów; na ekranie dotykowym
   i w odbiorcy tekstowym go nie ma.
3. **[U] Kontenery tylko `onenter` i `onexit`** (Michał, 2026-12-19): wejście, gdy kursor trafia do czegokolwiek
   w środku, wyjście, gdy opuszcza cały kontener; przejścia w środku nic nie zgłaszają.
4. Które elementy co dostają (rozstrzygnięcie techniczne SFORM, `sform/events.go`):
   - element, który może mieć kursor (kontrolka z wartością, przycisk, siatka, drzewo, kalendarz; ta sama reguła co
     `focus` na formularzu): wszystkie cztery;
   - element bez kursora (notatka, postęp, historia, etapy, podgląd pliku): `onclick` i `onhover`;
   - kontener (grupa, zakładki i zakładka, pola, wiersz pól, panele, podział, przyciski): `onenter`, `onexit`;
   - nic nowego: element bez atrybutu `name`, formularz, menu z pozycjami, pasek narzędzi, pasek stanu i akcja
     wiersza (mają tylko zdarzenia własne, jak `TMenuItem`), kontrolka w kolumnie siatki.
   Element ich nie wymienia: dopisuje je rejestr, więc `Vocabulary`, schemat i kontrakt biorą je z jednego miejsca.
   Zdarzenia siatki nie dostają numeru wiersza.
5. **Strona wysyła zdarzenie tylko wtedy, gdy program go słucha.** Formularz niesie listę (`data-sf-on`: klucz
   elementu → zdarzenia). Program Go słucha atrybutem (`onenter="PriceEnter"`, metoda wymagana przy starcie) albo,
   przy `events="by-name"`, metodą `{Name}Click`, `{Name}Enter`, `{Name}Exit`, `{Name}Hover`, jeśli ją ma; jej brak
   nie jest ostrzeżeniem (nie zalewa `Warnings`), a zła sygnatura jest błędem, jak przy przycisku (ADR 0004 pkt 18).
   Program bez struktury Go (slogic) poda listę przy starcie; to część wejścia dla takich programów, które jeszcze
   powstanie.
6. **Kolejność:** zmiana wartości dociera przed `onexit` (zdarzenie niesie bieżące wartości, a biblioteka woła
   `onchange` przed nim), wyjście przed kliknięciem przycisku, który zabrał kursor, a na polu wyboru zmiana przed
   kliknięciem. Wyjścia idą od najbliższego elementu, wejścia od najdalszego. Wejście i wyjście liczą się względem
   ostatniej kontrolki z kursorem w formularzu: przejście do innego okna ani kliknięcie w tło nie jest wyjściem,
   a podmiana elementu po odpowiedzi programu nie jest ani wyjściem, ani wejściem.
7. **Kliknięcie, wejście i najechanie wymagają elementu widocznego i dostępnego**; wyjście przychodzi zawsze.
   `onexit` nie cofa wyjścia; program może wrócić kursorem przez `SetFocus`, jak w Delphi.
8. **Kontrakt podaje kontener każdej kontrolki** (`Field.Parent`: najbliższy nazwany element nad nią; pusty, gdy
   stoi wprost w formularzu), a `sform contract` pisze go jako „in Box”. Z tego slogic wylicza `[Kontener].*`.
