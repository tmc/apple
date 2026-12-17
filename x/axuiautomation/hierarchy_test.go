//go:build darwin

package axuiautomation

import (
	"testing"

	"github.com/tmc/apple/corefoundation"
)

func TestCopyHierarchyKeys(t *testing.T) {
	keys, err := CopyHierarchyKeys()
	if err != nil {
		t.Fatalf("CopyHierarchyKeys: %v", err)
	}

	stringTypeID := corefoundation.CFStringGetTypeID()
	seen := make(map[uintptr]string, 7)
	for _, tc := range []struct {
		name string
		ref  uintptr
	}{
		{"SkipInspectionForAttributesKey", keys.SkipInspectionForAttributesKey},
		{"ArrayAttributesKey", keys.ArrayAttributesKey},
		{"TruncateStringsKey", keys.TruncateStringsKey},
		{"MaxArrayCountKey", keys.MaxArrayCountKey},
		{"ResultValueKey", keys.ResultValueKey},
		{"ResultCountKey", keys.ResultCountKey},
		{"IncompleteResultKey", keys.IncompleteResultKey},
	} {
		if tc.ref == 0 {
			t.Errorf("%s = 0, want non-zero CFStringRef", tc.name)
			continue
		}
		if got := corefoundation.CFGetTypeID(corefoundation.CFTypeRef(cfPtr(tc.ref))); got != stringTypeID {
			t.Errorf("%s CFTypeID = %d, want CFStringGetTypeID (%d)", tc.name, got, stringTypeID)
		}
		if s := cfStringToGo(tc.ref); s == "" {
			t.Errorf("%s decoded to empty string", tc.name)
		}
		if prev, dup := seen[tc.ref]; dup {
			t.Errorf("%s shares CFStringRef %#x with %s", tc.name, tc.ref, prev)
		}
		seen[tc.ref] = tc.name
	}
}

func TestAXUIElementCopyHierarchyValidation(t *testing.T) {
	var out uintptr
	if got := AXUIElementCopyHierarchy(0, 0, 0, &out); got != axErrorIllegalArgument {
		t.Errorf("AXUIElementCopyHierarchy(0, 0, 0, &out) = %d, want %d (axErrorIllegalArgument)", got, axErrorIllegalArgument)
	}
	if got := AXUIElementCopyHierarchy(1, 0, 0, nil); got != axErrorIllegalArgument {
		t.Errorf("AXUIElementCopyHierarchy(1, 0, 0, nil) = %d, want %d (axErrorIllegalArgument)", got, axErrorIllegalArgument)
	}

	var nilElem *Element
	if _, err := nilElem.CopyHierarchy(0, 0); err == nil {
		t.Error("(*Element)(nil).CopyHierarchy(0, 0) err = nil, want non-nil error")
	}
	var zeroElem Element
	if _, err := zeroElem.CopyHierarchy(0, 0); err == nil {
		t.Error("(&Element{}).CopyHierarchy(0, 0) err = nil, want non-nil error")
	}
}
