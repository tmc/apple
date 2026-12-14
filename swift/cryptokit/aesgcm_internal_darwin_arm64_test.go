//go:build darwin && arm64

package cryptokit

import (
	"errors"
	"testing"

	"github.com/tmc/swiftgo"
)

func TestCheckedNonceErrors(t *testing.T) {
	openErr := errors.New("test open failure")
	l := &Library{openErr: openErr}
	if n, err := l.newAESGCMNonce(); n != nil || !errors.Is(err, openErr) {
		t.Fatalf("nonce on failed library = (%v, %v), want open error", n, err)
	}

	l, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	// A previous error recorded by another call must not leak into this one.
	l.recordError(errors.New("earlier failure"))
	n, err := l.newAESGCMNonce()
	if err != nil {
		t.Fatal(err)
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if n, err := l.newAESGCMNonce(); n != nil || !errors.Is(err, swiftgo.ErrClosed) {
		t.Fatalf("nonce on closed library = (%v, %v), want ErrClosed", n, err)
	}
}
