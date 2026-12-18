// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [VMUOptionParser.AbortOnError]
//   - [VMUOptionParser.SetAbortOnError]
//   - [VMUOptionParser.AnalyticsEvent]
//   - [VMUOptionParser.SetAnalyticsEvent]
//   - [VMUOptionParser.ClearOptionDescriptions]
//   - [VMUOptionParser.CustomUsageDescription]
//   - [VMUOptionParser.SetCustomUsageDescription]
//   - [VMUOptionParser.Discussion]
//   - [VMUOptionParser.SetDiscussion]
//   - [VMUOptionParser.Optind]
//   - [VMUOptionParser.ParametersShowAsAssignment]
//   - [VMUOptionParser.SetParametersShowAsAssignment]
//   - [VMUOptionParser.ParseArgumentsWithBlock]
//   - [VMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [VMUOptionParser.PrintOptionDescriptions]
//   - [VMUOptionParser.PurposeDescription]
//   - [VMUOptionParser.SetPurposeDescription]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [VMUOptionParser.SingleHyphenLongNames]
//   - [VMUOptionParser.SetSingleHyphenLongNames]
//   - [VMUOptionParser.SyntaxDescription]
//   - [VMUOptionParser.SetSyntaxDescription]
//   - [VMUOptionParser.Usage]
//   - [VMUOptionParser.UsageShouldExit]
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
//   - [IVMUOptionParser.AbortOnError]
//   - [IVMUOptionParser.SetAbortOnError]
//   - [IVMUOptionParser.AnalyticsEvent]
//   - [IVMUOptionParser.SetAnalyticsEvent]
//   - [IVMUOptionParser.ClearOptionDescriptions]
//   - [IVMUOptionParser.CustomUsageDescription]
//   - [IVMUOptionParser.SetCustomUsageDescription]
//   - [IVMUOptionParser.Discussion]
//   - [IVMUOptionParser.SetDiscussion]
//   - [IVMUOptionParser.Optind]
//   - [IVMUOptionParser.ParametersShowAsAssignment]
//   - [IVMUOptionParser.SetParametersShowAsAssignment]
//   - [IVMUOptionParser.ParseArgumentsWithBlock]
//   - [IVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [IVMUOptionParser.PrintOptionDescriptions]
//   - [IVMUOptionParser.PurposeDescription]
//   - [IVMUOptionParser.SetPurposeDescription]
//   - [IVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [IVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [IVMUOptionParser.SingleHyphenLongNames]
//   - [IVMUOptionParser.SetSingleHyphenLongNames]
//   - [IVMUOptionParser.SyntaxDescription]
//   - [IVMUOptionParser.SetSyntaxDescription]
//   - [IVMUOptionParser.Usage]
//   - [IVMUOptionParser.UsageShouldExit]
type IVMUOptionParser interface {
	objectivec.IObject

	// Topic: Methods

	AbortOnError() bool
	SetAbortOnError(value bool)
	AnalyticsEvent() IVMUAnalyticsEvent
	SetAnalyticsEvent(value IVMUAnalyticsEvent)
	ClearOptionDescriptions()
	CustomUsageDescription() string
	SetCustomUsageDescription(value string)
	Discussion() string
	SetDiscussion(value string)
	Optind() int32
	ParametersShowAsAssignment() bool
	SetParametersShowAsAssignment(value bool)
	ParseArgumentsWithBlock(arguments *int8, block VoidHandler) objectivec.IObject
	ParseArgumentsArrayWithBlock(array objectivec.IObject, block VoidHandler) objectivec.IObject
	PrintOptionDescriptions(descriptions objectivec.IObject)
	PurposeDescription() string
	SetPurposeDescription(value string)
	RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, flags uint64, handler VoidHandler)
	RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, handler VoidHandler)
	SingleHyphenLongNames() bool
	SetSingleHyphenLongNames(value bool)
	SyntaxDescription() string
	SetSyntaxDescription(value string)
	Usage(usage objectivec.IObject)
	UsageShouldExit(usage objectivec.IObject, exit bool)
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

