package plist

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// UID represents a unique identifier used in NSKeyedArchiver binary plists.
// In keyed archives, UID values reference objects in the $objects array.
// UID implements [fmt.Stringer], [encoding.TextMarshaler],
// [encoding.TextUnmarshaler], and the json marshal/unmarshal interfaces.
type UID uint64

// String returns a human-readable representation like "UID(42)".
func (u UID) String() string {
	return fmt.Sprintf("UID(%d)", uint64(u))
}

// MarshalText encodes the UID as a decimal string.
func (u UID) MarshalText() ([]byte, error) {
	return strconv.AppendUint(nil, uint64(u), 10), nil
}

// UnmarshalText decodes a decimal string into a UID.
func (u *UID) UnmarshalText(b []byte) error {
	val, err := strconv.ParseUint(string(b), 10, 64)
	if err != nil {
		return fmt.Errorf("unmarshal uid: %w", err)
	}
	*u = UID(val)
	return nil
}

// MarshalJSON encodes the UID as a JSON number.
func (u UID) MarshalJSON() ([]byte, error) {
	return strconv.AppendUint(nil, uint64(u), 10), nil
}

// UnmarshalJSON decodes a JSON number into a UID.
func (u *UID) UnmarshalJSON(b []byte) error {
	val, err := strconv.ParseUint(string(b), 10, 64)
	if err != nil {
		return fmt.Errorf("unmarshal uid: %w", err)
	}
	*u = UID(val)
	return nil
}

// Format represents a plist format.
type Format int

const (
	FormatXML Format = iota
	FormatBinary
	FormatJSON
)

// DetectFormat detects the plist format from data.
func DetectFormat(data []byte) Format {
	if len(data) >= 6 && string(data[:6]) == "bplist" {
		return FormatBinary
	}
	// JSON may contain a single scalar.
	for _, b := range data {
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
			continue
		}
		if strings.IndexByte(`{["-0123456789tfn`, b) >= 0 {
			return FormatJSON
		}
		break
	}
	return FormatXML
}

// Parse parses plist data from a reader (auto-detects format).
func Parse(r io.Reader) (any, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseBytes(data)
}

// ParseFile parses a plist file (auto-detects format).
func ParseFile(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseBytes(data)
}

// ParseBytes parses plist data (auto-detects format).
func ParseBytes(data []byte) (any, error) {
	switch DetectFormat(data) {
	case FormatBinary:
		return parseBinary(data)
	case FormatJSON:
		return parseJSON(data)
	default:
		return parseXML(data)
	}
}

// parseJSON parses JSON plist data.
func parseJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("plist: trailing JSON data")
	}
	return normalizeJSON(v)
}

func normalizeJSON(v any) (any, error) {
	switch val := v.(type) {
	case map[string]any:
		for k, x := range val {
			n, err := normalizeJSON(x)
			if err != nil {
				return nil, err
			}
			val[k] = n
		}
	case []any:
		for i, x := range val {
			n, err := normalizeJSON(x)
			if err != nil {
				return nil, err
			}
			val[i] = n
		}
	case json.Number:
		// Parse integers directly so a float64 round trip cannot change them.
		if val != "-0" && !strings.ContainsAny(string(val), ".eE") {
			return val.Int64()
		}
		f, err := val.Float64()
		if err != nil {
			return nil, err
		}
		if f == 0 && math.Signbit(f) {
			return f, nil
		}
		if f == math.Trunc(f) && f >= -0x1p63 && f < 0x1p63 {
			return int64(f), nil
		}
		return f, nil
	}
	return v, nil
}

// parseXML parses XML plist data.
func parseXML(data []byte) (any, error) {
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	name, err := nextElement(decoder)
	if err != nil {
		return nil, err
	}
	if name != "plist" {
		return nil, fmt.Errorf("plist: expected <plist>, got <%s>", name)
	}
	v, err := parseXMLValue(decoder)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, fmt.Errorf("plist: missing value")
	}
	name, err = nextElement(decoder)
	if err != nil {
		return nil, err
	}
	if name != "" {
		return nil, fmt.Errorf("plist: unexpected <%s> after value", name)
	}
	if _, err := nextElement(decoder); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("plist: multiple root elements")
	}
	return v, nil
}

