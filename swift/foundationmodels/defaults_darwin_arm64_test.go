//go:build darwin && arm64

package foundationmodels_test

import (
	"strings"
	"testing"

	swiftfoundation "github.com/tmc/apple/swift/foundation"
	fm "github.com/tmc/apple/swift/foundationmodels"
)

func TestFoundationModelsDefaults(t *testing.T) {
	model := fm.NewSystemLanguageModel()
	if model == nil {
		t.Fatal("default model constructor returned nil")
	}
	defer model.Close()
	locale := swiftfoundation.LocaleCurrent()
	if locale == nil {
		t.Fatal("current locale returned nil")
	}
	defer locale.Close()
	if got, want := model.SupportsCurrentLocale(), model.SupportsLocale(locale); got != want {
		t.Errorf("SupportsCurrentLocale() = %t, explicit current locale = %t", got, want)
	}

	instructions := "Use short sentences."
	session := fm.NewLanguageModelSessionInstructions(&instructions)
	if session == nil {
		t.Fatal("default string session returned nil")
	}
	defer session.Close()
	typed := fm.NewLanguageModelSessionTypedInstructions(nil)
	if typed == nil {
		t.Fatal("default typed session returned nil")
	}
	defer typed.Close()
	transcript := session.Transcript()
	if transcript == nil {
		t.Fatal("session transcript returned nil")
	}
	defer transcript.Close()
	restored := fm.NewLanguageModelSessionTranscript(transcript)
	if restored == nil {
		t.Fatal("default transcript session returned nil")
	}
	defer restored.Close()

	first := fm.NewTranscriptTextSegment("first")
	second := fm.NewTranscriptTextSegment("second")
	defer first.Close()
	defer second.Close()
	if first == nil || second == nil {
		t.Fatal("default text segment returned nil")
	}
	firstID, secondID := first.ID(), second.ID()
	if firstID == secondID {
		t.Fatalf("text segments share default ID %q", firstID)
	}
	for _, id := range []string{firstID, secondID} {
		parts := strings.Split(id, "-")
		uuid, err := swiftfoundation.NewUUIDString(id)
		if err != nil || uuid == nil {
			t.Fatalf("default ID = %q: %v", id, err)
		}
		if uuid.UUIDString() != id || len(parts) != 5 || !strings.HasPrefix(parts[2], "4") {
			t.Errorf("default ID %q is not a Swift version 4 UUID string", id)
		}
		uuid.Close()
	}
	content, err := fm.NewGeneratedContentJSON(`{"answer":42}`)
	if err != nil {
		t.Fatal(err)
	}
	defer content.Close()
	structured := fm.NewTranscriptStructuredSegment("parity", content)
	if structured == nil || structured.ID() == "" {
		t.Fatal("default structured segment has no ID")
	}
	defer structured.Close()

	feedback := session.LogFeedbackAttachmentWithoutIssues(nil, nil)
	if feedback == nil {
		t.Fatal("empty-issue feedback attachment returned nil")
	}
	defer feedback.Close()

	entry := fm.NewTranscriptInstructions(nil, nil)
	prompt := fm.NewTranscriptPrompt(nil)
	response := fm.NewTranscriptResponse(nil, nil)
	defer entry.Close()
	defer prompt.Close()
	defer response.Close()
	if entry == nil || prompt == nil || response == nil {
		t.Fatal("default transcript entry returned nil")
	}
}
