// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUOptionParser] class.
var (
	_DvtVMUOptionParserClass     DvtVMUOptionParserClass
	_DvtVMUOptionParserClassOnce sync.Once
)

func getDvtVMUOptionParserClass() DvtVMUOptionParserClass {
	_DvtVMUOptionParserClassOnce.Do(func() {
		_DvtVMUOptionParserClass = DvtVMUOptionParserClass{class: objc.GetClass("DVT_VMUOptionParser")}
	})
	return _DvtVMUOptionParserClass
}

// GetDvtVMUOptionParserClass returns the class object for DVT_VMUOptionParser.
func GetDvtVMUOptionParserClass() DvtVMUOptionParserClass {
	return getDvtVMUOptionParserClass()
}

type DvtVMUOptionParserClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUOptionParserClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUOptionParserClass) Alloc() DvtVMUOptionParser {
	rv := objc.SendIfResponds[DvtVMUOptionParser](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUOptionParser.Dealloc]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [DvtVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [DvtVMUOptionParser.ParseArgumentsWithBlock]
//   - [DvtVMUOptionParser.UsageShouldExit]
//   - [DvtVMUOptionParser.Usage]
//   - [DvtVMUOptionParser.ClearOptionDescriptions]
//   - [DvtVMUOptionParser.PrintOptionDescriptions]
//   - [DvtVMUOptionParser.PurposeDescription]
//   - [DvtVMUOptionParser.SetPurposeDescription]
//   - [DvtVMUOptionParser.SyntaxDescription]
//   - [DvtVMUOptionParser.SetSyntaxDescription]
//   - [DvtVMUOptionParser.Discussion]
//   - [DvtVMUOptionParser.SetDiscussion]
//   - [DvtVMUOptionParser.CustomUsageDescription]
//   - [DvtVMUOptionParser.SetCustomUsageDescription]
//   - [DvtVMUOptionParser.SingleHyphenLongNames]
//   - [DvtVMUOptionParser.SetSingleHyphenLongNames]
//   - [DvtVMUOptionParser.ParametersShowAsAssignment]
//   - [DvtVMUOptionParser.SetParametersShowAsAssignment]
//   - [DvtVMUOptionParser.Optind]
//   - [DvtVMUOptionParser.AnalyticsEvent]
//   - [DvtVMUOptionParser.SetAnalyticsEvent]
//   - [DvtVMUOptionParser.AbortOnError]
//   - [DvtVMUOptionParser.SetAbortOnError]
type DvtVMUOptionParser struct {
	objectivec.Object
}

// DvtVMUOptionParserFromID constructs a [DvtVMUOptionParser] from an objc.ID.
func DvtVMUOptionParserFromID(id objc.ID) DvtVMUOptionParser {
	return DvtVMUOptionParser{objectivec.Object{ID: id}}
}

// DVT_VMUOptionParserFromID is an alias for [DvtVMUOptionParserFromID] for cross-framework compatibility.
func DVT_VMUOptionParserFromID(id objc.ID) DvtVMUOptionParser { return DvtVMUOptionParserFromID(id) }

// Ensure DvtVMUOptionParser implements IDvtVMUOptionParser.
var _ IDvtVMUOptionParser = DvtVMUOptionParser{}

// An interface definition for the [DvtVMUOptionParser] class.
//
// # Methods
//
//   - [IDvtVMUOptionParser.Dealloc]
//   - [IDvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [IDvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [IDvtVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [IDvtVMUOptionParser.ParseArgumentsWithBlock]
//   - [IDvtVMUOptionParser.UsageShouldExit]
//   - [IDvtVMUOptionParser.Usage]
//   - [IDvtVMUOptionParser.ClearOptionDescriptions]
//   - [IDvtVMUOptionParser.PrintOptionDescriptions]
//   - [IDvtVMUOptionParser.PurposeDescription]
//   - [IDvtVMUOptionParser.SetPurposeDescription]
//   - [IDvtVMUOptionParser.SyntaxDescription]
//   - [IDvtVMUOptionParser.SetSyntaxDescription]
//   - [IDvtVMUOptionParser.Discussion]
//   - [IDvtVMUOptionParser.SetDiscussion]
//   - [IDvtVMUOptionParser.CustomUsageDescription]
//   - [IDvtVMUOptionParser.SetCustomUsageDescription]
//   - [IDvtVMUOptionParser.SingleHyphenLongNames]
//   - [IDvtVMUOptionParser.SetSingleHyphenLongNames]
//   - [IDvtVMUOptionParser.ParametersShowAsAssignment]
//   - [IDvtVMUOptionParser.SetParametersShowAsAssignment]
//   - [IDvtVMUOptionParser.Optind]
//   - [IDvtVMUOptionParser.AnalyticsEvent]
//   - [IDvtVMUOptionParser.SetAnalyticsEvent]
//   - [IDvtVMUOptionParser.AbortOnError]
//   - [IDvtVMUOptionParser.SetAbortOnError]
type IDvtVMUOptionParser interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, handler unsafe.Pointer)
	RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, flags uint64, handler unsafe.Pointer)
	ParseArgumentsArrayWithBlock(array objectivec.IObject, block unsafe.Pointer) objectivec.IObject
	ParseArgumentsWithBlock(arguments *int8, block unsafe.Pointer) objectivec.IObject
	UsageShouldExit(usage objectivec.IObject, exit bool)
	Usage(usage objectivec.IObject)
	ClearOptionDescriptions()
	PrintOptionDescriptions(descriptions objectivec.IObject)
	PurposeDescription() string
	SetPurposeDescription(value string)
	SyntaxDescription() string
	SetSyntaxDescription(value string)
	Discussion() string
	SetDiscussion(value string)
	CustomUsageDescription() string
	SetCustomUsageDescription(value string)
	SingleHyphenLongNames() bool
	SetSingleHyphenLongNames(value bool)
	ParametersShowAsAssignment() bool
	SetParametersShowAsAssignment(value bool)
	Optind() int
	AnalyticsEvent() IDvtVMUAnalyticsEvent
	SetAnalyticsEvent(value IDvtVMUAnalyticsEvent)
	AbortOnError() bool
	SetAbortOnError(value bool)
}

