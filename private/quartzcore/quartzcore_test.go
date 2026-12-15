package quartzcore

import (
	"testing"

	"github.com/tmc/apple/corefoundation"
)

func TestCAFilterAndGlassGlobals(t *testing.T) {
	cls := GetCAFilterClass()
	if cls.Class() == 0 {
		t.Fatal("CAFilter ObjC class not loaded")
	}

	// Verify glass/blur filter type constants resolved as borrowed CFStringRefs.
	for _, tc := range []struct {
		name string
		str  string
		ref  corefoundation.CFStringRef
	}{
		{"KCAFilterGlassBackground", KCAFilterGlassBackground, KCAFilterGlassBackgroundRef},
		{"KCAFilterGlassForeground", KCAFilterGlassForeground, KCAFilterGlassForegroundRef},
		{"KCAFilterGaussianBlur", KCAFilterGaussianBlur, KCAFilterGaussianBlurRef},
		{"KCAFilterInputBlurRadius", KCAFilterInputBlurRadius, KCAFilterInputBlurRadiusRef},
		{"KCAFilterInputAmount", KCAFilterInputAmount, KCAFilterInputAmountRef},
	} {
		if tc.ref == 0 || tc.str == "" {
			t.Errorf("%s not resolved: str=%q ref=%#x", tc.name, tc.str, tc.ref)
		}
	}

	f := cls.FilterWithType(KCAFilterGaussianBlur)
	if f.ID == 0 {
		t.Fatal("FilterWithType(KCAFilterGaussianBlur) returned nil")
	}
	if types := cls.FilterTypes(); types.GetID() == 0 {
		t.Fatal("FilterTypes() returned nil")
	}
}
