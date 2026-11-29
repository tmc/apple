//go:build darwin

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	var buf bytes.Buffer
	err := run(context.Background(), &buf, config{
		duration: 150 * time.Millisecond,
		interval: 50 * time.Millisecond,
		tokens:   128,
	})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"== Host Status ==",
		"thermal state :",
		"power source  :",
		"[watch #1]",
		"== Benchmark Qualification & Energy Summary ==",
		"gate verdict  :",
		"efficiency    :",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\nfull output:\n%s", want, out)
		}
	}
	t.Logf("example output:\n%s", out)
}