// Init initializes the instance.
func (d DvtVMUOptionParser) Init() DvtVMUOptionParser {
	rv := objc.SendIfResponds[DvtVMUOptionParser](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUOptionParser) Autorelease() DvtVMUOptionParser {
	rv := objc.SendIfResponds[DvtVMUOptionParser](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUOptionParser creates a new DvtVMUOptionParser instance.
func NewDvtVMUOptionParser() DvtVMUOptionParser {
	class := getDvtVMUOptionParserClass()
	rv := objc.SendIfResponds[DvtVMUOptionParser](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUOptionParser) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:handler:"), name, name2, kind, name3, description, handler)
}
func (d DvtVMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, flags uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:flags:handler:"), name, name2, kind, name3, description, flags, handler)
}
func (d DvtVMUOptionParser) ParseArgumentsArrayWithBlock(array objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parseArgumentsArray:withBlock:"), array, block)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUOptionParser) ParseArgumentsWithBlock(arguments *int8, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parseArguments:withBlock:"), arguments, block)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUOptionParser) UsageShouldExit(usage objectivec.IObject, exit bool) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("usage:shouldExit:"), usage, exit)
}
func (d DvtVMUOptionParser) Usage(usage objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("usage:"), usage)
}
func (d DvtVMUOptionParser) ClearOptionDescriptions() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("clearOptionDescriptions"))
}
func (d DvtVMUOptionParser) PrintOptionDescriptions(descriptions objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printOptionDescriptions:"), descriptions)
}

func (d DvtVMUOptionParser) PurposeDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("purposeDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetPurposeDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPurposeDescription:"), objc.String(value))
}
func (d DvtVMUOptionParser) SyntaxDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("syntaxDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetSyntaxDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSyntaxDescription:"), objc.String(value))
}
func (d DvtVMUOptionParser) Discussion() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("discussion"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetDiscussion(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDiscussion:"), objc.String(value))
}
func (d DvtVMUOptionParser) CustomUsageDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("customUsageDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetCustomUsageDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCustomUsageDescription:"), objc.String(value))
}
func (d DvtVMUOptionParser) SingleHyphenLongNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("singleHyphenLongNames"))
	return rv
}
func (d DvtVMUOptionParser) SetSingleHyphenLongNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSingleHyphenLongNames:"), value)
}
func (d DvtVMUOptionParser) ParametersShowAsAssignment() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("parametersShowAsAssignment"))
	return rv
}
func (d DvtVMUOptionParser) SetParametersShowAsAssignment(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParametersShowAsAssignment:"), value)
}
func (d DvtVMUOptionParser) Optind() int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("optind"))
	return rv
}
func (d DvtVMUOptionParser) AnalyticsEvent() IDvtVMUAnalyticsEvent {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyticsEvent"))
	return DvtVMUAnalyticsEventFromID(objc.ID(rv))
}
func (d DvtVMUOptionParser) SetAnalyticsEvent(value IDvtVMUAnalyticsEvent) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAnalyticsEvent:"), value)
}
func (d DvtVMUOptionParser) AbortOnError() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("abortOnError"))
	return rv
}
func (d DvtVMUOptionParser) SetAbortOnError(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbortOnError:"), value)
}
