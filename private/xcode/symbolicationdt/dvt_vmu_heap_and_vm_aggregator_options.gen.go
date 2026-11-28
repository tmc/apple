// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUHeapAndVMAggregatorOptions] class.
var (
	_DvtVMUHeapAndVMAggregatorOptionsClass     DvtVMUHeapAndVMAggregatorOptionsClass
	_DvtVMUHeapAndVMAggregatorOptionsClassOnce sync.Once
)

func getDvtVMUHeapAndVMAggregatorOptionsClass() DvtVMUHeapAndVMAggregatorOptionsClass {
	_DvtVMUHeapAndVMAggregatorOptionsClassOnce.Do(func() {
		_DvtVMUHeapAndVMAggregatorOptionsClass = DvtVMUHeapAndVMAggregatorOptionsClass{class: objc.GetClass("DVT_VMUHeapAndVMAggregatorOptions")}
	})
	return _DvtVMUHeapAndVMAggregatorOptionsClass
}

// GetDvtVMUHeapAndVMAggregatorOptionsClass returns the class object for DVT_VMUHeapAndVMAggregatorOptions.
func GetDvtVMUHeapAndVMAggregatorOptionsClass() DvtVMUHeapAndVMAggregatorOptionsClass {
	return getDvtVMUHeapAndVMAggregatorOptionsClass()
}

type DvtVMUHeapAndVMAggregatorOptionsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUHeapAndVMAggregatorOptionsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUHeapAndVMAggregatorOptionsClass) Alloc() DvtVMUHeapAndVMAggregatorOptions {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregatorOptions](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUHeapAndVMAggregatorOptions.ClassFilterPatternMatcher]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetClassFilterPatternMatcher]
//   - [DvtVMUHeapAndVMAggregatorOptions.ClassesPattern]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetClassesPattern]
//   - [DvtVMUHeapAndVMAggregatorOptions.ClassesPatternMatcher]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetClassesPatternMatcher]
//   - [DvtVMUHeapAndVMAggregatorOptions.DebugTimer]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetDebugTimer]
//   - [DvtVMUHeapAndVMAggregatorOptions.GuessNonObjects]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetGuessNonObjects]
//   - [DvtVMUHeapAndVMAggregatorOptions.Scope]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetScope]
//   - [DvtVMUHeapAndVMAggregatorOptions.SeparateByZone]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetSeparateByZone]
//   - [DvtVMUHeapAndVMAggregatorOptions.ShowRawClassNames]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetShowRawClassNames]
//   - [DvtVMUHeapAndVMAggregatorOptions.ShowSizes]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetShowSizes]
//   - [DvtVMUHeapAndVMAggregatorOptions.ShowZoneHistograms]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetShowZoneHistograms]
//   - [DvtVMUHeapAndVMAggregatorOptions.ShowZoneSummaries]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetShowZoneSummaries]
//   - [DvtVMUHeapAndVMAggregatorOptions.SumObjectFields]
//   - [DvtVMUHeapAndVMAggregatorOptions.SetSumObjectFields]
type DvtVMUHeapAndVMAggregatorOptions struct {
	objectivec.Object
}

// DvtVMUHeapAndVMAggregatorOptionsFromID constructs a [DvtVMUHeapAndVMAggregatorOptions] from an objc.ID.
func DvtVMUHeapAndVMAggregatorOptionsFromID(id objc.ID) DvtVMUHeapAndVMAggregatorOptions {
	return DvtVMUHeapAndVMAggregatorOptions{objectivec.Object{ID: id}}
}

// DVT_VMUHeapAndVMAggregatorOptionsFromID is an alias for [DvtVMUHeapAndVMAggregatorOptionsFromID] for cross-framework compatibility.
func DVT_VMUHeapAndVMAggregatorOptionsFromID(id objc.ID) DvtVMUHeapAndVMAggregatorOptions {
	return DvtVMUHeapAndVMAggregatorOptionsFromID(id)
}

// Ensure DvtVMUHeapAndVMAggregatorOptions implements IDvtVMUHeapAndVMAggregatorOptions.
var _ IDvtVMUHeapAndVMAggregatorOptions = DvtVMUHeapAndVMAggregatorOptions{}

