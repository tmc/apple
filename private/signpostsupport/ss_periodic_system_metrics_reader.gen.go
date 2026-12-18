// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPeriodicSystemMetricsReader] class.
var (
	_SSPeriodicSystemMetricsReaderClass     SSPeriodicSystemMetricsReaderClass
	_SSPeriodicSystemMetricsReaderClassOnce sync.Once
)

func getSSPeriodicSystemMetricsReaderClass() SSPeriodicSystemMetricsReaderClass {
	_SSPeriodicSystemMetricsReaderClassOnce.Do(func() {
		_SSPeriodicSystemMetricsReaderClass = SSPeriodicSystemMetricsReaderClass{class: objc.GetClass("SSPeriodicSystemMetricsReader")}
	})
	return _SSPeriodicSystemMetricsReaderClass
}

// GetSSPeriodicSystemMetricsReaderClass returns the class object for SSPeriodicSystemMetricsReader.
func GetSSPeriodicSystemMetricsReaderClass() SSPeriodicSystemMetricsReaderClass {
	return getSSPeriodicSystemMetricsReaderClass()
}

type SSPeriodicSystemMetricsReaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPeriodicSystemMetricsReaderClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPeriodicSystemMetricsReaderClass) Alloc() SSPeriodicSystemMetricsReader {
	rv := objc.SendIfResponds[SSPeriodicSystemMetricsReader](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPeriodicSystemMetricsReader.DedicatedExtractor]
//   - [SSPeriodicSystemMetricsReader.HandleEvent]
//   - [SSPeriodicSystemMetricsReader.SetHighCadenceSystemMetricsBlock]
//   - [SSPeriodicSystemMetricsReader.SetMalformedHighCadenceBlock]
//   - [SSPeriodicSystemMetricsReader.SetMalformedMediumCadenceBlock]
//   - [SSPeriodicSystemMetricsReader.SetMediumCadenceSystemMetricsBlock]
type SSPeriodicSystemMetricsReader struct {
	objectivec.Object
}

// SSPeriodicSystemMetricsReaderFromID constructs a [SSPeriodicSystemMetricsReader] from an objc.ID.
func SSPeriodicSystemMetricsReaderFromID(id objc.ID) SSPeriodicSystemMetricsReader {
	return SSPeriodicSystemMetricsReader{objectivec.Object{ID: id}}
}

// Ensure SSPeriodicSystemMetricsReader implements ISSPeriodicSystemMetricsReader.
var _ ISSPeriodicSystemMetricsReader = SSPeriodicSystemMetricsReader{}

// An interface definition for the [SSPeriodicSystemMetricsReader] class.
//
// # Methods
//
//   - [ISSPeriodicSystemMetricsReader.DedicatedExtractor]
//   - [ISSPeriodicSystemMetricsReader.HandleEvent]
//   - [ISSPeriodicSystemMetricsReader.SetHighCadenceSystemMetricsBlock]
//   - [ISSPeriodicSystemMetricsReader.SetMalformedHighCadenceBlock]
//   - [ISSPeriodicSystemMetricsReader.SetMalformedMediumCadenceBlock]
//   - [ISSPeriodicSystemMetricsReader.SetMediumCadenceSystemMetricsBlock]
type ISSPeriodicSystemMetricsReader interface {
	objectivec.IObject

	// Topic: Methods

	DedicatedExtractor() objectivec.IObject
	HandleEvent(event objectivec.IObject) bool
	SetHighCadenceSystemMetricsBlock(block VoidHandler)
	SetMalformedHighCadenceBlock(block VoidHandler)
	SetMalformedMediumCadenceBlock(block VoidHandler)
	SetMediumCadenceSystemMetricsBlock(block VoidHandler)
}

// Init initializes the instance.
func (s SSPeriodicSystemMetricsReader) Init() SSPeriodicSystemMetricsReader {
	rv := objc.SendIfResponds[SSPeriodicSystemMetricsReader](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPeriodicSystemMetricsReader) Autorelease() SSPeriodicSystemMetricsReader {
	rv := objc.SendIfResponds[SSPeriodicSystemMetricsReader](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPeriodicSystemMetricsReader creates a new SSPeriodicSystemMetricsReader instance.
func NewSSPeriodicSystemMetricsReader() SSPeriodicSystemMetricsReader {
	class := getSSPeriodicSystemMetricsReaderClass()
	rv := objc.SendIfResponds[SSPeriodicSystemMetricsReader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSPeriodicSystemMetricsReader) DedicatedExtractor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dedicatedExtractor"))
	return objectivec.Object{ID: rv}
}
func (s SSPeriodicSystemMetricsReader) HandleEvent(event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("handleEvent:"), event)
	return rv
}

var _ssperiodicsystemmetricsreader_sethighcadencesystemmetricsblock_p0_key byte

func (s SSPeriodicSystemMetricsReader) SetHighCadenceSystemMetricsBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHighCadenceSystemMetricsBlock:"), _block0)
}

var _ssperiodicsystemmetricsreader_setmalformedhighcadenceblock_p0_key byte

func (s SSPeriodicSystemMetricsReader) SetMalformedHighCadenceBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMalformedHighCadenceBlock:"), _block0)
}

var _ssperiodicsystemmetricsreader_setmalformedmediumcadenceblock_p0_key byte

func (s SSPeriodicSystemMetricsReader) SetMalformedMediumCadenceBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMalformedMediumCadenceBlock:"), _block0)
}

