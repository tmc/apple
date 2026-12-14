//go:build darwin && arm64

package foundationmodels

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
	"github.com/tmc/swiftgo/swiftproto"
)

type testTool struct {
	name, description string
	schema            *GenerationSchema
	err               error
	calls             atomic.Int32
}

func (t *testTool) Name() string                           { return t.name }
func (t *testTool) Description() string                    { return t.description }
func (t *testTool) Parameters() (*GenerationSchema, error) { return t.schema, t.err }
func (t *testTool) Execute(context.Context, json.RawMessage) (string, error) {
	t.calls.Add(1)
	return "unexpected call", nil
}

func TestGoToolRevocation(t *testing.T) {
	// Keep a Swift reference even after the public session is closed. A
	// late call through the real Swift witness must fail without entering Go.
	schema, err := SchemaFor[struct {
		Room string `json:"room"`
	}]()
	if err != nil {
		t.Fatal(err)
	}
	defer schema.Close()
	p := &testTool{name: "lookupPalette", description: "Returns the unique paint color identifier assigned to a room.", schema: schema}
	s, err := NewSession(WithGoTools(p), WithInstructions("Use lookupPalette to look up the room. Return the exact identifier from the tool."))
	if errors.Is(err, ErrUnavailable) {
		t.Skipf("NOT_RUN: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !schema.SwiftValue().Closed() {
		t.Fatal("session did not release the original schema")
	}
	copy, err := s.native.val.Clone()
	if err != nil {
		t.Fatal(err)
	}
	retained := &Session{native: &LanguageModelSession{lib: s.native.lib, val: copy}}
	defer retained.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	r, err := s.begin(ctx, "one request", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.end()
	id := s.tools[0].id
	if _, ok := activeTools.Load(id); !ok {
		t.Fatal("missing active tool")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, ok := activeTools.Load(id); ok {
		t.Fatal("tool still registered after Close")
	}
	got, err := retained.Respond(ctx, "What is the paint color identifier for the orchid room? Check lookupPalette.", WithDeterministic(), WithMaxTokens(128))
	var native *swiftasync.Error
	if got != "" || !errors.As(err, &native) || !strings.Contains(native.Description, swiftproto.ErrRevoked.Error()) || p.calls.Load() != 0 {
		t.Fatalf("retained response %q, error %v, calls %d", got, err, p.calls.Load())
	}
	t.Logf("retained Swift copy threw %s, calls to Go = %d", native.TypeName, p.calls.Load())
}

func TestGoToolValidation(t *testing.T) {
	one := &testTool{name: "lookup"}
	for _, tc := range []struct {
		name string
		opts []SessionOption
	}{
		{"nil", []SessionOption{WithGoTools(nil)}},
		{"typed nil", []SessionOption{WithGoTools((*testTool)(nil))}},
		{"blank", []SessionOption{WithGoTools(&testTool{name: " \t"})}},
		{"utf8", []SessionOption{WithGoTools(&testTool{name: "\xff"})}},
		{"duplicate", []SessionOption{WithGoTools(one, one)}},
		{"repeat", []SessionOption{WithGoTools(one), WithGoTools(&testTool{name: one.name})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewSession(tc.opts...)
			defer s.Close()
			if s != nil || err == nil || errors.Is(err, ErrUnavailable) || errors.Is(err, swiftgo.ErrClosed) {
				t.Fatalf("session %v, want invalid tool, got %v", s, err)
			}
		})
	}
}

func TestGoToolParameters(t *testing.T) {
	bad := errors.New("cannot build schema")
	for _, tc := range []struct {
		name string
		want error
	}{
		{"error", bad}, {"nil", swiftgo.ErrClosed}, {"closed", swiftgo.ErrClosed}, {"description", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schema, err := SchemaFor[struct{ City string }]()
			if err != nil {
				t.Fatal(err)
			}
			defer schema.Close()
			p := &testTool{name: "weather", schema: schema}
			switch tc.name {
			case "error":
				p.err = bad
			case "nil":
				p.schema = nil
			case "closed":
				schema.Close()
			case "description":
				p.description = "\xff"
			}
			tool := sessionTool{tool: p, name: p.name}
			v, err := tool.value()
			defer v.Close()
			if v != nil || err == nil || (tc.want != nil && !errors.Is(err, tc.want)) {
				t.Fatalf("tool = %v, error %v, want %v", v, err, tc.want)
			}
			if !p.schema.SwiftValue().Closed() {
				t.Fatal("Parameters result still open")
			}
		})
	}
}

func TestGoToolIsolation(t *testing.T) {
	// One option can be reused. A call already in progress may finish
	// after Close, but must not report its error to the next session.
	a := &testTool{name: "alpha"}
	b := &testTool{name: "beta"}
	opt := WithGoTools(a, b)
	start := func() (*Session, *request) {
		t.Helper()
		var err error
		for _, tool := range []*testTool{a, b} {
			tool.schema, err = SchemaFor[struct{ City string }]()
			if err != nil {
				t.Fatal(err)
			}
			defer tool.schema.Close()
		}
		s, err := NewSession(opt)
		if errors.Is(err, ErrUnavailable) {
			t.Skipf("NOT_RUN: %v", err)
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		r, err := s.begin(t.Context(), "test", nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(r.end)
		return s, r
	}
	first, r1 := start()
	second, r2 := start()
	id := first.tools[0].id
	v, ok := activeTools.Load(id)
	if !ok {
		t.Fatal("missing tool")
	}
	call := v.(toolCall)
	if call.tool != a || call.r != r1 {
		t.Fatal("wrong tool or request")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if _, ok := activeTools.Load(id); ok {
		t.Fatal("closed tool still registered")
	}
	if _, err := call.execute(t.Context(), nil); !errors.Is(err, context.Canceled) || a.calls.Load() != 0 {
		t.Fatalf("late Execute = %v, calls = %d", err, a.calls.Load())
	}
	late := errors.New("late tool failure")
	call.fail(late)
	if !errors.Is(r1.result(ErrUnavailable), late) || errors.Is(r2.result(ErrUnavailable), late) {
		t.Fatal("tool error went to the wrong session")
	}
	for i, tool := range second.tools {
		v, ok := activeTools.Load(tool.id)
		if !ok {
			t.Fatal("second session lost its tool")
		}
		got := v.(toolCall)
		if got.tool != []GoTool{a, b}[i] || got.r != r2 {
			t.Fatalf("wrong registration for %s", tool.name)
		}
	}
}

func TestGoToolMixedNames(t *testing.T) {
	const name = "lookupExtendedPalette"
	schema, err := SchemaFor[struct{ Room string }]()
	if err != nil {
		t.Fatal(err)
	}
	defer schema.Close()
	p := &testTool{name: name, schema: schema}
	tool := sessionTool{tool: p, name: name}
	v, err := tool.value()
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	native := WithTools(nativeGoTool{v})
	for _, opts := range [][]SessionOption{{native, WithGoTools(p)}, {WithGoTools(p), native}, {native, native}} {
		s, err := NewSession(opts...)
		defer s.Close()
		if s != nil || err == nil || !strings.Contains(err.Error(), "duplicate tool name") || !strings.Contains(err.Error(), name) {
			t.Fatalf("duplicate native name: %v", err)
		}
	}
}

// Cancel the Swift task while the parent Go request is still live.
func TestGoToolTaskCancellation(t *testing.T) {
	task, cancel := context.WithCancel(t.Context())
	defer cancel()
	r := &request{ctx: t.Context()}
	tool := taskTool{cancel: cancel}
	c := toolCall{sessionTool{tool: tool}, r}
	if _, err := c.execute(task, nil); !errors.Is(err, context.Canceled) || r.ctx.Err() != nil {
		t.Fatalf("tool error %v, request error %v", err, r.ctx.Err())
	}
}

type taskTool struct {
	GoTool
	cancel context.CancelFunc
}

func (t taskTool) Execute(ctx context.Context, _ json.RawMessage) (string, error) {
	t.cancel()
	select {
	case <-ctx.Done():
		// A late success must not clear cancellation.
		return "late result", nil
	case <-time.After(5 * time.Second):
		return "", errors.New("tool never observed task cancellation")
	}
}
