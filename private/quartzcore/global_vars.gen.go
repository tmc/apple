// Code generated from Apple documentation. DO NOT EDIT.

package quartzcore

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
var (
	KCAFilterGaussianBlur string
	// KCAFilterGaussianBlurRef is the borrowed native CFStringRef for [KCAFilterGaussianBlur].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterGaussianBlurRef corefoundation.CFStringRef
	KCAFilterGlassBackground string
	// KCAFilterGlassBackgroundRef is the borrowed native CFStringRef for [KCAFilterGlassBackground].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterGlassBackgroundRef corefoundation.CFStringRef
	KCAFilterGlassForeground    string
	// KCAFilterGlassForegroundRef is the borrowed native CFStringRef for [KCAFilterGlassForeground].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterGlassForegroundRef corefoundation.CFStringRef
	KCAFilterInputAmount        string
	// KCAFilterInputAmountRef is the borrowed native CFStringRef for [KCAFilterInputAmount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputAmountRef corefoundation.CFStringRef
	KCAFilterInputAngle     string
	// KCAFilterInputAngleRef is the borrowed native CFStringRef for [KCAFilterInputAngle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputAngleRef      corefoundation.CFStringRef
	KCAFilterInputBackdropAware string
	// KCAFilterInputBackdropAwareRef is the borrowed native CFStringRef for [KCAFilterInputBackdropAware].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputBackdropAwareRef corefoundation.CFStringRef
	KCAFilterInputBleedAmount      string
	// KCAFilterInputBleedAmountRef is the borrowed native CFStringRef for [KCAFilterInputBleedAmount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputBleedAmountRef  corefoundation.CFStringRef
	KCAFilterInputBleedBlurRadius string
	// KCAFilterInputBleedBlurRadiusRef is the borrowed native CFStringRef for [KCAFilterInputBleedBlurRadius].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputBleedBlurRadiusRef corefoundation.CFStringRef
	KCAFilterInputBleedOpacity       string
	// KCAFilterInputBleedOpacityRef is the borrowed native CFStringRef for [KCAFilterInputBleedOpacity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputBleedOpacityRef corefoundation.CFStringRef
	KCAFilterInputBleedSaturation string
	// KCAFilterInputBleedSaturationRef is the borrowed native CFStringRef for [KCAFilterInputBleedSaturation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputBleedSaturationRef corefoundation.CFStringRef
	KCAFilterInputBlurRadius         string
	// KCAFilterInputBlurRadiusRef is the borrowed native CFStringRef for [KCAFilterInputBlurRadius].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputBlurRadiusRef corefoundation.CFStringRef
	KCAFilterInputColor         string
	// KCAFilterInputColorRef is the borrowed native CFStringRef for [KCAFilterInputColor].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputColorRef    corefoundation.CFStringRef
	KCAFilterInputColorMatrix string
	// KCAFilterInputColorMatrixRef is the borrowed native CFStringRef for [KCAFilterInputColorMatrix].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputColorMatrixRef corefoundation.CFStringRef
	KCAFilterInputFaceOpacity    string
	// KCAFilterInputFaceOpacityRef is the borrowed native CFStringRef for [KCAFilterInputFaceOpacity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputFaceOpacityRef        corefoundation.CFStringRef
	KCAFilterInputInnerRefractionAmount string
	// KCAFilterInputInnerRefractionAmountRef is the borrowed native CFStringRef for [KCAFilterInputInnerRefractionAmount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputInnerRefractionAmountRef corefoundation.CFStringRef
	KCAFilterInputInnerRefractionHeight    string
	// KCAFilterInputInnerRefractionHeightRef is the borrowed native CFStringRef for [KCAFilterInputInnerRefractionHeight].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCAFilterInputInnerRefractionHeightRef corefoundation.CFStringRef
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterGaussianBlur"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterGaussianBlurRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterGaussianBlur = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterGlassBackground"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterGlassBackgroundRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterGlassBackground = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterGlassForeground"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterGlassForegroundRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterGlassForeground = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputAmount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputAmountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputAmount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputAngle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputAngleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputAngle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputBackdropAware"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputBackdropAwareRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputBackdropAware = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputBleedAmount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputBleedAmountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputBleedAmount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputBleedBlurRadius"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputBleedBlurRadiusRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputBleedBlurRadius = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputBleedOpacity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputBleedOpacityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputBleedOpacity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputBleedSaturation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputBleedSaturationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputBleedSaturation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputBlurRadius"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputBlurRadiusRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputBlurRadius = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputColor"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputColorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputColor = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputColorMatrix"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputColorMatrixRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputColorMatrix = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputFaceOpacity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputFaceOpacityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputFaceOpacity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputInnerRefractionAmount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputInnerRefractionAmountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputInnerRefractionAmount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCAFilterInputInnerRefractionHeight"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCAFilterInputInnerRefractionHeightRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCAFilterInputInnerRefractionHeight = objc.GoString(cstr)
			}
		}
	}

}
