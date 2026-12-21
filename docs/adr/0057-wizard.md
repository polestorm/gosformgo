# 0057 Kreator `<wizard>`: części stałe i zachowanie z biblioteki (rozeznanie)

Status: **rozeznanie** · 2026-12-21. Wszystkie punkty to **[P]**, do decyzji Michała.

## Kontekst

STUDIO szykuje kreator importu bazy (wybór tabel, master-detail, podział długich formularzy) i zapytało, czy sform ma
kreator z krokami Dalej/Wstecz. Nie ma: są karty (`layout="tabbed"`, ADR 0046), a `<stages>` tylko pokazuje etap.
Pierwsza propozycja: układ `layout="steps"` na kontenerze. Michał (2026-12-21): zastanówmy się, co dałby osobny
wizard, co może mieć w standardzie, a co trzeba by dorobić; zwykle oprócz przycisków są nagłówek, opis pod nim, obszar
własnych kontrolek i stopka z nazwą programu i odnośnikiem; wizard dałby elementy stałe, które każdy kreator
pokazuje tak samo.

Wzór: kontrolka kreatora DevExpress VCL (`TdxWizardControl`), czytana tylko z dokumentacji producenta, bez kodu:
nagłówek strony (tytuł, opis, obrazek), pasek tytułu wspólny dla stron (styl Aero), znak wodny z boku (styl
Wizard 97), obszar przycisków Wstecz, Dalej, Anuluj, Zakończ, Pomoc z własnymi przyciskami i polem informacji
(napis albo odnośnik), strony ukrywane (`PageVisible`), zdarzenie przed zmianą strony z możliwością odmowy,
zdarzenie kliknięcia przycisku; Zakończ i Anuluj nie mają tam działania domyślnego, Wstecz i Dalej mają; przejścia
z animacją.

## Osobny element zamiast układu

Układ `layout="steps"` daje tylko przełączanie dzieci. Nagłówek z opisem, stopka, przyciski i zdarzenia kreatora
musiałyby wtedy wisieć na zwykłym kontenerze jako atrybuty, które w innych układach nic nie znaczą. Kreator to inny
kontrakt niż karty: ma bieżący krok, kolejność, sprawdzanie przed przejściem i zakończenie. Osobny element mówi to
wprost, a części stałe rysuje biblioteka, więc każdy kreator w każdym programie wygląda i działa tak samo. Karty
zostają układem.

```xml
<form name="ImportWizard" caption="Import bazy">
  <wizard name="Import" onstep="StepChanging" onfinish="Finish" oncancel="Cancel" link="{HelpLink}" linkcaption="Pomoc do importu">
    <step name="Source" caption="Źródło" hint="Wskaż skrypt SQL albo połączenie z bazą." icon="data">
      <file name="Script" caption="Skrypt SQL" accept=".sql"/>
    </step>
    <step name="Tables" caption="Tabele" hint="Zaznacz tabele, dla których powstaną okna.">
      <transfer name="Chosen" source="TableNames"/>
    </step>
    <step name="Details" caption="Powiązania" hint="Tabele podrzędne pokażą się pod rekordem nadrzędnym." visible="{HasRelations}">
      …
    </step>
    <step name="Summary" caption="Podsumowanie">
      <note name="Plan"/>
    </step>
  </wizard>
</form>
```

## Co kreator ma w standardzie (biblioteka, bez kodu programu)

1. **Nagłówek kroku**: tytuł (`caption` kroku), opis pod nim (`hint` kroku), ikona (`icon`), ten sam układ w każdym
   kreatorze.
2. **Postęp**: „Krok 2 z 4” i ścieżka etapów jak w `<stages>` (to samo `stageList`), kroki ukryte nie liczą się.
   Kliknąć w etap można tylko wstecz (do kroku już przejścia), nie w przód.
3. **Obszar kroku**: dowolne kontrolki; układ jak w każdym kontenerze (ADR 0046).
4. **Stopka**: po lewej nazwa i wersja programu (`App.Name`, `App.Version`, jak w `<appbar>`) i odnośnik (`link`,
   `linkcaption`; odpowiednik pola informacji), po prawej przyciski Wstecz, Dalej, Zakończ (na ostatnim kroku
   zamiast Dalej), Anuluj; Pomoc tylko przy `onhelp`.
