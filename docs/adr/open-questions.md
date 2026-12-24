# Pytania otwarte

Stan na 2026-12-15. Rozstrzygnięcie trafia do ADR, a wpis stąd znika.

## Z ustaleń

- Typy wartości w Go dla `number` (zmiennoprzecinkowy czy dziesiętny) i `date`.
- Czy `value="{…}"` na polu edytowalnym zapisuje zmianę z powrotem.
- Reguła odbiorcy: odświeżenie widoku nie może nadpisać pola, w którym użytkownik właśnie pisze.
- Furtka dla kontrolek spoza słownika (wstawka albo mechanizm własnych kontrolek).
- Nieprzećwiczone w przykładach: wybór pliku, pasek postępu, drzewo, komunikaty i okna modalne, otwieranie
  formularza z formularza, kolejność tabulatora, element wyboru wielu pozycji (nazwa).
- Konwencja nazw atrybutów złożonych (`maxlength` czy `max-length`).
- Wczytywanie sform w czasie działania czy pełne generowanie kodu.
- **Przebudowa prototypu na kontrolki w osobnych obszarach** (pkt 19a) i lista nazwanych wartości zamiaru
  (`tone` itp.).
- **Komponent tabeli** (pkt 19): osobny projekt; zakres (edycja, przeglądanie, oba),
  los tabeli tymczasowej z prototypu.
- **Więcej kontrolek** (życzenie właściciela z 2026-12-14, bez terminu: „może przyjść z czasem”). Słownik
  prototypu obejmuje proste formularze; kandydaci z przykładów 9.2 i 9.3 to tabela, akcje, menu, pasek narzędzi,
  pasek stanu i rozdzielacz, a dalej wybór wielu pozycji, wybór pliku, pasek postępu, drzewo i okna modalne.
- **Wiele formularzy na stronie.** Skrypt prototypu zakłada jeden formularz na stronie i jeden program na okno;
  osadzenie formularza jako fragmentu większej strony wymaga obsługi wielu formularzy i adresu zdarzeń
  zależnego od formularza.
- Nazwa repozytorium i biblioteki w Go (implementacji formatu); czy to projekt rodziny go*go.
- Adres przestrzeni nazw XML formatu.
- **Stosunek do `gosettingsgo/form` i planowanego `golocalguigo`.** `gosettingsgo` ma własny formularz HTML
  budowany ze schematu ustawień (prefiks `gs-`), a ksefbridge własną warstwę okna lokalnego. Do rozstrzygnięcia:
  czy sform ma je kiedyś zastąpić, współistnieć, czy dzielić z nimi arkusz stylów. Zauważone 2026-12-15 przy
  zakładaniu repozytorium; nie omawiane z właścicielem.
- **Publikacja.** Repozytorium jest przeznaczone do publikacji (Apache 2.0); kiedy staje się publiczne, nie
  ustalono.

- **Pakiet na kontrolkę czy plik na kontrolkę.** Od 2026-12-15 każdy element ma własny plik w pakiecie `sform`
  i wpis w rejestrze; izolacji pilnuje test, nie kompilator. Osobny pakiet na kontrolkę (`sform/edit`) dałby
  izolację wymuszoną przez kompilator, ale program pisałby `edit.Edit` zamiast `sform.Edit` i importował każdą
  kontrolkę osobno. Propozycja Claude'a: zostać przy plikach, a publiczny interfejs rejestracji zrobić dopiero
  dla komponentu tabeli, który ma być osobnym pakietem.

- **Formatowanie warunkowe w tabeli**: odłożone do jednej z kolejnych wersji (decyzja Michała z 2026-12-15).
  To cecha tabel wynikowych, a tabela sform jest częściej edytowalna. Kierunek zanotowany na później: program
  nadaje wierszowi albo komórce znaczenie z nazwanej listy (jak `tone="warning"`), a wygląd wybiera motyw;
  warunku w pliku nie zapisujemy.
