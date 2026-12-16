//go:build !darwin

package e5rt

import (
	"errors"
	"testing"
)

func TestNonDarwinGracefulDegradation(t *testing.T) {
	if _, err := Open(); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Open: got %v, want ErrUnsupported", err)
	}
	var lib Lib
	if _, err := lib.Sym("e5rt_execution_stream_create"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Lib.Sym: got %v, want ErrUnsupported", err)
	}
	if _, err := lib.Lookup("e5rt_execution_stream_create"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Lib.Lookup: got %v, want ErrUnsupported", err)
	}
	if got := lib.Resolved(); len(got) != 0 {
		t.Errorf("Lib.Resolved: got %v, want empty", got)
	}
}
