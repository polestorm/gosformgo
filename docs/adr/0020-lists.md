# 0020 Listy do układania: `<sortlist>` i `<transfer>`

Status: przyjęta w części [U], reszta [P] do potwierdzenia · 2026-12-15

## Kontekst

Michał potrzebuje listy, której kolejność układa użytkownik przeciąganiem, i dwóch paneli „Dostępne” i „Wybrane”,
między którymi pozycje się przenosi.

## Decyzja

1. **[U] Dwa osobne elementy:**

   ```xml
   <sortlist name="Columns" label="Kolumny wydruku" onchange="ColumnsChange">
     <item value="no" label="Lp." enabled="false"/>
     <item value="product" label="Towar"/>
   </sortlist>
   <transfer name="Auditors" label="Audytorzy" source="People" ordered="true" required="true"/>
   ```

2. **[P] `sform.SortList` ma `Items []Item`**: pozycje w bieżącej kolejności. Na początku są to `<item>` z pliku,
   a program może wpisać własne. Osobnego źródła (`source`) nie ma, bo lista i tak należy do programu.
3. **[P] `sform.Transfer` ma `Values []string`**: wartości wybranych. Wszystkie pozycje podaje plik albo `source`,
   jak w `<choice>`. Wartość, której nie ma wśród pozycji, widać wśród wybranych; nic nie znika po cichu.
4. **[P] `ordered="true"`** pozwala układać kolejność wybranych. Bez niego stoją w kolejności wszystkich pozycji.
   `required="true"` znaczy co najmniej jedną wybraną.
5. **[P] Trzy równorzędne sposoby**: mysz (przeciągnięcie, a w panelach dwuklik), klawisze (Alt ze strzałką
   przesuwa, Enter przenosi, Delete usuwa z wybranych, Shift i Ctrl albo Cmd zaznaczają kilka, litera szuka)
   i przyciski. Palcem przeciąga się za uchwyt, bo reszta listy się przewija.
6. **[P] Pozycja wyłączona stoi na swoim miejscu**, w liście i w panelu; pozostałe układają się wokół niej.
7. **[P] Układa program.** Strona pamięta tylko zaznaczenie. Wysyła prośbę z wartościami pozycji, nie z numerami,
   więc zmiana listy przez program w międzyczasie nie przesunie czego innego. `onchange` tylko przy rzeczywistej
   zmianie.
8. **[U] Pole szukania nad „Dostępne”** (`filterable="true"`). Szuka strona, bez względu na wielkość liter i znaki
   diakrytyczne; słowa mogą być w dowolnej kolejności. Wpisanie zaznacza pierwszą pasującą pozycję, Enter ją
   przenosi, Esc czyści pole. Odfiltrowanych pozycji nie da się przenieść.

## Czego nie ma

- szukania przez program (`Find`, jak w `<lookup>`): wszystkie pozycje są na stronie, więc lista tysięcy się tu nie nadaje;
- przeciągania między różnymi kontrolkami;
- obu elementów w kolumnie tabeli.
