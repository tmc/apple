//go:build darwin && arm64

// This optional integration test requires the Swift compiler. It is outside
// the Go client's build and the ordinary module test suite.
package nativetool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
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
	for _, mode := range []string{"return", "throw", "cancel"} {
		t.Run(mode, func(t *testing.T) { checkTool(t, lib, mode) })
	}
}

func checkTool(t *testing.T, lib *swiftgo.Library, mode string) {
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	// Palette supplies the Swift witness. Only Go knows the identifier.
	var calls atomic.Int32
	execute := func(ctx context.Context, input json.RawMessage) (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		var args struct{ Room string }
		if err := json.Unmarshal(input, &args); err != nil {
			return "", err
		}
		if !strings.Contains(strings.ToLower(args.Room), "orchid") {
			return "", fmt.Errorf("unexpected tool argument %q", args.Room)
		}
		calls.Add(1)
		switch mode {
		case "throw":
			return "", errors.New("palette offline")
		case "cancel":
			cancel()
			return "", ctx.Err()
		}
		return "RIVER-514", nil
	}
	run, err := swiftclosure.LendEscapingAsyncFrameFunc(true, func(f *swiftclosure.Frame) error {
		// Swift lends the JSON argument and takes the result string.
		text, err := swiftgo.DecodeStringResult(f.X[0], f.X[1], false)
		if err != nil {
			return err
		}
		reply, err := execute(ctx, json.RawMessage(text))
		if err != nil {
			return err
		}
		out, err := swiftstring.FromUTF8(reply)
		if err != nil {
			return err
		}
		f.X[0], f.X[1] = uintptr(out.CountAndFlags), out.Object
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Close()
	// The fixture is built with library evolution. Its non-frozen result
	// is returned indirectly and owned by the caller.
	v, err := lib.CallIndirectValue(swiftcall.Plan{
		Symbol: "$s5Probe7fixtureyAA7PaletteVS2SYaYbKcF", IndirectResult: true,
		Args:   []swiftcall.ArgSpec{{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow}},
		Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
	}, "$s5Probe7PaletteVMa", swiftgo.RawArg(swiftcall.Arg{Lo: run.Function(), Hi: run.Context(), Kind: swiftcall.KindInt}))
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	run.Detach() // The Swift tool now holds the callback.
	if run.Destroyed() {
		t.Fatal("tool did not retain callback")
	}
	t.Log("native type", v.Type().Name())
	// Read the actual name through Tool's dispatch thunk, including for
	// a type defined outside the FoundationModels image.
	if mode == "return" {
		dup, err := fm.NewSession(fm.WithTools(fixture{v}, fixture{v}))
		if dup != nil || err == nil || !strings.Contains(err.Error(), `duplicate tool name "lookupPalette"`) {
			dup.Close()
			t.Fatalf("duplicate Swift tool: %v", err)
		}
	}
	s, err := fm.NewSession(fm.WithTools(fixture{v}), fm.WithInstructions("Use the lookupPalette tool to look up the room. Return the exact identifier from the tool."))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := s.Respond(ctx, "What is the paint color identifier for the orchid room? Check lookupPalette.", fm.WithDeterministic(), fm.WithMaxTokens(128))
	switch mode {
	case "return":
		if err != nil || !strings.Contains(got, "RIVER-514") {
			t.Fatalf("Go tool produced %q, %v", got, err)
		}
	case "throw":
		var native *swiftasync.Error
		if got != "" || !errors.As(err, &native) || !strings.Contains(native.Description, "palette offline") {
			t.Fatalf("Go tool failure produced %q, %v", got, err)
		}
		t.Logf("Go tool error through Swift: %s", native.Description)
	case "cancel":
		if got != "" || !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel from Go tool produced %q, %v", got, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := run.Err(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for !run.Destroyed() {
		if time.Now().After(deadline) {
			t.Fatal("tool callback still retained")
		}
		time.Sleep(time.Millisecond)
	}
	t.Logf("Go tool calls %d, response %q, callback destroyed", calls.Load(), got)
	if calls.Load() < 1 {
		t.Fatal("Go tool was never called with the requested room")
	}
}
