# 0046 Układ: `layout`, `fixed`, `captions`, `<group as>`; `caption` zamiast `label`

Status: przyjęta [U] · 2026-12-20 · wdrożona 2026-12-20

## Kontekst

Michał (2026-12-20): dziś układ jest wyłącznie dopasowujący. Etykiety w wąskim oknie przechodzą nad pola, `<panels>`
zawija grupy (przy trzech grupach w średnim oknie wychodzi 2 + 1), `<split>` poniżej 48 rem staje się pionowy. Czasem
potrzeba układu niezmiennego jak w Delphi `*.dfm`: dwa panele obok siebie, a gdy się nie mieszczą, przeglądarka daje
pasek przewijania. Michałowi zależy na tym, żeby plik określał, które kontenery stoją obok siebie, a które pod sobą;
współrzędne go nie interesują. Druga potrzeba: programista, któremu kontenery się nie mieszczą albo niepotrzebnie są
widoczne naraz, zmienia jeden atrybut (np. na karty) zamiast przerabiać plik.

Stan przed decyzją: obok siebie stawiały grupy `<panels>` (tylko grupy) i części `<split>`; karty dawały `<tabs>`
z `<tab>`; tytuły w równej kolumnie dawało `<fields>` (z `columns`); poza `<fields>` tytuł stał nad polem. Tekst
nazywający element dla człowieka miał dwie nazwy: `label` (kontrolki z wartością, pozycje, kolumny i inne) i `caption`
(przyciski, grupy, zakładki, menu, pasek narzędzi). `<group>` bez tytułu rysował ramkę, więc nie było przezroczystego
kontenera.

## Decyzja

1. **[U] Bez współrzędnych i wymiarów w pliku** (Michał, 2026-12-20). Układ mówi tylko, co stoi obok czego; reguła
   ADR 0002 („nazwane wartości, nigdy piksele”) i odbiorca tekstowy zostają nienaruszone.
2. **[U] `caption` to jedyna nazwa tekstu, który nazywa element dla człowieka; `label` znika ze słownika całkowicie**
   (Michał, 2026-12-20): kontrolki, `<item>`, `<column>`, węzły drzewa, etapy, macierz, `<history>`, `<progress>`,
   `<viewer>`, `<row>`. Każda kontrolka i każdy kontener może mieć `caption`; nigdzie nie jest wymagany. Stały tekst
   bez edycji (odpowiednik TLabel) to `<note>`.
3. **[U] Układ dzieci to atrybut kontenera `layout`, nie osobny element** (Michał, 2026-12-20, za rekomendacją).
   Wartości:
   - `auto` (domyślna, Michał 2026-12-20): kontrolki stoją pod sobą, kontenery obok siebie, jeśli się mieszczą.
     Kolejne kontrolki tworzą jeden blok pod sobą, kolejne kontenery jeden rząd, który się zawija;
   - `vertical`: wszystkie dzieci pod sobą;
   - `horizontal`: wszystkie dzieci obok siebie;
   - `tabbed`: dzieci to karty; napis karty to `caption` dziecka, pusty, gdy go nie ma. Dzieckiem karty może być
     dowolny element, także pojedyncza kontrolka (np. sama siatka).

   Atrybut przyjmuje każdy kontener, który układa dowolne dzieci: `<form>` i `<group>`. Kontenery o stałej budowie
   (`<split>`, `<grid>`, `<menu>`, `<toolbar>`, `<status>`, `<buttons>`, `<row>`) go nie mają. `layout` nie dziedziczy
   się: dotyczy dzieci swojego kontenera.
4. **[U] `layout` może stać w `var` albo w klamrze** (ADR 0043; Michał, 2026-12-20). Zmiana nie zmienia budowy ani
   kontraktu, tylko sposób pokazania; strona przerysowuje kontener. Przy przejściu na `tabbed` otwiera się karta
   z kursorem, gdy kursor jest w kontenerze, inaczej ostatnio otwarta, a gdy takiej nie było, pierwsza. Kursor zostaje
   na tej samej kontrolce (zdarzenia z ADR 0045 opierają się na kluczu, więc przerysowanie nie daje wyjścia).
