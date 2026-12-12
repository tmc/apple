//go:build darwin

package kernel

import "testing"

func FuzzUuidParseUnparse(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, "00010203-0405-0607-0809-0a0b0c0d0e0f")
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, "FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF")
	f.Add([]byte{}, "")
	f.Add([]byte{1, 2, 3}, "not-a-uuid")

	f.Fuzz(func(t *testing.T, raw []byte, text string) {
		// 1. Round-trip arbitrary 16-byte UUID through Uuid_unparse(_lower/_upper) -> Uuid_parse.
		if len(raw) >= 16 {
			var in [16]byte
			copy(in[:], raw[:16])

			var s, sl, su Uuid_string_t
			Uuid_unparse(in, &s)
			Uuid_unparse_lower(in, &sl)
			Uuid_unparse_upper(in, &su)

			for _, candidate := range []Uuid_string_t{s, sl, su} {
				var out [16]byte
				if rc := Uuid_parse(candidate, &out); rc != 0 {
					t.Fatalf("Uuid_parse(%q) = %d, want 0", candidate[:36], rc)
				}
				if out != in {
					t.Fatalf("round-trip mismatch: got %x, want %x", out, in)
				}
			}
		}

		// 2. Fuzz Uuid_parse with arbitrary NUL-terminated strings (must never crash).
		var buf Uuid_string_t
		n := copy(buf[:36], text)
		buf[n] = 0
		var parsed [16]byte
		if rc := Uuid_parse(buf, &parsed); rc == 0 {
			var back Uuid_string_t
			Uuid_unparse_lower(parsed, &back)
			var reparsed [16]byte
			if rc2 := Uuid_parse(back, &reparsed); rc2 != 0 || reparsed != parsed {
				t.Fatalf("reparse failed: rc=%d got=%x want=%x", rc2, reparsed, parsed)
			}
		}
	})
}
