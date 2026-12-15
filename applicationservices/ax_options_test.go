package applicationservices

import "testing"

func TestAXTrustedCheckOptions(t *testing.T) {
	if KAXTrustedCheckOptionPromptRef == 0 {
		t.Fatal("KAXTrustedCheckOptionPromptRef is 0")
	}
	if KAXTrustedCheckOptionPrompt != "AXTrustedCheckOptionPrompt" {
		t.Errorf("KAXTrustedCheckOptionPrompt = %q, want %q", KAXTrustedCheckOptionPrompt, "AXTrustedCheckOptionPrompt")
	}
	if KAXTrustedCheckOptionTargetBundleIdentifier == "" {
		t.Error("KAXTrustedCheckOptionTargetBundleIdentifier is empty")
	}
}