5. **[U] Stałość to osobny atrybut `fixed="true|false"`, dziedziczony w dół (tryb „down”, ADR 0034), domyślnie
   `false`** (Michał, 2026-12-20, wariant B zamiast wartości łączonych w `layout`). `<form fixed="true">` daje cały
   formularz jak DFM; kontener niżej może wrócić przez `fixed="false"`. Znaczenie w każdym trybie:

   | tryb | `fixed="true"` | `fixed="false"` |
   |---|---|---|
   | `auto`, `horizontal` | rząd się trzyma, przewijanie w bok | rząd zawija się, gdy dziecko spadłoby poniżej ok. 18 rem |
   | `vertical` i tytuły `beside` | tytuły zostają obok kontrolek | w wąskim oknie tytuły przechodzą nad kontrolki |
   | `tabbed` | pasek kart w jednym wierszu, przewijany | karty w kilku wierszach |
   | `<split>` | zostaje podziałem z granicą | poniżej 48 rem części pod sobą |

   Kolejność „najpierw w dół, potem następna kolumna” (układ gazetowy) odłożona; gdy będzie potrzebna, dojdzie jako
   kolejna wartość `layout`.
6. **[U] Szerokości w rzędzie** (Michał, 2026-12-20): bez `width="fill"` dzieci dzielą szerokość po równo; gdy
   któreś ma `width="fill"`, pozostałe biorą tyle, ile potrzebują, a dzieci z `fill` dzielą resztę. `width="narrow|wide"`
   bez zmian. **[U] 2026-12-21**: dawny atrybut `grow="true"` stał się wartością `width="fill"` (jedna lista wartości
   szerokości wyklucza bezsensowne `width="narrow" grow="true"`); odrzucone `width="auto"` (w CSS i Delphi znaczy
   „tyle, ile treść”), `wide="true"` (myli się z `width="wide"`), `width="max"` i `width="greedy"` (żargon, a kilka
   „zachłannych” dzieli się resztą po równo).
   Z `fixed="true"` żadne dziecko nie schodzi poniżej swojej najmniejszej szerokości.
7. **[U] Miejsce tytułu: `captions="beside|above"`, dziedziczony w dół jak `update`** (Michał, 2026-12-20). Znaczenie
   jest jedno: „tytuły kontrolek od tego miejsca w dół stoją tu”; na kontrolce dotyczy jej samej. Własnego tytułu
   kontenera z ramką (ramka, karta) nie dotyczy. `beside` zamiast `left`, bo w języku pisanym od prawej tytuł stoi po
   prawej. Bez atrybutu: kontrolki jednowierszowe `beside` (tytuły rodzeństwa w jednej równej kolumnie), kontrolki
   szerokie z natury (siatka, drzewo, pole wielowierszowe, notatka, lista kontrolna, pliki, kalendarz…) `above`
   i cały wiersz. Więcej położeń (`right`, wyśrodkowane) nie na v0.1.0.
8. **[U] `<group as="family|area">`, domyślnie `family`** (Michał, 2026-12-20; `frame="true|false"` odrzucone jako
   wyjątek od reguły „znaczenie, nie wygląd”). `family`: elementy należą do siebie; odbiorca HTML rysuje ramkę
   z tytułem w ramce, czytnik ekranu ogłasza grupę. `area`: sam podział miejsca, bez ramki. Zwijanie
   (`collapsible`) działa w obu; przy `area` klika się nagłówek. Czytnik ogłasza grupę, gdy ma tytuł, w obu
   postaciach. W rodzicu z `tabbed` tytuł trafia na kartę niezależnie od `as`.
9. **[P] Tytuł `area` poza kartami stoi jako nagłówek nad zawartością.** Jedno pole złożone z kilku kontrolek pod
   jednym tytułem w kolumnie tytułów to nadal `<row>`.
10. **[U] Znikają `<panels>`, `<tabs>`, `<tab>` i `<fields>`; zostają `<row>` i `<split>`** (Michał, 2026-12-20;
    `<row>`: „zostawmy, może się przyda”). Przekład:
    - `<panels>` → zwykła `<group>` (tryb `auto` stawia grupy obok siebie) albo `<group as="area">`;
    - `<tabs>`/`<tab caption>` → `<group layout="tabbed">` z dziećmi z `caption`; otwartą kartę pamięta i przełącza
      kontener z `tabbed` tym samym mechanizmem co dziś (ADR 0023);
    - `<fields>` → zwykła zawartość kontenera (tytuły `beside` w równej kolumnie); `<fields name="X">` →
      `<group as="area" name="X">`; `<fields columns="2">` → `<group as="area" layout="horizontal">` z dwiema
      grupami `as="area"`. Strata: każda kolumna wyrównuje tytuły osobno.
11. **[U] Odbiorca tekstowy przy `fixed="true"` dopasowuje się do szerokości terminala** (Michał, 2026-12-20,
    wariant A): co się nie mieści, rysuje pod sobą. Terminal nie ma wygodnego przewijania w bok, a rozsypany rysunek
    jest gorszy niż zmieniony układ.
