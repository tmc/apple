//go:build darwin

package axuiautomation

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
)

const hiServicesFrameworkPath = "/System/Library/Frameworks/ApplicationServices.framework/Frameworks/HIServices.framework/HIServices"

// HierarchyKeys holds the CoreFoundation string keys (CFStringRef) exported by
// HIServices for [AXUIElementCopyHierarchy] options and result dictionaries.
// The returned refs are process-global framework constants and must not be
// released by callers.
type HierarchyKeys struct {
	SkipInspectionForAttributesKey uintptr
	ArrayAttributesKey             uintptr
	TruncateStringsKey             uintptr
	MaxArrayCountKey               uintptr
	ResultValueKey                 uintptr
	ResultCountKey                 uintptr
	IncompleteResultKey            uintptr
}

var (
	axHierarchyOnce sync.Once
	axHierarchyErr  error
	axHierarchyKeys HierarchyKeys

	axUIElementCopyHierarchy func(element AXUIElementRef, attributes, options uintptr, result *uintptr) AXError
)

func initAXHierarchy() {
	axHierarchyOnce.Do(func() {
		lib, err := purego.Dlopen(hiServicesFrameworkPath, purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			axHierarchyErr = fmt.Errorf("axuiautomation: open HIServices: %w", err)
			return
		}
		if lib == 0 {
			axHierarchyErr = errors.New("axuiautomation: open HIServices: zero handle")
			return
		}

		fnAddr, err := purego.Dlsym(lib, "AXUIElementCopyHierarchy")
		if err != nil || fnAddr == 0 {
			if err != nil {
				axHierarchyErr = fmt.Errorf("axuiautomation: resolve AXUIElementCopyHierarchy: %w", err)
			} else {
				axHierarchyErr = errors.New("axuiautomation: resolve AXUIElementCopyHierarchy: zero symbol")
			}
			return
		}

		stringTypeID := corefoundation.CFStringGetTypeID()
		loadKey := func(name string) (uintptr, error) {
			addr, err := purego.Dlsym(lib, name)
			if err != nil {
				return 0, fmt.Errorf("axuiautomation: resolve %s: %w", name, err)
			}
			if addr == 0 {
				return 0, fmt.Errorf("axuiautomation: resolve %s: zero symbol", name)
			}
			val := *(*uintptr)(cfPtr(addr))
			if val == 0 || corefoundation.CFGetTypeID(corefoundation.CFTypeRef(cfPtr(val))) != stringTypeID {
				return 0, fmt.Errorf("axuiautomation: resolve %s: invalid CFStringRef", name)
			}
			return val, nil
		}

		var keys HierarchyKeys
		for _, spec := range []struct {
			name string
			dst  *uintptr
		}{
			{"kAXUIElementCopyHierarchySkipInspectionForAttributesKey", &keys.SkipInspectionForAttributesKey},
			{"kAXUIElementCopyHierarchyArrayAttributesKey", &keys.ArrayAttributesKey},
			{"kAXUIElementCopyHierarchyTruncateStringsKey", &keys.TruncateStringsKey},
			{"kAXUIElementCopyHierarchyMaxArrayCountKey", &keys.MaxArrayCountKey},
			{"kAXUIElementCopyHierarchyResultValueKey", &keys.ResultValueKey},
			{"kAXUIElementCopyHierarchyResultCountKey", &keys.ResultCountKey},
			{"kAXUIElementCopyHierarchyIncompleteResultKey", &keys.IncompleteResultKey},
		} {
			val, err := loadKey(spec.name)
			if err != nil {
				axHierarchyErr = err
				return
			}
			*spec.dst = val
		}

		purego.RegisterFunc(&axUIElementCopyHierarchy, fnAddr)
		axHierarchyKeys = keys
	})
}

// CopyHierarchyKeys returns the 7 kAXUIElementCopyHierarchy* CoreFoundation
// string keys exported by HIServices and verifies that [AXUIElementCopyHierarchy]
// is available.
func CopyHierarchyKeys() (HierarchyKeys, error) {
	initAXHierarchy()
	if axHierarchyErr != nil {
		return HierarchyKeys{}, axHierarchyErr
	}
	return axHierarchyKeys, nil
}

// AXUIElementCopyHierarchy copies an accessibility hierarchy rooted at element
// via the private HIServices symbol AXUIElementCopyHierarchy.
//
// attributes is a CFArrayRef of CFStringRef attribute names, options is a
// CFDictionaryRef keyed by the kAXUIElementCopyHierarchy* keys from
// [CopyHierarchyKeys], and result receives a caller-owned CFDictionaryRef on
// success.
func AXUIElementCopyHierarchy(element AXUIElementRef, attributes, options uintptr, result *uintptr) AXError {
	if element == 0 || result == nil {
		return axErrorIllegalArgument
	}
	initAXHierarchy()
	if axHierarchyErr != nil || axUIElementCopyHierarchy == nil {
		return axErrorNotImplemented
	}
	return axUIElementCopyHierarchy(element, attributes, options, result)
}

// CopyHierarchy copies the accessibility hierarchy rooted at e using attributes
// (a CFArrayRef of CFStringRef attribute names) and options (a CFDictionaryRef
// keyed by [HierarchyKeys]). Callers must release non-zero returned
// CFDictionaryRef values with CFRelease.
func (e *Element) CopyHierarchy(attributes, options uintptr) (uintptr, error) {
	if e == nil || e.ref == 0 {
		return 0, errors.New("axuiautomation: nil element")
	}
	var result uintptr
	if errCode := AXUIElementCopyHierarchy(e.ref, attributes, options, &result); int(errCode) != axErrorSuccess {
		return 0, axErrorToGo(errCode)
	}
	return result, nil
}
