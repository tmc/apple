package appletest

import (
	"bytes"
	"encoding/xml"
)

// Common macOS entitlements that work with ad-hoc signing.
const (
	Hypervisor     = "com.apple.security.hypervisor"
	Virtualization = "com.apple.security.virtualization"
)

// Plist returns an XML entitlements property list enabling every key in
// entitlements as <true/>.
func Plist(entitlements ...string) []byte {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	buf.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	buf.WriteString(`<plist version="1.0">` + "\n<dict>\n")
	for _, key := range entitlements {
		if key == "" {
			continue
		}
		buf.WriteString("\t<key>")
		_ = xml.EscapeText(&buf, []byte(key))
		buf.WriteString("</key>\n\t<true/>\n")
	}
	buf.WriteString("</dict>\n</plist>\n")
	return buf.Bytes()
}