12. **[U] Odcinek pól bez żadnego tytułu nie ma kolumny tytułów** (Michał przez SLOGIC, 2026-12-21). Pole wyszukiwania
    bez `caption` i `<row>` z polami wyboru stały wcięte o odstęp kolumn względem siatki pod nimi. Reguła
    (`arrange.go`, `titled`): pole potrzebuje kolumny, gdy ma tytuł obok siebie, stały niepusty albo zmienny (`var`,
    klamra), także pusty w danej chwili, żeby układ nie skakał w trakcie pracy. Pole z tytułem nad sobą i kontrolka,
    która niesie podpis sama (pole wyboru), kolumny nie potrzebują; ukrycie pola nie ma znaczenia. Odcinek bez
    takiego pola dostaje klasę `sf-untitled` (jedna kolumna) i nie ma pustych komórek tytułu. Odcinek mieszany bez
    zmian: pole bez tytułu stoi w kolumnie kontrolek. Odbiorca tekstowy już tak rysował (szerokość kolumny to
    najdłuższy tytuł). Sam CSS z `:has` odrzucony: działałby tylko w przeglądarce i zostawiał puste tytuły w HTML.
13. **[U] `<form width="full">`: cała szerokość okna** (Michał przez SLOGIC, 2026-12-21: okno listy faktur w programie
    biurkowym zajmowało „raptem 1/3 szerokości”). Trzeci stopień obok domyślnego (44rem) i `wide` (62rem): formularz
    bez limitu, z marginesem 1,5rem po bokach, rośnie z oknem. Rośnie tylko to, co ma z tego pożytek (tabela z kolumną
    `width="fill"`, podział, rząd grup, kalendarz); kolumna pól (`.sf-fields`) zachowuje limit zwykłego formularza (42rem),
    bo pole edycji na całą szerokość szerokiego ekranu trudno czytać. Pasek narzędzi okna i komunikat stają w tej
    samej linii co formularz; pasek aplikacji i tak ma całą szerokość. W oknie modalnym: szerokość okna bez 3rem.
    Limit zależny od treści (np. sam `:has(.sf-grid)`) odrzucony: zmieniałby układ, gdy program pokaże albo ukryje
    tabelę, a nazwa mówi zamiar autora formularza. Odbiorca tekstowy bez zmian (i tak bierze szerokość terminala).

## Skutki

- Zmiana łamiąca dla plików (przed v0.1.0 dopuszczalna, jak ADR 0044): galeria, karta niezgodności, wzorce HTML
  i tekstowe, schemat XSD, kontrakt (`Contract`: zakładka staje się grupą), przykłady slogic (`<fields>`, `<row label>`).
  Sesja SLOGIC dostała plan 2026-12-20.
- Dziedziczenie stanu (ADR 0034: `enabled`, `readonly` w trybie „lock”) obejmuje `<group>` w obu postaciach; lista
  kontenerów w ADR 0034 pkt 1 się skraca.
- Formularze bez `<fields>` zmieniają wygląd: tytuły pól jednowierszowych przechodzą znad pola na bok; kolejne grupy
  na szerokim ekranie stają obok siebie.
- Wdrożenie: jeden krok, jeden commit, z działającym demo.

## Wdrożenie (2026-12-20)

- Kod: `sform/arrange.go` (podział dzieci na odcinki, wspólny dla odbiorcy HTML i tekstowego), `<group>` w `group.go`
  (z `as`, kartami i hakami `tabBody`/`tabBodyText` w rejestrze), flagi `region` (grupa) i `compound` (`<row>`).
  Usunięte `panels.go`, `tabs.go`, `fields.go`; arkusz kart (`tabs.css`, `tabs.js`) przeszedł do grupy.
- W Go także `Item.Label` i `TreeNode.Label` są teraz `Caption` (jedna nazwa, pkt 2).
- Grupa zapamiętuje dziecko, w którym stoi kursor (`SetFocus`, `focus`), także gdy nie jest kartami; po zmianie
  `layout` na `tabbed` otwiera się więc karta z kursorem (pkt 4).
- **[P] Odstępstwa na razie:** `fixed="true"` nie zmienia jeszcze paska kart na stronie (napisy zawijają się jak bez
  niego); karta z pojedynczą kontrolką pokazuje jej tytuł dwa razy (na karcie i przy polu). Odbiorca tekstowy dzieli
  rząd na kolumny po co najmniej 18 rem bez względu na `width="fill"`.