// nextElement returns the next start tag, or "" at the matching end tag.
// The XML decoder checks that start and end tags match.
func nextElement(decoder *xml.Decoder) (string, error) {
	for {
		tok, err := decoder.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return t.Name.Local, nil
		case xml.EndElement:
			return "", nil
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return "", fmt.Errorf("plist: unexpected text outside value")
			}
		}
	}
}

func parseXMLValue(decoder *xml.Decoder) (any, error) {
	name, err := nextElement(decoder)
	if err != nil {
		return nil, err
	}
	switch name {
	case "":
		return nil, nil
	case "dict":
		return parseXMLDict(decoder)
	case "array":
		var result []any
		for {
			val, err := parseXMLValue(decoder)
			if err != nil {
				return nil, err
			}
			if val == nil {
				return result, nil
			}
			result = append(result, val)
		}
	}
	text, err := parseXMLText(decoder, name)
	if err != nil {
		return nil, err
	}
	switch name {
	case "string":
		return text, nil
	case "integer":
		return strconv.ParseInt(text, 10, 64)
	case "real":
		return strconv.ParseFloat(text, 64)
	case "true", "false":
		if strings.TrimSpace(text) != "" {
			return nil, fmt.Errorf("plist: unexpected text in <%s>", name)
		}
		return name == "true", nil
	case "data":
		return base64.StdEncoding.DecodeString(strings.Join(strings.Fields(text), ""))
	case "date":
		return time.Parse(time.RFC3339, text)
	default:
		return nil, fmt.Errorf("plist: unknown element <%s>", name)
	}
}

func parseXMLDict(decoder *xml.Decoder) (map[string]any, error) {
	result := make(map[string]any)
	for {
		name, err := nextElement(decoder)
		if err != nil {
			return nil, err
		}
		if name == "" {
			return result, nil
		}
		if name != "key" {
			return nil, fmt.Errorf("plist: expected <key>, got <%s>", name)
		}
		key, err := parseXMLText(decoder, "key")
		if err != nil {
			return nil, err
		}
		value, err := parseXMLValue(decoder)
		if err != nil {
			return nil, err
		}
		if value == nil {
			return nil, fmt.Errorf("plist: missing value for key %q", key)
		}
		result[key] = value
	}
}

func parseXMLText(decoder *xml.Decoder, endTag string) (string, error) {
	var text strings.Builder

	for {
		tok, err := decoder.Token()
		if err != nil {
			return "", err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			return "", fmt.Errorf("plist: unexpected <%s> in <%s>", t.Name.Local, endTag)
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			if t.Name.Local == endTag {
				return text.String(), nil
			}
		}
	}
}

// Binary plist parsing
func parseBinary(data []byte) (any, error) {
	if len(data) < 32 {
		return nil, fmt.Errorf("plist: binary plist too short")
	}
	if string(data[:6]) != "bplist" {
		return nil, fmt.Errorf("plist: not a binary plist")
	}

	// Parse trailer (last 32 bytes)
	trailer := data[len(data)-32:]
	offsetSize := int(trailer[6])
	objectRefSize := int(trailer[7])
	numObjects := int(binary.BigEndian.Uint64(trailer[8:16]))
	topObject := int(binary.BigEndian.Uint64(trailer[16:24]))
	offsetTableOffset := int(binary.BigEndian.Uint64(trailer[24:32]))

	if offsetSize == 0 || offsetSize > 8 {
		return nil, fmt.Errorf("plist: invalid offset size: %d", offsetSize)
	}
	if objectRefSize == 0 || objectRefSize > 8 {
		return nil, fmt.Errorf("plist: invalid object ref size: %d", objectRefSize)
	}
	if numObjects < 0 || numObjects > len(data) {
		return nil, fmt.Errorf("plist: invalid object count: %d", numObjects)
	}
	if offsetTableOffset < 0 || offsetTableOffset+numObjects*offsetSize > len(data)-32 {
		return nil, fmt.Errorf("plist: offset table overflows data")
	}

	// Parse offset table
	offsets := make([]int, numObjects)
	for i := 0; i < numObjects; i++ {
		offset := 0
		for j := 0; j < offsetSize; j++ {
			offset = offset<<8 | int(data[offsetTableOffset+i*offsetSize+j])
		}
		if offset < 0 || offset >= len(data) {
			return nil, fmt.Errorf("plist: offset %d out of bounds at index %d", offset, i)
		}
		offsets[i] = offset
	}

	bp := &binaryParser{data: data, offsets: offsets, objectRefSize: objectRefSize}
	return bp.parseObject(topObject)
}

