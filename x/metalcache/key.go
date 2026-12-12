//go:build darwin

package metalcache

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"syscall"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
)

const keyFormatVersion = "metalcache/v1"

// KeyOptions configures additional inputs folded into a [Key].
type KeyOptions struct {
	// Label distinguishes independent archives stored in the same directory.
	// When empty, the default slot name "archive" is used.
	Label string

	// Constants maps specialization constant names or indices to their
	// canonical string values. Map keys are sorted before hashing.
	Constants map[string]string

	// Extra appends caller-defined discriminators (such as compiler flags
	// or math mode settings) to the key hash.
	Extra []string
}

// Key identifies a compiled Metal pipeline archive for a specific GPU,
// macOS build, MSL source, and specialization options.
type Key struct {
	// Digest is the lowercase hex SHA-256 digest of all key inputs.
	Digest string `json:"digest"`
	// Label is the optional cache slot label from KeyOptions.
	Label string `json:"label,omitempty"`
	// GPUName is the Metal device name reported by MTLDevice.Name.
	GPUName string `json:"gpu_name"`
	// OSBuild is the macOS product version and build identifier.
	OSBuild string `json:"os_build"`
	// SourceSHA256 is the lowercase hex SHA-256 of the MSL source.
	SourceSHA256 string `json:"source_sha256"`
}

// String returns the full hex digest of k.
func (k Key) String() string {
	return k.Digest
}

// Short returns the first 16 hex characters of k.Digest.
func (k Key) Short() string {
	if len(k.Digest) <= 16 {
		return k.Digest
	}
	return k.Digest[:16]
}

// Valid reports whether k carries a non-empty digest.
func (k Key) Valid() bool {
	return k.Digest != ""
}

// CacheKey computes a deterministic [Key] for dev, mslSource, and opts.
func CacheKey(dev metal.MTLDevice, mslSource string, opts KeyOptions) (Key, error) {
	if dev == nil || dev.GetID() == 0 {
		return Key{}, errors.New("metalcache: nil Metal device")
	}

	return cacheKey(dev.Name(), macOSBuildVersion(), mslSource, opts), nil
}

func cacheKey(gpuName, osBuild, mslSource string, opts KeyOptions) Key {
	srcSum := sha256.Sum256([]byte(mslSource))
	srcHex := hex.EncodeToString(srcSum[:])

	h := sha256.New()
	writeHashString(h, keyFormatVersion)
	writeHashString(h, gpuName)
	writeHashString(h, osBuild)
	writeHashString(h, srcHex)
	writeHashString(h, opts.Label)

	if len(opts.Constants) > 0 {
		keys := make([]string, 0, len(opts.Constants))
		for k := range opts.Constants {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		writeHashUint64(h, uint64(len(keys)))
		for _, k := range keys {
			writeHashString(h, k)
			writeHashString(h, opts.Constants[k])
		}
	} else {
		writeHashUint64(h, 0)
	}

	writeHashUint64(h, uint64(len(opts.Extra)))
	for _, e := range opts.Extra {
		writeHashString(h, e)
	}

	return Key{
		Digest:       hex.EncodeToString(h.Sum(nil)),
		Label:        opts.Label,
		GPUName:      gpuName,
		OSBuild:      osBuild,
		SourceSHA256: srcHex,
	}
}

func writeHashUint64(h interface{ Write([]byte) (int, error) }, v uint64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], v)
	_, _ = h.Write(buf[:])
}

func writeHashString(h interface{ Write([]byte) (int, error) }, s string) {
	writeHashUint64(h, uint64(len(s)))
	_, _ = h.Write([]byte(s))
}

var (
	osBuildOnce sync.Once
	osBuildVal  string
)

// macOSBuildVersion returns a stable identifier for the running macOS release
// and build (for example, "26.6.2 (25G83)").
func macOSBuildVersion() string {
	osBuildOnce.Do(func() {
		prod, errProd := syscall.Sysctl("kern.osproductversion")
		build, errBuild := syscall.Sysctl("kern.osversion")
		prod = strings.TrimRight(prod, "\x00")
		build = strings.TrimRight(build, "\x00")
		switch {
		case errProd == nil && prod != "" && errBuild == nil && build != "":
			osBuildVal = fmt.Sprintf("%s (%s)", prod, build)
		case errBuild == nil && build != "":
			osBuildVal = build
		case errProd == nil && prod != "":
			osBuildVal = prod
		default:
			pi := foundation.GetProcessInfoClass().ProcessInfo()
			if pi.GetID() != 0 {
				osBuildVal = pi.OperatingSystemVersionString()
			}
		}
	})
	return osBuildVal
}

// slotName converts a Key label into a safe filename stem.
func slotName(label string) string {
	if label == "" {
		return "archive"
	}
	var b strings.Builder
	b.Grow(len(label))
	for i := 0; i < len(label); i++ {
		c := label[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	s := strings.Trim(b.String(), "_-")
	if s == "" {
		return "archive"
	}
	return s
}