func (v VMUOptionParser) ClearOptionDescriptions() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("clearOptionDescriptions"))
}
func (v VMUOptionParser) ParseArgumentsWithBlock(arguments *int8, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parseArguments:withBlock:"), arguments, _block1)
	return objectivec.Object{ID: rv}
}
func (v VMUOptionParser) ParseArgumentsArrayWithBlock(array objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parseArgumentsArray:withBlock:"), array, _block1)
	return objectivec.Object{ID: rv}
}
func (v VMUOptionParser) PrintOptionDescriptions(descriptions objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printOptionDescriptions:"), descriptions)
}
func (v VMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, flags uint64, handler VoidHandler) {
	_block6, _cleanup6 := NewVoidBlock(handler)
	defer _cleanup6()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:flags:handler:"), name, name2, kind, name3, description, flags, _block6)
}
func (v VMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, handler VoidHandler) {
	_block5, _cleanup5 := NewVoidBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:handler:"), name, name2, kind, name3, description, _block5)
}
func (v VMUOptionParser) Usage(usage objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("usage:"), usage)
}
func (v VMUOptionParser) UsageShouldExit(usage objectivec.IObject, exit bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("usage:shouldExit:"), usage, exit)
}

func (v VMUOptionParser) AbortOnError() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("abortOnError"))
	return rv
}
func (v VMUOptionParser) SetAbortOnError(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAbortOnError:"), value)
}
func (v VMUOptionParser) AnalyticsEvent() IVMUAnalyticsEvent {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("analyticsEvent"))
	return VMUAnalyticsEventFromID(objc.ID(rv))
}
func (v VMUOptionParser) SetAnalyticsEvent(value IVMUAnalyticsEvent) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAnalyticsEvent:"), value)
}
func (v VMUOptionParser) CustomUsageDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("customUsageDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetCustomUsageDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCustomUsageDescription:"), objc.String(value))
}
func (v VMUOptionParser) Discussion() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("discussion"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetDiscussion(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDiscussion:"), objc.String(value))
}
func (v VMUOptionParser) Optind() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("optind"))
	return rv
}
func (v VMUOptionParser) ParametersShowAsAssignment() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("parametersShowAsAssignment"))
	return rv
}
func (v VMUOptionParser) SetParametersShowAsAssignment(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setParametersShowAsAssignment:"), value)
}
func (v VMUOptionParser) PurposeDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("purposeDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetPurposeDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setPurposeDescription:"), objc.String(value))
}
func (v VMUOptionParser) SingleHyphenLongNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("singleHyphenLongNames"))
	return rv
}
func (v VMUOptionParser) SetSingleHyphenLongNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSingleHyphenLongNames:"), value)
}
func (v VMUOptionParser) SyntaxDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("syntaxDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUOptionParser) SetSyntaxDescription(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSyntaxDescription:"), objc.String(value))
}

// ParseArgumentsWithBlockSync is a synchronous wrapper around [VMUOptionParser.ParseArgumentsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUOptionParser) ParseArgumentsWithBlockSync(ctx context.Context, arguments *int8) error {
	done := objcresult.New(func(*struct{}) {})
	v.ParseArgumentsWithBlock(arguments, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ParseArgumentsArrayWithBlockSync is a synchronous wrapper around [VMUOptionParser.ParseArgumentsArrayWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUOptionParser) ParseArgumentsArrayWithBlockSync(ctx context.Context, array objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.ParseArgumentsArrayWithBlock(array, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandlerSync is a synchronous wrapper around [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandlerSync(ctx context.Context, name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, flags uint64) error {
	done := objcresult.New(func(*struct{}) {})
	v.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name, name2, kind, name3, description, flags, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandlerSync is a synchronous wrapper around [VMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandlerSync(ctx context.Context, name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	v.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name, name2, kind, name3, description, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
