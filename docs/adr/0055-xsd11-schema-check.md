# 0055 Schemat XSD 1.1 z regułami parsera i sprawdzanie nim jako opt-in

Status: **przyjęte** · 2026-12-21 (prośba Michała w sesji SFORM; pkt 7: decyzja Michała z tego samego dnia). Rozszerza ADR 0042 (słownik i schemat XSD 1.0).

## Kontekst

Michał zapytał przez sesję STUDIO, czy XSD 1.1 mógłby zastąpić walidator formularzy w Go. Mamy własny walidator
XSD 1.1: goxsdgo v0.8.0 z modułem `xsd11` (XPath 2.0 z goxpath3go, podpisane tagi). Sesja XSD opisała, co daje:
asercje, typy warunkowe, `xs:unique`/`xs:key`, stałe kody błędów (`cvc-assertion`), wiersz, kolumnę i ścieżkę.
Michał (2026-12-21): „chcę sprawdzić jak zadziała nasz XSD 1.1, ale chcę aby to była opcja opt-in w sform, nawet do
tego stopnia, żeby można było bez tego kompilować (jak dziś), bo nasz *xsd ciągnie *xml oraz *xpath3, to może być
gruba binarka”.

## Decyzja

1. **[U] Opt-in, bez zależności w bibliotece.** `sform` dalej zależy tylko od biblioteki standardowej (K8,
   `TestDependencies`). Walidator jest w osobnym module `github.com/polestorm/gosformgo/xsdcheck` (katalog
   `xsdcheck/`, własny `go.mod`, zależy od goxsdgo v0.8.0 i goxsdgo/xsd11 v0.8.0). Program, który go nie importuje,
   nie ma w binarce ani goxsdgo, ani goxpath3go.
2. **[P] Zaczep w rdzeniu.** `sform.UseSchemaChecker(c SchemaChecker)` ustawia funkcję `func(src []byte) Errors`,
   którą `Parse` woła po własnych kontrolach na tekście pliku (gdy XML jest poprawny składniowo). Błąd sprawdzenia
   trafia do wyniku tylko wtedy, gdy parser nie zgłosił błędu z tym samym kodem: parser zostaje pełnym sprawdzeniem,
   schemat jest drugą opinią. `xsdcheck.Enable()` kompiluje schemat raz i ustawia zaczep; `Disable()` go zdejmuje;
   `Check(src)` sprawdza bez zaczepu.
3. **[P] Reguły przy elementach.** Element zapisuje swoje reguły w XPath 2.0 obok kontroli w Go (`asserts`
   w `register`), reguły całego formularza w `formAsserts` (stawiane na elemencie głównym, bo asercja widzi tylko
   swój element i jego zawartość). Część reguł wynika z rejestru (`assert.go`): atrybut dozwolony dopiero przy
   wartości innego (`When` w `Vocabulary`), `type` razem z `onclick`, opcje pytania bez pytania, ta sama zgoda
   i odmowa, nazwa razem z wartością w klamrach. `Vocabulary` wystawia je jako `ElementInfo.Asserts`
   (`AssertInfo`: `Test`, `Code`, `Message`).
4. **[P] Drugi schemat.** `sform.Schema11` (`sform schema -xsd11`, plik `schema/sform11.xsd`, pilnowany jak
   `sform.xsd` przez `TestSchemaIsCurrent`) to schemat 1.0 z `xs:assert`. Test asercji zaczyna się komentarzem
   XPath z kodem i komunikatem parsera: `(: sform.conflict: dragselect needs multiselect="true" :) not(...)`.
   goxsdgo oddaje test w `Error.Value`, a `sform.AssertOf` czyta z niego kod i komunikat. Schemat 1.0 się nie zmienia,
   bo edytory (VS Code z lemminx) znają tylko 1.0.
5. **[P] Kody.** Błąd asercji dostaje kod reguły parsera. Pozostałe błędy schematu dostają najbliższy kod biblioteki
   (atrybut spoza słownika `sform.unknown-attribute`, wartość spoza typu `sform.bad-value`, element nie na miejscu
   `sform.misplaced-element` albo `sform.unknown-element`, tekst `sform.unexpected-text`), a gdy go nie ma, nowy kod
   `sform.schema` z kodem reguły rekomendacji w komunikacie.
6. **[P] Porównanie w testach modułu.** `xsdcheck` sprawdza, że każdy plik `*.sform.xml`, który przyjmuje parser,
   przechodzi schemat 1.1, i że dla 32 złamanych reguł parser i schemat dają ten sam kod w tym samym wierszu (reguły
   formularza: w wierszu `<form>`). CI uruchamia moduł osobno, jak `tools/schemacheck`.

