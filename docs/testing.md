# Pomiary

Datowane, z commitem i sposobem pomiaru. Wpisy dopisujemy.

## 2026-12-14: tło wyboru drogi (przed założeniem repozytorium)

- Pomiar narzutu binarki, 2026-12-14, Go 1.26.6, darwin/arm64, `-trimpath -ldflags="-s -w"`, minimalne okno
  z jedną etykietą: „hello world” 1,64 MB, Gio v0.10.3 6,20 MB (+4,56 MB), Fyne v2.8.4 22,74 MB (+21,10 MB).
  Gio na windows/amd64 bez cgo: 6,72 MB. Fyne nie buduje się skrośnie bez cgo. Źródła pomiaru były
  w katalogu tymczasowym sesji i nie są zachowane.
- Gio i Fyne nie wymagają przeglądarki; Wails wymaga systemowego WebView.
- ksefbridge używa lokalnego serwera i przeglądarki w trybie aplikacji (`--app=`), stron z `html/template`
  i kilku kilobajtów zwykłego JS; buduje się bez cgo na trzy systemy (ok. 15 MB).
- W Go nie ma dojrzałego projektanta formularzy na poziomie Delphi.
- Odrzucone drogi: własna biblioteka natywnych kontrolek w stylu LCL (za droga), Lazarus jako projektant
  z plikami `.lfm` (układ w pikselach, kontrolki spoza listy, wydmuszka `.pas`), czysty HTML jako format
  (nie daje typowanego drzewa kontrolek ani wymienialnego odbiorcy).

## 2026-12-15: stan testów przy założeniu repozytorium

Go 1.26.6, darwin/arm64, drzewo robocze przed pierwszym commitem. `gofmt -l .` bez wyników, `go vet ./...` czysto,
`go test -race -count=1 ./...` przechodzi. Formularze kontrahenta i faktury sprawdzone ręcznie w Chromie przez
`cmd/sformdemo` (przebieg opisany w `docs/roadmap.md`). Panele sprawdzone na zrzutach przy szerokościach 1300,
800 i 520 px.

## 2026-12-15: przebudowa na elementy w osobnych plikach (krok 2)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie 6eba435. Wzorce HTML formularzy kontrahenta i faktury
bez zmian co do bajta (test bez `-update`); arkusz po podziale na fragmenty ma te same reguły (porównanie
posortowanych wierszy z wersją z 6eba435). `go test -race -count=1 ./...` przechodzi; 23 wymagania przyjęte.

## 2026-12-15: liczba dziesiętna i data (krok 2a)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie f68ed4d. `go test -race -count=1 ./...` przechodzi;
24 wymagania przyjęte. Faktura z `cmd/sformdemo` sprawdzona w Chromie: 2 × 1500,5 daje wartość 3001,00, VAT
690,23 i brutto 3691,23; 3 × 0,1 daje 0,30 (w `float64` 0,30000000000000004); „drogo” w cenie zostawia 1500,50
z komunikatem „Wpisz liczbę”; kurs „4,3” wraca jako „4,3000”; daty przechodzą jako `time.Time`.

## 2026-12-15: hasło, plik, dłuższy tekst (krok 3)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie 7e92670. `go test -race -count=1 ./...` przechodzi;
27 wymagań przyjętych. Formularz certyfikatu z `cmd/sformdemo` sprawdzony w Chromie: plik złego typu daje
komunikat, dwa pliki PEM odblokowują „Sprawdź”, brak hasła przy zaszyfrowanym kluczu daje błąd przy polu,
wpisane hasło nie występuje w kodzie strony po odświeżeniu pola, „Zapomnij” czyści pliki i hasło. Faktura po
wydzieleniu skryptu tabeli: wskazanie wiersza, dodanie pozycji z przejściem kursora i usunięcie działają;
konsola bez błędów.

## 2026-12-15: program z wieloma formularzami, okna modalne, postęp, motywy (krok 3a)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie 59d7af9. `go test -race -count=1 ./...` przechodzi
(testy z gorutynami powtórzone trzykrotnie z `-race`). `cmd/sformdemo -theme coffee` w Chromie: adres główny
prowadzi do formularza głównego w motywie; „Wyślij” otwiera pytanie jako okno modalne; po „Tak” strona wraca,
pokazuje stan pośredni i pasek rośnie w trakcie procedury (odczyty 4, 7, 9 z 20); „Przerwij” kończy ją po 13
z 20; bez przerwania kończy się na 20 z 20. Konsola bez błędów. Przejść `Open`/`Close` w przeglądarce nie
klikano (pokrywają je testy na poziomie HTTP; ten sam mechanizm strony co przy oknie modalnym).

## 2026-12-15: egzemplarze formularzy (krok 3b, ADR 0011)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie f4f196f. `go test -race -count=1 ./...` przechodzi (testy
pakietu powtórzone trzykrotnie z `-race`); 38 wymagań przyjętych. `cmd/sformdemo` w Chromie: adres główny
prowadzi do egzemplarza menu; „Faktura” otwiera nowy egzemplarz pod własnym adresem; „Od nowa” po wpisaniu
tekstu pyta, a po „Tak” ten sam adres pokazuje świeży formularz; ten sam adres otwarty w drugiej karcie od razu
wyłącza pierwszą z komunikatem „Formularz jest otwarty w innym oknie”; „Wyślij” pokazuje okno pytania `Ask`,
a „Nie” wraca do menu bez wysyłki. Konsola bez błędów. Nie sprawdzono w przeglądarce: ostrzeżenia przed
wygaśnięciem, strony po wygaśnięciu i pracy dwóch właścicieli (to pokrywają testy na poziomie HTTP).

## 2026-12-15: tabela przeglądowa (krok 4a, ADR 0012)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie 7838706. `go test -race -count=1 ./...` przechodzi (testy
pakietu powtórzone dwukrotnie z `-race`); 39 wymagań przyjętych. Rejestr faktur z `cmd/sformdemo` (47 wierszy,
10 na stronę) obejrzany na zrzucie z Chrome bez okna (`--headless --screenshot`): porządek początkowy z pliku,
liczby do prawej z przecinkiem, „tak/nie”, akcja „Wyślij” wyłączona dla wysłanych. Klikanie sprawdzono w Chrome bez okna sterowanym przez port diagnostyczny (rozszerzenie Chrome nie odpowiadało):
sortowanie kliknięciem w nagłówek rosnąco i malejąco ze znacznikiem `aria-sort`, przejście na stronę 2
i z powrotem, akcja „Wyślij” (wiersz zmienia się na „tak”, przycisk gaśnie, wiersz jest wskazany), strzałka
w dół (kursor i wskazanie przechodzą do następnego wiersza), „Usuń” z oknem pytania (47 → 46 wierszy, powrót
do tego samego egzemplarza), Enter na wierszu (otwiera formularz faktury). Dwukliku nie sprawdzono; idzie tą
samą drogą co Enter.

## 2026-12-15: filtr tabeli (krok 4b, część pierwsza)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie 07a9a4c. `go test -race -count=1 ./...` przechodzi;
40 wymagań przyjętych. Rejestr faktur z `cmd/sformdemo` w Chrome bez okna sterowanym przez port diagnostyczny:
„zawiera” na nabywcy (7 z 47, kursor wraca do pola filtra), zmiana rodzaju warunku na „≥” zostaje przed wpisaniem
wartości, kwota ≥ 5000 (2 wiersze), tekst zamiast liczby („Wpisz liczbę”, wpisany tekst zostaje), „Wyczyść
filtry”, lista tak/nie (15 wysłanych), zakres dat z jednym końcem. Wygląd wiersza filtrów obejrzany na zrzucie.
Nie sprawdzono: wyjścia z pola klawiszem Tab (zdarzenie `change` wysłano skryptem) ani czytnika ekranu.

## 2026-12-15: układ kolumn, magazyn ustawień, pinezka (krok 4b, część druga)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie d9452da. `go test -race -count=1 ./...` przechodzi;
41 wymagań przyjętych. Rejestr faktur z `cmd/sformdemo -settings <katalog>` w Chrome bez okna sterowanym przez
port diagnostyczny: przeciągnięcie krawędzi nagłówka zwęża kolumnę do 59 px i poszerza inną do 214 px (szerokość
rzeczywista równa zadanej), lista „Kolumny” ukrywa kolumnę i przestawia ją strzałką, zostając otwarta,
przeciągnięcie nagłówka „Data” na „Numer” zamienia je miejscami, pinezka po włączeniu przenosi porządek i filtr
do nowego egzemplarza razem z układem, „Ustawienia domyślne” przywracają układ z pliku i opróżniają magazyn.
Zdarzenia wskaźnika i przeciągania wysłano skryptem, nie prawdziwą myszą. Nie sprawdzono: dotyku, czytnika
ekranu, Firefoksa i Safari.

## 2026-12-15: strona do prób formatu

Drzewo robocze na commicie d9452da. `go test -race -count=1 ./...` przechodzi. `sformdemo`, adres `/play/`, w
Chrome bez okna sterowanym przez port diagnostyczny: przykład „Klient” rysuje się po otwarciu (14 pól, 22
wiersze kontraktu), kliknięcie „Zapisz” daje w dzienniku „program wywołałby SaveClick()”, nieznany element daje
błąd z wierszem, a kliknięcie błędu zaznacza ten wiersz w edytorze, przełączniki `{Show}` i `{Ready}` ukrywają
pole i wyłączają przycisk, przykład „Lista faktur” rysuje nagłówki tabeli bez wierszy. Nie sprawdzono: pisania
prawdziwą klawiaturą (tekst wstawiał skrypt), wąskiego okna.

## 2026-12-15: edycja w tabeli (krok 4c)

Go 1.26.6, darwin/arm64, drzewo robocze na commicie 273fe34. `go test -race -count=1 ./...` przechodzi;
42 wymagania przyjęte. `cmd/sformdemo` w Chrome bez okna sterowanym przez port diagnostyczny. Rejestr faktur
(tryb `row`): F2 zamienia wiersz w pola i kursor idzie do pierwszego, Enter z pustym polem wymaganym daje
„Wypełnij to pole”, Enter po poprawce zatwierdza i kursor wraca na wiersz, dwuklik zaczyna edycję, Esc
przywraca wiersz, błąd z `onpost` zostawia wiersz w edycji i wstrzymuje sortowanie, „Anuluj” go przywraca.
Faktura (tryb `always`): „Dodaj” dokłada wiersz z wartościami domyślnymi i kursor idzie do nazwy, zmiana ceny
przelicza wartość netto, „Usuń” usuwa wiersz. Znaleziony i poprawiony błąd: przycisk „Anuluj” w wierszu miał
ten sam atrybut co przycisk przerwania postępu (`data-sf-cancel`) i strona wołała nie to zdarzenie; test na
poziomie programu tego nie widział. Klawisze i kliknięcia wysyłał skrypt. Nie sprawdzono: klawiszy Insert
i Delete, przycisku formularza przy wierszu z błędem (tylko test programu), czytnika ekranu.

## 2026-12-15: edytor kolumny w zapisie C

Drzewo robocze na commicie 8f135ba. `go test -race -count=1 ./...` przechodzi; wzorzec `invoice.golden.html`
bez zmian po przepisaniu pliku na nowy zapis. Faktura i rejestr z `cmd/sformdemo` w Chrome bez okna: pola
liczbowe z trzema i dwoma miejscami, listy ze źródła, pole wymagane z gwiazdką, edycja nabywcy z `maxlength`.

## 2026-12-15: podsumowanie i zaznaczanie wielu wierszy (krok 4d)

Drzewo robocze na commicie 6b779d5. `go test -race -count=1 ./...` przechodzi; 44 wymagania przyjęte.
`cmd/sformdemo` w Chrome bez okna. Rejestr faktur: stopka z sumą brutto wszystkich 47 faktur (nie tylko
strony), przycisk „Wyślij zaznaczone” wyłączony bez zaznaczeń, włącza się po zaznaczeniu dwóch wierszy, po
kliknięciu zaznaczenie znika; pole w nagłówku zaznacza 10 z 10 wierszy strony. Faktura: suma wartości netto
w stopce zmienia się po zmianie ilości i ceny. Kliknięcia wysyłał skrypt. Zauważone, niepoprawione: przy
szerokości okna 1300 px przyciski wiersza w rejestrze wychodzą poza ramkę tabeli (kolumna zaznaczania
i przycisk „Edytuj” ją poszerzyły).

