//go:build race

package mdedit

// raceSlowdown: the race detector makes the code several times slower (about 13 times on TestLongInput), so time
// limits of tests are multiplied by it; an ordinary run keeps the limit as it is.
const raceSlowdown = 10