7. **[U] Parser w Go zostaje pełnym sprawdzeniem; XSD 1.1 go nie zastępuje** (Michał, 2026-12-21: „zostajemy przy
   obecnym układzie”). Rozważone i odrzucone: przeniesienie kontroli pliku z Go do asercji. Powody:
   - parser i tak zostaje, bo buduje drzewo i kontrakt (pola, procedury, typy wartości w klamrach); ubyłoby tylko
     ok. 100 miejsc zgłaszających błąd;
   - schemat nie sprawdzi zgodności z programem, nazw w całym formularzu z ich zasięgami, `name-conflict`, typów
     odwołań, atrybutów dziedziczonych z kontenerów (asercja nie widzi przodków), reguł opartych na danych w Go
     (zakazane skróty, formaty, ikony, `sform.Decimal`) ani naszych limitów rozmiaru;
   - komunikaty byłyby ogólne (bez wartości, która złamała regułę, bez podpowiedzi nazwy), reguły formularza
     wskazywałyby wiersz `<form>`, a jedna asercja daje jeden błąd zamiast każdego powtórzenia osobno;
   - biblioteka straciłaby K8 (goxsdgo, goxpath3go, goxmlgo, goregexgo), każdy program płaciłby ok. 3,1 MB
     i ok. 11 ms przy starcie, a sprawdzanie zależałoby od trybu 1.1 goxsdgo, wydanego 2026-12-21 (KI-19);
   - reguły w XPath są tekstem bez sprawdzenia przy kompilacji Go, a element dodany przez `register(...)` musiałby
     umieć je zapisać.

   Zysk z rezygnacji (sprawdzanie formatu bez Go, w każdym walidatorze XSD 1.1) daje już `schema/sform11.xsd`
   przy obecnym układzie: parser jest pełnym sprawdzeniem, schemat 1.1 przenosi te same reguły poza Go, a moduł
   `xsdcheck` pozwala porównać jedno z drugim.

8. **[U] Nazwy kontrolek w schemacie** (Michał, 2026-12-21). Oba schematy (1.0 i 1.1) mają na `<form>`
   `xs:unique` z selektorem po wszystkich nazwanych elementach, które nie mogą stać w zasięgu tabeli ani listy
   zapisów (`formNamed` w `schema.go`; dziś odpada tylko `<action>`). Selektor XSD nie zna warunków, więc element,
   który mógłby stać i w formularzu, i w wierszu, w ogóle by do niego nie wszedł; nowy taki element zmniejszy
   pokrycie, ale nie da fałszywego odrzucenia. Błąd `cvc-identity-constraint.4.1` to `sform.duplicate-name`,
   w wierszu drugiej nazwy, jak w parserze.

## Czego schemat nie wyraża (zostaje tylko w parserze)

- wszystko, co zależy od programu: pola rekordu w Go, odwołania `{Pole}`, `var` po stronie programu, `not-variable`;
- niepowtarzalność nazw w wierszu tabeli i w liście zapisów (`<action>` w tabeli) oraz `name-conflict` (ta sama
  nazwa jako kontrolka i procedura); nazwy kontrolek formularza pilnuje od 2026-12-21 `xs:unique` na `<form>`
  w obu schematach (pkt 8);
- reguły `var` (powtórzenia, `all` z innymi, atrybut stały), lista kontrolna, macierz, granice suwaka liczby, krok
  daty w minutach, pozycja w menu i pasku stanu, limity rozmiaru;
- komunikat: dla asercji ten sam sens co w parserze, ale ogólniejszy (np. bez nazwy powtórzonej wartości).

## Pomiar (2026-12-21, M4, orientacyjnie)

- Binarka z samym `sform.Parse`: 8,93 MB; z `xsdcheck.Enable()`: 12,00 MB (`-trimpath -ldflags="-s -w"`), czyli
  +3,1 MB.
- 45 plików repozytorium sprawdzonych schematem 1.1 w 7,5 ms łącznie (ok. 0,17 ms na plik); uruchomienie programu
  z kompilacją schematu kosztuje ok. 11 ms więcej (20 przebiegów, 0,67 s wobec 0,46 s).
- Schemat ma 70 asercji.

## Konsekwencje

- Nowa reguła w parserze powinna dostać asercję, gdy da się ją zapisać w XPath; test modułu `xsdcheck` wychwyci
  rozjazd tylko dla reguł z listy przypadków, więc przypadek dopisujemy razem z regułą.
- Edytor (STUDIO) może włączyć `xsdcheck`, żeby sprawdzić, jak zachowuje się XSD 1.1, bez zmiany wyniku dla
  poprawnych plików.
