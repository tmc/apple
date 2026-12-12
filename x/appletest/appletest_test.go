package appletest

import (
	"strings"
	"testing"
)

func TestPlist(t *testing.T) {
	got := string(Plist(Hypervisor, Virtualization))
	for _, want := range []string{
		"<key>com.apple.security.hypervisor</key>",
		"<key>com.apple.security.virtualization</key>",
		"<true/>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Plist() missing %q:\n%s", want, got)
		}
	}
}

func TestPlistEscapesXML(t *testing.T) {
	got := string(Plist("com.example.<foo&bar>"))
	if !strings.Contains(got, "<key>com.example.&lt;foo&amp;bar&gt;</key>") {
		t.Fatalf("Plist() did not escape XML:\n%s", got)
	}
}
