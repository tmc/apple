package oslog

import (
	"log/slog"
	"strings"
	"testing"
)

func TestLoggerClose(t *testing.T) {
	l := New("com.example.test", "close")
	if err := l.Close(); err != nil {
		t.Fatalf("Close() = %v, want nil", err)
	}
	// Second Close is a no-op.
	if err := l.Close(); err != nil {
		t.Fatalf("second Close() = %v, want nil", err)
	}
	if l.Enabled(TypeDefault) {
		t.Fatal("Enabled() = true after Close, want false")
	}
	// Logging after Close must not panic.
	l.Info("after close")

	// Nil and zero loggers are safe to close.
	var nilLogger *Logger
	if err := nilLogger.Close(); err != nil {
		t.Fatalf("nil.Close() = %v, want nil", err)
	}
	var zero Logger
	if err := zero.Close(); err != nil {
		t.Fatalf("zero.Close() = %v, want nil", err)
	}
}

func TestWriteAttrSkipsEmpty(t *testing.T) {
	tests := []struct {
		name   string
		groups []string
		attr   slog.Attr
		want   string
	}{
		{
			name: "empty attr",
			attr: slog.Attr{},
			want: "",
		},
		{
			name:   "empty attr in group",
			groups: []string{"http"},
			attr:   slog.Attr{},
			want:   "",
		},
		{
			name: "group containing only empty attrs",
			attr: slog.Group("g", slog.Attr{}, slog.Attr{}),
			want: "",
		},
		{
			name: "group with mixed empty and non-empty",
			attr: slog.Group("g", slog.Attr{}, slog.Int("n", 7)),
			want: " g.n=7",
		},
		{
			name: "non-empty attr",
			attr: slog.String("k", "v"),
			want: " k=v",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			writeAttr(&b, tt.groups, tt.attr)
			if got := b.String(); got != tt.want {
				t.Fatalf("writeAttr() = %q, want %q", got, tt.want)
			}
		})
	}
}