// An interface definition for the [DvtVMUHeapAndVMAggregatorOptions] class.
//
// # Methods
//
//   - [IDvtVMUHeapAndVMAggregatorOptions.ClassFilterPatternMatcher]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetClassFilterPatternMatcher]
//   - [IDvtVMUHeapAndVMAggregatorOptions.ClassesPattern]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetClassesPattern]
//   - [IDvtVMUHeapAndVMAggregatorOptions.ClassesPatternMatcher]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetClassesPatternMatcher]
//   - [IDvtVMUHeapAndVMAggregatorOptions.DebugTimer]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetDebugTimer]
//   - [IDvtVMUHeapAndVMAggregatorOptions.GuessNonObjects]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetGuessNonObjects]
//   - [IDvtVMUHeapAndVMAggregatorOptions.Scope]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetScope]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SeparateByZone]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetSeparateByZone]
//   - [IDvtVMUHeapAndVMAggregatorOptions.ShowRawClassNames]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetShowRawClassNames]
//   - [IDvtVMUHeapAndVMAggregatorOptions.ShowSizes]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetShowSizes]
//   - [IDvtVMUHeapAndVMAggregatorOptions.ShowZoneHistograms]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetShowZoneHistograms]
//   - [IDvtVMUHeapAndVMAggregatorOptions.ShowZoneSummaries]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetShowZoneSummaries]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SumObjectFields]
//   - [IDvtVMUHeapAndVMAggregatorOptions.SetSumObjectFields]
type IDvtVMUHeapAndVMAggregatorOptions interface {
	objectivec.IObject

	// Topic: Methods

	ClassFilterPatternMatcher() IDvtVMUClassPatternMatcher
	SetClassFilterPatternMatcher(value IDvtVMUClassPatternMatcher)
	ClassesPattern() string
	SetClassesPattern(value string)
	ClassesPatternMatcher() IDvtVMUClassPatternMatcher
	SetClassesPatternMatcher(value IDvtVMUClassPatternMatcher)
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	GuessNonObjects() bool
	SetGuessNonObjects(value bool)
	Scope() int32
	SetScope(value int32)
	SeparateByZone() bool
	SetSeparateByZone(value bool)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ShowSizes() bool
	SetShowSizes(value bool)
	ShowZoneHistograms() bool
	SetShowZoneHistograms(value bool)
	ShowZoneSummaries() bool
	SetShowZoneSummaries(value bool)
	SumObjectFields() bool
	SetSumObjectFields(value bool)
}

// Init initializes the instance.
func (d DvtVMUHeapAndVMAggregatorOptions) Init() DvtVMUHeapAndVMAggregatorOptions {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregatorOptions](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUHeapAndVMAggregatorOptions) Autorelease() DvtVMUHeapAndVMAggregatorOptions {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregatorOptions](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUHeapAndVMAggregatorOptions creates a new DvtVMUHeapAndVMAggregatorOptions instance.
func NewDvtVMUHeapAndVMAggregatorOptions() DvtVMUHeapAndVMAggregatorOptions {
	class := getDvtVMUHeapAndVMAggregatorOptionsClass()
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregatorOptions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUHeapAndVMAggregatorOptions) ClassFilterPatternMatcher() IDvtVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classFilterPatternMatcher"))
	return DvtVMUClassPatternMatcherFromID(objc.ID(rv))
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetClassFilterPatternMatcher(value IDvtVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setClassFilterPatternMatcher:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) ClassesPattern() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classesPattern"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetClassesPattern(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setClassesPattern:"), objc.String(value))
}
func (d DvtVMUHeapAndVMAggregatorOptions) ClassesPatternMatcher() IDvtVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classesPatternMatcher"))
	return DvtVMUClassPatternMatcherFromID(objc.ID(rv))
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetClassesPatternMatcher(value IDvtVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setClassesPatternMatcher:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) GuessNonObjects() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("guessNonObjects"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetGuessNonObjects(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGuessNonObjects:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) Scope() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("scope"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetScope(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScope:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) SeparateByZone() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("separateByZone"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetSeparateByZone(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSeparateByZone:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) ShowSizes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showSizes"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetShowSizes(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowSizes:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) ShowZoneHistograms() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showZoneHistograms"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetShowZoneHistograms(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowZoneHistograms:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) ShowZoneSummaries() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showZoneSummaries"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetShowZoneSummaries(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowZoneSummaries:"), value)
}
func (d DvtVMUHeapAndVMAggregatorOptions) SumObjectFields() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("sumObjectFields"))
	return rv
}
func (d DvtVMUHeapAndVMAggregatorOptions) SetSumObjectFields(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSumObjectFields:"), value)
}
