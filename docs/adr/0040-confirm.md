# 0040 Pytanie przed czynnością: `confirm` i `confirmdelete`

Status: przyjęta [U] · 2026-12-18

## Kontekst

Przy przeglądzie ADR 0014 pkt 6 (lista plików usuwa bez pytania) Michał zapytał, czy zamiast procedury programu
(`ondelete` jak w tabeli) nie wystarczy atrybut: „chodzi o to, żeby rzeczy popularne uprościć”. Pytanie
„Na pewno?” przed czynnością to częsta potrzeba, która nie wymaga logiki: zamiar zapisany w pliku zastępuje kod
w programie, w Go i w języku skryptowym (slogic, ADR 0036 pkt 15).

## Decyzja

1. **[U] Atrybut z tekstem pytania, opt-in** (Michał, 2026-12-18). Nazwa mówi, przed którą czynnością pytać:
   - `confirm="…"` na tym, co się klika: `<button>`, `<menuitem>`, `<tool>`; pytanie pada przed hakiem `press`
     (przycisk przełączany), `onclick` i zamknięciem okna przez `result`;
   - `confirmdelete="…"` na kontrolkach, które usuwają część swojej wartości: `<files>` (plik) i `<grid>` (wiersz;
     tylko z `deletable="true"`). Atrybut jest przypięty do całej kontrolki, więc nazwa musi mówić, przy której
     czynności pytać (lista plików także dodaje).
2. **[U] Wartość to tekst pytania** (`confirmdelete="Usunąć ten plik?"`), a nie `"true"` z ogólnym „Czy na pewno?”:
   konkretne pytanie się czyta, ogólne zatwierdza się odruchowo. Tekst w klamrach pochodzi od programu, jak każdy
   podpis (np. nazwa usuwanego wiersza).
3. **[U] Odpowiedzi „Tak” i „Nie” z języka programu, domyślne „Nie”**, żeby Enter nie potwierdzał odruchowo. Okno to
   `Ask` (ADR 0022), nie okno przeglądarki. Pyta biblioteka, zanim zawoła cokolwiek z programu.
4. **[U] Bez `App`** (podgląd w /play, samo `Bind`) okna modalnego nie ma: czynność idzie bez pytania, jak bez
   atrybutu.
5. **[P] Pytanie o niezatwierdzony, nowy wiersz tabeli nie pada**: znika bez pytania, jak dotąd bez `ondelete`.
6. **[U] „Nie pokazuj więcej tego komunikatu”: `confirmskip="true"`, opt-in** (Michał przez SLOGIC, 2026-12-21; nazwę
   wybrała Claude). Atrybut stoi obok `confirm`/`confirmdelete` na tych samych elementach i mówi zamiar: użytkownik
   może pominąć to pytanie na przyszłość. Bez pytania jest błędem (`conflict`). Okno `Ask` dostaje pole wyboru
   z tekstem z języka programu. Nazwa `skippable` odrzucona: na przycisku czytałaby się jak „przycisk do pominięcia”.
7. **[U] Pamiętana jest tylko zgoda.** Zaznaczone pole i „Tak” znaczą, że czynność idzie odtąd bez pytania;
   „Nie” niczego nie zapisuje, także z zaznaczonym polem.
8. **[P] Klucz pytania: formularz, nazwa elementu, rodzaj pytania (`confirm`/`confirmdelete`) i zapis pytania w pliku.**
   Tekst w klamrach to nazwa pola programu, więc zgoda nie zależy od tego, co program wstawia (np. nazwy wiersza);
   zmiana stałego tekstu w pliku to inne pytanie i pada od nowa. Element bez nazwy stoi pod pustą nazwą, więc dwa
   takie z tym samym pytaniem w jednym formularzu dzielą zgodę (to to samo pytanie).
