//go:build race

package jaccl

// raceEnabled reports whether the race detector is on; it adds allocations
// that allocation-count tests cannot attribute to the code under test.
const raceEnabled = true