## 2026-12-15: podpowiedzi i pozycje wyłączone

Drzewo robocze na commicie 2c2d7f4. `go test -race -count=1 ./...` przechodzi; 45 wymagań przyjętych.
Wzorzec `invoice.golden.html` bez zmian (nowe atrybuty są opt-in). Zrzut faktury z `cmd/sformdemo` w Chrome
bez okna: podpowiedź pod polem „Termin płatności”.

## 2026-12-15: dodatki do kontrolek (data z godziną, jednostka, wybór wielu, zwijana grupa, znaczek stanu)

Drzewo robocze na commicie 86a4b63. `go test -race -count=1 ./...` przechodzi; 46 wymagań przyjętych. Wzorzec
`invoice.golden.html` bez zmian. Formularz próbny (poza repozytorium) w Chrome bez okna: grupa z `collapsed`
zaczyna zwinięta i rozwija się po kliknięciu tytułu, zaznaczenie dwóch pozycji listy idzie do programu
i grupa zostaje rozwinięta po odpowiedzi, pozycja wyłączona jest nieaktywna, znaczek stanu ma kolor ostrzeżenia,
jednostka stoi za polem. Kliknięcia wysyłał skrypt. Nie sprawdzono: motywu ciemnego, czytnika ekranu,
wpisywania daty z godziną z klawiatury.

## 2026-12-15: wybór zapisu `<lookup>`

Drzewo robocze na commicie 4dc78da. `go test -race -count=1 ./...` przechodzi; 47 wymagań przyjętych. Faktura
z `cmd/sformdemo` (nabywca z 12 zapisów, kolumny nazwa, NIP, miasto) w Chrome bez okna: pisanie „gda” pokazuje
dwa zapisy i kursor zostaje w polu, dopisany znak trafia do następnego szukania, strzałki wskazują wiersz, Enter
wybiera, Esc zamyka listę i wraca poprzedni wybór, opuszczenie pustego pola zdejmuje wybór, strzałka w dół przy
pustym polu pokazuje wszystkie zapisy, wybór myszą działa. Znaleziony i poprawiony błąd: Esc przy otwartej liście
uruchamiał też przycisk „Anuluj” formularza; rdzeń pomija teraz klawisz, który element obsłużył sam. Klawisze
i kliknięcia wysyłał skrypt. Nie sprawdzono: czytnika ekranu, listy dłuższej niż okno, wolnego szukania.

## 2026-12-15: `<lookup>` w tabeli, załączniki `<files>`, drzewo `<tree>`

Drzewo robocze na commicie b10bf02. `go test -race -count=1 ./...` przechodzi; 49 wymagań przyjętych. Drzewo
o 20 000 poziomów i pętle w danych nie zawieszają programu. `cmd/sformdemo` w Chrome bez okna:

- faktura, towar wybierany w komórce: szukanie, wybór klawiszem i myszą, Esc, cena i jednostka z towaru, lista
  nie jest przycinana przez tabelę, nowy wiersz zaczyna od pola towaru;
- faktura, załączniki: z trzech plików wybranych naraz dwa przyjęte, `program.exe` odrzucony z powodem,
  otwarcie pliku oddaje jego treść, usunięcie działa;
- „Struktura organizacji”: wskazywanie, zwijanie myszą i strzałkami, cztery szybkie strzałki pod rząd, dodanie
  jednostki i zmiana jej nazwy w polu obok widoczna w drzewie.

Klawisze, kliknięcia i wybór plików wysyłał skrypt. Nie sprawdzono: systemowego okna wyboru plików, dużych
plików w przeglądarce, czytnika ekranu, motywu ciemnego.

## 2026-12-15: plan miesiąca `<calendar>`

Drzewo robocze na commicie d576da3. `go test -race -count=1 ./...` przechodzi; 50 wymagań przyjętych. Formularz
„Plan audytów” z `cmd/sformdemo` w Chrome bez okna, tym razem kliknięciami i klawiszami przeglądarki, a nie
zdarzeniami ze skryptu: wskazanie wpisu wypełnia pola, dwuklik i Enter na dniu dodają wpis, trzy szybkie
strzałki od 31 grudnia trafiają na 3 stycznia, dwa razy PageDown na 3 marca, „Dziś” wraca do grudnia. Tak samo
sprawdzony dwuklik w drzewie. Nie sprawdzono: czytnika ekranu, motywu ciemnego, wąskiego ekranu.

## 2026-12-15: kursor po otwarciu, podgląd bez programu, strona kontrolek

Drzewo robocze na commicie 84b1271. `go test -race -count=1 ./...` przechodzi; 52 wymagania przyjęte. Strona
`/play/` w Chrome bez okna: 16 przykładów kontrolek i 7 formularzy programu rusza bez błędu; `focus` stawia
kursor w polu, także na drugiej zakładce, która się wtedy otwiera; pisanie w edytorze nie traci kursora przy
odświeżeniu podglądu; błąd w pliku podaje wiersz i zostawia ostatni poprawny podgląd; motywy zmieniają się bez
ponownego uruchamiania formularza; szukanie w `<lookup>`, dodanie wiersza i zmiana miesiąca działają na danych
przykładowych. Formularz kontrahenta: `SetFocus` stawia kursor w polu z błędem. Nie sprawdzono: innych
przeglądarek, czytnika ekranu, wąskiego ekranu.

## 2026-12-15: cofanie wiersza, wyjście z pola wyboru, kolory w edytorze strony

Drzewo robocze na commicie 84b1271. `go test -race -count=1 ./...` w obu modułach przechodzi. Chrome bez okna, mysz
i klawisze przeglądarki: nowy wiersz z pustym polem wymaganym cofa się przyciskiem; „Kod 1” i Tab zostawia
wybór, także gdy Tab pada przed odpowiedzią programu; „Usuń” kliknięte wprost ze zmienionej komórki działa; lista
z 20 zapisami przewija się za strzałką i mieści w oknie; w żadnym z 23 przykładów pole nie wychodzi poza grupę
(okno 1600 px); sumy faktury wracają po cofnięciu pozycji. Edytor: tekst w kolorach jest równy tekstowi pola od
razu po wpisaniu znaku. Nie sprawdzono: Safari i Firefoksa.

Uzupełnienie tego samego dnia: w tabeli z kolumnami wszystkich rodzajów (tekst, liczba, lista, data, wybór zapisu,
tak/nie) i z akcją programu położenie i rozmiar każdej komórki i przycisku przed wejściem w edycję i po nim są
takie same (Chrome, zaokrąglenie do piksela). Komunikat o błędzie podwyższa wiersz, szerokości nie zmienia.

Etykiety: w żadnym z 23 przykładów środek etykiety nie odbiega od środka pierwszego wiersza pola o więcej niż 2 px,
także przy podpowiedzi pod polem (Chrome).

## 2026-12-15: ikony

Drzewo robocze na commicie a08b5ae. `go test -race -count=1 ./...` w obu modułach przechodzi; 53 wymagania przyjęte.
Formularz „Ikony” w Chrome pokazuje wszystkie znaczenia; zakładki, przyciski, grupy i akcje obejrzane na zrzutach.

Uwagi po obejrzeniu demo, Chrome bez okna, prawdziwe zdarzenia myszy i klawiszy: środek pola zaznaczenia i środek
wielkich liter obok różnią się najwyżej o 0,02 px (pismo systemowe, Georgia, Optima, Verdana); `dragselect` w dół,
z cofnięciem i odznaczanie w górę; `nextonenter` w obu trybach edycji, w edycji wierszami także z błędem; dwuklik
w pustym polu wyboru otwiera listę, w polu z tekstem zaznacza słowo. Safari i Firefox niesprawdzone.

Strzałki przy liczbie (`as="spinner"`), w formularzu i w kolumnie tabeli: klik, przytrzymanie, klawisze, zatrzymanie
na `min` i `max`. Przy okazji znaleziony i poprawiony błąd: suma i ikona cofania nie odświeżały się, gdy wpisana
wartość była od razu w docelowym zapisie (`TestChangedCellRefreshesTable`).
Ikony wierszy dostały stałe identyfikatory: po wpisaniu wartości i szybkich Tabach kursor nie ginie przy odświeżeniu tabeli.

Ikona „Dodaj” w nagłówku i przypięta kolumna przycisków obejrzane w Chrome (okno 1500 i 700 px). Formularz „Kontrahent”
w uruchomionym programie: zmiana rodzaju na osobę fizyczną ukrywa NIP i pokazuje PESEL po 12 ms (na tej samej maszynie).

## 2026-12-15: sprawdzanie pól

Drzewo robocze na commicie 2344953; 54 wymagania przyjęte. Chrome bez okna, prawdziwe klawisze: w przykładzie „Sprawdzanie pól”
siedem formatów wpisanych z kreskami, odstępami i nawiasami, komunikaty po Tab, Enter z błędami nie woła `SaveClick`
i stawia kursor w pierwszym błędnym polu, „Anuluj” działa przy błędach. „Klient”: błędny telefon na drugiej zakładce
wstrzymuje zapis i otwiera tę zakładkę. „Faktura”: brak nabywcy i towaru w pozycji wstrzymuje zapis.
Strona kontrolek otwiera formularze programu jako działające; po zmianie źródła pokazuje podgląd pliku.

## 2026-12-15: listy do układania

Drzewo robocze na commicie 9b4a89a; 56 wymagań przyjętych. Chrome bez okna, prawdziwa mysz i klawisze: przeciągnięcie
jednej i kilku pozycji, Esc w trakcie, Alt ze strzałką, dwuklik, Enter, Delete, zaznaczanie z Shift i Ctrl, przyciski,
wąskie miejsce (panele jeden pod drugim), `required` i „Zapisz”. Nie sprawdzono: ekranu dotykowego, czytnika ekranu,
Safari i Firefoksa.

Pole szukania w `<transfer filterable="true">` (commit b8ad3f6 i zmiany robocze), Chrome, prawdziwe klawisze: słowa
w innej kolejności, „lodz” znajduje „Łódź”, Enter przenosi, Esc czyści, strzałka w dół i Ctrl+A biorą tylko widoczne pozycje.

`<note format="markdown">` (commit 3f760aa i zmiany robocze, gomdgo v0.1.1 w demo): przykład „Tekst markdown” w Chrome,
lista, tabela, cytat, pola zadań, odnośnik w nowej karcie; `<script>` w źródle widać jako tekst.

## 2026-12-15: karta niezgodności

Drzewo robocze na commicie 78f907c, formularz `cmd/sformdemo/nonconformity.sform.xml` według opisu procesu w QMS.Studio
(sam proces i słownictwo, bez jego kodu). Chrome bez okna, prawdziwa mysz: cała droga zgłoszona → wstrzymana →
po decyzji → zamknięta, z brakami na pierwszych dwóch etapach, za dużą ilością, regułą o działaniu korygującym i pytaniem
przed krokiem nieodwracalnym. Znalezione i poprawione: utracone kliknięcie po zniknięciu komunikatu, utracony kursor
i `Window.Open` po `Ask`, zawieszenie przy trzecim `Ask` w procedurze, wartości zamiast etykiet w komórkach.
Nie sprawdzono: Safari, Firefoksa, ekranu dotykowego, czytnika ekranu.

## 2026-12-16: okna dialogowe

Drzewo robocze na commicie 0a13583, 58 wymagań przyjętych. Chrome bez okna, prawdziwa mysz i klawisze: zatwierdzenie decyzji
z pustymi polami, ze złym hasłem (Enter), powrót przez Esc, zatwierdzenie, potem zamknięcie karty samym hasłem; powód jest
w historii karty. Kursor po powrocie stoi na przycisku, który otworzył okno.

Zakładki i zwijane grupy (commit 61e7a11 i zmiany robocze, 59 wymagań przyjętych), Chrome, mysz i klawisze, karta
niezgodności: wybrana zakładka i zwinięta instrukcja zostają po oknie zatwierdzenia zamkniętym przez Esc i po odświeżeniu
strony, także po zmianie zakładki strzałką.

Kwoty i ilości (commit c98d441 i zmiany robocze, 60 wymagań przyjętych), Chrome: lista faktur z sumą i faktura, w której
wpisanie `12345,6` i `1 250` daje `12 345,60`, `1 250` i przeliczone sumy z walutą. Zapis angielski i niemiecki sprawdzają testy.
Pomiar w Chrome wykrył ucinanie kwoty `12 345,60` w tabeli `editing="always"` (pole 67 px, tekst 77 px); po poprawce pole
ma 77 px, a pole z `15 432 000,00` mieści całą kwotę. Tabela jest wtedy szersza niż formularz (731 px na 702) i przewija się w bok.

