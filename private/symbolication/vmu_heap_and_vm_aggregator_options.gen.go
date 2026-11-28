// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUHeapAndVMAggregatorOptions] class.
var (
	_VMUHeapAndVMAggregatorOptionsClass     VMUHeapAndVMAggregatorOptionsClass
	_VMUHeapAndVMAggregatorOptionsClassOnce sync.Once
)

func getVMUHeapAndVMAggregatorOptionsClass() VMUHeapAndVMAggregatorOptionsClass {
	_VMUHeapAndVMAggregatorOptionsClassOnce.Do(func() {
		_VMUHeapAndVMAggregatorOptionsClass = VMUHeapAndVMAggregatorOptionsClass{class: objc.GetClass("VMUHeapAndVMAggregatorOptions")}
	})
	return _VMUHeapAndVMAggregatorOptionsClass
}

// GetVMUHeapAndVMAggregatorOptionsClass returns the class object for VMUHeapAndVMAggregatorOptions.
func GetVMUHeapAndVMAggregatorOptionsClass() VMUHeapAndVMAggregatorOptionsClass {
	return getVMUHeapAndVMAggregatorOptionsClass()
}

type VMUHeapAndVMAggregatorOptionsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUHeapAndVMAggregatorOptionsClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUHeapAndVMAggregatorOptionsClass) Alloc() VMUHeapAndVMAggregatorOptions {
	rv := objc.SendIfResponds[VMUHeapAndVMAggregatorOptions](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUHeapAndVMAggregatorOptions.ClassFilterPatternMatcher]
//   - [VMUHeapAndVMAggregatorOptions.SetClassFilterPatternMatcher]
//   - [VMUHeapAndVMAggregatorOptions.ClassesPattern]
//   - [VMUHeapAndVMAggregatorOptions.SetClassesPattern]
//   - [VMUHeapAndVMAggregatorOptions.ClassesPatternMatcher]
//   - [VMUHeapAndVMAggregatorOptions.SetClassesPatternMatcher]
//   - [VMUHeapAndVMAggregatorOptions.DebugTimer]
//   - [VMUHeapAndVMAggregatorOptions.SetDebugTimer]
//   - [VMUHeapAndVMAggregatorOptions.GuessNonObjects]
//   - [VMUHeapAndVMAggregatorOptions.SetGuessNonObjects]
//   - [VMUHeapAndVMAggregatorOptions.Scope]
//   - [VMUHeapAndVMAggregatorOptions.SetScope]
//   - [VMUHeapAndVMAggregatorOptions.SeparateByZone]
//   - [VMUHeapAndVMAggregatorOptions.SetSeparateByZone]
//   - [VMUHeapAndVMAggregatorOptions.ShowRawClassNames]
//   - [VMUHeapAndVMAggregatorOptions.SetShowRawClassNames]
//   - [VMUHeapAndVMAggregatorOptions.ShowSizes]
//   - [VMUHeapAndVMAggregatorOptions.SetShowSizes]
//   - [VMUHeapAndVMAggregatorOptions.ShowZoneHistograms]
//   - [VMUHeapAndVMAggregatorOptions.SetShowZoneHistograms]
//   - [VMUHeapAndVMAggregatorOptions.ShowZoneSummaries]
//   - [VMUHeapAndVMAggregatorOptions.SetShowZoneSummaries]
//   - [VMUHeapAndVMAggregatorOptions.SumObjectFields]
//   - [VMUHeapAndVMAggregatorOptions.SetSumObjectFields]
type VMUHeapAndVMAggregatorOptions struct {
	objectivec.Object
}

// VMUHeapAndVMAggregatorOptionsFromID constructs a [VMUHeapAndVMAggregatorOptions] from an objc.ID.
func VMUHeapAndVMAggregatorOptionsFromID(id objc.ID) VMUHeapAndVMAggregatorOptions {
	return VMUHeapAndVMAggregatorOptions{objectivec.Object{ID: id}}
}

// Ensure VMUHeapAndVMAggregatorOptions implements IVMUHeapAndVMAggregatorOptions.
var _ IVMUHeapAndVMAggregatorOptions = VMUHeapAndVMAggregatorOptions{}

// An interface definition for the [VMUHeapAndVMAggregatorOptions] class.
//
// # Methods
//
//   - [IVMUHeapAndVMAggregatorOptions.ClassFilterPatternMatcher]
//   - [IVMUHeapAndVMAggregatorOptions.SetClassFilterPatternMatcher]
//   - [IVMUHeapAndVMAggregatorOptions.ClassesPattern]
//   - [IVMUHeapAndVMAggregatorOptions.SetClassesPattern]
//   - [IVMUHeapAndVMAggregatorOptions.ClassesPatternMatcher]
//   - [IVMUHeapAndVMAggregatorOptions.SetClassesPatternMatcher]
//   - [IVMUHeapAndVMAggregatorOptions.DebugTimer]
//   - [IVMUHeapAndVMAggregatorOptions.SetDebugTimer]
//   - [IVMUHeapAndVMAggregatorOptions.GuessNonObjects]
//   - [IVMUHeapAndVMAggregatorOptions.SetGuessNonObjects]
//   - [IVMUHeapAndVMAggregatorOptions.Scope]
//   - [IVMUHeapAndVMAggregatorOptions.SetScope]
//   - [IVMUHeapAndVMAggregatorOptions.SeparateByZone]
//   - [IVMUHeapAndVMAggregatorOptions.SetSeparateByZone]
//   - [IVMUHeapAndVMAggregatorOptions.ShowRawClassNames]
//   - [IVMUHeapAndVMAggregatorOptions.SetShowRawClassNames]
//   - [IVMUHeapAndVMAggregatorOptions.ShowSizes]
//   - [IVMUHeapAndVMAggregatorOptions.SetShowSizes]
//   - [IVMUHeapAndVMAggregatorOptions.ShowZoneHistograms]
//   - [IVMUHeapAndVMAggregatorOptions.SetShowZoneHistograms]
//   - [IVMUHeapAndVMAggregatorOptions.ShowZoneSummaries]
//   - [IVMUHeapAndVMAggregatorOptions.SetShowZoneSummaries]
//   - [IVMUHeapAndVMAggregatorOptions.SumObjectFields]
//   - [IVMUHeapAndVMAggregatorOptions.SetSumObjectFields]
type IVMUHeapAndVMAggregatorOptions interface {
	objectivec.IObject

	// Topic: Methods

	ClassFilterPatternMatcher() IVMUClassPatternMatcher
	SetClassFilterPatternMatcher(value IVMUClassPatternMatcher)
	ClassesPattern() string
	SetClassesPattern(value string)
	ClassesPatternMatcher() IVMUClassPatternMatcher
	SetClassesPatternMatcher(value IVMUClassPatternMatcher)
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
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
func (v VMUHeapAndVMAggregatorOptions) Init() VMUHeapAndVMAggregatorOptions {
	rv := objc.SendIfResponds[VMUHeapAndVMAggregatorOptions](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUHeapAndVMAggregatorOptions) Autorelease() VMUHeapAndVMAggregatorOptions {
	rv := objc.SendIfResponds[VMUHeapAndVMAggregatorOptions](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUHeapAndVMAggregatorOptions creates a new VMUHeapAndVMAggregatorOptions instance.
func NewVMUHeapAndVMAggregatorOptions() VMUHeapAndVMAggregatorOptions {
	class := getVMUHeapAndVMAggregatorOptionsClass()
	rv := objc.SendIfResponds[VMUHeapAndVMAggregatorOptions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUHeapAndVMAggregatorOptions) ClassFilterPatternMatcher() IVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classFilterPatternMatcher"))
	return VMUClassPatternMatcherFromID(objc.ID(rv))
}
func (v VMUHeapAndVMAggregatorOptions) SetClassFilterPatternMatcher(value IVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setClassFilterPatternMatcher:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) ClassesPattern() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classesPattern"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUHeapAndVMAggregatorOptions) SetClassesPattern(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setClassesPattern:"), objc.String(value))
}
func (v VMUHeapAndVMAggregatorOptions) ClassesPatternMatcher() IVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classesPatternMatcher"))
	return VMUClassPatternMatcherFromID(objc.ID(rv))
}
func (v VMUHeapAndVMAggregatorOptions) SetClassesPatternMatcher(value IVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setClassesPatternMatcher:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUHeapAndVMAggregatorOptions) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) GuessNonObjects() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("guessNonObjects"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetGuessNonObjects(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGuessNonObjects:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) Scope() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("scope"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetScope(value int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScope:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) SeparateByZone() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("separateByZone"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetSeparateByZone(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSeparateByZone:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) ShowSizes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showSizes"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetShowSizes(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowSizes:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) ShowZoneHistograms() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showZoneHistograms"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetShowZoneHistograms(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowZoneHistograms:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) ShowZoneSummaries() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showZoneSummaries"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetShowZoneSummaries(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowZoneSummaries:"), value)
}
func (v VMUHeapAndVMAggregatorOptions) SumObjectFields() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("sumObjectFields"))
	return rv
}
func (v VMUHeapAndVMAggregatorOptions) SetSumObjectFields(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSumObjectFields:"), value)
}
