# 0038 Pasek narzędzi: `<toolbar>`, `<tool>`

Status: przyjęta · 2026-12-17

## Kontekst

ADR 0004 pkt 17: pasek narzędzi miał przyjść po menu. Michał (2026-12-17) poprosił o niego od razu, po menu
(ADR 0037), i rozstrzygnął trzy pytania: tylko ikony, zawijanie, tylko na górze. Akcji jak `TActionList` nie ma
(ADR 0004 pkt 18), więc przycisk paska ma własne `onclick`, podpis i dostępność.

## Decyzja

1. **[U] Pasek jest teraz, przed v0.1.0** (decyzja Michała z 2026-12-17).
2. **[U] Tylko ikony.** Podpis (`caption`) jest wymagany, ale widać go jako podpowiedź (`title`) i czyta go
   czytnik ekranu (`aria-label`); `icon` też jest wymagana. Bez `ShowCaptions` z Delphi.
3. **[U] Za wąski pasek zawija się** do następnego rzędu; bez przycisku „»” z resztą w liście.
4. **[U] Tylko na górze formularza**, jak menu: grupa `@top` w rejestrze. Menu i pasek stoją przed resztą treści,
   każdy najwyżej raz, w dowolnej kolejności (zwykle menu, potem pasek).
5. **[P] Składnia jak `TToolBar`/`TToolButton`:**

   ```xml
   <toolbar>
     <tool name="ToolSave" icon="save" caption="Zapisz" onclick="SaveClick"/>
     <separator/>
     <tool name="ToolFilter" icon="filter" caption="Filtr" toggle="true" onclick="FilterClick"/>
   </toolbar>
   ```

   Program: `sform.ToolButton` (stan jak przycisku i `Down`). To samo polecenie co w menu woła tę samą procedurę.
6. **[P] Przycisk przełączany** (`toggle="true"`, jak `Style = tbsCheck`): kliknięcie zmienia `Down` przed
   procedurą, a program może go ustawić sam. Wymaga `name`, bo stan trzyma program; `down="true"` daje stan
   początkowy. Strona pokazuje go przez `aria-pressed`. Rdzeń dostał ogólny hak `press` (działa po kliknięciu
   dostępnego elementu, przed `onclick`).
7. **[P] Klawiatura jak w wzorcu ARIA `toolbar`:** pasek to jedno miejsce w kolejności Tab, strzałki w lewo
   i w prawo chodzą po dostępnych przyciskach (z zawinięciem), Home i End skaczą na początek i koniec.
8. **[P] Tekst:** podpisy w nawiasach przycisku (w tekście nie ma ikon), wciśnięty jak przycisk domyślny,
   wyłączony jak wyłączony przycisk, grupy rozdziela `│`; za długi wiersz zawija się jak na stronie.

## Konsekwencje

- Pasek nie ma skrótów: skrót należy do pozycji menu (ADR 0037).
- Gdy to samo polecenie stoi w menu i na pasku, dostępność ustawia się w obu miejscach. Jeśli to zacznie uwierać,
  wracamy do akcji (ADR 0004 pkt 18).
