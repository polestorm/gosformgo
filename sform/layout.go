package sform

// Liczby układu wspólne dla arkusza i odbiorcy tekstowego (ADR 0035 pkt 4). Arkusz ma je w rem; test
// TestLayoutMatchesStylesheet pilnuje, że assets/*.css mówią to samo.
const (
	panelMinRem   = 18 // najmniejsza szerokość dziecka w rzędzie (sform.css, .sf-hz)
	narrowPageRem = 34 // poniżej tej szerokości etykiety pól idą nad pola (sform.css, @media)
	narrowRem     = 8  // pole width="narrow" (sform.css)
	numberRem     = 10 // pole liczby (sform.css)
	charsPerRem   = 2  // odbiorca tekstowy: znaki pisma o stałej szerokości na 1rem
)

// chars przelicza rem z arkusza na znaki.
func chars(rem int) int { return rem * charsPerRem }
