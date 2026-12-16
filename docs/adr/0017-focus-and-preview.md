# 0017 Kursor po otwarciu i podgląd działający bez programu

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

Michał poprosił o wskazanie pola, w którym stoi kursor po uruchomieniu formularza (w Delphi `ActiveControl`),
z pytaniem, czy to ustawienie silnika, czy szablonu, oraz o stronę pokazującą wszystkie kontrolki, z plikiem
źródłowym obok i zmianą motywu. Dotychczasowy podgląd `/play/` rysował formularz bez programu: tabele były
puste, a drzewo, plan miesiąca i wybór zapisu nie działały.

## Decyzja

1. **[U] Kursor po otwarciu zapisuje plik formularza**: `<form focus="NIP">`. To zachowanie formularza, nie
   wygląd, więc nie należy do motywu; program może je zmienić.
2. **[P] Nazwa musi wskazywać kontrolkę, która może mieć kursor** (pole, przycisk, tabela, drzewo, plan);
   inna nazwa to błąd pliku. Zakładka i zwinięta grupa, w których stoi kontrolka, otwierają się same.
   Bez `focus` nic się nie zmienia: kursor nie stoi nigdzie (Delphi wybrałoby pierwszą kontrolkę).
3. **[P] W programie `f.NIP.SetFocus()`**, jak w Delphi: kursor przechodzi po zakończeniu procedury, wygrywa
   ostatnie wywołanie, a wywołanie przed pokazaniem okna ma pierwszeństwo przed `focus` z pliku. Działa też
   po `Ask` i `ShowModal`: kursor dostaje strona, która ładuje się po zamknięciu okna; bez
   wywołania wraca do przycisku, od którego okno otwarto.
4. **[P] `sform.Preview` uruchamia formularz bez programu** w zwykłym oknie tego samego silnika. Kontrakt
   mówi, czego brakuje: wiersze i listy dostają dane przykładowe, a każda procedura istnieje i tylko zgłasza,
   że ją zawołano. `ondelete` dodatkowo usuwa wiersz, bo w programie to ona o tym decyduje. `sform.Vocabulary`
   podaje elementy i atrybuty. Oba mają też posłużyć kreatorowi (ADR 0006).
5. **[P] Zapis pokazywany w komórce** może zamiast metody `String()` mieć pole ze znacznikiem `sform:"text"`.
6. **[U] Strona kontrolek** (`sformdemo`, adres `/play/`): spis wszystkich elementów, plik formularza do
   zmieniania, działający podgląd w ramce, wybór motywu, dziennik wywołań, lista atrybutów. Test pilnuje, że
   galeria pokazuje każdy element słownika.
7. **[U] Źródło jest kolorowane przez `gohighlightgo`** (Michał, 2026-12-15). **[P]** `cmd/sformdemo` jest przez to
   osobnym modułem z własnym `go.mod` (`replace` na `../..`), a biblioteka i `cmd/sform` zostają bez zależności
   (K8). Edytor to pokolorowany tekst pod polem z przezroczystymi literami; kolory liczy program po każdej
   zmianie, a do jego odpowiedzi zmienione wiersze widać zwykłym tekstem.

## Czego nie ma

- wyróżnienia kolorem pola, w którym stoi kursor: odłożone przez Michała, wystarczy do tego arkusz;
- wartości z kropką (`{Selected.Name}`) w podglądzie, tak jak w wiązaniu z programem.
