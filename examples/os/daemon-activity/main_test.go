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
		reason:  "daemon-activity test",
		samples: 50,
		period:  2 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"== Service Status ==",
		"service status :",
		"== Acquire Latency-Critical Guard ==",
		"assertion kind : PreventUserIdleSystemSleep",
		"== pmset Verification (Active) ==",
		"pmset live     : yes",
		"== High-Frequency Timer Wake Jitter",
		"p50            :",
		"p95            :",
		"p99            :",
		"== Release & pmset Verification (After Close) ==",
		"guard closed   : yes",
		"pmset live     : no",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\nfull output:\n%s", want, out)
		}
	}
	t.Logf("example output:\n%s", out)
}