var _ssperiodicsystemmetricsreader_setmediumcadencesystemmetricsblock_p0_key byte

func (s SSPeriodicSystemMetricsReader) SetMediumCadenceSystemMetricsBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMediumCadenceSystemMetricsBlock:"), _block0)
}

func (_SSPeriodicSystemMetricsReaderClass SSPeriodicSystemMetricsReaderClass) AddNeededSCToAllowlist(allowlist objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_SSPeriodicSystemMetricsReaderClass.class), objc.Sel("addNeededSCToAllowlist:"), allowlist)
}
func (_SSPeriodicSystemMetricsReaderClass SSPeriodicSystemMetricsReaderClass) FilterSupportsPeriodicSystemMetricsReading(reading objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SSPeriodicSystemMetricsReaderClass.class), objc.Sel("filterSupportsPeriodicSystemMetricsReading:"), reading)
	return rv
}
func (_SSPeriodicSystemMetricsReaderClass SSPeriodicSystemMetricsReaderClass) RequiredFilterPredicate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSPeriodicSystemMetricsReaderClass.class), objc.Sel("requiredFilterPredicate"))
	return objectivec.Object{ID: rv}
}
func (_SSPeriodicSystemMetricsReaderClass SSPeriodicSystemMetricsReaderClass) RequiredFilterPredicateString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSPeriodicSystemMetricsReaderClass.class), objc.Sel("requiredFilterPredicateString"))
	return objectivec.Object{ID: rv}
}

// SetHighCadenceSystemMetricsBlockSync is a synchronous wrapper around [SSPeriodicSystemMetricsReader.SetHighCadenceSystemMetricsBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSPeriodicSystemMetricsReader) SetHighCadenceSystemMetricsBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetHighCadenceSystemMetricsBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetMalformedHighCadenceBlockSync is a synchronous wrapper around [SSPeriodicSystemMetricsReader.SetMalformedHighCadenceBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSPeriodicSystemMetricsReader) SetMalformedHighCadenceBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetMalformedHighCadenceBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetMalformedMediumCadenceBlockSync is a synchronous wrapper around [SSPeriodicSystemMetricsReader.SetMalformedMediumCadenceBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSPeriodicSystemMetricsReader) SetMalformedMediumCadenceBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetMalformedMediumCadenceBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetMediumCadenceSystemMetricsBlockSync is a synchronous wrapper around [SSPeriodicSystemMetricsReader.SetMediumCadenceSystemMetricsBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSPeriodicSystemMetricsReader) SetMediumCadenceSystemMetricsBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetMediumCadenceSystemMetricsBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
