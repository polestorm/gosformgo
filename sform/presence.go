package sform

import (
	"cmp"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Presence of pages (ADR 0053): a program on the user's computer wants to know that the last window of the application
// was closed. A page with App.LastPageClosed keeps an open request under presencePath (an event stream that carries
// nothing); the program counts such requests by owner. When the counter drops to zero and nobody comes back within
// presenceGrace (a reload, a move to a modal window, a reconnect after sleep), the program calls LastPageClosed.

// presencePath is the address of the presence stream, relative to the program root.
const presencePath = "~presence"

const (
	defaultPresenceGrace = 5 * time.Second
	presenceKeepAlive    = 30 * time.Second // an empty comment, so that a proxy does not consider the connection dead
)

// presence counts open pages by owner key.
type presence struct {
	mu    sync.Mutex
	grace time.Duration // 0: defaultPresenceGrace (tests shorten it)
	pages map[string]*openPages
}

type openPages struct {
	n     int
	timer *time.Timer // waits whether someone comes back after the last page was closed
}

// servePresence holds the stream until the page closes it.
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
	rc.SetWriteDeadline(time.Time{}) // the server's WriteTimeout does not break the stream; without support the error means nothing
	fmt.Fprint(w, "retry: 1000\n\n") // after a break the browser comes back after a second, within presenceGrace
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
