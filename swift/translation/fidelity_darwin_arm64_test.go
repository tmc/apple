//go:build darwin && arm64

package translation_test

import (
	"testing"

	"github.com/tmc/apple/swift/translation"
)

func TestTranslationRequestRoundTrip(t *testing.T) {
	id := "test-request"
	request, err := translation.NewTranslationSessionRequestSourceTextClientIdentifier("bonjour", &id)
	if err != nil {
		t.Fatal(err)
	}
	defer request.Close()

	got, present, err := request.ClientIdentifier()
	if err != nil || !present || got != id {
		t.Fatalf("ClientIdentifier = %q, %t, %v, want %q, true, nil", got, present, err, id)
	}
	if err := request.SetClientIdentifier(nil); err != nil {
		t.Fatal(err)
	}
	if got, present, err := request.ClientIdentifier(); err != nil || present {
		t.Fatalf("ClientIdentifier after clearing = %q, %t, %v, want no identifier", got, present, err)
	}
	if err := request.SetSourceText("こんにちは"); err != nil {
		t.Fatal(err)
	}
	if got, err := request.SourceText(); err != nil || got != "こんにちは" {
		t.Fatalf("SourceText = %q, %v, want こんにちは, nil", got, err)
	}
}