type binaryParser struct {
	data          []byte
	offsets       []int
	objectRefSize int
}

func (bp *binaryParser) parseObject(index int) (any, error) {
	if index >= len(bp.offsets) {
		return nil, fmt.Errorf("plist: invalid object index: %d", index)
	}
	offset := bp.offsets[index]
	if offset >= len(bp.data) {
		return nil, fmt.Errorf("plist: invalid offset: %d", offset)
	}

	marker := bp.data[offset]
	objType := marker >> 4
	objInfo := int(marker & 0x0F)

	switch objType {
	case 0x0: // null, bool, fill
		switch objInfo {
		case 0x0:
			return nil, nil
		case 0x8:
			return false, nil
		case 0x9:
			return true, nil
		}
	case 0x1: // int
		size := 1 << objInfo
		return bp.parseInt(offset+1, size)
	case 0x2: // real
		size := 1 << objInfo
		return bp.parseReal(offset+1, size)
	case 0x3: // date
		return bp.parseDate(offset + 1)
	case 0x4: // data
		length, dataOffset, err := bp.parseLength(offset, objInfo)
		if err != nil {
			return nil, err
		}
		if dataOffset+length > len(bp.data) {
			return nil, fmt.Errorf("plist: data object out of bounds at offset %d", offset)
		}
		return append([]byte(nil), bp.data[dataOffset:dataOffset+length]...), nil
	case 0x5: // ascii string
		length, dataOffset, err := bp.parseLength(offset, objInfo)
		if err != nil {
			return nil, err
		}
		if dataOffset+length > len(bp.data) {
			return nil, fmt.Errorf("plist: string object out of bounds at offset %d", offset)
		}
		return string(bp.data[dataOffset : dataOffset+length]), nil
	case 0x6: // unicode string
		length, dataOffset, err := bp.parseLength(offset, objInfo)
		if err != nil {
			return nil, err
		}
		return bp.parseUTF16(dataOffset, length)
	case 0x8: // uid
		size := objInfo + 1
		val, err := bp.parseInt(offset+1, size)
		if err != nil {
			return nil, err
		}
		return UID(val), nil
	case 0xA: // array
		length, dataOffset, err := bp.parseLength(offset, objInfo)
		if err != nil {
			return nil, err
		}
		return bp.parseArray(dataOffset, length)
	case 0xD: // dict
		length, dataOffset, err := bp.parseLength(offset, objInfo)
		if err != nil {
			return nil, err
		}
		return bp.parseDict(dataOffset, length)
	}

	return nil, fmt.Errorf("plist: unknown object type: %x at offset %d", marker, offset)
}

func (bp *binaryParser) parseLength(offset, objInfo int) (int, int, error) {
	if objInfo == 0x0F {
		if offset+1 >= len(bp.data) {
			return 0, 0, fmt.Errorf("plist: length marker out of bounds at offset %d", offset)
		}
		intMarker := bp.data[offset+1]
		intSize := 1 << (intMarker & 0x0F)
		if offset+2+intSize > len(bp.data) {
			return 0, 0, fmt.Errorf("plist: length value out of bounds at offset %d", offset)
		}
		length, err := bp.parseInt(offset+2, intSize)
		if err != nil {
			return 0, 0, err
		}
		return int(length), offset + 2 + intSize, nil
	}
	return objInfo, offset + 1, nil
}

