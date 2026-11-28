//go:build darwin && arm64

package foundationmodels_test

import (
	"strings"
	"testing"

	"github.com/tmc/apple/swift/foundationmodels"
)

func TestGeneratedContentJSONLive(t *testing.T) {
	gc, err := foundationmodels.NewGeneratedContentJSON(`{"greeting":"hello","count":42}`)
	if err != nil {
		t.Fatalf("NewGeneratedContentJSON: %v", err)
	}
	defer func() {
		if err := gc.Close(); err != nil {
			t.Errorf("gc.Close: %v", err)
		}
	}()

	if !gc.IsComplete() {
		t.Error("IsComplete() = false, want true")
	}
	got := gc.JSONString()
	if !strings.Contains(got, "hello") || !strings.Contains(got, "42") {
		t.Errorf("JSONString() = %q, want JSON containing hello and 42", got)
	}

	eq, err := foundationmodels.GeneratedContentEqual(gc, gc)
	if err != nil {
		t.Fatalf("GeneratedContentEqual: %v", err)
	}
	if !eq {
		t.Error("GeneratedContentEqual(gc, gc) = false, want true")
	}
}

func TestSystemLanguageModelDefaultLive(t *testing.T) {
	model := foundationmodels.SystemLanguageModelDefault()
	if model == nil {
		t.Fatal("SystemLanguageModelDefault returned nil")
	}
	defer func() {
		if err := model.Close(); err != nil {
			t.Errorf("model.Close: %v", err)
		}
	}()

	avail := model.Availability()
	if avail == nil {
		t.Fatal("Availability() returned nil")
	}
	defer avail.Close()

	t.Logf("SystemLanguageModel.IsAvailable()=%v Availability=%s", model.IsAvailable(), avail.String())
}