9. **[P] Pamięć: ustawienia aplikacji właściciela** (`App.Settings`, ten sam wpis `~app` co styl, ADR 0052), czyli
   na użytkownika, także po ponownym uruchomieniu. Bez `App.Settings` zgoda żyje tyle co program, jak wybrany styl
   i układ tabel (ADR 0012 pkt 18): pole pokazuje się zawsze, gdy plik na nie pozwala.
10. **[P] Powrót pytań: czynność standardowa `type="askagain"`** (ADR 0041) na przycisku, pozycji menu albo przycisku
    paska oraz `App.AskAgain(owner)` i `Window.AskAgain()` w Go. Tę czynność wykonuje sama biblioteka: program nie
    dostaje jej w `Action` i nie potrzebuje tej metody, gdy plik nie używa innych czynności. Przywraca wszystkie
    pominięte pytania właściciela naraz.
11. **[U] Bez `App`** (podgląd, samo `Bind`, odbiorca tekstowy formularza) pytania nie ma, więc i pola; `askagain`
    nic nie robi.
12. **[U] Wybrane odpowiedzi** (Michał przez SLOGIC, 2026-12-21; zapis wybrała Claude). `confirmanswers="yesno|okcancel"`
    wybiera parę z języka programu: `yesno` (domyślna, „Tak”/„Nie”) albo `okcancel` („OK”/„Anuluj”). `confirmyes="…"`
    i `confirmno="…"` podają własny tekst zgody i odmowy, każdy osobno i także w klamrach, np. `confirmyes="Usuń
    tabelę"` przy domyślnym „Nie”. Nazwy z rodziny `confirm…`, bo `type` to na przycisku czynność standardowa
    (ADR 0041); lista słów `buttons="Usuń Anuluj"` odrzucona, bo nie udźwignie tekstu ze spacją, a z dwoma atrybutami
    osobna wartość `custom` jest zbędna. Opcje pytania bez `confirm`/`confirmdelete` są błędem, tak samo dwa
    jednakowe stałe teksty (odpowiedź to tekst przycisku).
13. **[U] Domyślna zostaje odmowa** (pkt 3), bez względu na teksty: Enter nie potwierdza. `confirmskip` zapamiętuje
    tylko zgodę.
14. **[P] Odpowiedzi podane w pliku należą do klucza zgody** (pkt 8): zmiana ich stałego tekstu pyta od nowa, jak
    zmiana pytania. Dochodzą do klucza tylko wtedy, gdy plik je podaje, więc zgody sprzed tego punktu zostają ważne.
15. **[U] Pytanie zadane przez program: `Window.Confirm(Question) bool`** (Michał przez SLOGIC, 2026-12-21: wyrażenie
    `ask` w slogic jako lustro `confirm`). `Question` ma pola `Text`, `Answers` (`yesno`/`okcancel`), `Yes`, `No`
    i `Skip`; te same reguły co atrybuty: odmowa domyślna, pamiętana tylko zgoda, pytanie z zapamiętaną zgodą daje
    `true` bez okna, bez `App` też `true`. Klucz zgody (`Skip`) podaje wywołujący, bo tylko on wie, co jest stałą
    częścią pytania (slogic: nazwa okna i tekst pytania ze skryptu bez wstawionych wartości); biblioteka trzyma go
    przy właścicielu obok zgód z plików, pod osobnym przedrostkiem, więc się z nimi nie miesza, a `askagain`
    przywraca oba rodzaje. Struktura zamiast parametrów, bo pól opcjonalnych jest kilka i mogą dojść następne.
16. **[U] `askagain` mówi, co zrobił** (Michał przez SLOGIC, 2026-12-21): po przywróceniu pytań okno z „OK”
    i zdaniem „Pominięte pytania znów będą zadawane.” Lżejszej formy (dymek) biblioteka nie ma, a pasek stanu jest
    tylko w niektórych oknach. `App.AskAgain` i `Window.AskAgain` w Go nic nie pokazują: program mówi sam.