func (bp *binaryParser) parseInt(offset, size int) (int64, error) {
	if offset+size > len(bp.data) {
		return 0, fmt.Errorf("plist: int out of bounds at offset %d", offset)
	}
	// CoreFoundation sometimes writes large 64-bit values as 128-bit
	// integers with an empty high half. Drop the high 64 bits.
	if size == 16 {
		offset += 8
		size = 8
	}
	var val int64
	for i := 0; i < size; i++ {
		val = val<<8 | int64(bp.data[offset+i])
	}
	return val, nil
}

func (bp *binaryParser) parseReal(offset, size int) (float64, error) {
	if offset+size > len(bp.data) {
		return 0, fmt.Errorf("plist: real out of bounds at offset %d", offset)
	}
	if size == 4 {
		bits := binary.BigEndian.Uint32(bp.data[offset : offset+4])
		return float64(math.Float32frombits(bits)), nil
	} else if size == 8 {
		bits := binary.BigEndian.Uint64(bp.data[offset : offset+8])
		return math.Float64frombits(bits), nil
	}
	return 0, fmt.Errorf("plist: invalid real size: %d", size)
}

const appleEpochUnix = 978307200 // 2001-01-01 00:00:00 UTC

func (bp *binaryParser) parseDate(offset int) (time.Time, error) {
	if offset+8 > len(bp.data) {
		return time.Time{}, fmt.Errorf("plist: date out of bounds at offset %d", offset)
	}
	bits := binary.BigEndian.Uint64(bp.data[offset : offset+8])
	secs := math.Float64frombits(bits)
	if math.IsNaN(secs) || secs < -0x1p63 || secs >= 0x1p63 || int64(secs) > math.MaxInt64-appleEpochUnix {
		return time.Time{}, fmt.Errorf("plist: date out of range")
	}
	whole, frac := math.Modf(secs)
	return time.Unix(int64(whole)+appleEpochUnix, int64(math.Round(frac*1e9))).UTC(), nil
}

func (bp *binaryParser) parseUTF16(offset, length int) (string, error) {
	if offset+length*2 > len(bp.data) {
		return "", fmt.Errorf("plist: utf16 string out of bounds at offset %d", offset)
	}
	var runes []rune
	for i := 0; i < length; i++ {
		u := binary.BigEndian.Uint16(bp.data[offset+i*2:])
		if u >= 0xD800 && u <= 0xDBFF && i+1 < length {
			lo := binary.BigEndian.Uint16(bp.data[offset+(i+1)*2:])
			if lo >= 0xDC00 && lo <= 0xDFFF {
				r := rune((uint32(u)-0xD800)<<10 + (uint32(lo) - 0xDC00) + 0x10000)
				runes = append(runes, r)
				i++
				continue
			}
		}
		runes = append(runes, rune(u))
	}
	return string(runes), nil
}

func (bp *binaryParser) parseArray(offset, length int) ([]any, error) {
	result := make([]any, length)
	for i := 0; i < length; i++ {
		ref, err := bp.readRef(offset + i*bp.objectRefSize)
		if err != nil {
			return nil, err
		}
		val, err := bp.parseObject(ref)
		if err != nil {
			return nil, err
		}
		result[i] = val
	}
	return result, nil
}

func (bp *binaryParser) parseDict(offset, length int) (map[string]any, error) {
	result := make(map[string]any)
	keyOffset := offset
	valOffset := offset + length*bp.objectRefSize

	for i := 0; i < length; i++ {
		keyRef, err := bp.readRef(keyOffset + i*bp.objectRefSize)
		if err != nil {
			return nil, err
		}
		valRef, err := bp.readRef(valOffset + i*bp.objectRefSize)
		if err != nil {
			return nil, err
		}

		key, err := bp.parseObject(keyRef)
		if err != nil {
			return nil, err
		}
		keyStr, ok := key.(string)
		if !ok {
			return nil, fmt.Errorf("plist: dict key is not a string")
		}

		val, err := bp.parseObject(valRef)
		if err != nil {
			return nil, err
		}
		result[keyStr] = val
	}
	return result, nil
}

func (bp *binaryParser) readRef(offset int) (int, error) {
	if offset+bp.objectRefSize > len(bp.data) {
		return 0, fmt.Errorf("plist: object ref out of bounds at offset %d", offset)
	}
	ref := 0
	for i := 0; i < bp.objectRefSize; i++ {
		ref = ref<<8 | int(bp.data[offset+i])
	}
	return ref, nil
}

