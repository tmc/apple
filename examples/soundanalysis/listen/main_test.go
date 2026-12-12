package main

import "testing"

func TestInvalidCount(t *testing.T) {
	for _, n := range []int{-1, 0} {
		if err := run("", n, 0); err == nil || err.Error() != "-n must be positive" {
			t.Errorf("-n=%d: got %v, want count error", n, err)
		}
	}
}