17. **[P] Fokus na przycisku domyślnym od otwarcia okna** (zgłoszenie SLOGIC, 2026-12-21): Enter zaraz po pokazaniu
    pytania nic nie robił, bo strona nie miała fokusu. Okno pytania ma `focus="A1"` (domyślna odpowiedź), więc
    Enter od razu znaczy odmowę, jak w pkt 3; okno powodu ma fokus w polu powodu.
18. **[U] „Nie pokazuj więcej” w stopce pod przyciskami** (Michał przez SLOGIC, 2026-12-21: tekst „trochę mniejszy
    i na wysokości przycisków, albo pod poziomą kreską pod przyciskami jako osobny opcjonalny element”; wariant
    wybrała sesja SFORM). Pole stoi za przyciskami, w pasku oddzielonym kreską od początku tekstu pytania do prawej
    krawędzi ostatniego przycisku (Michał, 2026-12-21: kreska krótsza niż karta), mniejszym i przygaszonym tekstem, jak pole weryfikacji w oknie zadań Windows. Wariant „w wierszu przycisków”
    odrzucony, bo w wąskim oknie albo przy długich `confirmyes`/`confirmno` zabierałby przyciskom miejsce albo
    zawijał się nad nimi. Tab dochodzi do pola po przyciskach.

19. **[U] Rodzaj, tytuł i jeden do trzech przycisków** (Michał przez SLOGIC, 2026-12-23: wariant „para message + ask”;
    kształt API wybrała sesja SFORM **[P]**). `Question` dostaje `Title` (tytuł okna, pusty: brak), `Kind`
    (`info`, `warning`, `error`, `question`: kolor z motywu przez znaczenie notatki i rysunek rodzaju z zestawu ikon;
    pusty albo nieznany nic nie zmienia; zmienione w pkt 21) i `Cancel` (własny tekst anulowania). `Answers` ma też `ok` (jeden przycisk,
    tekst w `Yes`) i `yesnocancel`. Nowa metoda `Window.Choose(Question) Reply` zwraca `ReplyYes`, `ReplyNo` albo
    `ReplyCancel`; `Confirm` zostaje i pokazuje tylko dwie pary. Przycisk bezpieczny stoi ostatni, jest domyślny
    (Enter) i to on odpowiada na Esc: odmowa przy dwóch, anulowanie przy trzech, OK przy komunikacie; porzucone
    okno daje to samo. „Nie pokazuj więcej” działa przy każdym zestawie: zapamiętana zgoda (`Yes`/OK) to `ReplyYes`
    bez okna. Esc naciska teraz przycisk domyślny także w `Window.Ask` i w pytaniu przed czynnością z pliku
    (wcześniej nie robił nic); to zawsze bezpieczna odpowiedź. Poza zakresem: więcej niż trzy przyciski i komunikat
    niemodalny.
20. **[U] Nazwa usuwanego pliku pod pytaniem** (Michał, 2026-12-23: „czy nie warto, aby podczas usuwania
    w komunikacie była informacja, o jaki plik chodzi?”; wybrał wariant „zawsze, w osobnym wierszu pod pytaniem”).
    `confirmdelete` na `<files>` pokazuje pod tekstem pytania pogrubioną nazwę klikniętego pliku. Program jej nie
    poda, bo pytanie pada, zanim cokolwiek dostanie, a tekst w klamrach to pole programu, nie usuwany plik. Autor
    pliku niczego nie dopisuje, więc nazwę mają też istniejące formularze. Klucz zgody `confirmskip` (pkt 8) od
    nazwy nie zależy: zgoda dotyczy listy, nie pliku. Odrzucone: znacznik w tekście (`{.}`), bo klamry zawsze znaczą
    pole programu; zostawienie bez nazwy. Tabela (`<grid>`) bez zmian: jej wiersz nie ma jednej nazwy, a program
    może ją wstawić w klamrach (pytanie pyta o bieżący wiersz).