// Writing functions

// WriteXML writes plist data as XML to a writer.
func WriteXML(dst io.Writer, v any) error {
	w := bufio.NewWriter(dst)
	fmt.Fprintln(w, `<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintln(w, `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">`)
	fmt.Fprintln(w, `<plist version="1.0">`)
	if err := writeXMLValue(w, v, 0); err != nil {
		return err
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, `</plist>`)
	return w.Flush()
}

func writeXMLValue(w io.Writer, v any, indent int) error {
	prefix := strings.Repeat("\t", indent)

	switch val := v.(type) {
	case map[string]any:
		fmt.Fprintln(w, prefix+"<dict>")
		// Sort keys for consistent output
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(w, "%s\t<key>%s</key>\n", prefix, xmlEscape(k))
			if err := writeXMLValue(w, val[k], indent+1); err != nil {
				return err
			}
			fmt.Fprintln(w)
		}
		fmt.Fprint(w, prefix+"</dict>")

	case []any:
		fmt.Fprintln(w, prefix+"<array>")
		for _, item := range val {
			if err := writeXMLValue(w, item, indent+1); err != nil {
				return err
			}
			fmt.Fprintln(w)
		}
		fmt.Fprint(w, prefix+"</array>")

	case string:
		fmt.Fprintf(w, "%s<string>%s</string>", prefix, xmlEscape(val))

	case int64:
		fmt.Fprintf(w, "%s<integer>%d</integer>", prefix, val)

	case int:
		fmt.Fprintf(w, "%s<integer>%d</integer>", prefix, val)

	case UID:
		fmt.Fprintf(w, "%s<integer>%d</integer>", prefix, val)

	case float64:
		fmt.Fprintf(w, "%s<real>%g</real>", prefix, val)

	case bool:
		if val {
			fmt.Fprint(w, prefix+"<true/>")
		} else {
			fmt.Fprint(w, prefix+"<false/>")
		}

	case []byte:
		encoded := base64.StdEncoding.EncodeToString(val)
		fmt.Fprintf(w, "%s<data>%s</data>", prefix, encoded)

	case time.Time:
		fmt.Fprintf(w, "%s<date>%s</date>", prefix, val.UTC().Format(time.RFC3339))

	case nil:
		// Skip nil values

	default:
		return fmt.Errorf("unsupported type: %T", v)
	}

	return nil
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\r", "&#13;")
	return s
}

// WriteJSON writes plist data as JSON to a writer.
func WriteJSON(w io.Writer, v any) error {
	v = convertForJSON(v)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func convertForJSON(v any) any {
	switch val := v.(type) {
	case map[string]any:
		m := make(map[string]any)
		for k, vv := range val {
			m[k] = convertForJSON(vv)
		}
		return m
	case []any:
		a := make([]any, len(val))
		for i, vv := range val {
			a[i] = convertForJSON(vv)
		}
		return a
	case []byte:
		return base64.StdEncoding.EncodeToString(val)
	case time.Time:
		return val.UTC().Format(time.RFC3339Nano)
	case float64:
		// JSON uses integer notation for some floats outside the int64
		// range. Use an exponent so the reader recognizes them as reals.
		if (val >= 0x1p63 || val <= -0x1p63) && !math.IsInf(val, 0) {
			return json.Number(strconv.FormatFloat(val, 'e', -1, 64))
		}
		return val
	case UID:
		return uint64(val)
	default:
		return v
	}
}

// WriteBinary writes plist data as binary to a writer.
func WriteBinary(w io.Writer, v any) error {
	data, err := Marshal(v, FormatBinary)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// Lint validates plist data and returns any errors.
func Lint(data []byte) error {
	_, err := ParseBytes(data)
	return err
}

// LintFile validates a plist file and returns any errors.
func LintFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return Lint(data)
}

// TypeOf returns the plist type name for a value.
func TypeOf(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case int64, int:
		return "integer"
	case float64:
		return "float"
	case bool:
		return "bool"
	case []byte:
		return "data"
	case time.Time:
		return "date"
	case []any:
		return "array"
	case map[string]any:
		return "dictionary"
	case UID:
		return "uid"
	default:
		return "unknown"
	}
}