Schowane kolumny (commit 30d9714 i zmiany robocze, 61 wymagań przyjętych), Chrome bez okna, szerokości 1300, 660, 500 i 420 px:
cień i strzałka na liście faktur i w planie miesiąca, brak obu w drzewie, które się mieści; przewinięcie strzałką (mysz i Enter),
zachowane po sortowaniu i zmianie strony. Safari, Firefox i ekran dotykowy niesprawdzone.

Pole z tekstem markdown (commit 0f86562 i zmiany robocze, 62 wymagania przyjęte), Chrome bez okna, karta niezgodności: 26 prób
przycisków paska z różnym zaznaczeniem, Enter na liście, Cofnij, skrót ⌘B, podgląd włączony i wyłączony, odświeżenie strony.
Wyszło, że podgląd nie przychodził w odpowiedzi; poprawione, z testem. Safari i Firefox niesprawdzone.

Okienko daty i godziny (commit 6a1652b i zmiany robocze, 63 wymagania przyjęte), Chrome bez okna: mysz, przytrzymana
strzałka, kółko, klawiatura, Esc, kliknięcie obok (program dostaje jedną zmianę), filtr listy faktur, komórka tabeli, miesiąc,
sama godzina, krok 15 minut. Kolumny zegara i siatka dni mają tę samą górę i dół (280 i 504 px). Safari, Firefox i ekran
dotykowy niesprawdzone.

Pisanie w gotowym tekście (commit ec9b511 i zmiany robocze, 64 wymagania przyjęte). Zamiana w obie strony, sprawdzona
przez `gomdgo` v0.1.1: 652 przykłady CommonMark 0.31.2 i 673 GFM 0.29 wracają co do znaku, a zapisane od nowa znaczą to
samo (pominięte 2 z tabulatorem na początku); w 370 i 378 z nich jest blok, którego edytor nie zmienia. 20 000 losowych
dokumentów: tekst zgodny zawsze, w 14 przepadło wyróżnienie. Krótki fuzzing lokalny (`FuzzRoundTrip`,
2 procesy): 13 znalezisk (w konwerterze albo w samym teście) zapisanych jako ziarna, dwa ostatnie przebiegi po 85 s czyste; kampanii na
stacjach jeszcze nie było. Wejścia z podwójnym odwrotnym apostrofem są pomijane, bo `gomdgo` v0.1.1 gubi kod po
niesparowanej serii (`` ```a ``b`c`` `d` ``).
Chrome bez okna, macOS: pisanie, listy, Tab, Cofnij, schowek wewnątrz edytora, składanie znaków, tabela, pola zadań, zapis
bez utraty kursora. Windows, Firefox, Safari, ekran dotykowy i czytnik ekranu niesprawdzone.

Blok kodu i powody odmowy w gotowym tekście (commit b3d1125 i zmiany robocze, 65 wymagań przyjętych): te same 1325
przykładów bez różnic, z blokiem nietykalnym w 348 i 356; 20 000 losowych dokumentów, także z blokami kodu: tekst zgodny
zawsze, w 20 przepadło wyróżnienie. Chrome bez okna, macOS: zamiana w obie strony, wcięcia, wyjście z bloku, wklejanie,
kopiowanie, składanie znaków, trzy komunikaty.

Wklejanie w gotowym tekście (commit ebcd7a1 i zmiany robocze, 66 wymagań przyjętych): 20 000 losowych dokumentów, także
z tabelami: tekst zgodny zawsze, w 29 przepadło wyróżnienie; trzy przebiegi `FuzzRoundTrip` po 58 s bez znaleziska. Chrome
bez okna, macOS: schowek z Worda na Macu (dokument próbny z nagłówkiem, listami, odnośnikiem i tabelą) oraz napisane ręcznie
wzory zapisu Worda, Google Docs, stron i VS Code. Niesprawdzone: Word i Excel na Windows, Firefox, Safari.

Odnośniki w gotowym tekście (commit 18cad7b i zmiany robocze, 67 wymagań przyjętych): Chrome bez okna, macOS: założenie,
zmiana, usunięcie i Cofnij, klawiatura i mysz, odmowa przy złym adresie, zachowany tytuł i adres względny, wklejenie adresu
na zaznaczenie, zamknięcie kliknięciem obok. Niesprawdzone: Windows, Firefox, Safari, czytnik ekranu.

## 2026-12-16: style, czcionki i pierwsze przebiegi na stacji

Commit 568c372 i zmiany robocze. Kontrast policzony wzorem WCAG dla 12 par kolorów na styl: storm, graphite i laboratory
mają co najmniej 4,5:1 dla tekstu i 3:1 dla ramek pól. Obecne style tych progów w całości nie mają: ramki pól 1,5–1,9:1
(light, dark, coffee, rainy-day), „ok” i „warn” na tle strony 3,9–4,1:1 (coffee, rainy-day), tekst pomocniczy na tle strony
4,3:1 (rainy-day). Chrome bez okna, macOS: 28 plików krojów wczytanych, wybór kroju i stylu przechodzi do ramki z formularzem.
Niesprawdzone: wygląd krojów na Windows.

`FuzzRoundTrip` na M6 (darwin/arm64, 6 procesów), próby po 20 min, każda do pierwszego znaleziska: 1,1 mln wykonań
(tabulator zapisany kodem na końcu tekstu; poprawiony test), 15 tys. (to samo w środku tekstu; test), 7,7 mln (blok kodu pod
niedomkniętym znacznikiem; **błąd czytania, poprawiony**), 6,8 mln (pusty wiersz na końcu niedomkniętego kodu w punkcie
listy; test). Znaleziska są w `cmd/sformdemo/testdata/fuzz`.

Dalsze próby tego samego dnia (commit 277a7db i zmiany robocze), też do pierwszego znaleziska, od 1,2 do 22,7 mln wykonań:
cztery błędy czytania, poprawione (punkt listy z samym `[x]`, wyróżnienie po U+FFFD, twarda spacja na końcu nagłówka, nazwa
definicji odnośnika złamana na dwa wiersze), oraz cztery niedokładności testu przy adresach, które same stają się odnośnikami.

Próby 12–17 (commit 60b27b4 i zmiany robocze), od 5,1 do 47,4 mln wykonań: cztery dalsze błędy czytania i zapisu, poprawione,
i dwie usterki samych poprawek, złapane przed commitem.

## 2026-12-16: suwak i przebieg etapów

Commit 60f4644 i zmiany robocze. `go test -race -count=1 ./...` przechodzi w obu modułach. Chrome bez okna, macOS, prawdziwe
klawisze i mysz: pierwsza strzałka i kliknięcie wybierają początek skali, End, Delete, ×, kliknięcie w nazwę stanu, suwak
pionowy; układ w oknie 500 px. Linia suwaka ma co najmniej 4,3:1 do tła we wszystkich stylach (wzór WCAG; pierwsza wersja
miała 2,3:1). Niesprawdzone: Windows i jego tryb wysokiego kontrastu, Firefox, Safari, ekran dotykowy, czytnik ekranu.

## 2026-12-16: lista kontrolna i pierwsza czysta próba fuzzingu

Lista kontrolna, commit 2ba207e i zmiany robocze: `go test -race -count=1 ./...` przechodzi w obu modułach. Chrome bez okna,
macOS, prawdziwe klawisze i mysz: wybór, strzałki, Delete, braki po przycisku domyślnym, komentarz i od razu kliknięcie
w następne pytanie, zmiana odpowiedzi z zachowanym komentarzem, okno 480 px. Niesprawdzone: Windows, Firefox, Safari, ekran
dotykowy, czytnik ekranu.

`FuzzRoundTrip`, próba 18 na M6 (kod jak w 60f4644): 20 min, 6 procesów, 63,8 mln wykonań, bez znaleziska.

## 2026-12-16: historia, zmiany wartości i podpis

Commit 8fdf70a i zmiany robocze: `go test -race -count=1 ./...` przechodzi w obu modułach. Chrome bez okna, macOS: karta
niezgodności od zgłoszenia do zatwierdzonej decyzji (podpis z hasłem, zmiana decyzji po podpisaniu, odmowa przejścia dalej,
powrót do podpisanej treści, historia ze zmianami). Niesprawdzone: Windows, Firefox, Safari, ekran dotykowy, czytnik ekranu.

`FuzzRoundTrip`, kampania na 24 h rdzenia na M6 (commit 2ba207e): przerwana po 108 s i 3,7 mln wykonań znaleziskiem, którego
próba 18 nie trafiła (podkreślnik po U+2029 czytany jako wyróżnienie; **błąd czytania, poprawiony**, ziarno w korpusie).
Po poprawce dwa krótkie przebiegi na M4 (60 i 75 s, 2 procesy, razem 1,5 mln wykonań) bez znaleziska.

## 2026-12-16: wyłączone, tylko do odczytu i ikony odpowiedzi

Commit c28b72d i zmiany robocze. Wzorzec faktury zmieniony: pola tylko do odczytu mają klasę `sf-readonly` (cztery wiersze).
Chrome bez okna, macOS: przykład „Wyłączone i tylko do odczytu” w stylach light, coffee, graphite, laboratory, lista kontrolna
z ikonami w light, dark, coffee, storm. Niesprawdzone: Windows i jego tryb wysokiego kontrastu, Firefox, Safari.

`FuzzRoundTrip`, próba 19 na M6 (commit 2ba207e i poprawka U+2029): 13 min, 33,5 mln wykonań do znaleziska: linia pozioma
wcięta pod punktem listy czytana jako punkt; **błąd czytania, poprawiony**, ziarno w korpusie.

Próba 20 na M6 (z poprawką linii poziomej): 18 min, 60,7 mln wykonań do znaleziska: kod `&#150;` czytany według strony
kodowej Windows zamiast jako znak sterujący; **błąd czytania, poprawiony** (akapit zostaje nietknięty), ziarno w korpusie.

Próba 21 na M6 (z poprawką kodów znaków): 12 min, 35,3 mln wykonań do znaleziska: definicja odnośnika z etykietą w dwóch
wierszach czytana jako akapit; **błąd czytania, poprawiony** (zostaje nietknięta, także w punkcie listy), ziarno w korpusie.

Próba 22 na M6 (wszystkie trzy poprawki): 20 min zegarowo, 6 procesów, 2 h rdzenia, 68,3 mln wykonań, bez znalezisk.

## 2026-12-16: macierz

Commit b8f4037 i zmiany robocze. Chrome bez okna, macOS: wybór myszą i strzałkami (także na brzegu siatki), cofnięcie klawiszem
Delete, brak wyboru przy przycisku domyślnym, style light, dark, coffee, graphite, macierz wyłączona i okno szerokości 500 px (siatka się
przewija). Niesprawdzone: Windows i jego tryb wysokiego kontrastu, czytnik ekranu, Firefox, Safari, dotyk.

Kampania `FuzzRoundTrip` na M6 (commit b8f4037, zaplanowane 24 h rdzenia): przerwana znaleziskiem po 21 min zegarowo, 6 procesów,
2,1 h rdzenia, 64,2 mln wykonań. Blok HTML wcięty za mało, by należeć do punktu `*  0`, czytany jako jego część; **błąd czytania,
poprawiony**, razem z takim samym błędem przy bloku kodu. W korpusie ziarno z kampanii i cztery pokrewne przypadki.

Próba 23 na M6 i krótkie przebiegi lokalne po tej poprawce dały jeszcze trzy układy z tej samej rodziny: tekst zaraz pod pustym punktem
(`* ` i `0`), pusty `0)` wcięty pod tekstem i blok po pustym wierszu pod pustym punktem. **Poprawione**: lista kończy się tam, gdzie
punkt nie ma otwartego akapitu, a gdy nie da się tego rozstrzygnąć, reszta dokumentu zostaje nietknięta. Potem lokalnie 110 s,
2,0 mln wykonań, bez znalezisk.

Próba 24 na M6 (commit 4a6a9ca): 83 s, 3,3 mln wykonań do znaleziska: wiersz pod blokiem kodu w punkcie kończy listę, a edytor czytał ją
dalej. **Poprawione regułą ogólną**: gdy pod listą stał niewcięty wiersz, a dalej zaczyna się wcięty blok kodu albo HTML, reszta
dokumentu zostaje nietknięta. Potem lokalnie 110 s, 1,1 mln wykonań, bez znalezisk, ale z przestojami po kilkanaście sekund (na Macu
działała kopia Time Machine). Najwolniejsze z 2477 wejść w korpusie roboczym zajmuje 4,4 ms.

