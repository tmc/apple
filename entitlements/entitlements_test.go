package entitlements

import (
	"fmt"
	"strings"
	"testing"
)

func TestWellKnownEntitlements(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Hypervisor", Hypervisor, "com.apple.security.hypervisor"},
		{"Virtualization", Virtualization, "com.apple.security.virtualization"},
		{"AppSandbox", AppSandbox, "com.apple.security.app-sandbox"},
		{"NetworkClient", NetworkClient, "com.apple.security.network.client"},
		{"NetworkServer", NetworkServer, "com.apple.security.network.server"},
		{"CSAllowJIT", CSAllowJIT, "com.apple.security.cs.allow-jit"},
		{"VMHypervisor", VMHypervisor, "com.apple.vm.hypervisor"},
		{"VMNetworking", VMNetworking, "com.apple.vm.networking"},
		{"KeychainAccessGroups", KeychainAccessGroups, "keychain-access-groups"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestPlist(t *testing.T) {
	data := string(Plist(Hypervisor, "", Virtualization))
	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<key>com.apple.security.hypervisor</key>`,
		`<key>com.apple.security.virtualization</key>`,
		`<true/>`,
	} {
		if !strings.Contains(data, want) {
			t.Errorf("Plist output missing %q:\n%s", want, data)
		}
	}
	if strings.Count(data, "<key>") != 2 {
		t.Errorf("expected 2 <key> entries (empty key skipped), got:\n%s", data)
	}
}

func ExamplePlist() {
	fmt.Print(string(Plist(Hypervisor)))
	// Output:
	// <?xml version="1.0" encoding="UTF-8"?>
	// <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
	// <plist version="1.0">
	// <dict>
	// 	<key>com.apple.security.hypervisor</key>
	// 	<true/>
	// </dict>
	// </plist>
}