- **Procedura rysowania komórki tabeli** (pomysł Michała z 2026-12-15, jak `OnCustomDrawCell` w Delphi):
  program zamienia wartość komórki na coś innego niż tekst, np. znaczek stanu albo obrazek SVG z liczby. Do
  rozstrzygnięcia razem z formatowaniem warunkowym: co procedura zwraca (znaczenie z listy, gotowy HTML, SVG),
  jak to się ma do zasady, że wygląd wybiera motyw, i jak rysuje to odbiorca inny niż HTML (wydruk).
- **Tekst, który nie wskazuje jednego zapisu.** Po wyjściu z `<lookup>` wraca poprzedni wybór, bez komunikatu. Czy
  mówić wtedy „Wybierz pozycję z listy”? Trzeba by rozstrzygnąć, kiedy taki komunikat znika.
- **Lista, której pozycje użytkownik układa** (Michał, 2026-12-15, wkrótce). Propozycja Claude'a: `<sortlist>`
  z nazwanym źródłem pozycji; wartością jest kolejność, program dostaje `onchange`. Przeciąganie i odpowiednik
  z klawiatury (Alt+strzałki).
- **Przenoszenie pozycji między dwoma panelami** (Michał, 2026-12-15, wkrótce). Propozycja: `<transfer>` z dwoma
  podpisami, „dostępne” i „wybrane”; wartością są wybrane pozycje w kolejności. Ten sam kod przeciągania, do tego
  dwuklik i przyciski między panelami.
- **Wyróżnienie aktywnego pola kolorem** (Michał, 2026-12-15, na później). Kierunek: zmienna motywu, np.
  `--sf-active`, i jedna reguła `:focus`, bez atrybutu w pliku.
- **Data z godziną w kolumnie tabeli** (karta niezgodności, 2026-12-15). Edytor kolumny zna tylko dzień, bo `as`
  na kolumnie dopuszcza tylko `type="number"`. Kolumna bez `type` pokazuje godzinę, ale jej nie edytuje.
- **Reguły między polami** (karta niezgodności, 2026-12-15). Komunikat o całej tabeli („dodaj co najmniej jedno
  działanie”) trafia do notatki nad przyciskami, bo tabela nie ma własnego miejsca na błąd.
- **Domyślne nazwy dla innych zdarzeń** w `events="by-name"` (ADR 0004 pkt 18): dziś tylko kliknięcie; czy też
  `onchange` → `{Name}Change`, `onselect` → `{Name}Select` i podobne.
- **Odbiorca wydruku.** Drugi odbiorca tego samego pliku (HTML do druku albo PDF) jest założony w ADR 0002,
  ale nikt go jeszcze nie pisał.
- **Przyciski z samą ikoną** (Michał, 2026-12-23, „dodatek ani ważny, ani pilny”, na później). Przyciski, które
  mają ikonę z automatu (czynność standardowa `type`, ADR 0041 pkt 7, i przyciski rysowane przez kontrolki, pkt 8),
  mogłyby pokazywać samą ikonę, np. trybem `icononly` ustawianym w pliku sform. Do ustalenia: gdzie stoi
  przełącznik (przycisk, grupa przycisków, formularz, aplikacja), podpis zostaje jako `title` i `aria-label`
  dla czytnika ekranu, jak na pasku narzędzi, oraz co pokazuje odbiorca tekstowy (dziś podpis w nawiasach).
- **Diagram reagujący** (Michał, 2026-12-24, zamiast kontrolek w blokach diagramu, ADR 0021 pkt 9). Kliknięcie
  bloku diagramu woła zdarzenie programu z nazwą bloku (np. `StepClick("Ocena")`), a program nadaje blokom
  znaczenie (zrobione, bieżący, zaległy), od którego motyw bierze kolor; edycja zostaje w polach obok albo
  w oknie. Wymaga nazw bloków w SVG z gomermaidgo; bliskie `<lifecycle>` i `<stages>`, ale dla dowolnego grafu.

## Z budowy prototypu (2026-12-14, 2026-12-15)

- **Pola w wierszu bez etykiety** (kod pocztowy i miejscowość) dostają dla czytników ekranu etykietę wiersza,
  obie tę samą. Potrzebna własna, niewidoczna nazwa kontrolki.