21. **[U] Każde okno pytania ma rysunek rodzaju** (Michał, 2026-12-23: „czy okienko pytania ma ikonę? albo inną
    znaczącą? chciałbym, żeby miało. W standardzie”; przydział rodzajów wybrała Claude **[P]**). `confirm` z pliku
    to pytanie (`question`, znak zapytania), `confirmdelete` to ostrzeżenie (`warning`, trójkąt), bo usunięcia nie
    cofa nic w formularzu. Pusty albo nieznany `Kind` w `Question`, `Window.Ask` i pytanie kreatora o porzucenie
    wpisanego: komunikat z jednym przyciskiem to informacja (`info`), inne okno to pytanie. Okno `askagain` to
    informacja. Zmienia pkt 19 („pusty albo nieznany nic nie zmienia”). Okno powodu (`AskReason`) bez zmian:
    to osobny formularz z polem.
22. **[U] Przyciski okna pytania mają ikony według roli odpowiedzi** (Michał, 2026-12-23, razem z ADR 0041 pkt 7;
    przydział wybrała Claude **[P]**). Zgoda: znaczek zatwierdzenia, przy `confirmdelete` kosz; odmowa krzyżyk;
    anulowanie przy trzech odpowiedziach strzałka „wróć” (`undo`), żeby nie stały dwa krzyżyki; „OK” komunikatu
    znaczek zatwierdzenia. Rolę zna biblioteka, więc ikona nie zależy od tekstu ani języka (także przy
    `confirmyes="Usuń dowód"`). `Window.Ask` z własnymi odpowiedziami ról nie zna: ikonę ma tylko samo „OK”.
23. **[U] Kopiowanie treści okna pytania** (Michał, 2026-12-23: „każdy komunikat mógłby mieć mały przycisk w górnym
    prawym rogu pozwalający na skopiowanie jego treści do schowka … można użyć naszego kopiowania … do wersji
    ASCII/Unicode”; wariant „w każdym oknie”). Okno pytania ma `copyable="true"` (ADR 0035 pkt 10): przycisk
    w prawym górnym rogu kopiuje tytuł, pytanie, nazwę pliku i teksty przycisków jako tekst, jak Ctrl+C w oknie
    komunikatu Windows. Ukryte pole „Nie pokazuj więcej” do kopii nie trafia.
24. **[U] Jedno wywołanie pytania w programie: `Window.Ask(Question) Response`** (Michał, 2026-12-23: „nie podoba mi
    się, że programista musi znać wiele funkcji aby zadać pytanie w kodzie … to powinna być jedna komenda
    z opcjami”; potwierdzone „tak” na propozycję). Zastępuje `Window.Ask(tekst, odpowiedzi…)`, `Window.Confirm`
    (pkt 15), `Window.Choose` (pkt 19) i `Window.AskReason` (ADR 0022 pkt 6); te znikają, bo biblioteka nie ma
    jeszcze wydania. Wygląd i okno zostają (formularz pytania, okno powodu jako osobny formularz z polem). Opcje
    w `Question`: zestaw `Answers` z własnymi `Yes`, `No`, `Cancel`; własne odpowiedzi `Choices` (do czterech,
    w podanej kolejności); pole powodu `Reason`; `Title`, `Kind`, `Skip` jak dotąd. Wynik `Response`: `Reply`
    (zgoda, odmowa, anulowanie), `Choice` (tekst wybranej odpowiedzi przy `Choices`), `Reason`. **[P]** Szczegóły
    wykonania:
    - bezpieczna odpowiedź stoi zawsze ostatnia i jest pod Esc, także przy `Choices` (ostatnia z listy; `Reply` to
      wtedy odmowa, przy każdej innej zgoda). Znika pułapka dawnego `Ask`, w którym pod Esc stała pierwsza podana
      odpowiedź (demo pytało „Usuń” / „Zostaw” i Esc usuwał fakturę; pkt 19 mówił błędnie, że to zawsze
      bezpieczna odpowiedź);
    - przy `Reason` Enter daje „OK” dopiero z wpisanym powodem, a Esc „Anuluj”; okno powodu dostaje tytuł, rodzaj
      i ikony przycisków jak okno pytania;
    - `Skip` działa tylko z `Answers`; `Skip` z `Choices` albo `Reason` i `Choices` z `Reason` to błąd programisty
      (`panic`), tak jak więcej niż cztery odpowiedzi;
    - bez `App` okna nie ma: zgoda, przy `Choices` pierwsza odpowiedź.
    Kryterium dla programisty: pytanie o jedną czynność z pliku to atrybut `confirm` albo `confirmdelete` (bez kodu);
    każde pytanie w kodzie to `Window.Ask`; okno, które pyta o więcej niż powód (pole, wybór, hasło), to własny
    formularz programu (`RegisterDialog`, `ShowModal`). Slogic bez zmian: jego `ask` i `message` (ADR 0001 slogic)
    wołają to samo `Window.Ask`. Wymagania CTL-058, CTL-070, APP-010, test `TestWindowAsk`.
