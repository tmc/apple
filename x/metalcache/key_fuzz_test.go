//go:build darwin

package metalcache

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"testing"
)

func FuzzCacheKey(f *testing.F) {
	f.Add("", uint32(1), uint32(2), "fast", "math")
	f.Add("réduction", uint32(32), uint32(32), "", "unroll")
	f.Fuzz(func(t *testing.T, label string, width, height uint32, a, b string) {
		if len(label)+len(a)+len(b) > 4096 {
			t.Skip()
		}
		w := strconv.FormatUint(uint64(width), 10)
		h := strconv.FormatUint(uint64(height), 10)
		opts := KeyOptions{
			Label:     label,
			Constants: map[string]string{"width": w, "height": h},
			Extra:     []string{a, b},
		}
		const gpu, build = "Apple M4", "26.0 (25A354)"
		src := testMSL + "// width " + w
		key := cacheKey(gpu, build, src, opts)
		if !key.Valid() || len(key.String()) != 64 || key.Short() != key.String()[:16] {
			t.Fatalf("invalid key %q", key)
		}
		if key.Label != label || key.GPUName != gpu || key.OSBuild != build ||
			key.SourceSHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(src))) {
			t.Fatalf("unexpected metadata %#v", key)
		}
		opts.Constants = map[string]string{"height": h, "width": w}
		if got := cacheKey(gpu, build, src, opts); got != key {
			t.Fatal("changing constant insertion order changed key")
		}
		// The same bytes in one argument must differ from two arguments.
		opts.Extra = []string{a + b}
		if got := cacheKey(gpu, build, src, opts); got.Digest == key.Digest {
			t.Fatal("merging extra arguments preserved digest")
		}
	})
}
