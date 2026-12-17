# 0035 Odbiorca tekstowy: formularz w znakach ASCII albo Unicode

Status: kierunek przyjęty (Michał, 2026-12-17: „to samo źródło, inne wyjście; obie wersje, ASCII i Unicode”; „układ
responsywny jak w HTML”), szczegóły [P]

## Kontekst

Użytkownik końcowy ma móc skopiować formularz albo jego część do schowka jako tekst (mail, zgłoszenie, terminal). Najpierw
potrzebny jest odbiorca, który rysuje formularz znakami: na razie jako statyczny obraz, bez działania. Format zakłada wymienialnego
odbiorcę (ADR 0002), więc to drugi odbiorca obok HTML, a nie eksport z HTML.

## Decyzja

1. **[U] Drugi odbiorca z tego samego źródła.** Odbiorca tekstowy pyta o stan tym samym interfejsem co odbiorca HTML (`state`):
   plik z wartościami od programu daje statyczny obraz, a działające okno (etap 4) obraz tego, co użytkownik wpisał. Wartość,
   stan i błąd kontrolki zbiera jedna funkcja wspólna dla obu odbiorców.
2. **[U] Dwa zestawy znaków, jedna tabela.** Kontrolka prosi o znak według znaczenia („pole zaznaczone”, „róg ramki”), a tabela
   podaje go w ASCII albo w Unicode. Nie ma dwóch odbiorców ani równoległej logiki. „ASCII” dotyczy ramek i znaczników; tekst
   z formularza i od użytkownika zostaje bez zmian (polskie litery też). Ikony: w ASCII pomijane, w Unicode tylko te, które mają
   sensowny zamiennik (etap 2).
3. **[U] Układ responsywny jak strona.** Szerokość to szerokość całego wyniku w znakach (`TextOptions.Width`; gdy jej nie podano,
   80). Bloki rysuje się od najbardziej wewnętrznych: element dostaje dostępną szerokość i oddaje prostokąt wierszy, a kontener
   składa prostokąty dzieci pod sobą albo obok siebie. Panele stoją obok siebie, gdy każdy dostanie co najmniej najmniejszą
   szerokość kolumny (ta sama liczba co w arkuszu: 18rem), inaczej jeden pod drugim; siatka pól ma kolumnę etykiet szerokości
   najdłuższej etykiety, a przy wąskim wyniku (poniżej 34rem, jak w arkuszu) etykiety idą nad pola. Wiersz (`row`) przenosi
   komórki, które się nie mieszczą, do następnej linii.
4. **[P] Przeliczenie rem na znaki:** 1rem to 2 znaki pisma o stałej szerokości (znak ma ok. 0,5–0,6 em). Liczby układu, które
   zna arkusz, są zapisane raz w Go (`layout.go`), a test pilnuje, że arkusz ma te same.
5. **[P] Rdzeń nie zna elementów** (`text.go`, jak `html.go`; `TestCoreNamesNoElement`). Element rysuje się sam przez zaczep
   `text`; kontrolka z wartością daje tylko zaczep `textInput` (samo pole), a etykietę, podpowiedź i błąd dokłada rdzeń, jak
   w HTML. Element bez zaczepu: kontener rysuje dzieci pod sobą, kontrolka pokazuje wartość jako tekst w ramce pola (etap 1);
   od etapu 2 test wymaga zaczepu od każdego elementu.
6. **[P] Znaki** (ASCII / Unicode):

   | Znaczenie | ASCII | Unicode |
   |---|---|---|
   | pole tekstowe | `[Kaniula 18G_______]`, puste `[__________]` | `▕Kaniula 18G       ▏` |
   | liczba | `[_______120] szt.` (do prawej) | `▕       120▏ szt.` |
   | lista rozwijana | `[Wyrób      v]` | `▕Wyrób      ▾▏` |
   | wybór jednego | `(*) Mała  ( ) Duża` | `◉ Mała  ○ Duża` |
   | pole wyboru | `[x] Pilne`, `[ ] Pilne` | `☑ Pilne`, `☐ Pilne` |
   | suwak | `0 |----O-----| 10  4` | `0 ├────●─────┤ 10  4` |
   | przycisk | `[ Zamknij ]`, domyślny `[[ Zapisz ]]` | `⟨ Zamknij ⟩`, domyślny `⟪ Zapisz ⟫` |
   | ramka grupy | `+- Partia ----+` | `┌─ Partia ────┐` |
   | błąd, wymagane | `! Wypełnij to pole`, `Nazwa *` | `⚠ Wypełnij to pole`, `Nazwa *` |