25. **[U] Pytanie o usunięcie z programu: `Kind: "delete"` i `Subject`** (Michał, 2026-12-24: „zrób Kind delete
    z Subject i domyślnymi tekstami”; powód: usuwanie będzie częste, więc pytanie o nie ma być jednym krótkim
    wywołaniem, a okno ma wyglądać tak samo jak przy `confirmdelete`). Dotąd pytanie z kodu o usunięcie miało przy
    „Usuń” ptaszek zgody, bo kosz dawał tylko `confirmdelete` w pliku. **[P]** Szczegóły:
    - `delete` wygląda jak `warning` (pkt 21), zgoda ma kosz; `confirmdelete` w pliku to ten sam rodzaj, więc oba
      okna są jednakowe, a ukryta ikona zgody w bibliotece znika;
    - czego program nie podał, uzupełnia biblioteka w jego języku: pytanie „Czy usunąć?” (`delete-question`),
      a przy zestawie `yesno` (domyślnym) i przy `Reason` napisy „Usuń” i „Zostaw” (`delete-yes`, `delete-no`);
      wybrany inny zestaw, np. `okcancel`, zostaje przy swoich napisach. Zmienia to też `confirmdelete` bez
      `confirmyes`/`confirmno`: zamiast „Tak” i „Nie” pokazuje „Usuń” i „Zostaw”;
    - `Subject` to osobny wiersz pod pytaniem z tym, czego pytanie dotyczy (np. „Faktura FV/032”), znany już
      z `confirmdelete` na liście plików (pkt 20), teraz dostępny w kodzie, także przy `Choices` i `Reason`. Rzecz
      nie jest doklejana do zdania, bo biblioteka nie zna odmiany („fakturę”, „plik”, „klienta”): ogólne pytanie
      z rzeczą pod spodem jest poprawne w każdym języku, a kto chce pełne zdanie, podaje `Text`.
    Przykład: `w.Ask(sform.Question{Kind: "delete", Subject: "Faktura " + nr})`. Slogic może później dostać
    `ask delete …` (decyzja SLOGIC). Wymaganie CTL-074, test `TestWindowAsk`.

## Konsekwencje

- Przycisk z własną procedurą może pytać sam (`Ask` w `onclick`), np. inaczej zależnie od stanu; atrybut jest dla
  zwykłego przypadku. Osobnego `beforeclick` nie ma: `onclick` jest już procedurą programu.
- `ondelete` na `<files>` (program decyduje, czy usunąć) nie powstał; dojdzie, gdy prawdziwy program będzie go
  potrzebował. ADR 0014 pkt 6: usuwanie bez pytania zostaje domyślne.