Próba 25 na M6: 119 s, 5,6 mln wykonań do znaleziska: kod wcięty w punkcie (`*     0`) też nie ma dalszego ciągu bez wcięcia. **Poprawione**,
razem z pustym punktem po wierszu, o którym nie wiadomo, czy należy jeszcze do listy. Przestojów na M6 nie było, więc te z przebiegu
lokalnego nie pochodzą od edytora. Potem lokalnie 110 s, 1,6 mln wykonań, bez znalezisk.

Próba 26 na M6: 222 s, 10,9 mln wykonań do znaleziska: znak punktu wcięty o cztery odstępy obok punktu to dalszy ciąg tekstu, a nie nowy
punkt. **Poprawione**. Potem lokalnie 110 s, 1,5 mln wykonań, bez znalezisk.

Próba 27 na M6: 168 s, 7,4 mln wykonań do znaleziska: po pustym wierszu tekst wcięty za mało, by należeć do punktu, kończy listę.
**Poprawione**.

## 2026-12-16: podgląd pliku

Commit 4a6a9ca i zmiany robocze. Chrome bez okna, macOS: PDF w elemencie `object` przy `default-src 'self'`, pisanie w innym polu nie
przeładowuje dokumentu (ten sam element na stronie), wybór pliku z listy, obrót i pełny rozmiar obrazu, usunięcie pokazanego pliku.
Niesprawdzone: Edge i Firefox na Windows, Safari, przeglądarka z wyłączonym podglądem PDF, zdjęcia z telefonu, dotyk.

Próba 28 `FuzzRoundTrip` na M6: 491 s, 19,4 mln wykonań do znaleziska: kod wcięty w drugim wierszu pustego punktu też nie ma dalszego
ciągu bez wcięcia. **Poprawione**.
Lokalne przestoje fuzzera to uśpienie Maca z zamkniętą klapą (dziennik `pmset`), a nie wolne wejścia.

Próba 29 na M6: 955 s, 57,1 mln wykonań do znaleziska: akapit z samego znaku U+2029 znikał przy zapisie i łączył dwie listy.
**Poprawione**: taki akapit zostaje nietknięty.

Próba 30 na M6: 2 s do znaleziska: `&nbsp0;` to zwykły tekst, a pakiet `html` czyta początek jako twardą spację. **Poprawione**.

Próba 31 na M6 (commit c998035): przerwana znaleziskiem: pusty punkt po punkcie z nagłówkiem, który skończył listę. Ostatni
błąd dawnego rozpoznawania końca listy; ziarno `heading-under-item`.

## 2026-12-16: bloki w edytorze według algorytmu CommonMark

Commit c998035 i zmiany robocze (ADR 0027 pkt 14). Przykłady ze specyfikacji (652 CommonMark 0.31.2, 673 GFM 0.29): wszystkie
zgodne, jak przedtem; z blokiem, którego edytor nie zmienia: 346 i 353 (dawniej 349 i 357). Korpus 61 trudnych przypadków:
zgodny. Nowy `TestRandomSources`: 100 tys. źródeł z samych początków bloków, także ze zmianą tylko jednego bloku; przy
pierwszym uruchomieniu z 800 tys. źródeł bez znalezisk. Po drodze znalazł akapit tuż nad tabelą i tabulator w opisie bloku
kodu, przez który dokumentu nie dało się odesłać (błąd także dawnego kodu). **Poprawione**.

Porównanie na plikach lokalnych (dane prywatne, niepowtarzalne z zewnątrz): 3428 plików `.md`, 28,9 MB, oba parsery oddają każdy co
do znaku; niezmienianych 10,38 MB (dawniej 10,39 MB); czas czytania 0,72 s (dawniej 0,99 s; jeden przebieg, Mac właściciela).

Znaleziony błąd gomdgo v0.1.1 (zgłoszony): wiersz tabeli zakończony ukośnikiem gubi ostatnią komórkę. Do poprawki testy
pomijają wiersze z `|` zakończone ukośnikiem. Lokalnie `FuzzRoundTrip` 110 s, 537 tys. wykonań, bez znalezisk.

Commit 37a8aa7 i zmiany robocze, kopia z gomdgo 8bf5046 (poprawiony wiersz tabeli i kod w wierszu) bez obu pominięć w testach:
`TestRandomSources` na 2 mln źródeł. Znalezisko: zmieniony akapit `|` tuż nad punktem `- |` stawał się tabelą. **Poprawione**, po
poprawce bez znalezisk.

Próba 32 na M6 (edytor z 37a8aa7): 2995 s, 6 procesów, 189,8 mln wykonań do znaleziska: akapit z samego `&#1;` znikał przy zapisie
i łączył dwie listy. **Poprawione**: zostaje nietknięty, jak U+2029. W rozpoznawaniu bloków nic nie znaleziono.

Próba 33 (kod roboczy po próbie 32) na E16 (linux/amd64, Core Ultra 7 155H, WSL2), zaplanowane 24 h rdzenia: 4315 s, 10 procesów,
132,3 mln wykonań do znaleziska: odstęp zapisany kodem (`&#10;`, `&#32;`) na końcu wiersza liczył się jak spacja i robił z końca
wiersza złamanie. **Poprawione**.

Próba 34 na E16 (linux/amd64, Core Ultra 7 155H, WSL2), 2026-12-16 23:54 do 2026-12-17 04:42: 4,8 h zegarowo, 10 procesów,
24 h rdzenia, 515,6 mln wykonań, **bez znalezisk**. Kod: 37a8aa7 z poprawkami po próbach 32 i 33, zatwierdzony razem z tym wpisem.
Testy pomijały jeszcze podwójny grawis i wiersze z `|` zakończone ukośnikiem (błędy gomdgo v0.1.1).

## 2026-12-17: fuzzery parsera formularzy i serwera zdarzeń (K6)

Zmiany robocze po 5b57b90. Parser ma limity (1 MiB, 10 tys. elementów, 50 poziomów; `sform.too-large`) i nie skleja już tekstu
w czasie kwadratowym. Nowe `FuzzForm` (dowolny plik: błędy z kodem i wierszem albo powtarzalny, bezpieczny HTML i szkielet
programu) i `FuzzEvent` (dowolne zdarzenia na formularzach z galerii przez `Preview`: odpowiedź bez paniki, kontrolka bez
możliwości edycji nie zmienia wartości, strona zgodna ze stanem, bezpieczny HTML). `TestRandomForms` składa formularze ze
słownika (wartości atrybutów według rodzaju, elementy tylko tam, gdzie wolno im stać) i gra na nich losowe zdarzenia,
`TestRandomEvents` gra losowe zdarzenia na formularzach z galerii.

Pierwszy przebieg (60 tys. prób, Mac właściciela) znalazł: kontrolka z `name` i `value="{…}"` przechodziła sprawdzenie, a strona
wywracała się przy otwarciu (panika w `boolProp`). **Poprawione**: parser zgłasza `sform.conflict` (ADR 0003 pkt 8). Po poprawce
60 tys. losowych formularzy (10,8 tys. poprawnych, 34 z 38 elementów) i 6 tys. scenariuszy zdarzeń na formularzach z galerii bez
znalezisk; pokrycie pakietu `sform` przez same testy losowe 73,7%.

Krótkie przebiegi lokalne (`-parallel 2`): `FuzzForm` 45 s, 1,19 mln wykonań; `FuzzEvent` 30 s, 20 tys. wykonań; bez znalezisk
w bibliotece (dwa pierwsze znaleziska były błędami sprawdzianu: tekst „ on…” w wartości atrybutu i plik bez nazwy, poprawione).
`FuzzEvent` jest wolny (ok. 50–350 wykonań/s), a każde nowe ciekawe wejście Go minimalizuje do 60 s, przez co licznik stoi; to
nie zawieszenie.

## 2026-12-17: odbiorca tekstowy, etap 1 (ADR 0035)

Commit bazowy `53aca48` plus zmiany etapu 1. Wzorce: 7 przykładów z galerii × szerokość 80 i 48 × ASCII i Unicode
(`sform/testdata/text`, 28 plików). `checkText` (każdy wiersz najwyżej w zadanej szerokości, w ASCII znaki spoza ASCII tylko
z tekstu formularza, wynik powtarzalny) działa w `checkForm`, więc obejmuje go `FuzzForm` i `TestRandomForms`. Mac właściciela:
30 tys. losowych formularzy bez znalezisk (7 s); `FuzzForm` 60 s, `-parallel 2`, 1,0 mln wykonań, bez znalezisk.
`TestTextWidth` rysuje formularz z szerokimi znakami, znakami łączącymi i długimi słowami we wszystkich szerokościach 1–130.
Przypisy (ADR 0035 pkt 8): `TestTextFootnotes` sprawdza, że długie wartości nie zmieniają kształtu formularza (szerokości
wszystkich wierszy jak przy pustym), każda ucięta wartość ma jeden przypis ze ścieżką, a przypis pola na kilka wierszy ma całą wartość.

## 2026-12-17: odbiorca tekstowy, etap 2 (ADR 0035 pkt 11)

Commit bazowy `9d1f1f5` plus zmiany etapu 2. `TestTextDrawsEveryElement` (TXT-007): każdy element z treści albo kontrolka ma
zaczep tekstowy. Wzorce: cała galeria (31 przykładów) z danymi podglądu i stałą chwilą × szerokość 80 i 48 × ASCII i Unicode,
124 pliki w `sform/testdata/text`; test sprawdza też szerokość każdego wiersza. `checkText` rysuje teraz także okno z danymi
podglądu (w szerokościach nieparzystych). Mac właściciela: 20 tys. losowych formularzy bez znalezisk (5 s); `FuzzForm` 120 s,
`-parallel 2`, 0,9 mln wykonań, bez znalezisk. Przebieg wykazał kwadratowe zwężanie kolumn siatki przy bardzo długiej wartości
(poprawione: szerokość kolumny od razu ograniczona do miejsca) i półpauzę w zakresie stron w wyniku ASCII (poprawione).

## 2026-12-17: odbiorca tekstowy, etap 3 (ADR 0035 pkt 12)

Commit bazowy `d91eef7` plus zmiany etapu 3. `TestTextColor` (TXT-008): tekst z kolorami po usunięciu kodów ANSI jest
identyczny z tekstem bez kolorów, każdy wiersz z kodem kończy się powrotem do zwykłego pisma; to samo porównanie robi `checkText`
(szerokość 61), więc obejmuje je `FuzzForm` i losowe formularze. `TestRuntimeServesText` i `TestTextCommand` (TXT-009): adres `text`
okna (szerokość ograniczona, bez kolorów, 403 dla innej maszyny), `Runtime.Text` i polecenie `sform text`. `/play/`: test strony
i adresu tekstu podglądu; ręcznie (curl, port 8766) tekst żywego okna programu `InvoicesForm` z danymi i po polsku. Widoku
w przeglądarce nie sprawdzono (rozszerzenie Chrome niepodłączone); składnię `play.js` sprawdził silnik JavaScript systemu.
Przy okazji: `TestProcedureContinuesAfterQuestions` (okna modalne, `instances_test.go`) bywa niestabilny i zależy od czasu:
300 powtórzeń dało 5 porażek na commicie `d91eef7` bez zmian i 8 ze zmianami etapu 3 (strona dostaje pusty adres zamiast HubForm
po ostatniej odpowiedzi). Zmiany etapu 3 nie dotykają okien modalnych; do wyjaśnienia osobno.

## 2026-12-17: kopiowanie jako tekst, etap 4 (ADR 0035 pkt 13)

Commit bazowy `d991d09` plus zmiany etapu 4. `TestCopyAsText` (TXT-010): przyciski tylko przy kontenerach z `copyable` i tylko
w żywym oknie; zdarzenie `copy` z wartościami strony daje tekst samej grupy (z wpisaną wartością, bez innych grup) w szerokości
ze strony, cały formularz z obiema zakładkami w najwyżej 120 znakach i bez kolorów, samą zakładkę; element bez `copyable` daje
pusty tekst. Wzorce tekstowe galerii bez zmian (atrybut nie zmienia rysunku). Ręcznie (curl, port 8766): przyciski w podglądzie
`30-layout` i tekst grupy z wpisaną wartością. Schowka w przeglądarce nie sprawdzono (rozszerzenie Chrome niepodłączone);
składnię `sform.js` sprawdził silnik JavaScript systemu.
`FuzzEvent` wysyła teraz także zdarzenia `copy` (szerokość liczbą albo dowolnym słowem) i sprawdza, że żaden wiersz kopii nie
przekracza 120 znaków; lokalnie 90 s, `-parallel 2`, 27 tys. wykonań, bez znalezisk.

