//go:build darwin && arm64

package foundationmodels_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tmc/apple/swift/foundationmodels"
)

func TestLanguageModelSessionLive(t *testing.T) {
	lib, err := foundationmodels.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	model := lib.SystemLanguageModel().Default()
	if model == nil {
		t.Fatal("default language model returned nil")
	}
	defer model.Close()

	instructions := "Use terse responses."
	session := lib.LanguageModelSession().NewModelToolsInstructions(model, nil, &instructions)
	if session == nil {
		t.Fatalf("new language model session returned nil: %v", lib.Err())
	}
	defer session.Close()
	if session.IsResponding() {
		t.Fatal("new session is already responding")
	}
	transcript := session.Transcript()
	if transcript == nil {
		t.Fatal("session transcript returned nil")
	}
	defer transcript.Close()
	start := transcript.StartIndex()
	initial := transcript.EndIndex() - start
	if initial != 1 {
		t.Fatalf("new session transcript has %d entries, want 1 instructions entry", initial)
	}
	entry := transcript.GetAt(start)
	if entry == nil {
		t.Fatal("first transcript entry returned nil")
	}
	defer entry.Close()
	if got := entry.Description(); !strings.Contains(got, instructions) {
		t.Fatalf("first transcript entry = %q, want instructions %q", got, instructions)
	}

	limit := 16
	options := lib.GenerationOptions().NewSamplingTemperatureMaximumResponseTokens(nil, nil, &limit)
	if options == nil {
		t.Fatalf("new generation options returned nil: %v", lib.Err())
	}
	defer options.Close()
	if got, ok := options.MaximumResponseTokens(); !ok || got != limit {
		t.Fatalf("MaximumResponseTokens() = (%d, %v), want (%d, true)", got, ok, limit)
	}

	requireModel(t)

	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	response, err := session.RespondToOptionsStringGenerationOptions(ctx, "Reply with the word ready.", options)
	if err != nil {
		t.Fatalf("respond to prompt: %v", err)
	}
	if response == nil {
		t.Fatal("response returned nil")
	}
	defer response.Close()
	updated := session.Transcript()
	if updated == nil {
		t.Fatal("updated transcript returned nil")
	}
	defer updated.Close()
	if got := updated.EndIndex() - updated.StartIndex(); got <= initial {
		t.Fatalf("response left transcript at %d entries, want more than %d", got, initial)
	}
}

func requireModel(t *testing.T) {
	t.Helper()
	ok, reason, err := foundationmodels.Available()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Skipf("NOT_RUN: system language model unavailable (%s)", reason)
	}
	t.Log("system language model available")
}
