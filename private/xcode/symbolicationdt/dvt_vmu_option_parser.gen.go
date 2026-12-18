// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMUOptionParser.AbortOnError]
//   - [DvtVMUOptionParser.SetAbortOnError]
//   - [DvtVMUOptionParser.AnalyticsEvent]
//   - [DvtVMUOptionParser.SetAnalyticsEvent]
//   - [DvtVMUOptionParser.ClearOptionDescriptions]
//   - [DvtVMUOptionParser.CustomUsageDescription]
//   - [DvtVMUOptionParser.SetCustomUsageDescription]
//   - [DvtVMUOptionParser.Discussion]
//   - [DvtVMUOptionParser.SetDiscussion]
//   - [DvtVMUOptionParser.Optind]
//   - [DvtVMUOptionParser.ParametersShowAsAssignment]
//   - [DvtVMUOptionParser.SetParametersShowAsAssignment]
//   - [DvtVMUOptionParser.ParseArgumentsWithBlock]
//   - [DvtVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [DvtVMUOptionParser.PrintOptionDescriptions]
//   - [DvtVMUOptionParser.PurposeDescription]
//   - [DvtVMUOptionParser.SetPurposeDescription]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [DvtVMUOptionParser.SingleHyphenLongNames]
//   - [DvtVMUOptionParser.SetSingleHyphenLongNames]
//   - [DvtVMUOptionParser.SyntaxDescription]
//   - [DvtVMUOptionParser.SetSyntaxDescription]
//   - [DvtVMUOptionParser.Usage]
//   - [DvtVMUOptionParser.UsageShouldExit]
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
//   - [IDvtVMUOptionParser.AbortOnError]
//   - [IDvtVMUOptionParser.SetAbortOnError]
//   - [IDvtVMUOptionParser.AnalyticsEvent]
//   - [IDvtVMUOptionParser.SetAnalyticsEvent]
//   - [IDvtVMUOptionParser.ClearOptionDescriptions]
//   - [IDvtVMUOptionParser.CustomUsageDescription]
//   - [IDvtVMUOptionParser.SetCustomUsageDescription]
//   - [IDvtVMUOptionParser.Discussion]
//   - [IDvtVMUOptionParser.SetDiscussion]
//   - [IDvtVMUOptionParser.Optind]
//   - [IDvtVMUOptionParser.ParametersShowAsAssignment]
//   - [IDvtVMUOptionParser.SetParametersShowAsAssignment]
//   - [IDvtVMUOptionParser.ParseArgumentsWithBlock]
//   - [IDvtVMUOptionParser.ParseArgumentsArrayWithBlock]
//   - [IDvtVMUOptionParser.PrintOptionDescriptions]
//   - [IDvtVMUOptionParser.PurposeDescription]
//   - [IDvtVMUOptionParser.SetPurposeDescription]
//   - [IDvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler]
//   - [IDvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler]
//   - [IDvtVMUOptionParser.SingleHyphenLongNames]
//   - [IDvtVMUOptionParser.SetSingleHyphenLongNames]
//   - [IDvtVMUOptionParser.SyntaxDescription]
//   - [IDvtVMUOptionParser.SetSyntaxDescription]
//   - [IDvtVMUOptionParser.Usage]
//   - [IDvtVMUOptionParser.UsageShouldExit]
type IDvtVMUOptionParser interface {
	objectivec.IObject

	// Topic: Methods

	AbortOnError() bool
	SetAbortOnError(value bool)
	AnalyticsEvent() IDvtVMUAnalyticsEvent
	SetAnalyticsEvent(value IDvtVMUAnalyticsEvent)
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

func (d DvtVMUOptionParser) ClearOptionDescriptions() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("clearOptionDescriptions"))
}
func (d DvtVMUOptionParser) ParseArgumentsWithBlock(arguments *int8, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parseArguments:withBlock:"), arguments, _block1)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUOptionParser) ParseArgumentsArrayWithBlock(array objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parseArgumentsArray:withBlock:"), array, _block1)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUOptionParser) PrintOptionDescriptions(descriptions objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printOptionDescriptions:"), descriptions)
}
func (d DvtVMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, flags uint64, handler VoidHandler) {
	_block6, _cleanup6 := NewVoidBlock(handler)
	defer _cleanup6()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:flags:handler:"), name, name2, kind, name3, description, flags, _block6)
}
func (d DvtVMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, handler VoidHandler) {
	_block5, _cleanup5 := NewVoidBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("registerOptionWithLongName:shortName:argumentKind:argumentName:optionDescription:handler:"), name, name2, kind, name3, description, _block5)
}
func (d DvtVMUOptionParser) Usage(usage objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("usage:"), usage)
}
func (d DvtVMUOptionParser) UsageShouldExit(usage objectivec.IObject, exit bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("usage:shouldExit:"), usage, exit)
}