## 2026-12-17: zakładki w kopii, wyłączony kontener (ADR 0035 pkt 14)

`TestCopyShowsOpenTab`: kopia całego formularza ma jeden pasek z otwartą zakładką w nawiasach przed ramkami obu zakładek.
`TestDisabledContainerCaption`: nazwa wyłączonej zakładki ma `data-sf-off`, a przełączenie `enabled` przez pole wyboru daje łatkę
z `off`; w tekście `Kontakt [off]` w pasku. Chrome (port 8766, `31-tabs` z wyłączoną zakładką i `copyable` na formularzu):
nazwa „Kontakt” przygaszona, ikony kopiowania przy tytule i na ramce zakładki; kliknięcie dało komunikat „Skopiowano”, a schowek
macOS (`pbpaste`) miał pasek `⟦ Dane ⟧  Kontakt [off]` i obie zakładki w ramkach (szerokość 120).

## 2026-12-17: ruch w drzewie i drzewo stałe (ADR 0015 pkt 8–9)

Ruch: Chrome (port 8766, `42-tree`), wysokość treści wiersza co kilkadziesiąt ms: zwijanie 22 → 15 → 4 → 0 px, rozwijanie
7 → 18 → 23 px, dwa razy myszą i raz klawiaturą; po ruchu na stronie nie zostaje żadna klasa animacji.
Drzewo stałe: `TestTreeNodesFromFile` (węzły w kolejności pliku, `collapsed` przy węźle, procedura z numerem zapisu, ten sam
obraz w `Form.HTML` i `Form.Text`, szkielet z `sform.Tree[sform.TreeNode]` bez struktury wiersza), `TestTreeNodesChecked`
(kolumny i węzły naraz, powtórzona wartość, brak `value`, kolumna w węźle, węzeł poza drzewem, inny typ pola). Przykład
„Węzły w pliku” w `42-tree`; wzorce tekstu odświeżone. `go test ./...` w obu modułach przechodzi; `FuzzForm` 60 s lokalnie
(`-parallel 2`) bez znalezisk. `TestProcedureContinuesAfterQuestions` padł raz w pełnym przebiegu (znana niestabilność,
wpis wyżej) i przeszedł w następnym.

## 2026-12-17: niestabilny `TestProcedureContinuesAfterQuestions` naprawiony

Przyczyna była w teście, nie w bibliotece (ślad żądań w obsłudze strony, 400 przebiegów): po odpowiedzi na pytanie strona
formularza dostaje stan pośredni z `data-sf-sync`, a test zamiast wysłać `sync` z tej strony otwierał adres jeszcze raz.
Gdy procedura zdążyła się w tym czasie skończyć, ponowne otwarcie samo przechodziło do HubForm, a `sync` wysłany z HubForm
dawał pusty adres. Przeglądarka robi to, co teraz test: wysyła `sync` ze strony, którą dostała (pomocnik `web.client`).
Przed poprawką ok. 1,5% porażek (5–8 na 300), po niej 2000 przebiegów bez porażki, 300 z `-race` czystych.

## 2026-12-17: menu okna (ADR 0037)

`TestMenuItemsRunProcedures` (pozycje wołają procedury przez `click`, wyłączona pozycja i pozycja w wyłączonym podmenu nic
nie wołają, menu nad polami, tekst „Plik  Pomoc”), `TestMenuShortcuts` (dobre i złe skróty, zajęte skróty, `Alt`, `Cmd`,
powtórzony skrót, menu nie na górze, dwa menu, separator poza podmenu, podmenu bez podpisu). Przykład `21-menu` w galerii,
wzorce tekstu dopisane. Chrome na Macu (8766): `/play/keys` z polem w fokusie: `⌘S`, `F9` i `⌘⇧E` wołają `KeyCtrlS`, `KeyF9`,
`KeyCtrlShiftE`, a control+S nic (na Macu `Ctrl` z pliku to `⌘`); w `21-menu` Tab, strzałki i Enter otwierają „Plik”,
podmenu „Eksport” i wykonują „Do CSV”. Błąd znaleziony w Chrome: pozycja w zamkniętej liście była uznana za niedostępną
i skrót nie działał; poprawione w `menu.js`. Skrótów zabieranych przez przeglądarkę narzędzie nie sprawdzi (naciśnięcia
omijają przeglądarkę); próba należy do Michała.
Poprawka po uwadze Michała (2026-12-17): przy otwartej „Edycji” najechanie na „Pomoc” (pozycja bez podmenu na pasku) nie
zamykało listy. Teraz najechanie na zwykłą pozycję zamyka listy otwarte obok niej. Chrome (8766): Edycja → Pomoc zamyka
listę i gasi podświetlenie; w „Plik” Eksport → Drukuj zamyka podmenu.
Druga uwaga Michała (2026-12-17): po przejściu przez „Pomoc” (polecenie na pasku) powrót na „Edycję” jej nie otwierał,
a po kliknięciu „Pomocy” najechanie na „Edycję” też nie. Dodany stan „menu aktywne” jak w Windows (`data-sf-active`): od
kliknięcia na pasku do kliknięcia obok, Esc, wykonania polecenia z listy albo ponownego kliknięcia otwartej pozycji.
Chrome (8766): Plik → Edycja → Pomoc → Edycja otwiera „Edycję”; klik „Pomoc” woła `HelpClick`, potem najechanie na
„Edycję” ją otwiera; po Esc najechanie na „Plik” niczego nie otwiera.

## 2026-12-17: pasek narzędzi (ADR 0038)

`TestToolbarRunsProcedures` (przyciski wołają procedury, przełączany zmienia `Down` przed procedurą, wyłączony nic nie woła,
`down="true"` na starcie, pasek pod menu i nad polami, tekst), `TestToolbarChecked` (pusty pasek, sam separator, brak `icon`
albo `caption`, przełączany bez nazwy, `down` bez `toggle`, pasek nie na górze, dwa paski, `<tool>` poza paskiem; menu i pasek
w obu kolejnościach). Przykład `21-menu` z paskiem, wzorce tekstu odświeżone. Chrome (8766): „Filtr” po kliknięciu wciśnięty
(`aria-pressed="true"`), dziennik `FilterClick`, `SaveClick`; strzałki i End chodzą po dostępnych przyciskach, pomijają
wyłączony „Eksport”; przy szerokości podglądu 190 px dwa ostatnie przyciski schodzą do drugiego rzędu.

## 2026-12-17: `events="by-name"` (ADR 0004 pkt 18)

`TestEventsByName`: przycisk, pozycja menu i przycisk paska bez `onclick` wołają `{Name}Click`, jawne `onclick` zostaje,
przycisk z `result` bez procedury; brak `CloseClick` z samej konwencji: `Bind` przechodzi, jedno ostrzeżenie, kliknięcie
nic nie woła, a `SaveClick` działa; brak procedury wpisanej w `onclick` zatrzymuje `Bind`; bez opcji w kontrakcie jest tylko
jawne `onclick`; `events="yes"` to `sform.bad-value`.

## 2026-12-17: podział okna i pasek stanu (ADR 0039)

`TestSplitKeepsDivider` (miejsce startowe z `first`, `open` z 45 przyjęte, 47, 85 i „x” pominięte, 80 przyjęte, arkusz ma
szerokości dla każdego miejsca), `TestStatusBar` (tekst z pliku na starcie, `Text` i `Tone` od programu, pole stałe, pasek
na końcu, tekst), `TestSplitAndStatusChecked` (jedna i trzy części, zła wartość `first`, pusty pasek, pole bez nazwy
i tekstu, złe znaczenie, treść po pasku, dwa paski, pasek w grupie, `<cell>` poza paskiem; menu, pasek narzędzi, podział
i pasek stanu razem). Przykład `33-split` w galerii, wzorce tekstu dopisane. Chrome (8766, formularz w osobnej karcie):
przeciągnięcie granicy myszą, Home → 20%, dwie strzałki → 30%, trzy kolejne → 45% i po odświeżeniu strony nadal 45%;
w wąskim podglądzie części stoją jedna pod drugą; przy treści wyższej niż okno pasek stanu stoi na dole okna (dół paska
= wysokość okna, 836 px).

## 2026-12-18: pasek stanu na dole okna i poprawka z fuzzingu

`<status anchor="window">`: `TestStatusBar` sprawdza, że bez atrybutu strona go nie ma, a z nim ma `data-sf-anchor`
i regułę w arkuszu; `TestSplitAndStatusChecked` odrzuca inną wartość. Chrome (8766, podgląd „Podział okna i pasek
stanu”): krótki formularz, dół paska 658,5 px przy wysokości okna 658 px, bez przewijania; z treścią o 2000 px wyższą
i przewinięciem o 500 px pasek nadal na dole okna. Poprawka końcowych spacji w tekście (błąd z kampanii `cb9d356`,
`docs/test-log.md`): ziarno `FuzzForm/9b49a318f46abd0d` przechodzi; `FuzzForm` lokalnie 90 s, `-parallel 2`, bez błędów.

## 2026-12-18: przeglądanie listy wyboru w oknie (ADR 0013 pkt 9)

`TestLookupBrowsesInDialog`: w `App` tylko pole z `browse="dialog"` dostaje okno; lista przycięta do 20 z 30 ma
„Pokaż wszystkie (30)…”, wybór tego wiersza prowadzi do okna (karta, podpisy kolumn także z cudzysłowem, 15 wierszy na
stronie), otwarcie wiersza wraca do formularza i wybiera zapis z jednym `onchange`; `browse:` z tekstem pokazuje to,
co program znalazł dla tekstu, a „Anuluj” zostawia wybór; bez `App` pole nie ma okna. `TestLookupBrowseChecked`: inna
wartość `browse` to `CodeBadValue`, kolumna bez pola w zapisie zatrzymuje `App.Add`. Chrome (8766, faktura w demo,
kartoteka 60 nabywców): strzałka w dół otwiera listę z 21 pozycjami, ostatnia „Pokaż wszystkie (60)…”, Enter na niej
otwiera okno „Nabywca” (1–15 z 60, 4 strony); filtr Miasto „Lublin” zostawia 8 wierszy; wskazanie wiersza włącza
„Wybierz”, a „Wybierz” wraca z „Perła Serwis” w polu; przycisk ze strzałką otwiera okno od razu, dwuklik w wierszu
wybiera „Mewa Handel”, kursor wraca do pola.

Uzupełnienie tego samego dnia (ikony i wskazanie wybranego zapisu): test sprawdza, że lista otwarta bez pisania
wskazuje wybrany zapis (`sf-lookup-at`, `aria-selected`), a okno dla „Firma 20” otwiera się na stronie 16–30 z tym
wierszem wskazanym. Chrome (8766, faktura): po wyborze „Wisła Rolnictwo” strzałka otwiera okno na stronie 4/4 z nim
wskazanym, przyciski „Anuluj” i „Wybierz” mają ikony, „Wybierz” jest od razu dostępny; po wyborze „Fregata s.c.”
strzałka w dół otwiera listę z tym zapisem podświetlonym (`aria-activedescendant` na nim).

Drugie uzupełnienie (przycisk „…” i „Wyczyść wybór”): test sprawdza, że pole z `browse` ma przycisk „…”, że okno
w polu nieobowiązkowym z wyborem pokazuje „Wyczyść wybór”, a bez wyboru go chowa, i że „Wyczyść wybór” zdejmuje wybór
z jednym `onchange`. Chrome (8766, faktura): „…” stoi między tekstem a strzałką, oddzielony kreską; kliknięcie otwiera
okno, w którym „Wyczyść wybór” jest ukryty (pole obowiązkowe); strzałka rozwija listę (21 pozycji); po wpisaniu „Gda”
Ctrl+Enter otwiera okno z 9 nabywcami z Gdańska.

## 2026-12-18: pytanie przed czynnością (ADR 0040)

