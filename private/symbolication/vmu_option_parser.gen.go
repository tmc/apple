// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUOptionParser] class.
var (
	_VMUOptionParserClass     VMUOptionParserClass
	_VMUOptionParserClassOnce sync.Once
)

func getVMUOptionParserClass() VMUOptionParserClass {
	_VMUOptionParserClassOnce.Do(func() {
		_VMUOptionParserClass = VMUOptionParserClass{class: objc.GetClass("VMUOptionParser")}
	})
	return _VMUOptionParserClass
}

// GetVMUOptionParserClass returns the class object for VMUOptionParser.
func GetVMUOptionParserClass() VMUOptionParserClass {
	return getVMUOptionParserClass()
}

type VMUOptionParserClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUOptionParserClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUOptionParserClass) Alloc() VMUOptionParser {
	rv := objc.SendIfResponds[VMUOptionParser](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUOptionParser.PrintOptionDescriptions]
//   - [VMUOptionParser.Usage]
//   - [VMUOptionParser.UsageShouldExit]
//   - [VMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [VMUOptionParser.ParseArgumentsWithBlock]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [VMUOptionParser.ClearOptionDescriptions]
//   - [VMUOptionParser.Dealloc]
//   - [VMUOptionParser.PurposeDescription]
//   - [VMUOptionParser.SetPurposeDescription]
//   - [VMUOptionParser.SyntaxDescription]
//   - [VMUOptionParser.SetSyntaxDescription]
//   - [VMUOptionParser.Discussion]
//   - [VMUOptionParser.SetDiscussion]
//   - [VMUOptionParser.CustomUsageDescription]
//   - [VMUOptionParser.SetCustomUsageDescription]
//   - [VMUOptionParser.SingleHyphenLongNames]
//   - [VMUOptionParser.SetSingleHyphenLongNames]
//   - [VMUOptionParser.ParametersShowAsAssignment]
//   - [VMUOptionParser.SetParametersShowAsAssignment]
//   - [VMUOptionParser.Optind]
//   - [VMUOptionParser.AnalyticsEvent]
//   - [VMUOptionParser.SetAnalyticsEvent]
//   - [VMUOptionParser.AbortOnError]
//   - [VMUOptionParser.SetAbortOnError]
type VMUOptionParser struct {
	objectivec.Object
}

// VMUOptionParserFromID constructs a [VMUOptionParser] from an objc.ID.
func VMUOptionParserFromID(id objc.ID) VMUOptionParser {
	return VMUOptionParser{objectivec.Object{ID: id}}
}

// Ensure VMUOptionParser implements IVMUOptionParser.
var _ IVMUOptionParser = VMUOptionParser{}

// An interface definition for the [VMUOptionParser] class.
//
// # Methods
//
//   - [IVMUOptionParser.PrintOptionDescriptions]
//   - [IVMUOptionParser.Usage]
//   - [IVMUOptionParser.UsageShouldExit]
//   - [IVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [IVMUOptionParser.ParseArgumentsWithBlock]
//   - [IVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [IVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [IVMUOptionParser.ClearOptionDescriptions]
//   - [IVMUOptionParser.Dealloc]
//   - [IVMUOptionParser.PurposeDescription]
//   - [IVMUOptionParser.SetPurposeDescription]
//   - [IVMUOptionParser.SyntaxDescription]
//   - [IVMUOptionParser.SetSyntaxDescription]
//   - [IVMUOptionParser.Discussion]
//   - [IVMUOptionParser.SetDiscussion]
//   - [IVMUOptionParser.CustomUsageDescription]
//   - [IVMUOptionParser.SetCustomUsageDescription]
//   - [IVMUOptionParser.SingleHyphenLongNames]
//   - [IVMUOptionParser.SetSingleHyphenLongNames]
//   - [IVMUOptionParser.ParametersShowAsAssignment]
//   - [IVMUOptionParser.SetParametersShowAsAssignment]
//   - [IVMUOptionParser.Optind]
//   - [IVMUOptionParser.AnalyticsEvent]
//   - [IVMUOptionParser.SetAnalyticsEvent]
//   - [IVMUOptionParser.AbortOnError]
//   - [IVMUOptionParser.SetAbortOnError]
type IVMUOptionParser interface {
	objectivec.IObject

	// Topic: Methods

	PrintOptionDescriptions(descriptions objectivec.IObject)
	Usage(usage objectivec.IObject)
	UsageShouldExit(usage objectivec.IObject, exit bool)
	ParseArgumentsArrayWithBlock(array objectivec.IObject, block unsafe.Pointer) objectivec.IObject
	ParseArgumentsWithBlock(arguments *int8, block unsafe.Pointer) objectivec.IObject
	RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, handler unsafe.Pointer)
	RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, flags uint64, handler unsafe.Pointer)
	ClearOptionDescriptions()
	Dealloc()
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
	AnalyticsEvent() IVMUAnalyticsEvent
	SetAnalyticsEvent(value IVMUAnalyticsEvent)
	AbortOnError() bool
	SetAbortOnError(value bool)
}