// Get retrieves a value at a key path (dot-separated or variadic).
func Get(v any, keys ...string) any {
	if len(keys) == 1 && strings.Contains(keys[0], ".") {
		keys = strings.Split(keys[0], ".")
	}

	current := v
	for _, key := range keys {
		switch c := current.(type) {
		case map[string]any:
			current = c[key]
		case []any:
			if i, err := strconv.Atoi(key); err == nil && i >= 0 && i < len(c) {
				current = c[i]
			} else {
				return nil
			}
		default:
			return nil
		}
	}
	return current
}

// Set sets a value at a key path. Returns the modified root value.
func Set(v any, keypath string, value any) (any, error) {
	keys := strings.Split(keypath, ".")
	if len(keys) == 0 {
		return value, nil
	}

	// Ensure root is a map
	root, ok := v.(map[string]any)
	if !ok {
		if v == nil {
			root = make(map[string]any)
		} else {
			return nil, fmt.Errorf("root is not a dictionary")
		}
	}

	// Navigate to parent
	current := root
	for i := 0; i < len(keys)-1; i++ {
		key := keys[i]
		next, ok := current[key].(map[string]any)
		if !ok {
			next = make(map[string]any)
			current[key] = next
		}
		current = next
	}

	// Set the value
	current[keys[len(keys)-1]] = value
	return root, nil
}

// Remove removes a value at a key path. Returns the modified root value.
func Remove(v any, keypath string) (any, error) {
	keys := strings.Split(keypath, ".")
	if len(keys) == 0 {
		return v, nil
	}

	root, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("root is not a dictionary")
	}

	// Navigate to parent
	current := root
	for i := 0; i < len(keys)-1; i++ {
		key := keys[i]
		next, ok := current[key].(map[string]any)
		if !ok {
			return root, nil // Path doesn't exist
		}
		current = next
	}

	// Remove the key
	delete(current, keys[len(keys)-1])
	return root, nil
}

// String retrieves a string at a key path.
func String(v any, keys ...string) string {
	if s, ok := Get(v, keys...).(string); ok {
		return s
	}
	return ""
}

// Int retrieves an integer at a key path.
func Int(v any, keys ...string) int {
	switch n := Get(v, keys...).(type) {
	case int64:
		return int(n)
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

// Int64 retrieves an int64 at a key path.
func Int64(v any, keys ...string) int64 {
	switch n := Get(v, keys...).(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}

// Float retrieves a float64 at a key path.
func Float(v any, keys ...string) float64 {
	switch n := Get(v, keys...).(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	}
	return 0
}

// Bool retrieves a bool at a key path.
func Bool(v any, keys ...string) bool {
	if b, ok := Get(v, keys...).(bool); ok {
		return b
	}
	return false
}

// Bytes retrieves base64-decoded data at a key path.
func Bytes(v any, keys ...string) []byte {
	if b, ok := Get(v, keys...).([]byte); ok {
		return b
	}
	return nil
}

// Array retrieves an array at a key path.
func Array(v any, keys ...string) []any {
	if a, ok := Get(v, keys...).([]any); ok {
		return a
	}
	return nil
}

// Dict retrieves a dict at a key path.
func Dict(v any, keys ...string) map[string]any {
	if d, ok := Get(v, keys...).(map[string]any); ok {
		return d
	}
	return nil
}

// CreateEmpty creates an empty plist (empty dictionary).
func CreateEmpty() map[string]any {
	return make(map[string]any)
}

// WriteToFile writes plist data to a file in the specified format.
func WriteToFile(path string, v any, format Format) error {
	var buf bytes.Buffer
	var err error

	switch format {
	case FormatXML:
		err = WriteXML(&buf, v)
	case FormatJSON:
		err = WriteJSON(&buf, v)
	case FormatBinary:
		err = WriteBinary(&buf, v)
	default:
		err = fmt.Errorf("unknown format")
	}

	if err != nil {
		return err
	}

	return os.WriteFile(path, buf.Bytes(), 0644)
}
