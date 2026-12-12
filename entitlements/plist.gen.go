// Code generated from Apple documentation for Bundle Resources Entitlements. DO NOT EDIT.

package entitlements

import (
	"bytes"
	"encoding/xml"
)

// Plist returns an XML entitlements property list enabling every non-empty key
// in keys as <true/>.
func Plist(keys ...string) []byte {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	buf.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	buf.WriteString(`<plist version="1.0">` + "\n<dict>\n")
	for _, key := range keys {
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