`TestConfirmAsksBeforeTheAction` (przez `App`): przycisk z `confirm` przenosi stronę do okna pytania z „Tak” i „Nie”
(„Nie” domyślne, na końcu); „Nie” nie woła `onclick`, „Tak” woła; pozycja menu tak samo; lista plików z
`confirmdelete` po „Nie” zostawia plik, po „Tak” usuwa właściwy; tabela pyta tekstem od programu (`{RowQuestion}`,
nazwa wiersza) i po „Tak” usuwa wiersz; bez `App` kliknięcie idzie bez pytania. `TestConfirmChecked`: `confirmdelete`
bez `deletable` to `CodeConflict`, `confirm` na polu edycyjnym to `CodeUnknownAttribute`. W przeglądarce nie
sprawdzane osobno: okno to `Ask`, sprawdzone wcześniej.

## 2026-12-18: czynności standardowe (ADR 0041)

`TestActionRunsTheStandardAction`: formularz z `events="by-name"` i elementami z `type` ma w kontrakcie tylko metodę
`Action`; `save` z pustym polem obowiązkowym nie dochodzi do programu, a pole pokazuje błąd; `cancel`, pozycja menu
`new`, przycisk paska `next` i poprawny `save` wołają `Action` z właściwą czynnością, po kolei; błąd pola ustawiony
w `Action` widać na stronie; szkielet ma `func (f *ActionForm) Action(a sform.Action) {}`. `TestActionChecked`: `type`
z `onclick` to `CodeConflict`, `type="print"` to `CodeBadValue`, `type` na polu edycyjnym to `CodeUnknownAttribute`,
program bez `Action` nie przechodzi `Bind`. Przykład `goslogicgo/examples/shop/ProductForm.sform.xml` przechodzi
`sform check`. Galeria „Menu i pasek narzędzi” używa `type="new"` i `type="save"` w menu i na pasku.

## 2026-12-18: schemat XSD i opis słownika (ADR 0042), okno powodu (ADR 0022 pkt 6)

`TestSchemaIsCurrent`: `schema/sform.xsd` (918 wierszy) równy temu, co pisze `sform schema`, i poprawny jako XML.
`tools/schemacheck` (osobny moduł, `goxsdgo` v0.7.1): schemat się kompiluje, wszystkie 44 pliki `*.sform.xml`
repozytorium, które przyjmuje parser, są poprawne według schematu; nieznany element, nieznany atrybut, `type="print"`,
`visible="maybe"`, `<form>` bez nazwy i plik od `<fields>` są odrzucane; ten sam `type` przechodzi na kolumnie
(`number`) i na przycisku (`save`). `TestSchemaLocationOnTheRootOnly`: `xsi:noNamespaceSchemaLocation` tylko na
`<form>`. `TestVocabularyDescribesEvents`: zdarzenia przycisku i tabeli z numerem wiersza (`onselect` tak,
`oncancel` nie), `decimals` na kolumnie z warunkiem `type=number`. `TestAskReasonNeedsAReason`: „OK” ze spacjami nie
zamyka okna, z powodem zwraca go bez spacji na brzegach, „Anuluj” zwraca pusty powód i `false`.

## 2026-12-18: jedna reguła dla atrybutów, `var` (ADR 0043)

`TestVarChecked`: `var` z atrybutem, którego element nie ma, z literówką, na grupie bez elementu z tym atrybutem,
z powtórzeniem, z `all` obok innych nazw, z `name` albo `multiple`, pusty; klamra na `multiple` i na `onclick` są
odrzucane; `var="all"`, `var="deletable"` na formularzu z tabelą i klamry na `deletable`/`editable` przechodzą.
`TestVarLetsTheProgramChangeOnlyWhatTheFormNames`: `Set` zmienia `label` i `deletable` z `var`, odrzuca atrybut
spoza `var`, atrybut z klamrą, `name` i złą wartość (kody); `Get` podaje wartość z klamry i domyślną; `Visible` w grupie
z `var="visible"` się zmienia, `Enabled` przycisku spoza `var` wraca i trafia do `Warnings`; drugie okno tego samego
formularza ma swoje wartości (ten sam tekst co przed zmianą); formularz bez `var` dzieli drzewo. `TestVarInVocabularyAndContract`:
`Fixed`, `Default`, `var` z listą nazw w opisie słownika, zmienne atrybuty w kontrakcie. Schemat odtworzony
(`var` jako `xs:list`), `tools/schemacheck` przechodzi. Demo: pięć notatek stanu dostało `var="visible"`;
testy formularzy, które przestawiają stan (`InheritForm`, `MenuForm`, `LiveForm`), dostały `var`.

## 2026-12-19: `<grid>` zamiast `<table>` (ADR 0044)

Zmiana nazwy bez zmiany zachowania. Wszystkie testy (moduł główny, `cmd/sformdemo`, `tools/schemacheck`,
`internal/project`) przechodzą po przemianowaniu; wzorzec `testdata/invoice.golden.html` różni się tylko klasą
`sf-grid*` i atrybutem `data-sf-grid`, wzorce tekstowe galerii są te same (zmieniły się tylko nazwy plików
`40-grid-browse`, `41-grid-edit`). Schemat odtworzony (`grid.type`), wszystkie pliki formularzy repozytorium
przechodzą walidację. Nowy przypadek w `TestErrors`: `<table>` daje `sform.unknown-element`.

## 2026-12-19: zdarzenia wspólne (ADR 0045)

`TestSharedEventsInTheVocabulary`: pole i przycisk mają cztery zdarzenia, grupa i zakładka wejście i wyjście,
notatka kliknięcie i najechanie, pozycja menu i przycisk paska tylko `onclick`, formularz nic nowego; zdarzenia
siatki bez numeru wiersza; `onclick` na grupie, `onenter` w kolumnie siatki i `onhover` na pozycji menu są
odrzucane. `TestSharedEventsCallTheProgram`: strona dostaje w `data-sf-on` tylko słuchane zdarzenia; kolejność
wejście, kliknięcie, zmiana, wyjście (z nową wartością), wyjście z grupy, najechanie, wejście z `events="by-name"`,
kliknięcie przycisku; wyłączone pole kliknięcia nie zgłasza, niesłuchane najechanie nic nie woła, brak metod
z `by-name` nie daje ostrzeżeń. `TestSharedEventByNameWithAWrongSignature`: `PlainExit(int)` to błąd wiązania.
`TestContractNamesTheContainer`: `Field.Parent`. Losowe zdarzenia (`TestRandomEvents`, `FuzzEvent`) dostały krok
`h` (wejście, wyjście, najechanie); przebieg znalazł od razu błąd (kliknięcie akcji wiersza szło nową drogą bez numeru
wiersza), poprawiony przed commitem. Przykład galerii `34-events`; w Chrome (podgląd `/play/`) dziennik wywołań
pokazał: wejście do grupy, wejście do pola, zmiana, wyjście z pola, kliknięcie drugiego pola (bez wyjścia z grupy),
najechanie notatki, wyjście z grupy przy przejściu do pola zgody, zmiana i kliknięcie zgody, wejście i kliknięcie OK.
Krótki `FuzzEvent` lokalnie (60 s, `-parallel 2`): 13 967 wykonań, 11 nowych wejść, bez błędu.

## 2026-12-20: układ bez współrzędnych (ADR 0046)

`TestLayoutModes`: `auto` stawia pola w kolumnie tytułów (`sf-fields`), a kolejne grupy w rzędzie (`sf-hz`);
`vertical` stawia grupy pod sobą; `horizontal` stawia pola obok siebie, każde z tytułem w swojej komórce, a pole z `grow`
bierze resztę; `tabbed` robi kartę z grupy (bez ramki i legendy) i z pojedynczej kontrolki; `fixed` przechodzi w dół
na kolumnę tytułów, rząd i podział; pole wielowierszowe ma domyślnie tytuł nad sobą, a `captions="above"` zmienia
każde pole; `as="area"` daje obszar bez ramki nazwany tytułem; `<row>` stoi w kolumnie tytułów.
`TestLayoutFromTheProgram`: `layout="{Mode}"` przełącza ten sam kontener między kartami a układem pionowym.
`TestLayoutErrors`: `<fields>`, `<panels>`, `<tabs>`, atrybut `label`, złe `layout` i `as`, zwijana grupa z kartami
i `layout` na kontrolce są odrzucane. Wszystkie formularze repozytorium, testy, galeria i wzorce przeszły na nowy zapis
(wzorce HTML i tekstowe odświeżone i przejrzane; przykłady `30-layout` i `31-tabs` napisane od nowa). W Chrome
(podgląd `/play/` na kopii demo): grupy „Dane osobiste” i „Adres” obok siebie, pola wyszukiwania w jednym rzędzie
z tytułami nad nimi, karta otwarta przez `focus`, karta z samym polem „Uwagi”; przy podglądzie szerokim na 420 px
zwykłe grupy stanęły pod sobą, a tytuły nad polami, kolumny z `fixed="true"` zostały obok siebie i strona przewija się
w bok (604 px treści). Krótki `FuzzEvent` lokalnie (60 s, `-parallel 2`): 30 974 wykonania, 11 nowych wejść, bez błędu.

## 2026-12-20: kolumna wyboru zapisu bez `source` (ADR 0013 pkt 10)

`TestLookupColumnWithoutSource`: plik przechodzi sprawdzenie; kontrakt ma jednego findera z pustą nazwą, siatką `T`,
polem `Product` i kolumną; szkielet nie pisze dla niego metody; `Bind` programu w Go zwraca „missing source: the column
Product of the grid T”; podgląd bez programu otwiera listę zapisów w komórce. `TestLookupColumnContract` nie oczekuje
już błędu pliku bez `source`.

## 2026-12-20: program bez struktury Go, krok 1 (ADR 0047)

`program_test.go`, program testowy `scripted` (zapisuje wywołania):
- `TestProgramHandlesEventsAndState`: `create` ustawia wartości czterech typów (tekst, liczba z `int`, prawda/fałsz,
  data) i strona je pokazuje; zmiana pola, kliknięcie i `type="save"` przychodzą w tej kolejności jako
  `change`, `click`, `action`; kliknięcie czyta liczbę jako `Decimal`, zwiększa ją i wyłącza pole przez `var`;
  strona dostaje w `data-sf-on` tylko słuchane `exit`; nazwy procedur `~…` nie trafiają na stronę.
- `TestProgramStateErrors`: kody błędów `Get`/`Set` (nieznana kontrolka, właściwość spoza `var`, zły typ, nieznany
  atrybut, przycisk bez wartości); pusta liczba to `nil`; `enabled` to `bool`.
- `TestProgramErrors`: `UserError` i zwykły błąd wracają w odpowiedzi zdarzenia, okno zostaje; błąd w `create`
  daje stronę „Nie można otworzyć formularza” z tekstem.
- `TestProgramMismatch`: nieznany element, nieznane zdarzenie, procedura z pliku, której program nie słucha,
  klamry i siatka są błędami `AddProgram`; nieobsłużone `events="by-name"` nie jest.

## 2026-12-20: program bez struktury Go, krok 2 (ADR 0047)

`TestProgramCreatesAndWaits`: `Create` woła `create` z argumentem (lista `[FV 2026]` dochodzi bez zmian) przed
pokazaniem, a `Set` na nowym oknie widać na stronie okna modalnego; `show` przychodzi przy jego otwarciu;
`CloseWithValue(int64(1042))` wraca z `ShowAndWait` jako `int64`, przycisk `result="no"` jako tekst `"no"`;
`CloseOwner` w trakcie czekania daje błąd `sform.window-gone`; `Show` prowadzi do nowego okna; `Validate` przy
pustym polu wymaganym daje `false` i oznacza pole. Przebieg z `-race -count=3` (testy programu, `Ask`, okna
dialogowe) bez wyścigów.

## 2026-12-20: program bez struktury Go, krok 3 (ADR 0047)

`TestProgramGrid`, program `shop` z trzema zapisami pod kluczami `FV/1…3`: pierwsza strona (`pagesize="2"`)
przychodzi z `Query{Offset:0, Limit:2}`; sortowanie przychodzi jako `SortKey{Name}` i program je wykonuje; zmiana
ceny daje `change` z kluczem `FV/3` i wartościami wiersza w ich typach, a `SetCell` liczy wartość (900); `post`
oddaje wiersz programowi; odmowa usunięcia (`UserError`) zostawia wiersz i pokazuje powód, a przyjęte usunięcie
go zabiera; nowy wiersz dostaje w `newrow` klucz `new/1` i ilość przez `SetRow`, błąd `post` zostawia go w edycji,
a poprawiony trafia do programu pod tym kluczem; `Refresh` w zmianie pola pobiera stronę od nowa.
`TestProgramMismatch`: siatka bez `GridProgram` jest błędem dodania.

