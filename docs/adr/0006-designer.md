# 0006 Kreator graficzny

Status: **przyjęty** · 2026-12-14, uzupełniany do 2026-12-15 (rozmowa właściciela z Claude'em, sesja „GUI”)

Oznaczenia: **[U]** ustalone z właścicielem, **[P]** propozycja Claude'a bez wyraźnego potwierdzenia,
**[O]** otwarte. Numery punktów są wspólne dla ADR 0002–0006 i pochodzą z pierwotnego zapisu ustaleń
(`docs/adr/README.md`); odwołanie „pkt 19” znaczy to samo w każdym pliku.

## Decyzje

28. **[U] Własny kreator webowy zamiast Lazarusa** (kierunek): pokazuje to samo, co odbiorca HTML, układ
    kontenerowy zamiast pikseli, paleta ograniczona do obsługiwanych kontrolek.
29. **[P] Kolejność prac:** najpierw format, odbiorca HTML i wiązanie zdarzeń z formularzami pisanymi ręcznie;
    potem kilka prawdziwych formularzy; kreator dopiero wtedy, najlepiej jako tryb projektowania z tym samym
    odbiorcą. Kreator jest edytorem pliku sform i ma zachowywać komentarze oraz formatowanie.