func (d DvtVMUOptionParser) AbortOnError() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("abortOnError"))
	return rv
}
func (d DvtVMUOptionParser) SetAbortOnError(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAbortOnError:"), value)
}
func (d DvtVMUOptionParser) AnalyticsEvent() IDvtVMUAnalyticsEvent {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyticsEvent"))
	return DvtVMUAnalyticsEventFromID(objc.ID(rv))
}
func (d DvtVMUOptionParser) SetAnalyticsEvent(value IDvtVMUAnalyticsEvent) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAnalyticsEvent:"), value)
}
func (d DvtVMUOptionParser) CustomUsageDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("customUsageDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetCustomUsageDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCustomUsageDescription:"), objc.String(value))
}
func (d DvtVMUOptionParser) Discussion() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("discussion"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetDiscussion(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDiscussion:"), objc.String(value))
}
func (d DvtVMUOptionParser) Optind() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("optind"))
	return rv
}
func (d DvtVMUOptionParser) ParametersShowAsAssignment() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("parametersShowAsAssignment"))
	return rv
}
func (d DvtVMUOptionParser) SetParametersShowAsAssignment(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParametersShowAsAssignment:"), value)
}
func (d DvtVMUOptionParser) PurposeDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("purposeDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetPurposeDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPurposeDescription:"), objc.String(value))
}
func (d DvtVMUOptionParser) SingleHyphenLongNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("singleHyphenLongNames"))
	return rv
}
func (d DvtVMUOptionParser) SetSingleHyphenLongNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSingleHyphenLongNames:"), value)
}
func (d DvtVMUOptionParser) SyntaxDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("syntaxDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUOptionParser) SetSyntaxDescription(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSyntaxDescription:"), objc.String(value))
}

// ParseArgumentsWithBlockSync is a synchronous wrapper around [DvtVMUOptionParser.ParseArgumentsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUOptionParser) ParseArgumentsWithBlockSync(ctx context.Context, arguments *int8) error {
	done := objcresult.New(func(*struct{}) {})
	d.ParseArgumentsWithBlock(arguments, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ParseArgumentsArrayWithBlockSync is a synchronous wrapper around [DvtVMUOptionParser.ParseArgumentsArrayWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUOptionParser) ParseArgumentsArrayWithBlockSync(ctx context.Context, array objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.ParseArgumentsArrayWithBlock(array, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandlerSync is a synchronous wrapper around [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandlerSync(ctx context.Context, name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject, flags uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionFlagsHandler(name, name2, kind, name3, description, flags, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandlerSync is a synchronous wrapper around [DvtVMUOptionParser.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUOptionParser) RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandlerSync(ctx context.Context, name objectivec.IObject, name2 objectivec.IObject, kind int32, name3 objectivec.IObject, description objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.RegisterOptionWithLongNameShortNameArgumentKindArgumentNameOptionDescriptionHandler(name, name2, kind, name3, description, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
