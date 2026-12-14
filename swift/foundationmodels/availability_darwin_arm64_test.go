//go:build darwin && arm64

package foundationmodels

import (
	"errors"
	"testing"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
)

func TestAvailability(t *testing.T) {
	ok, reason, err := Available()
	if err != nil {
		t.Fatal(err)
	}
	if ok != (reason == "") {
		t.Fatalf("Available() = %v, %q", ok, reason)
	}
	t.Logf("system language model available=%t reason=%q", ok, reason)
	m := SystemLanguageModelDefault()
	if m == nil {
		t.Fatal("nil default model")
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := modelAvailability(m); !errors.Is(err, swiftgo.ErrClosed) {
		t.Fatalf("closed model: %v", err)
	}
}

func TestAvailabilityCases(t *testing.T) {
	l := Default()
	a, err := l.NewSystemLanguageModelAvailabilityAvailable()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if ok, why, err := availability(a); !ok || why != "" || err != nil {
		t.Fatalf("available case = %v, %q, %v", ok, why, err)
	}
	typ, err := l.SystemLanguageModelAvailabilityUnavailableReason().SwiftType()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range reasons {
		t.Run(string(c.reason), func(t *testing.T) {
			addr, err := l.lib.Resolve(c.symbol)
			if err != nil {
				t.Fatal(err)
			}
			tag, err := swiftruntime.EnumCaseTag(addr)
			if err != nil {
				t.Fatal(err)
			}
			mv, err := swiftruntime.NewEnumEmpty(typ, tag)
			if err != nil {
				t.Fatal(err)
			}
			v, err := l.lib.Adopt(mv)
			if err != nil {
				mv.Destroy()
				t.Fatal(err)
			}
			p := &SystemLanguageModelAvailabilityUnavailableReason{lib: l, val: v}
			defer p.Close()
			a, err := l.NewSystemLanguageModelAvailabilityUnavailable(p)
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			if ok, why, err := availability(a); ok || why != c.reason || err != nil {
				t.Fatalf("unavailable case = %v, %q, %v", ok, why, err)
			}
		})
	}
}