5. **Zachowanie**:
   - Wstecz jest wyłączone na pierwszym kroku, Zakończ pojawia się na ostatnim widocznym;
   - Dalej najpierw sprawdza pola bieżącego kroku (ADR 0019, te same komunikaty co przy przycisku domyślnym)
     i dopiero potem woła `onstep`; Wstecz nie sprawdza, żeby dało się cofnąć z błędnym polem;
   - Zakończ sprawdza wszystkie widoczne kroki i woła `onfinish`, pole z błędem otwiera swój krok (jak karta,
     ADR 0023);
   - Anuluj woła `oncancel`, a bez procedury zamyka okno; przy zmienionych danych pyta (ADR 0040, `confirm`);
   - Enter to Dalej albo Zakończ (przycisk domyślny), Esc to Anuluj; po przejściu kursor stoi w pierwszym polu kroku;
   - krok z `visible` w klamrach jest pomijany w obie strony, gdy program mówi „nie” (np. powiązania bez relacji).
6. **Program** (strona Go): `Wizard{Step string; To string; Control}`; przed przejściem `onstep` widzi bieżący krok
   i docelowy (`To`), może odmówić komunikatem (`UserError`) albo przekierować (`To` na inny krok), np. pominąć
   krok na podstawie wybranych tabel; po przejściu program może wypełnić następny krok (lista tabel ze skryptu).
   `Window.Get`/`Set` dla programu bez struktury (ADR 0047).
7. **Odbiorca tekstowy**: nagłówek, „Krok 2 z 4”, pola kroku, stopka z przyciskami w wierszu.

## Czego nie dajemy (wygląd albo program)

- Znak wodny z boku, obraz tła nagłówka, animacja przejść, styl Aero albo Wizard 97: to wygląd, wybiera go motyw
  (ADR 0052), nie plik formularza.
- Własne przyciski w stopce: na razie nie; gdy będą potrzebne, jako `<button>` w `<wizard>` poza krokami.
- Kreator w kreatorze i kreator obok innych kontrolek w oknie: nie (pkt „Okno kreatora”).

## Okno kreatora

**[U] `<wizard>` jest jedyną treścią okna** (Michał, 2026-12-21: „jedyna treść okna”). Poza nim w `<form>` nic nie
stoi (także `<appbar>` i `<menu>`: kreator to okno zadania, nie okno programu); stopka kreatora jest stopką okna,
a Zakończ i Anuluj zwracają wynik okna jak w oknach dialogowych (ADR 0022), więc `ShowAndWait` daje wynik kreatora.

**[U] Okno „prawie na cały ekran”** (Michał, tamże: „z marginesami, ale w tle może być szaro jak w oknach
modalnych (confirm…)”): kreator stoi jak okno modalne (`sf-modal`, szare tło) w ramce na prawie całą szerokość
i wysokość okna przeglądarki, z marginesem dookoła; stopka przyklejona do dołu ramki, obszar kroku przewija się
sam, gdy krok jest dłuższy niż ekran. Szerokość bierze to samo, co `width="full"` w oknie modalnym (ADR 0046
pkt 13). Odbiorca tekstowy rysuje kreator na całą szerokość terminala.

## Co trzeba dorobić w rdzeniu

- sprawdzanie pól tylko w poddrzewie kroku (dziś `validate` obejmuje cały formularz albo tabelę);
- bieżący krok w stanie okna: ten sam mechanizm co otwarta karta (`open.go`), żeby kreator wracał do kroku po
  odświeżeniu strony;
- wspólne rysowanie stopki z nazwą programu z `<appbar>` (`appbar.go`), bez kopiowania;
- przycisk Zakończ i Anuluj jako przyciski okna (wynik okna modalnego, ADR 0022), żeby `ShowAndWait` zwracało wynik
  kreatora.

## Odnośnik w stopce

**[U] Oba, domyślnie odnośnik programu, atrybut kreatora go zastępuje** (Michał, 2026-12-21). Program podaje
`App.HelpLink` (adres i napis, np. „Pomoc”), który stoi w stopce każdego kreatora obok nazwy i wersji programu.
Kreator z atrybutem `link` (adres, stały albo w klamrach) i `linkcaption` (napis) pokazuje swój odnośnik zamiast
odnośnika programu; sam `linkcaption` bez `link` zmienia tylko napis. Bez jednego i drugiego stopka nie ma
odnośnika. Adres otwiera się w nowej karcie przeglądarki (w oknie programu: w przeglądarce systemu).

## Pytania otwarte

1. ~~Jedyna treść okna czy element obok innych?~~ Rozstrzygnięte: jedyna treść, okno prawie na cały ekran na
   szarym tle (wyżej).
2. ~~Odnośnik w stopce: z atrybutu czy wspólny?~~ Rozstrzygnięte: oba (punkt „Odnośnik w stopce”).
3. Postęp: zawsze ścieżka etapów i „Krok N z M”, czy atrybut `progress` z wyborem (etapy, sam licznik, nic)?
