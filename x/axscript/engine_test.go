//go:build darwin

package axscript

import (
	"bufio"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"rsc.io/script"
)

func TestSelector(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want selector
		rest []string
	}{
		{"combined", []string{"role=AXButton", "title=Save As", "id=a=b"}, selector{"AXButton", "Save As", "a=b"}, nil},
		{"value", []string{"title=Path", "Desktop", "5s"}, selector{title: "Path"}, []string{"Desktop", "5s"}},
		{"literal", []string{"id=field", "--", "title=foo"}, selector{id: "field"}, []string{"title=foo"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, rest, err := parseSelector(tt.args)
			if err != nil || got != tt.want || !slices.Equal(rest, tt.rest) {
				t.Fatalf("parseSelector(%q) = %v, %q, %v", tt.args, got, rest, err)
			}
		})
	}
	for _, args := range [][]string{nil, {"title="}, {"rol=AXButton"}, {"title=A", "title=B"}, {"id=x", "rol=Y"}, {"--", "foo"}} {
		if _, _, err := parseSelector(args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestEngine(t *testing.T) {
	for _, cfg := range []Config{{}, {App: "  "}, {App: "a", Timeout: -1}} {
		if _, err := NewEngine(cfg); err == nil {
			t.Errorf("accepted %+v", cfg)
		}
	}
	e, err := NewEngine(Config{App: "unused"})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if e.cfg.Timeout != 10*time.Second {
		t.Fatal(e.cfg.Timeout)
	}
	for _, name := range []string{"trusted", "screencapture", "app-running", "GOOS"} {
		if e.Conds[name] == nil {
			t.Errorf("missing condition %s", name)
		}
	}
	s, err := script.NewState(t.Context(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.CloseAndWait(io.Discard)
	for _, name := range []string{"app-activate", "click", "menu-click", "window-wait", "exists", "value-wait", "type", "select", "screenshot"} {
		cmd := e.Cmds[name]
		if cmd == nil {
			t.Fatalf("missing command %s", name)
		}
		var args []string
		if name == "app-activate" {
			args = []string{"extra"}
		}
		if _, err := cmd.Run(s, args...); !errors.Is(err, script.ErrUsage) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := e.Execute(s, "example", bufio.NewReader(strings.NewReader("echo hello\nstdout hello\n")), io.Discard); err != nil {
		t.Fatal(err)
	}
	if e.app != nil {
		t.Error("opened application before first AX operation")
	}
}

func TestWait(t *testing.T) {
	e, err := NewEngine(Config{App: "unused"})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, args := range [][]string{{"bad"}, {"0s"}, {"-2s"}, {"1s", "2s"}} {
		if err := e.wait(t.Context(), args, func() bool { return true }); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := e.wait(ctx, nil, func() bool {
		t.Fatal("polled after cancellation")
		return false
	}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := e.wait(t.Context(), nil, func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	if err := e.wait(t.Context(), []string{"1ms"}, func() bool { return false }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
