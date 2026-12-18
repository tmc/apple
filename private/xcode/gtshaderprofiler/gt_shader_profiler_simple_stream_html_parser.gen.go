// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerSimpleStreamHTMLParser] class.
var (
	_GTShaderProfilerSimpleStreamHTMLParserClass     GTShaderProfilerSimpleStreamHTMLParserClass
	_GTShaderProfilerSimpleStreamHTMLParserClassOnce sync.Once
)

func getGTShaderProfilerSimpleStreamHTMLParserClass() GTShaderProfilerSimpleStreamHTMLParserClass {
	_GTShaderProfilerSimpleStreamHTMLParserClassOnce.Do(func() {
		_GTShaderProfilerSimpleStreamHTMLParserClass = GTShaderProfilerSimpleStreamHTMLParserClass{class: objc.GetClass("GTShaderProfilerSimpleStreamHTMLParser")}
	})
	return _GTShaderProfilerSimpleStreamHTMLParserClass
}

// GetGTShaderProfilerSimpleStreamHTMLParserClass returns the class object for GTShaderProfilerSimpleStreamHTMLParser.
func GetGTShaderProfilerSimpleStreamHTMLParserClass() GTShaderProfilerSimpleStreamHTMLParserClass {
	return getGTShaderProfilerSimpleStreamHTMLParserClass()
}

type GTShaderProfilerSimpleStreamHTMLParserClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerSimpleStreamHTMLParserClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerSimpleStreamHTMLParserClass) Alloc() GTShaderProfilerSimpleStreamHTMLParser {
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamHTMLParser](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerSimpleStreamHTMLParser.Delegate]
//   - [GTShaderProfilerSimpleStreamHTMLParser.SetDelegate]
//   - [GTShaderProfilerSimpleStreamHTMLParser.PushLine]
type GTShaderProfilerSimpleStreamHTMLParser struct {
	objectivec.Object
}

// GTShaderProfilerSimpleStreamHTMLParserFromID constructs a [GTShaderProfilerSimpleStreamHTMLParser] from an objc.ID.
func GTShaderProfilerSimpleStreamHTMLParserFromID(id objc.ID) GTShaderProfilerSimpleStreamHTMLParser {
	return GTShaderProfilerSimpleStreamHTMLParser{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerSimpleStreamHTMLParser implements IGTShaderProfilerSimpleStreamHTMLParser.
var _ IGTShaderProfilerSimpleStreamHTMLParser = GTShaderProfilerSimpleStreamHTMLParser{}

// An interface definition for the [GTShaderProfilerSimpleStreamHTMLParser] class.
//
// # Methods
//
//   - [IGTShaderProfilerSimpleStreamHTMLParser.Delegate]
//   - [IGTShaderProfilerSimpleStreamHTMLParser.SetDelegate]
//   - [IGTShaderProfilerSimpleStreamHTMLParser.PushLine]
type IGTShaderProfilerSimpleStreamHTMLParser interface {
	objectivec.IObject

	// Topic: Methods

	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	PushLine(line objectivec.IObject)
}

// Init initializes the instance.
func (g GTShaderProfilerSimpleStreamHTMLParser) Init() GTShaderProfilerSimpleStreamHTMLParser {
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamHTMLParser](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerSimpleStreamHTMLParser) Autorelease() GTShaderProfilerSimpleStreamHTMLParser {
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamHTMLParser](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerSimpleStreamHTMLParser creates a new GTShaderProfilerSimpleStreamHTMLParser instance.
func NewGTShaderProfilerSimpleStreamHTMLParser() GTShaderProfilerSimpleStreamHTMLParser {
	class := getGTShaderProfilerSimpleStreamHTMLParserClass()
	rv := objc.SendIfResponds[GTShaderProfilerSimpleStreamHTMLParser](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTShaderProfilerSimpleStreamHTMLParser) PushLine(line objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("pushLine:"), line)
}

func (g GTShaderProfilerSimpleStreamHTMLParser) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("delegate"))
	return rv
}
func (g GTShaderProfilerSimpleStreamHTMLParser) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDelegate:"), value)
}