- **Tekst zaczynający się od klamry** nie da się zapisać jako literał; potrzebny zapis ucieczki.
- **Zakładki bez skryptu** działają myszą i klawiaturą, ale dla czytników są grupą pól radiowych, a nie zakładkami.
- **`value` przy `source`** (np. `value="PL"`) nie da się sprawdzić statycznie; przy braku wartości lista rozwijana
  zaczyna od pustej pozycji.
- **Przestrzeń nazw XML** nie jest jeszcze przyjmowana (`xmlns` jest zgłaszany jako nieznany atrybut).
- **Numer wiersza w błędzie** wskazuje koniec znacznika otwierającego, nie jego początek.
- **Przywracanie stanu początkowego.** „Anuluj” w demonstracji musi ręcznie odtworzyć wartości i stan kontrolek;
  biblioteka powinna dać gotowe „przywróć stan z pliku formularza”.
- **Pole stanu a atrybut w klamrach.** Gdy `visible` jest w pliku nazwą w klamrach, przypisanie
  `f.X.Visible = …` w Go jest po cichu ignorowane. Powinno to być błędem albo ostrzeżeniem.
- **Tabela jest odsyłana w całości** po zmianie w dowolnej komórce. Przy kilku wierszach to bez znaczenia;
  przy setkach trzeba będzie odsyłać pojedyncze wiersze.
- **Błąd w komórce wskazuje się nazwą kolumny jako tekstem** (`SetError(i, "Name", …)`), czego kompilator nie
  sprawdzi; błędy są przypięte do numeru wiersza i giną przy usunięciu wiersza.
- **Wartości z kropką** (`{Selected.Address}`) działają tylko w renderowaniu statycznym, nie w wiązaniu z programem.
- **Własny podgląd PDF** (ADR 0032): jednolity wygląd w każdej przeglądarce, numer czytanej strony i notatki wymagałyby własnego
  rysowania. Do rozważenia tylko jako osobny moduł: strona jako SVG albo obraz z niewidoczną warstwą tekstu do zaznaczania.
- **Pisownia w edytorze gotowego tekstu** (ADR 0027 i 0033; odłożone przez Michała 2026-12-17: „zostaw jak jest, na kiedyś”).
  Edytor przechwytuje każde naciśnięcie klawisza i po każdej zmianie rysuje akapit od nowa, więc Chrome niczego w nim nie
  podkreśla; przycisk pisowni przełącza tylko atrybut. Rozwiązanie: zwykłe litery wstawia przeglądarka, a edytor odczytuje je
  potem do modelu (jak przy metodach wprowadzania, `reread`) i zostawia akapit, którego tekst już się zgadza. Pół dnia do dnia
  pracy i przebieg testów losowych; ryzyko: kursor, Cofnij, pisanie w pogrubieniu i w odnośniku.
  Druga droga (Michał, 2026-12-17, „kiedyś, nie pilne”): własne sprawdzanie słownikiem Hunspell poza przeglądarką
  i własne podkreślanie. Edytor gotowego tekstu sam rysuje akapity, więc podkreślenie byłoby po prostu kolejnym
  oznaczeniem w modelu; ten sam wynik w każdej przeglądarce. Warunki: czytnik plików `.aff`/`.dic` pisany z opisu
  formatu, bez czytania cudzych implementacji; licencja słownika polskiego w `NOTICE`; sprawdzanie po stronie
  serwera (Go) albo słownik wysyłany do strony. Ocena z 2026-12-17: 1–2 tygodnie i więcej.
  Także w zwykłym polu Chrome podkreśla dopiero po edycji albo po wejściu użytkownika do pola, nie od razu po
  włączeniu (2026-12-17). Sprawdzone bez skutku: fokus ze skryptu, powrót fokusu do pola po kliknięciu przycisku
  (u Michała gorzej), pusta edycja `execCommand`. Własne sprawdzanie usunęłoby i tę różnicę.
- ~~**Podgląd pod nazwą publiczną (zgłoszenie STUDIO, 2026-12-22).**~~ Rozstrzygnięte: `Preview.Guarded`, tylko podgląd
  (Michał, 2026-12-22; ADR 0062).
