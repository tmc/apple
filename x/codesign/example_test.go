package codesign_test

import (
	"log"

	"github.com/tmc/apple/x/codesign"
)

func ExampleEnsureSigned() {
	const plist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>com.apple.security.virtualization</key>
	<true/>
</dict>
</plist>`

	if err := codesign.EnsureSigned(codesign.Options{
		Entitlements: []byte(plist),
		RequireKeys:  []string{"com.apple.security.virtualization"},
		GuardEnv:     "MYAPP_CODESIGN_DONE",
	}); err != nil {
		log.Fatal(err)
	}
}

func ExampleSignBinary() {
	if err := codesign.SignBinary("/path/to/binary", codesign.SignOptions{
		Force: true,
	}); err != nil {
		log.Fatal(err)
	}
}

func ExampleSignBinary_identity() {
	if err := codesign.SignBinary("/path/to/agent", codesign.SignOptions{
		Identity:   "Developer ID Application: Example Corp",
		Identifier: "com.example.agent",
		Force:      true,
	}); err != nil {
		log.Fatal(err)
	}
}
