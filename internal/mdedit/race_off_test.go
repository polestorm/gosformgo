//go:build !race

package mdedit

// raceSlowdown: without the race detector time limits stay as they are (race_on_test.go).
const raceSlowdown = 1
