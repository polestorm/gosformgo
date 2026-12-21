package sform

import (
	"cmp"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Obecność stron (ADR 0053): program na komputerze użytkownika chce wiedzieć, że zamknięto ostatnie okno aplikacji.
// Strona z App.LastPageClosed trzyma otwarte żądanie pod presencePath (strumień zdarzeń, który nic nie niesie);
// program liczy takie żądania według właściciela. Gdy licznik spadnie do zera i przez presenceGrace nikt nie wróci
// (przeładowanie, przejście do okna modalnego, ponowne połączenie po uśpieniu), program woła LastPageClosed.

// presencePath to adres strumienia obecności, względem korzenia programu.
const presencePath = "~presence"

const (
	defaultPresenceGrace = 5 * time.Second
	presenceKeepAlive    = 30 * time.Second // pusty komentarz, żeby pośrednik nie uznał połączenia za martwe
)

// presence liczy otwarte strony według klucza właściciela.
type presence struct {
	mu    sync.Mutex
	grace time.Duration // 0: defaultPresenceGrace (testy skracają)
	pages map[string]*openPages
}

type openPages struct {
	n     int
	timer *time.Timer // czeka, czy ktoś wróci po zamknięciu ostatniej strony
}

// servePresence trzyma strumień, dopóki strona go nie zamknie.
func (a *App) servePresence(w http.ResponseWriter, r *http.Request, owner ownerInfo) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	rc := http.NewResponseController(w)
	rc.SetWriteDeadline(time.Time{}) // WriteTimeout serwera nie przerywa strumienia; bez obsługi błąd nic nie znaczy
	fmt.Fprint(w, "retry: 1000\n\n") // po zerwaniu przeglądarka wraca po sekundzie, w czasie presenceGrace
	if rc.Flush() != nil {
		return
	}
	a.opened(owner)
	defer a.left(owner)
	tick := time.NewTicker(presenceKeepAlive)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			fmt.Fprint(w, ":\n\n")
			if rc.Flush() != nil {
				return
			}
		}
	}
}

func (a *App) opened(owner ownerInfo) {
	p := &a.presence
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pages == nil {
		p.pages = map[string]*openPages{}
	}
	o := p.pages[owner.key]
	if o == nil {
		o = &openPages{}
		p.pages[owner.key] = o
	}
	if o.timer != nil {
		o.timer.Stop()
		o.timer = nil
	}
	o.n++
}

func (a *App) left(owner ownerInfo) {
	p := &a.presence
	p.mu.Lock()
	defer p.mu.Unlock()
	o := p.pages[owner.key]
	if o.n--; o.n > 0 {
		return
	}
	var t *time.Timer
	t = time.AfterFunc(cmp.Or(p.grace, defaultPresenceGrace), func() {
		p.mu.Lock()
		gone := p.pages[owner.key] == o && o.n == 0 && o.timer == t
		if gone {
			delete(p.pages, owner.key)
		}
		p.mu.Unlock()
		if gone {
			a.LastPageClosed(owner.value)
		}
	})
	o.timer = t
}
