package sform

// Layout numbers shared by the stylesheet and the text renderer (ADR 0035 point 4). The stylesheet has them in rem;
// the TestLayoutMatchesStylesheet test makes sure that assets/*.css say the same.
const (
	panelMinRem   = 18 // the smallest width of a child in a row (sform.css, .sf-hz)
	narrowPageRem = 34 // below this width field labels go above the fields (sform.css, @media)
	narrowRem     = 8  // a width="narrow" field (sform.css)
	numberRem     = 10 // a number field (sform.css)
	charsPerRem   = 2  // text renderer: characters of a fixed-width font per 1rem
)

// chars converts rem from the stylesheet into characters.
func chars(rem int) int { return rem * charsPerRem }