7. **[P] Stany bez koloru.** Tylko do odczytu: sama wartość, bez ramki pola (stan jest po to, żeby czytać). Wyłączone: ramka
   z kropek w ASCII (`[nieaktywne........]`, `[. Zapisz .]`) i przerywana w Unicode (`┆nieaktywne┆`,
   `┆ Zapisz ┆`). Pola wyboru i wyboru jednego wyłączone: `{x}`, `{ }`, `{*}` w ASCII oraz `⊠`, `⬚`, `◎`, `◌` w Unicode;
   „tylko do odczytu” wygląda przy nich jak wyłączone, tak jak na stronie. **[U] Kontener** wyłączony albo tylko do odczytu
   (własnym atrybutem albo przez kontener wyżej) ma ramkę przerywaną (`┄ ┆`, w ASCII kropki `.` i `:`) i znacznik stanu po prawej
   w górnej krawędzi, naprzeciw podpisu: `[off]` albo `[RO]`; wyłączenie wygrywa (Michał, 2026-12-17). Zwinięta grupa ma znacznik
   za podpisem. Kolory ANSI tylko
   jako opcja polecenia w terminalu (etap 3), nigdy w schowku ani w pliku: to sekwencje sterujące, które poza terminalem są
   śmieciami w tekście.
8. **[U] Jeden tryb: kształt jak przy pustym formularzu, przypisy pod nim** (Michał, 2026-12-17; zastępuje dwa tryby „kształt”
   i „całość”). Wpisany tekst nie powiększa formularza. Wartość, która nie mieści się w polu (także w polu na kilka wierszy
   i w polu tylko do odczytu), kończy się wielokropkiem z numerem (`...[1]`, w Unicode `…[1]`), a pełny tekst stoi pod formularzem:
   `[1] Zamówienie > Dodatkowe > Uwagi:` i niżej wartość w cudzysłowie, z wcięciem i z podziałem wierszy z pola. Ścieżka to
   podpisy widoczne dla użytkownika (tytuł formularza, podpisy kontenerów, etykieta pola; kontener bez podpisu pominięty, pole
   bez etykiety nazwą), wersja „a” (Michał, 2026-12-17: „napisy zrozumiałe”). Przypis dostają tylko wartości (od użytkownika albo
   programu), nie hasło; podpisy i etykiety z pliku są ucinane bez przypisu (ucięcie zbyt długich etykiet: odłożone).
9. **[P] Statyczny obraz pokazuje otwartą zakładkę** i zwinięte grupy jako sam nagłówek; kopia całego formularza bierze wszystkie
   zakładki po kolei (etap 2 i 4).
10. **[P] Kopiowanie** (etap 4): atrybut `copyable="true"` na `form`, `group` i `tab`, niedziedziczony. Ikona stoi po prawej
    w górnej ramce grupy (naprzeciw tytułu), a dla formularza w nagłówku okna. Tekst składa serwer z bieżącymi wartościami
    strony; strona oddaje go do schowka jeszcze w kliknięciu (`ClipboardItem` z obietnicą), a bez dostępu do schowka (zwykłe
    `http` spoza tego komputera) pokazuje tekst zaznaczony do skopiowania. Szerokość kopii to szerokość bloku na ekranie
    przeliczona na znaki, najwyżej 120.

## Etapy

| Etap | Zakres |
|---|---|
| 1 | rdzeń (bloki, ramki, szerokość znaków), tabela znaków, `form`, `group`, `fields`, `panels`, `row`, `buttons`, `button`, `edit`, `number`, `check`, `choice`, `note`; `Form.Text`; wzorce w obu zestawach |
| 2 | pozostałe elementy (tabela, zakładki, drzewo, lista kontrolna, macierz, pliki, kalendarz…); zaczep wymagany od każdego elementu; **wykonany 2026-12-17** (pkt 11) |
| 3 | `/play/`: podgląd HTML, ASCII i Unicode z szerokością; `sform text`; kolory ANSI w terminalu; **wykonany 2026-12-17** (pkt 12) |
| 4 | żywe okno i jego część, `copyable`, schowek; **wykonany 2026-12-17** (pkt 13) |

## Konsekwencje

- Każdy nowy element dostaje zaczep tekstowy i przykład we wzorcach tekstowych.
- Szerokość znaków liczy własna krótka lista zakresów (znaki łączące 0, szerokie znaki wschodnioazjatyckie i emoji 2), bez
  tabel Unicode w repozytorium; to przybliżenie, wystarczające dla tekstu formularzy.
