//go:build darwin

package thermal

import (
	"fmt"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	cf "github.com/tmc/apple/corefoundation"
)

// PowerSourceKind identifies the host's active power source.
type PowerSourceKind int

const (
	Unknown PowerSourceKind = iota
	AC
	Battery
	UPS
)

// String returns a lowercase name for the power source kind.
func (k PowerSourceKind) String() string {
	switch k {
	case AC:
		return "ac"
	case Battery:
		return "battery"
	case UPS:
		return "ups"
	default:
		return "unknown"
	}
}

// PowerSource describes the host's active power source and battery state.
// When no battery is present (for example on a desktop Mac), BatteryPercent is -1.
type PowerSource struct {
	Kind           PowerSourceKind
	BatteryPercent int // 0..100, or -1 if no battery is present
	Charging       bool
}

// String formats the power source for human-readable output.
func (p PowerSource) String() string {
	if p.BatteryPercent < 0 {
		return p.Kind.String()
	}
	if p.Charging {
		return fmt.Sprintf("%s (%d%%, charging)", p.Kind, p.BatteryPercent)
	}
	return fmt.Sprintf("%s (%d%%)", p.Kind, p.BatteryPercent)
}

var (
	iopsOnce sync.Once
	iopsErr  error

	iopsCopyPowerSourcesInfo       func() cf.CFTypeRef
	iopsCopyPowerSourcesList       func(blob cf.CFTypeRef) cf.CFArrayRef
	iopsGetPowerSourceDescription  func(blob, ps cf.CFTypeRef) cf.CFDictionaryRef
	iopsGetProvidingPowerSourceTyp func(snapshot cf.CFTypeRef) cf.CFStringRef
)

func iopsInit() error {
	iopsOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			iopsErr = fmt.Errorf("load IOKit: %w", err)
			return
		}
		for _, s := range []struct {
			name string
			fn   any
		}{
			{"IOPSCopyPowerSourcesInfo", &iopsCopyPowerSourcesInfo},
			{"IOPSCopyPowerSourcesList", &iopsCopyPowerSourcesList},
			{"IOPSGetPowerSourceDescription", &iopsGetPowerSourceDescription},
			{"IOPSGetProvidingPowerSourceType", &iopsGetProvidingPowerSourceTyp},
		} {
			if _, err := purego.Dlsym(lib, s.name); err != nil {
				iopsErr = fmt.Errorf("resolve %s: %w", s.name, err)
				return
			}
			purego.RegisterLibFunc(s.fn, lib, s.name)
		}
	})
	return iopsErr
}

// CurrentPowerSource queries IOKit's IOPowerSources API for the active power
// source and internal battery status.
func CurrentPowerSource() PowerSource {
	ps := PowerSource{
		Kind:           Unknown,
		BatteryPercent: -1,
	}
	if err := iopsInit(); err != nil {
		return ps
	}
	blob := iopsCopyPowerSourcesInfo()
	if blob == nil {
		return ps
	}
	defer cf.CFRelease(blob)

	if kindStr := cfStringToGo(iopsGetProvidingPowerSourceTyp(blob)); kindStr != "" {
		ps.Kind = parsePowerSourceKind(kindStr)
	}

	list := iopsCopyPowerSourcesList(blob)
	if list == 0 {
		return ps
	}
	defer cf.CFRelease(cfPtr(uintptr(list)))

	n := cf.CFArrayGetCount(list)
	for i := range n {
		elem := cf.CFArrayGetValueAtIndex(list, i)
		if elem == nil {
			continue
		}
		desc := iopsGetPowerSourceDescription(blob, elem)
		if desc == 0 {
			continue
		}
		if ps.Kind == Unknown {
			if stateStr, ok := dictString(desc, "Power Source State"); ok {
				ps.Kind = parsePowerSourceKind(stateStr)
			}
		}
		cur, hasCur := dictInt(desc, "Current Capacity")
		maxCap, hasMax := dictInt(desc, "Max Capacity")
		if hasCur && hasMax && maxCap > 0 {
			pct := int((cur * 100) / maxCap)
			if pct < 0 {
				pct = 0
			} else if pct > 100 {
				pct = 100
			}
			ps.BatteryPercent = pct
			if charging, ok := dictBool(desc, "Is Charging"); ok {
				ps.Charging = charging
			}
			break
		}
	}
	return ps
}

func parsePowerSourceKind(s string) PowerSourceKind {
	switch s {
	case "AC Power":
		return AC
	case "Battery Power":
		return Battery
	case "UPS Power":
		return UPS
	default:
		return Unknown
	}
}

func cfString(s string) cf.CFStringRef {
	return cf.CFStringCreateWithCString(0, s, uint32(cf.KCFStringEncodingUTF8))
}

func cfStringToGo(s cf.CFStringRef) string {
	if s == 0 {
		return ""
	}
	buf := make([]byte, 256)
	if !cf.CFStringGetCString(s, &buf[0], len(buf), uint32(cf.KCFStringEncodingUTF8)) {
		return ""
	}
	if i := strings.IndexByte(string(buf), 0); i >= 0 {
		return string(buf[:i])
	}
	return string(buf)
}

func cfPtr(ref uintptr) cf.CFTypeRef {
	return *(*cf.CFTypeRef)(unsafe.Pointer(&ref))
}

func dictValue(d cf.CFDictionaryRef, key string) cf.CFTypeRef {
	k := cfString(key)
	if k == 0 {
		return nil
	}
	kp := cfPtr(uintptr(k))
	defer cf.CFRelease(kp)
	return cf.CFDictionaryGetValue(d, kp)
}

func dictString(d cf.CFDictionaryRef, key string) (string, bool) {
	v := dictValue(d, key)
	if v == nil || cf.CFGetTypeID(v) != cf.CFStringGetTypeID() {
		return "", false
	}
	return cfStringToGo(cf.CFStringRef(v)), true
}

func dictInt(d cf.CFDictionaryRef, key string) (int64, bool) {
	v := dictValue(d, key)
	if v == nil || cf.CFGetTypeID(v) != cf.CFNumberGetTypeID() {
		return 0, false
	}
	var out int64
	if !cf.CFNumberGetValue(cf.CFNumberRef(v), cf.KCFNumberSInt64Type, unsafe.Pointer(&out)) {
		return 0, false
	}
	return out, true
}

func dictBool(d cf.CFDictionaryRef, key string) (bool, bool) {
	v := dictValue(d, key)
	if v == nil || cf.CFGetTypeID(v) != cf.CFBooleanGetTypeID() {
		return false, false
	}
	return cf.CFBooleanGetValue(cf.CFBooleanRef(v)), true
}
