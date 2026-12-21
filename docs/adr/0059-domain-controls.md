# 0059. Kontrolki dziedzinowe: granica w rdzeniu, moduły później

Data: 2026-12-21. Stan: przyjęte [U] (Michał, 2026-12-21).

## Kontekst

Kontrolki QMS (ADR 0056) miały być ogólne, ale część z nich należy do jednej dziedziny. Z listy QMS ogólne okazały się
termin `duedays`, `<links>`, `<lifecycle>`, `<diff>`, `<tiles>`, `<comments>` i `<wizard>`; dziedzinowe są
`<measurements>` (pomiar z tolerancją) i `<causes>` (5 × dlaczego, czyli analiza przyczyn, ang. root cause analysis).
Nazwy elementów dziedzinowych brzmią tak samo ogólnie jak `<group>` czy `<row>`, a słownik podstawowy rósłby
o rozwiązania z wąskich dziedzin.

Rozważone:

- **wspólny znacznik z typem w atrybucie** (`<control family="QMS" type="RCA">`): odrzucone; łamie ustalenie
  „element to rodzaj kontrolki, atrybut to opcja” (ADR 0002–0006), schemat nie powie, które atrybuty pasują do typu,
  a w programie i tak każdy typ ma własny typ wartości;
- **makra składane z mniejszych części w pliku**: odrzucone; to logika w pliku formularza (parametry, podstawienia),
  której format nie dopuszcza;
- **przestrzenie nazw XML** (`<qms:whys xmlns:qms="…">`): właściwy zapis w pliku, ale sam prefiks niczego nie
  oddziela, dopóki ten sam pakiet rysuje elementy podstawowe i dziedzinowe. Sens ma dopiero z osobnym modułem, który
  dostarcza elementy przestrzeni przez publiczne API rozszerzeń. Sprawdzone: `encoding/xml` rozwiązuje prefiksy
  (sform już przenosi adres przestrzeni do nazwy elementu), ale nie zgłasza prefiksu niezadeklarowanego, co trzeba
  by sprawdzać samemu; goxsdgo sprawdza schematy z wieloma przestrzeniami, goxpathgo i goxpath3go obsługują je
  przez mapę prefiksów.

Zachowanie kontrolki (np. w `<causes>`: po n-tej odpowiedzi pojawia się pytanie n+1) jest opisane w Go, na serwerze:
zaczep `accept` przyjmuje wartości, `render` rysuje stan, rdzeń wysyła podmianę, a strona tylko wstawia HTML. XSD
opisuje, co wolno napisać, a wymagania (`requirements/`) prozą, co kontrolka robi; dla innej implementacji formatu
kontraktem są schemat i wymagania.

## Decyzja

1. **[U] Na razie bez modułów, API rozszerzeń i przestrzeni nazw.** Dwie kontrolki dziedzinowe tego nie uzasadniają:
   publiczne API zamroziłoby część rdzenia, a przestrzenie nazw dotknęłyby STUDIO, SLOGIC i schematu. Nazwy zostają
   (`<causes>`, `<measurements>`), pliki formularzy bez `xmlns`.
2. **[U] Granica jest zapisana i pilnowana.** Kontrolka dziedzinowa ma w rejestrze pole `domain` (dziś `"qms"`),
   rejestruje się we własnym pliku `<nazwa>.go` i ma własny CSS. `TestDomainBoundary` (przez `go/types`) sprawdza, że:
   - żaden plik rdzenia nie korzysta z deklaracji kontrolek dziedzinowych;
   - kontrolka dziedzinowa sięga do rdzenia tylko po to, co wymienia `sform/testdata/domain-api.txt`.
3. **Spis `domain-api.txt` to inwentarz, nie projekt API.** Pierwszy zapis (105 pozycji) pokazuje, jak głęboko dwie
   kontrolki sięgają dziś w rdzeń: rejestr, opis atrybutów, `Control`, pisarz HTML, odbiorca tekstowy, zapis liczb,
   `rt.force`. Nowa pozycja (`go test ./sform -run TestDomainBoundary -update`) poszerza przyszłe API, więc przegląd
   zmiany ją ocenia. Przy wydzielaniu ten spis trzeba zawęzić do świadomie zaprojektowanego API.
4. **[U] Warunek powrotu do tematu**, gdy zajdzie którekolwiek:
   - kontrolek dziedzinowych będzie około pięciu;
   - pojawi się druga dziedzina;
   - program będzie potrzebował sform bez nich (rozmiar, walidacja modułu w QMS).

   Wtedy plan: najpierw wąskie API rozszerzeń w rdzeniu (opis atrybutów, typ wartości, zaczepy zachowania `accept`
   i `event`, rysowanie przez ograniczony pisarz HTML z gotowymi częściami, rysowanie tekstu, CSS; bez dostępu do
   mechanizmu podmian i bez własnego JavaScriptu poza wyjątkami), sprawdzone przeniesieniem tych kontrolek do
   osobnego modułu włączanego przez program (np. `qms.Enable(app)`); potem przestrzeń nazw w pliku z osobnym
   schematem i plikiem wymagań dziedziny.

## Liczba pytań w `<causes>`

[U] (Michał, 2026-12-21): zostaje jak jest: `steps` (2–20), domyślnie 5. Piątka wynika z nazwy metody, nie z normy
(ISO 9001 pkt 10.2.1 b wymaga ustalenia przyczyn bez wskazania metody; 8D i AIAG CQI-20 wymieniają 5 × dlaczego bez
liczby kroków). Gdy okaże się potrzebne, kontrolka przejdzie do modułu QMS (punkt 4) albo wartość domyślną opisze
podręcznik.