- Wzorce tekstowe (`sform/testdata/text/`) zmienia `go test ./sform -update`, jak wzorce HTML.

## 11. Etap 2: rysunki pozostałych elementów [P] (2026-12-17)

Każdy element z treści formularza albo kontrolka ma zaczep (`TestTextDrawsEveryElement`, TXT-007). Rysunek bierze ten sam
stan co strona; gdzie oba odbiorcy potrzebowali tego samego wyliczenia, jest ono jedną funkcją (`lookupShown`, `readControl`,
`groupOpen`). Ustalenia rysunku:

- **siatka** (`grid`, rdzeń): tabela, drzewo, macierz i kalendarz. Kolumna ma szerokość treści; gdy całość się nie mieści,
  zwęża się najszersza. Liczby do prawej. W tabeli wartość ucięta ma przypis ze ścieżką „podpis tabeli › numer wiersza ›
  kolumna”; pod tabelą zakres wierszy strony („1–6 z 16”), gdy stron jest więcej;
- **tabela**: kolumny w kolejności użytkownika, bez ukrytych; tak/nie jako znacznik pola zaznaczenia;
- **drzewo**: gałęzie `├─ └─ │` (ASCII `+- `` `- `` |`), znacznik zwinięcia jak w zwijanej grupie, dzieci zwiniętego węzła
  nie ma;
- **kalendarz**: tytuł z miesiącem, siedem równych kolumn; w dniu numer i pierwszy zapis, „+n” przy kolejnych, a gdy zapis
  się nie mieści, gwiazdka po numerze;
- **zakładki**: pasek nazw, otwarta w nawiasach `⟦ ⟧` (ASCII `[ ]`), pod nim ramka z treścią tylko otwartej zakładki;
  zakładka wyłączona albo tylko do odczytu ma ramkę przerywaną i znacznik jak grupa (pkt 7);
- **etapy**: w wierszu, oddzielone znakiem ścieżki; bieżący w nawiasach, zakończony z ptaszkiem (Unicode), pominięty
  w tyldach;
- **lista kontrolna**: pytanie, pod nim odpowiedzi jako przełączniki w wierszu, komentarz z przypisem, licznik odpowiedzi;
- **macierz**: siatka z nazwami obu skal, w polu przełącznik i poziom, pod siatką słowny opis wyboru;
- **lista do ułożenia** i **dwa panele**: ramki z pozycjami, wybrane ponumerowane, gdy kolejność ma znaczenie; dwa panele
  obok siebie, gdy się mieszczą, o równej wysokości;
- **pliki**, **podgląd pliku**, **podpis**, **historia**, **postęp**, **data**, **wyszukiwanie**: nazwy i rozmiary plików,
  ramka z nazwą pliku zamiast treści, znaczenie podpisu z osobą i datą albo przycisk, wpisy od najnowszego w dniach, pasek
  z procentem, pole ze znacznikiem kalendarza (zegara) albo listy.

Napisy biblioteki („Brak plików”, „Podpisz”) są w języku okna; `TextOptions.Lang` daje go obrazowi z pliku. Zegar biblioteki
(`clock`) jest jeden dla podglądu, kalendarza, historii i podpisu, żeby wzorce tekstowe mogły użyć stałej chwili. Wzorce
obejmują całą galerię z danymi podglądu (`/play/`): 31 przykładów × 80 i 48 znaków × ASCII i Unicode.

## 12. Etap 3: podgląd, polecenie i kolory [P] (2026-12-17)

- **Okno jako tekst**: `Runtime.Text` (z procedury albo poza zdarzeniem) i adres `text?width=N&unicode=1` w obsłudze okna.
  Adres działa jak strona formularza: tylko dla tej maszyny, bez żetonu (niczego nie zmienia, a cudza strona nie odczyta
  odpowiedzi), w kolejce zdarzeń okna; szerokość z adresu najwyżej 400 znaków. Kolorów tu nie ma.
- **`/play/`**: wybór „Widok”: HTML, Tekst ASCII, Tekst Unicode. Widok tekstowy pokazuje ten sam działający formularz (z galerii
  albo z programu) w ramce w tle, więc to, co wpisano w HTML, widać po przełączeniu. Szerokość domyślnie idzie za szerokością
  podglądu (zmierzona szerokość znaku pisma o stałej szerokości), także przy przeciąganiu rozdzielacza; pole „Znaków” ją ustala.
- **`sform text`** rysuje plik z wartościami z JSON (jak `render`): `-width` (domyślnie `$COLUMNS`, inaczej 80), `-unicode`,
  `-lang`, `-color`.
- **Kolory ANSI** (`TextOptions.Color`): tytuł formularza, podpisy kontenerów, nagłówki przypisów i przycisk domyślny pogrubione;
  błędy czerwone; wyłączone pola, przyciski i znaczniki `[off]`/`[RO]` przygaszone. Wyróżnienie to niewidoczny znacznik
  (znaki U+FDD0–FDD3, zarezerwowane przez Unicode do użytku wewnętrznego) o zerowej szerokości, więc nie zmienia układu; na
  końcu staje się kodem ANSI albo znika. Wiersz z otwartym wyróżnieniem (ucięty napis) kończy się powrotem do zwykłego pisma.

## 13. Etap 4: kopiowanie do schowka [P] (2026-12-17)

- **`copyable="true"`** na `form`, `group` i `tab` (niedziedziczony, jak w pkt 10). Przycisk z ikoną `copy` (jest w zestawie
  ikon) stoi po prawej w górnej krawędzi kontenera; przy formularzu w prawym górnym rogu, obok tytułu; w zwijanej grupie
  w jej nagłówku, a kliknięcie go nie zwija grupy. Podpis dla czytnika ekranu: „Kopiuj jako tekst: <podpis kontenera>”.
  Przycisk jest tylko w żywym oknie (`Form.Page` bez programu go nie ma).
- **Zdarzenie `copy`** idzie zwykłą kolejką zdarzeń, z wartościami strony: program przyjmuje je jak przy każdym zdarzeniu
  (także procedury zmian), a odpowiedź ma pole `text` z tekstem kontenera, złożonym jeszcze pod blokadą okna. Kontener bez
  `copyable` albo niewidoczny daje pusty tekst.
- **Tekst**: sam kontener tak, jak stoi w formularzu (grupa z ramką i podpisem, zakładka jako ramka z jej podpisem), pod nim
  przypisy; cały formularz z tytułem i wszystkimi zakładkami po kolei (pkt 9). **[U] Unicode** zawsze, bez kolorów (Michał,
  2026-12-17: „kopia w Unicode zostaje, potwierdzam”): kopia
  trafia do poczty, zgłoszeń i edytorów, które znaki ramek pokazują, a ASCII byłoby gorsze dla wszystkich. Szerokość to
  szerokość kontenera na ekranie w znakach (1rem = 2 znaki, pkt 4), najwyżej 120.
- **Schowek**: strona woła `navigator.clipboard.write` z `ClipboardItem`, którego treść jest obietnicą odpowiedzi, jeszcze
  w kliknięciu (przeglądarka pozwala pisać do schowka tylko w odpowiedzi na gest użytkownika); bez `ClipboardItem`
  `writeText` po odpowiedzi. Udana kopia: przycisk na chwilę w kolorze akcentu i komunikat „Skopiowano” w pasku stanu. Bez
  dostępu do schowka (np. zwykłe `http` z innej maszyny) okienko z zaznaczonym tekstem i podpowiedzią skrótu.

## 14. Zakładki w kopii i wyłączony kontener (2026-12-17)

- **[U] Która zakładka była otwarta** (Michał, 2026-12-17: „na samym początku wypisać w poziomie te zakładki i jedną
  otoczyć”): kopia całego formularza ma najpierw jeden pasek zakładek, otwarta w nawiasach `⟦ ⟧` jak w zwykłym obrazie, a pod
  nim każdą zakładkę we własnej ramce z jej nazwą w górnej krawędzi.
- **[P] Wyłączona zakładka w tekście**: w pasku za nazwą ten sam znacznik co przy ramce kontenera, `Kontakt [off]` (albo
  `[RO]`). Tylda odpada, bo znaczy już pominięty etap (`<stages>`).
- **[P] Wyłączony kontener w HTML**: podpis grupy i nazwa zakładki przygaszone (`data-sf-off`, kolor `--sf-off`), jak podpis
  `TGroupBox` w Delphi; wyłączoną zakładkę dalej da się otworzyć, bo zawartość wolno oglądać (w VCL `TTabSheet.Enabled`
  wyłącza kontrolki, a zakładkę da się wybrać; przygaszenie nazwy zależy tam od stylu). Stan przychodzi razem z łatką ukrycia
  kontenera, więc zmienia się od razu, gdy program przełączy `enabled`, także przez kontener wyżej.
