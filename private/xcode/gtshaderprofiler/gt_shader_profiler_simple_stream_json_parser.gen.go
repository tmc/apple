// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerSimpleStreamJSONParser] class.
var (
	_GTShaderProfilerSimpleStreamJSONParserClass     GTShaderProfilerSimpleStreamJSONParserClass
	_GTShaderProfilerSimpleStreamJSONParserClassOnce sync.Once
)

func getGTShaderProfilerSimpleStreamJSONParserClass() GTShaderProfilerSimpleStreamJSONParserClass {
	_GTShaderProfilerSimpleStreamJSONParserClassOnce.Do(func() {
		_GTShaderProfilerSimpleStreamJSONParserClass = GTShaderProfilerSimpleStreamJSONParserClass{class: objc.GetClass("GTShaderProfilerSimpleStreamJSONParser")}
	})
	return _GTShaderProfilerSimpleStreamJSONParserClass
}

// GetGTShaderProfilerSimpleStreamJSONParserClass returns the class object for GTShaderProfilerSimpleStreamJSONParser.
func GetGTShaderProfilerSimpleStreamJSONParserClass() GTShaderProfilerSimpleStreamJSONParserClass {
	return getGTShaderProfilerSimpleStreamJSONParserClass()
}

type GTShaderProfilerSimpleStreamJSONParserClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerSimpleStreamJSONParserClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerSimpleStreamJSONParserClass) Alloc() GTShaderProfilerSimpleStreamJSONParser {
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamJSONParser](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerSimpleStreamJSONParser.Delegate]
//   - [GTShaderProfilerSimpleStreamJSONParser.SetDelegate]
//   - [GTShaderProfilerSimpleStreamJSONParser.PushLine]
type GTShaderProfilerSimpleStreamJSONParser struct {
	objectivec.Object
}

// GTShaderProfilerSimpleStreamJSONParserFromID constructs a [GTShaderProfilerSimpleStreamJSONParser] from an objc.ID.
func GTShaderProfilerSimpleStreamJSONParserFromID(id objc.ID) GTShaderProfilerSimpleStreamJSONParser {
	return GTShaderProfilerSimpleStreamJSONParser{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerSimpleStreamJSONParser implements IGTShaderProfilerSimpleStreamJSONParser.
var _ IGTShaderProfilerSimpleStreamJSONParser = GTShaderProfilerSimpleStreamJSONParser{}

// An interface definition for the [GTShaderProfilerSimpleStreamJSONParser] class.
//
// # Methods
//
//   - [IGTShaderProfilerSimpleStreamJSONParser.Delegate]
//   - [IGTShaderProfilerSimpleStreamJSONParser.SetDelegate]
//   - [IGTShaderProfilerSimpleStreamJSONParser.PushLine]
type IGTShaderProfilerSimpleStreamJSONParser interface {
	objectivec.IObject

	// Topic: Methods

	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	PushLine(line objectivec.IObject)
}

// Init initializes the instance.
func (g GTShaderProfilerSimpleStreamJSONParser) Init() GTShaderProfilerSimpleStreamJSONParser {
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamJSONParser](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerSimpleStreamJSONParser) Autorelease() GTShaderProfilerSimpleStreamJSONParser {
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamJSONParser](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerSimpleStreamJSONParser creates a new GTShaderProfilerSimpleStreamJSONParser instance.
func NewGTShaderProfilerSimpleStreamJSONParser() GTShaderProfilerSimpleStreamJSONParser {
	class := getGTShaderProfilerSimpleStreamJSONParserClass()
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamJSONParser](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTShaderProfilerSimpleStreamJSONParser) PushLine(line objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("pushLine:"), line)
}

func (g GTShaderProfilerSimpleStreamJSONParser) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("delegate"))
	return rv
}
func (g GTShaderProfilerSimpleStreamJSONParser) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDelegate:"), value)
}