// Init initializes the instance.
func (v VMUOptionParser) Init() VMUOptionParser {
	rv := objc.SendIfResponds[VMUOptionParser](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUOptionParser) Autorelease() VMUOptionParser {
	rv := objc.SendIfResponds[VMUOptionParser](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUOptionParser creates a new VMUOptionParser instance.
func NewVMUOptionParser() VMUOptionParser {
	class := getVMUOptionParserClass()
	rv := objc.SendIfResponds[VMUOptionParser](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUOptionParser) PrintOptionDescriptions(descriptions objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printOptionDescriptions:"), descriptions)
}
func (v VMUOptionParser) Usage(usage objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("usage:"), usage)
}
func (v VMUOptionParser) UsageShouldExit(usage objectivec.IObject, exit bool) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("usage:shouldExit:"), usage, exit)
}
func (v VMUOptionParser) ParseArgumentsArrayWithBlock(array objectivec.IObject, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parseArgumentsArray:withBlock:"), array, block)
	return objectivec.Object{ID: rv}
}
func (v VMUOptionParser) ParseArgumentsWithBlock(arguments *int8, block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parseArguments:withBlock:"), arguments, block)
	return objectivec.Object{ID: rv}
}
func (v VMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:handler:"), name, name2, kind, name3, description, handler)
}
func (v VMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name objectivec.IObject, name2 objectivec.IObject, kind int, name3 objectivec.IObject, description objectivec.IObject, flags uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:flags:handler:"), name, name2, kind, name3, description, flags, handler)
}
func (v VMUOptionParser) ClearOptionDescriptions() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("clearOptionDescriptions"))
}
func (v VMUOptionParser) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}

func (v VMUOptionParser) PurposeDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("purposeDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetPurposeDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setPurposeDescription:"), objc.String(value))
}
func (v VMUOptionParser) SyntaxDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("syntaxDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetSyntaxDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSyntaxDescription:"), objc.String(value))
}
func (v VMUOptionParser) Discussion() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("discussion"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetDiscussion(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDiscussion:"), objc.String(value))
}
func (v VMUOptionParser) CustomUsageDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("customUsageDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetCustomUsageDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCustomUsageDescription:"), objc.String(value))
}
func (v VMUOptionParser) SingleHyphenLongNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("singleHyphenLongNames"))
	return rv
}
func (v VMUOptionParser) SetSingleHyphenLongNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSingleHyphenLongNames:"), value)
}
func (v VMUOptionParser) ParametersShowAsAssignment() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("parametersShowAsAssignment"))
	return rv
}
func (v VMUOptionParser) SetParametersShowAsAssignment(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setParametersShowAsAssignment:"), value)
}
func (v VMUOptionParser) Optind() int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("optind"))
	return rv
}
func (v VMUOptionParser) AnalyticsEvent() IVMUAnalyticsEvent {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("analyticsEvent"))
	return VMUAnalyticsEventFromID(objc.ID(rv))
}
func (v VMUOptionParser) SetAnalyticsEvent(value IVMUAnalyticsEvent) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAnalyticsEvent:"), value)
}
func (v VMUOptionParser) AbortOnError() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("abortOnError"))
	return rv
}
func (v VMUOptionParser) SetAbortOnError(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbortOnError:"), value)
}
