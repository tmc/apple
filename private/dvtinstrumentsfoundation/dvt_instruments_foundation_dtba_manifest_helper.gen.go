// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationDTBAManifestHelper] class.
var (
	_DVTInstrumentsFoundationDTBAManifestHelperClass     DVTInstrumentsFoundationDTBAManifestHelperClass
	_DVTInstrumentsFoundationDTBAManifestHelperClassOnce sync.Once
)

func getDVTInstrumentsFoundationDTBAManifestHelperClass() DVTInstrumentsFoundationDTBAManifestHelperClass {
	_DVTInstrumentsFoundationDTBAManifestHelperClassOnce.Do(func() {
		_DVTInstrumentsFoundationDTBAManifestHelperClass = DVTInstrumentsFoundationDTBAManifestHelperClass{class: objc.GetClass("DVTInstrumentsFoundation.DTBAManifestHelper")}
	})
	return _DVTInstrumentsFoundationDTBAManifestHelperClass
}

// GetDVTInstrumentsFoundationDTBAManifestHelperClass returns the class object for DVTInstrumentsFoundation.DTBAManifestHelper.
func GetDVTInstrumentsFoundationDTBAManifestHelperClass() DVTInstrumentsFoundationDTBAManifestHelperClass {
	return getDVTInstrumentsFoundationDTBAManifestHelperClass()
}

type DVTInstrumentsFoundationDTBAManifestHelperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationDTBAManifestHelperClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationDTBAManifestHelperClass) Alloc() DVTInstrumentsFoundationDTBAManifestHelper {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBAManifestHelper](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DVTInstrumentsFoundationDTBAManifestHelper struct {
	objectivec.Object
}

// DVTInstrumentsFoundationDTBAManifestHelperFromID constructs a [DVTInstrumentsFoundationDTBAManifestHelper] from an objc.ID.
func DVTInstrumentsFoundationDTBAManifestHelperFromID(id objc.ID) DVTInstrumentsFoundationDTBAManifestHelper {
	return DVTInstrumentsFoundationDTBAManifestHelper{objectivec.Object{ID: id}}
}

// Ensure DVTInstrumentsFoundationDTBAManifestHelper implements IDVTInstrumentsFoundationDTBAManifestHelper.
var _ IDVTInstrumentsFoundationDTBAManifestHelper = DVTInstrumentsFoundationDTBAManifestHelper{}

// An interface definition for the [DVTInstrumentsFoundationDTBAManifestHelper] class.
type IDVTInstrumentsFoundationDTBAManifestHelper interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DVTInstrumentsFoundationDTBAManifestHelper) Init() DVTInstrumentsFoundationDTBAManifestHelper {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBAManifestHelper](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationDTBAManifestHelper) Autorelease() DVTInstrumentsFoundationDTBAManifestHelper {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBAManifestHelper](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTInstrumentsFoundationDTBAManifestHelper creates a new DVTInstrumentsFoundationDTBAManifestHelper instance.
func NewDVTInstrumentsFoundationDTBAManifestHelper() DVTInstrumentsFoundationDTBAManifestHelper {
	class := getDVTInstrumentsFoundationDTBAManifestHelperClass()
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBAManifestHelper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DVTInstrumentsFoundationDTBAManifestHelperClass DVTInstrumentsFoundationDTBAManifestHelperClass) SynthesizeManifestFromDirectoryPlatformPrimaryLanguageDownloadBaseURLError(directory objectivec.IObject, platform objectivec.IObject, language objectivec.IObject, url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DVTInstrumentsFoundationDTBAManifestHelperClass.class), objc.Sel("synthesizeManifestFromDirectory:platform:primaryLanguage:downloadBaseURL:error:"), directory, platform, language, url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
