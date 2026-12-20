# 0048 Narzędzia pola: `tools="copy clear"`

Status: przyjęta [U] · 2026-12-20

## Kontekst

Michał chce pola tekstowego z przyciskami „wyczyść” i „kopiuj do schowka”, obsługiwanymi przez bibliotekę, bez
kodu w programie. Rozważone (2026-12-20): nowy element `<editbutton>` (odrzucony: element to rodzaj kontrolki,
atrybut to opcja, a pole z przyciskiem jest dalej polem tekstowym), dwa atrybuty logiczne `copyvalue`/`clearable`,
jeden atrybut z listą, osobna składnia ustawień globalnych i przyciski zawsze, bez atrybutu (zmieniłyby wygląd
wszystkich formularzy; nowe opcje są opt-in). Michał wolał jeden atrybut z listą, czytelny i pisany raz dla całego
formularza. `buttons` nazywa wygląd, a `actions` zderza się z czynnościami standardowymi programu (ADR 0041:
`type`, metoda `Action`, zdarzenie `"action"` w ADR 0047), które wykonuje program, a nie biblioteka.

## Decyzja

1. **[U] Atrybut `tools` z listą słów rozdzielonych spacjami** (Michał, 2026-12-20). Na start `copy` i `clear`;
   każde słowo najwyżej raz, inne słowo to `sform.bad-value`. Pusta lista wyłącza narzędzia. Lista to nowy rodzaj
   wartości atrybutu (w słowniku typ `names`, w XSD `xs:list`), ten sam, który miał już `var`.
2. **[U] Dziedziczony w dół (ADR 0034, `down`)**: przyjmuje go `<edit>`, każdy kontener i `<form>`; obowiązuje
   najbliższa wartość, a lista podana niżej zastępuje wyższą w całości. Wystarczy `<form tools="copy clear">`,
   wyjątek to `tools=""` albo krótsza lista na grupie albo polu. `copyable` kontenera (ADR 0035) zostaje i znaczy
   dalej „kopiuj tę część jako tekst”.
3. **[U] Czynności wykonuje biblioteka.** `copy` kopiuje całą wartość pola do schowka bez zaznaczania i niczego
   nie wysyła do programu; bez schowka (np. `http` z innej maszyny) zaznacza wartość do skopiowania skrótem.
   `clear` opróżnia pole jak użytkownik, który skasował tekst: program dostaje zwykłą zmianę, `onchange` działa
   jak zawsze, a kursor zostaje w polu. Program w Go ani slogic nie potrzebują niczego nowego.
4. **[U] Kiedy pole dostaje narzędzia:** wyłączone żadnego; tylko do odczytu tylko `copy`; hasło (`secret`)
   żadnego, bo strona nie zna jego wartości; pole z formatowaniem (`format="markdown"`) ma własny pasek i na razie
   ich nie dostaje. Na start tylko `<edit>`; `number`, `date` i inne pola dostaną ten sam atrybut, gdy będą
   potrzebne.
5. **[P] Wygląd w odbiorcy HTML** (plik o nim nie mówi): ikony wewnątrz pola przy prawej krawędzi, widoczne przy
   wskazaniu myszą albo fokusie (na ekranie dotykowym przy fokusie); pole ma na nie miejsce od początku, więc tekst
   się nie przesuwa; przy pustej wartości ich nie widać. Ikony ze znaczeń `copy` i `delete` (kosz; ADR 0018): krzyżyk `cancel` kojarzy się z zamykaniem (Michał, 2026-12-20). Ikony są o ok. 1,5 px mniejsze od zwykłych i stoją ciasno obok siebie; przy polu jednowierszowym na środku wysokości. Klasy CSS mają przedrostek `sf-field-tool`, bo `sf-tool` należy do paska narzędzi (ADR 0038).
   Odbiorca tekstowy ich nie rysuje.
6. **[P] Przyciski nie są przystankami klawisza Tab**: przechodzenie między polami zostaje takie samo, a z
   klawiatury to samo daje zaznaczenie i skrót. Czytnik ekranu dochodzi do nich swoją nawigacją (mają
   `aria-label`).

## Skutki

`sform/tools.go`, `assets/tools.css`, `assets/tools.js`; nowy rodzaj atrybutu `kindList` w parserze i słowniku;
wymaganie CTL-051; przykład w galerii `10-edit`.
