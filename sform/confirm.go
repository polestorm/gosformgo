package sform

// Pytanie przed czynnością (ADR 0040): confirm="…" na tym, co się klika (przycisk, pozycja menu, przycisk paska),
// confirmdelete="…" na liście plików i tabeli, przed usunięciem. Pyta biblioteka, oknem Ask, zanim zawoła
// cokolwiek z programu, więc program (w Go czy w języku skryptowym) nie potrzebuje do tego kodu.

// confirmed mówi, czy czynność może iść dalej: bez atrybutu tak; z nim decyduje użytkownik w oknie z odpowiedziami
// „Tak” i „Nie” (domyślnie „Nie”, żeby Enter nie potwierdzał odruchowo). Bez App (podgląd, samo Bind) okna nie ma
// i czynność idzie bez pytania.
func (rt *Runtime) confirmed(n *Node, key string) bool {
	if _, ok := n.attrs[key]; !ok || rt.app == nil || rt.app.classes[askFormName] == nil {
		return true
	}
	text, _ := rt.textProp(n, key)
	if text == "" {
		return true
	}
	loc := rt.locale()
	yes := loc.msg("yes")
	return rt.showModal(askFormName, []any{&askForm{Question: Note{Text: text}, answers: []string{loc.msg("no"), yes}}}) == yes
}