## 2026-12-20: program bez struktury Go, krok 4 (ADR 0047)

`TestProgramLookupsValuesItems` (program `crm`): klamra `{Title}` i lista `source="Units"` od programu na stronie;
komórka siatki pokazuje zapis z `Rows` podany jako `Row`; szukanie w polu idzie do findera `FindCustomers`, w kolumnie
bez `source` do `Lines.Product`; finder oddaje więcej pól, niż lista pokazuje; wybrany zapis wraca w `Get` i w
wartościach wiersza jako `Row` z kluczem.
`TestProgramFieldMessagesAndDestroy`: `UserError{Element: "Qty"}` nie jest komunikatem okna, stawia komunikat przy
polu i kursor; zmiana pola go zdejmuje; `CloseOwner` daje `destroy`; `UserError{Element: "Items.Price"}` w `post`
zostawia wiersz w edycji z komunikatem przy komórce. `-race -count=3` (testy programu, okien, `Ask`) bez wyścigów.

## 2026-12-20: narzędzia pola (ADR 0048)

`TestFieldTools`: `tools="copy clear"` na `<form>` daje narzędzia każdemu `<edit>`; grupa z `tools=""` i pole
z `tools="copy"` je zmieniają; pole tylko do odczytu tylko `copy`, wyłączone i hasło nic; pusta wartość zaczyna
z narzędziami ukrytymi (`data-sf-empty`); przyciski mają `tabindex="-1"`; wyczyszczenie to zwykła zmiana; słowo
spoza listy, powtórzone słowo i `tools` na `<note>` to błąd pliku; słownik podaje typ `names` i dziedziczenie `down`.
Wzorce tekstowe `10-edit` dostały nowe pole z galerii (bez rysowania narzędzi).

## 2026-12-20: tak/nie na środku kolumny, daty cyframi równej szerokości

Siatka: kolumna `bool` ma klasę `sf-mark` w nagłówku, w komórkach i w polu zaznaczenia w edycji (`text-align:
center`), a w odbiorcy tekstowym znaczek stoi na środku kolumny (`cellAlign`, wzorce `00-overview` i `41-grid-edit`
zmienione tylko w tej kolumnie). Kolumna daty ma klasę `sf-date` (`font-variant-numeric: tabular-nums`). Chrome,
galeria „Tabela: edycja”, motyw ciemny: środek znaczka 504,16 px, środek nagłówka „Aktywna” 504,17 px, tak samo
w edycji wiersza; „Lista faktur”: komórki dat z `tabular-nums`. Oczekiwania testów siatki dostały nowe klasy.

## 2026-12-20: liczba w kolumnie bez `type` (ADR 0049)

`TestColumnShowsNumber`: `format="money"` pokazuje 1 234,50 i 3,00 (także suma 1 237,50), `decimals="1"` przy `int`
pokazuje 7,0; pole tekstowe w takiej kolumnie to błąd `Bind` z opisem `Net (number)`, a program bez struktury Go
z typem `text` dostaje błąd przy `AddProgram`; `format="nip"` na kolumnie bez `type` to błąd pliku. Słownik:
`decimals` na każdej kolumnie, `format` jako tekst (inne reguły przy `type="edit"`), `min` tylko z `type="number"`
albo `type="date"`. Galeria `40-grid-browse`: Netto bez `type`.

## 2026-12-20: puste komórki liczby i daty (ADR 0050)

`TestEmptyCells`: wiersz z `*Decimal` i `*time.Time`; `nil` bez tekstu, po wypełnionych w porządku rosnącym, poza
sumą (2,00); edytor `number` dla `*Decimal`; wyczyszczenie daje `nil`, „3,5” daje wskaźnik na 3.5.
`TestProgramEmptyCells`: program podaje `nil` w `Rows`, komórka bez tekstu; wymagana pusta cena nie przechodzi `post`
(komunikat przy komórce), po wpisaniu 2,5 zdarzenie `post` niesie `Decimal` 2.5, a pusta wartość `nil`.
`-race` (testy programu i siatek) bez wyścigów.

## 2026-12-20: dziennik debugowania (ADR 0051)

`TestDebugLog`: bez `App.Debug` strony nie ma `sf-debug`; z nim `create` dopisuje 505 wierszy i tekst z dwoma
wierszami, strona ma `role="log"`, `data-sf-lines="3"` i ostatnie wiersze, okno trzyma 500; dwa `<debug>` to błąd
pliku. Wzorce tekstowe `34-events` dostały nagłówek dziennika (podgląd ma debugowanie włączone).
`TestProgramEmptyCells` (uzupełnienie): po odmowie zapisu program wpisuje cenę przez `SetCell` w zdarzeniu innego
pola; komunikat „Wypełnij to pole” znika od razu, cena 89 stoi w komórce.

## 2026-12-20: krój liczb i dat, Esc, klasa komórki paska stanu

Chrome, demo na 127.0.0.1:8766: komórki dat listy faktur mają `"Encode Sans Condensed"` (czcionka wczytana);
Esc po kliknięciu w tło zamyka listę faktur; komórki `<row>` mają `overflow: visible` i bez linii (wcześniej
reguła `.sf-cell` paska stanu obcinała obwódkę fokusu); pasek stanu w galerii bez zmian; `<debug>` z odstępem
`--sf-gap`. `TestFonts` sprawdza nowe pliki, sumy i licencję.

## 2026-12-20: pasek aplikacji i style (ADR 0052)

`TestAppbar`: nazwa i wersja od programu, bez `App.User` bez osoby, lista stylów tylko z `App.Themes`; wybór
„burza” trafia do magazynu ustawień (`~app`), styl spoza listy jest pomijany, następne okno po „ponownym
uruchomieniu” ma `data-sf-theme="storm"`; zamknięcie prowadzi na `~closed/`, zamyka okna i woła `App.Quit`; dwa
`<close>` to błąd pliku. Wzorce tekstowe `21-menu` dostały pasek.

## 2026-12-20: cyfry w tabelach w każdym stylu

Chrome na macOS, demo `02bcb42`, szerokość „1111111111” / „8888888888” przy 16 px z `tabular-nums` w kroju stylu:
systemowy, jasny, ciemny 97,7 / 97,7; burza 92,5 / 92,5; grafit 96,0 / 96,0; laboratorium 84,6 / 84,6; deszczowy
(Optima) 89,0 / 89,0; kawowy (Georgia) 68,8 / 95,4. Kawowy i deszczowy dostały `--sf-figures` (ADR 0052 pkt 6a).
Candary i Segoe UI na Windows nie zmierzono (brak Windows w tej sesji).

## 2026-12-20: pasek aplikacji u góry strony

Chrome, demo na 127.0.0.1:8766: pasek przy górnej krawędzi na całą szerokość, formularz pod nim bez nakładania;
z klasą `sf-modal` (wygląd okna modalnego) pasek stoi nad szarym tłem, okienko pod nim; wysokość dokumentu równa
wysokości okna (836 px), bez przewijania.

## 2026-12-20: zwijany dziennik debugowania

`TestDebugLog` (uzupełnienie): dziennik startuje rozwinięty; po zdarzeniu `open` z `false` strona ma `<details>`
bez `open` i ostatni wpis w nagłówku. Chrome, galeria „Zdarzenia wspólne”: zwinięty dziennik zostaje zwinięty po
kolejnych zdarzeniach i pokazuje ostatni wpis.

## 2026-12-21: odcinek pól bez tytułów (ADR 0046 pkt 12)

`TestLayoutModes` (cztery nowe przypadki): odcinek bez tytułów ma `sf-untitled` i nie ma pustych `sf-label`; odcinek
mieszany bez zmian; tytuł w klamrze i w `var` liczy się jako tytuł; tytuł nad polem i podpis pola wyboru kolumny nie
potrzebują. Wzorce HTML `customer` i `invoice` oraz tekstowe `30-layout` przejrzane. Chrome: galeria „Układ”, grupa
„Bez tytułów”: pole i pola wyboru zaczynają się tam, gdzie notatka pod nimi.

## 2026-12-21: „Nie pokazuj więcej tego komunikatu” (ADR 0040 pkt 6–11)

`TestConfirmSkip`: pole tylko przy `confirmskip`; „Nie” z zaznaczonym polem nic nie zapamiętuje; „Tak” z polem
zapamiętuje zgodę w magazynie ustawień (wraca po wyzerowaniu pamięci App); inne pytanie pyta dalej; `askagain`
przywraca pytanie i nie dopisuje `Action` do kontraktu; zmieniony stały tekst pytania pyta od nowa.
`TestConfirmChecked`: `confirmskip` bez pytania to `conflict`. Chrome, próbny program z `App`: okno
pytania z polem pod pytaniem; po zaznaczeniu i „Tak” przycisk działa bez pytania, po `askagain` pytanie wraca.

## 2026-12-21: wybrane odpowiedzi pytania (ADR 0040 pkt 12–14)

`TestConfirmAnswers`: własne teksty (stały i z klamry), `okcancel` z własną zgodą, `okcancel` na liście plików;
odmowa domyślna i na końcu; zmiana odpowiedzi w pliku zmienia klucz zgody. `TestConfirmChecked`: opcje bez
pytania, zła wartość `confirmanswers` i jednakowe teksty to błędy.
Chrome, próbny program: okno z „Usuń tabelę” i domyślnym „Anuluj”.

## 2026-12-21: `Window.Confirm` i informacja po `askagain` (ADR 0040 pkt 15–16)

`TestWindowConfirm` (program bez struktury Go): własna zgoda przy `okcancel`, „Anuluj” daje `false`, zgoda na stałe
daje `true` bez okna, `App.AskAgain` przywraca pytanie, bez `App` `true`. `TestConfirmSkip`: `askagain` otwiera okno
z „OK” i zdaniem o przywróconych pytaniach.
Chrome, próbny program: po „Przywróć pytania” okno z tym zdaniem i „OK”.
Chrome: okno pytania otwiera się z fokusem na „Anuluj”; Enter bez klikania w stronę zamyka je odmową.

## 2026-12-21: `App.LastPageClosed` (ADR 0053)

`TestLastPageClosed` (także z `-race`, zwłoka skrócona do 150 ms): dwie strony jednego właściciela, zamknięcie
pierwszej nie woła niczego; zamknięcie drugiej i nowy strumień w czasie zwłoki (przeładowanie) też nie; po
zamknięciu ostatniej jedno wywołanie z właścicielem, a strona innego właściciela liczy się osobno. Bez funkcji strona
nie ma `data-sf-presence`, a `~presence` daje 404.
Chrome, próbny program: dwie karty trzymają jedną blokadę i jeden strumień; po zamknięciu pierwszej druga go przejmuje,
przeładowanie nie woła funkcji, a po zamknięciu ostatniej karty program wypisał wywołanie po ok. 5 s.

## 2026-12-21: `App.QuitCloses` (ADR 0052 pkt 8) i wyśrodkowany krzyżyk paska

`TestQuitCloses`: z opcją strona ma `data-sf-replace`, odpowiedź na `quit` nie ma `go`, ma `close` z nazwą aplikacji
i tekstem, okna znikają, `App.Quit` raz; bez opcji jak dawniej. Chrome 2026-12-21 w osobnym profilu z `--app`
(sterowany przez DevTools): bez `location.replace` po trzech przejściach (historia 4) `window.close()` nie zamknął
okna i strona pokazała komunikat zastępczy bez przycisku, bez żadnego żądania po odpowiedzi; okno z jednym wpisem
zamknęło się; z `data-sf-replace` po trzech przejściach między formularzami historia miała 1 wpis i okno się
zamknęło. Ikona w `.sf-appbar-close` i `.sf-appbar-user` ma `margin: 0` (było 0.45em z `.sf-svg`).

## 2026-12-21: pytanie przed zamknięciem z paska (ADR 0052 pkt 9)

