//go:build darwin && arm64

// This optional integration test requires the Swift compiler. It is outside
// the Go client's build and the ordinary module test suite.
package nativetool

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
)

type fixture struct{ v *swiftgo.Value }

func (f fixture) SwiftValue() *swiftgo.Value            { return f.v }
func (f fixture) SwiftType() (swiftruntime.Type, error) { return f.v.Type(), nil }

func TestNativeTool(t *testing.T) {
	available, why, err := fm.Available()
	if err != nil {
		t.Fatal(err)
	}
	if !available {
		t.Skipf("NOT_RUN: %s", why)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	path := filepath.Join(t.TempDir(), "libProbe.dylib")
	cmd := exec.CommandContext(ctx, "xcrun", "swiftc", "-parse-as-library", "-module-name", "Probe",
		"-O", "-enable-library-evolution", "-target", "arm64-apple-macos26.0",
		"-emit-library", "Palette.swift", "-o", path)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build native tool: %v\n%s", err, output)
	}
	lib, err := swiftgo.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	// The fixture is built with library evolution. Its non-frozen result
	// is returned indirectly and owned by the caller.
	v, err := lib.CallIndirectValue(swiftcall.Plan{
		Symbol: "$s5Probe7fixtureAA7PaletteVyF", IndirectResult: true,
		Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
	}, "$s5Probe7PaletteVMa")
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	t.Log("native type", v.Type().Name())
	s, err := fm.NewSession(fm.WithTools(fixture{v}), fm.WithInstructions("Use the lookupPalette tool to look up the room. Return the exact identifier from the tool."))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := s.Respond(ctx, "What is the paint color identifier for the orchid room? Check lookupPalette.", fm.WithDeterministic(), fm.WithMaxTokens(128))
	if err != nil {
		t.Fatal(err)
	}
	n, err := lib.CallScalar(swiftcall.Plan{Symbol: "$s5Probe5countSiyF", Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("tool calls %d, response %q", n.R1, got)
	if n.R1 < 1 || !strings.Contains(got, "RIVER-514") {
		t.Fatal("native Tool response mismatch")
	}
}