`TestQuitConfirm` (także z `-race`): `quit` przy `<close confirm confirmskip>` otwiera okno pytania z polem „Nie
pokazuj więcej”; „Nie” nie zamyka okien i nie woła `App.Quit`; „Tak” z polem daje oknu pytania `~closed/`, zamyka
okna i woła `App.Quit`; następne zamknięcie bez pytania; po `AskAgain` i z `QuitCloses` „Tak” daje oknu pytania
zamknięcie okna. `confirmskip` bez `confirm` na `<close>` to błąd.
Chrome `--app` (osobny profil, DevTools), próbny program z `QuitCloses` i dwoma formularzami: krzyżyk otworzył okno
pytania z polem; „Nie” wróciło do formularza (historia 1 wpis); „Tak” z polem zamknęło okno i program wypisał
`App.Quit`; w nowym oknie krzyżyk zamknął je od razu, bez pytania.

## 2026-12-21: stopka „Nie pokazuj więcej” (ADR 0040 pkt 18)

`go test ./sform` bez zmian wzorców (okno pytania nie ma wzorca HTML). Chrome, próbny program z `<close confirm
confirmskip>`: pole pod przyciskami, za kreską przez całą kartę, mniejszym przygaszonym tekstem. Okna bez
`confirmskip` w Chrome nie oglądałam; reguła arkusza ukrywa wtedy całą sekcję pól.

## 2026-12-21: pozycja zbędnego tekstu i kolumna w `sform.Error`

Zgłoszenie STUDIO (uwaga Michała): `sform.unexpected-text` wskazywał wiersz elementu nadrzędnego. Teraz wiersz
i kolumnę pierwszego niebiałego znaku tekstu (licznik przyrostowy na surowym pliku, tylko gdy tekst nie jest
pusty); błąd składni XML też ma kolumnę. `TestErrorPosition` (FMT-002) na przykładzie STUDIO z literą „Ł” przed
tekstem (kolumna w znakach). `go vet ./...`, `go test ./...`, `cmd/sformdemo`, `tools/schemacheck`,
`internal/project` przechodzą; wzorce bez zmian.

## 2026-12-21: schemat XSD 1.1 i sprawdzanie nim jako opt-in (ADR 0055)

Moduł `xsdcheck` (goxsdgo v0.8.0, goxsdgo/xsd11 v0.8.0, goxpath3go v0.2.0): schemat 1.1 (70 asercji) się kompiluje;
45 plików `*.sform.xml` przyjętych przez parser przechodzi go w 7,5 ms łącznie; 32 złamane reguły dają ten sam kod
co parser, w tym samym wierszu (dwie reguły formularza w wierszu `<form>`). Pierwszy przebieg wychwycił trzy
rozjazdy: `starts-with(@value, …)` na atrybucie liczbowym (wartość ma typ, więc trzeba `string()`), przypadek
testowy, który parser przyjmuje (`decimals` na kolumnie bez `type`, ADR 0049), i wiersz reguł formularza.
Rozmiar (M4, `-trimpath -ldflags="-s -w"`): program z samym `sform.Parse` 8,93 MB, z `xsdcheck.Enable()` 12,00 MB.
20 uruchomień na `nonconformity.sform.xml`: 0,46 s bez, 0,67 s z kompilacją schematu przy każdym starcie.
`go vet`, `go test` w module głównym, `cmd/sformdemo`, `tools/schemacheck`, `xsdcheck`; `internal/project` przechodzi;
`schema/sform.xsd` bez zmian.

## 2026-12-21: `xs:unique` na nazwy kontrolek (ADR 0055 pkt 8)

Oba schematy dostały `xs:unique` na `<form>`. `tools/schemacheck` (goxsdgo v0.7.1, XSD 1.0) odrzuca tę samą nazwę
w polu i w grupie, a wszystkie pliki repozytorium dalej przechodzą; `xsdcheck` (XSD 1.1): ten sam przypadek daje
`sform.duplicate-name` w wierszu drugiej nazwy, jak parser (33 przypadki). Pozostałe testy bez zmian.

## 2026-12-21: kontrolki QMS do zatwierdzenia (ADR 0056, kroki 1–4)

`due` na `<date>`, `<links>`, `<lifecycle>`, `<diff>`. Testy `TestDue`, `TestLinks`, `TestLifecycle`, `TestDiff`
(CTL-060–063); wzorce tekstowe czterech przykładów `qms-*` (zegar 2026-12-17) przejrzane; `xsdcheck` z dwoma nowymi
przypadkami (35); schematy przegenerowane. Pierwszy przebieg `TestRandomForms` odrzucił polskie dane podglądu w tekście
ASCII, więc dane przykładowe są po angielsku jak w `<history>`. Chrome (motyw ciemny, `/play/` na 8766): cztery
przykłady w grupie „QMS: do zatwierdzenia”; termin z trzema tonami, kliknięcie powiązania woła `OpenRelated`,
przejście woła `Move`; w różnicach w wierszu usunięte i wstawione słowo się stykały, dostały odstęp. Motywu jasnego
nie oglądałam.

## 2026-12-21: `<form width="full">` (ADR 0046 pkt 13)

`TestFullWidthForm` (FMT-010): klasa `sf-full`, reguły arkusza. Chrome, okno 1456 px, lista faktur demo z
`width="full"`: tabela na całą szerokość z marginesem, kolumna „Nabywca” (`grow`) bierze resztę miejsca, przyciski pod
tabelą przy prawej krawędzi. Okna modalnego z `full` i pasków narzędzi okna (pinezka) nie oglądałam. Pozostałe testy
bez zmian.

## 2026-12-21: `<measurements>` i termin w kolumnie (ADR 0056 kroki 5–6)

`TestMeasurements` (CTL-064): opisy wymagań (±, przedział, ≥, ≤; w ASCII `>=`), ocena, wynik poza granicami
z tłem wiersza i licznikiem, wpis niebędący liczbą, `required` przy przycisku domyślnym, zapis mimo wyniku poza
granicami. `TestDueColumn` (CTL-060). Pierwszy przebieg pokazał, że strona nie dostawała nowej oceny: rdzeń pomija
łatę elementu, który różni się tylko wartością przysłaną przez stronę, więc element wymusza przerysowanie
(`rt.force`) poza trybem pisania. `TestRandomForms` odrzucił `±` i `·` w tekście ASCII: znaki idą z zestawu
odbiorcy (`glyphs`). Chrome, ciemny motyw: wpis 5,98 przy granicy 6,00 daje „Poniżej dolnej granicy”, licznik
4 / 5 · poza granicami: 2, kursor przechodzi do następnego pola; kolumna terminów z trzema tonami.

## 2026-12-21: `<tiles>`, `<comments>`, `<causes>` (ADR 0056 kroki 7–9)

`TestTiles`, `TestComments`, `TestCauses` (CTL-065–067); wzorce tekstowe trzech przykładów przejrzane. `<links>` przeszedł
na wspólne części z `parts.go` bez zmiany HTML (wzorce bez różnic). Chrome, styl „Laboratorium”: kafelki z tonami
i strzałkami; uwagi z przyciskiem przy niezałatwionej (napis „Załatwione” mylił się ze stanem „Załatwiona”, zmieniony
na „Oznacz jako załatwioną”); w 5 × dlaczego numery znikały (wiersz jest siatką), stawia je licznik CSS. Wpis
czwartej odpowiedzi i Tab: pojawia się piąte pytanie, przyczyna źródłowa przechodzi niżej, ale kursor trafia za
element, nie do nowego pola.

## 2026-12-21: `<wizard>` (ADR 0057)

`TestWizard`, `TestWizardInTheFile` (CTL-068): licznik, odnośnik programu i zastąpiony napisem kreatora, Dalej
z pustym polem wymaganym zostaje, program zatrzymuje przejście, krok ukryty pominięty, przejście przez łaty
widoczności, Wstecz bez sprawdzania, Zakończ tylko na ostatnim kroku z wynikiem `finish`, Anuluj z `cancel`; dwa
nowe przypadki w `xsdcheck` (pierwszy przebieg: schemat zgłaszał regułę w wierszu `<form>`, parser w wierszu
kreatora; parser zgłasza teraz w wierszu `<form>`). Pierwsza nazwa kroku `<step>` zderzyła się ze stopniem skali
w `<matrix>` (panika rejestru), stąd `<page>`. Chrome, styl „Laboratorium”: okno na szarym tle w podglądzie, Dalej
z pustym „Plik skryptu” pokazuje „Wypełnij to pole”, Enter po wpisaniu przechodzi do kroku 2 (dziennik: `onstep`),
kursor w liście tabel. Esc i ostatniego kroku w przeglądarce nie oglądałam (są w teście).

## 2026-12-22: dane formularza `*.sdata.xml` (ADR 0061)

Commity 9de3a54, 6bb6636, 214709d. `TestGalleryDataRoundTrip` (DATA-001): dla 43 przykładów galerii dane wczytane
do podglądu wracają z `Window.Data` co do bajta (zapisy wyszukiwania pominięte, bo okno ich nie zwraca).
`TestReadDataProblems` (DATA-002): 9 rodzajów złego dokumentu, każdy z kodem. `TestLoadData` (DATA-003): pełny
obieg na formularzu z każdym rodzajem wartości i drzewem trzypoziomowym, sześć złych wartości z kodem i wierszem 2,
dane innego formularza odrzucone. `TestEverySampleRuns`, `TestPlayDataProblems` (DATA-004). `TestDataSchema` w
`xsdcheck` (DATA-005): schemat XSD 1.1 generowany dla każdego z 43 formularzy kompiluje się w goxsdgo i przyjmuje
jego dane; siedem złych dokumentów (kwota z przecinkiem, data `15.01.2027`, pozycja spoza listy, nieznana nazwa,
nieznane pole wiersza, tekst w polu liczby, powtórzona wartość) odrzuconych z wierszem 2. `TestDataCommands`
(DATA-006). Pierwszy obieg znalazł: listę `<transfer>` (pole `Values` bez `multiple`), mapę odpowiedzi
`<checklist>` o poziom wyżej niż w moim pliku, kwotę „1 250,50” przyjmowaną przez `ParseDecimal` (dane wymagają
cyfr z kropką). Pamięć typów podglądu (pytanie STUDIO): `reflect.StructOf` dla tego samego kształtu 100 000 razy
+3 KB sterty, dla 100 000 różnych kształtów jednopolowych +38 MB (go 1.26, M4). Chrome na 8766: karta „Dane” na
stronie Przegląd, zmiana wartości w danych zmienia podgląd, „99,50” daje „dane, wiersz 4: … [sform.data-value]”;
Wskaźniki i Plan miesiąca z polskimi danymi z plików.

## 2026-12-28: fuzzer dokumentu danych `FuzzData` (SAFE-003)

Zgłoszenie SLOGIC przed upublicznieniem: `ReadData` czyta pliki z zewnątrz, a nie miał fuzzera. `FuzzData`
(`sform/data_fuzz_test.go`) bierze dowolny dokument i jeden z formularzy galerii z własnym `.sdata.xml`: dokument
albo daje błędy z kodem `sform.*`, wierszem w dokumencie i treścią, albo zapisany przez `WriteTo` czyta się znowu
i zapisuje co do bajta tak samo, a wczytany do podglądu (`Preview{Data}`) daje bezpieczną stronę i dane okna, które
się czytają. Ziarna to dane galerii; `TestGalleryDataIsClean` sprawdza je tym samym sprawdzianem. Mac właściciela
(M4), na kodzie `02e8d3f` z fuzzerem: 90 s, `-parallel 2`, 1,08 mln wykonań, 24 nowe wejścia, bez znalezisk.
Kampania 24 h rdzenia na każdy fuzzer zlecona przez `fuzzboard submit` (wpis w `docs/test-log.md`).

## 2026-12-28: historia repozytorium bez binarki demo

Decyzja Michała przed upublicznieniem („tak przepisz aby usunąć”): binarka `cmd/sformdemo/sformdemo` (23 MB,
Mach-O) leżała w historii od dawnego `1947942`. `git filter-repo --invert-paths --path cmd/sformdemo/sformdemo`
przepisał wszystkie commity od tego miejsca (pierwszy niezmieniony: `ab63805`); drzewo plików ostatniego commita
jest identyczne co do bajta (`1c9ddad` przed i po), repozytorium ma 2,8 MB zamiast 24 MB. Skróty commitów
w dokumentach przepisane według mapy filter-repo; skróty w opisach commitów przepisał sam filter-repo. Starsze
skróty, które jeszcze krążą: `1947942` → `9de3a54`, `d5a880e` → `02e8d3f`, `a474b81` → `8ba70be`, `1c8af13` →
`39c6935`. Kampania fuzzingu zlecona przed przepisaniem biegnie na P16 w zadaniu `gosformgo/gosformgo-a474b81`;
jej kod to `8ba70be`.
