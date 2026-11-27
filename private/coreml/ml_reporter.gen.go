// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLReporter] class.
var (
	_MLReporterClass     MLReporterClass
	_MLReporterClassOnce sync.Once
)

func getMLReporterClass() MLReporterClass {
	_MLReporterClassOnce.Do(func() {
		_MLReporterClass = MLReporterClass{class: objc.GetClass("MLReporter")}
	})
	return _MLReporterClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLReporterClass returns the class object for MLReporter.
func GetMLReporterClass() MLReporterClass {
	return getMLReporterClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLReporterClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLReporterClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLReporterClass) Alloc() MLReporter {
	rv := objc.SendIfResponds[MLReporter](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLReporter.LogMetric]
//   - [MLReporter.DebugDescription]
//   - [MLReporter.Description]
//   - [MLReporter.Hash]
//   - [MLReporter.Superclass]
type MLReporter struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLReporterFromID constructs a [MLReporter] from an objc.ID.
func MLReporterFromID(id objc.ID) MLReporter {
	return MLReporter{objectivec.Object{ID: id}}
}

// Ensure MLReporter implements IMLReporter.
var _ IMLReporter = MLReporter{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLReporter] class.
//
// # Methods
//
//   - [IMLReporter.LogMetric]
//   - [IMLReporter.DebugDescription]
//   - [IMLReporter.Description]
//   - [IMLReporter.Hash]
//   - [IMLReporter.Superclass]
type IMLReporter interface {
	objectivec.IObject

	// Topic: Methods

	LogMetric(metric objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLReporter) Init() MLReporter {
	rv := objc.SendIfResponds[MLReporter](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLReporter) Autorelease() MLReporter {
	rv := objc.SendIfResponds[MLReporter](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLReporter creates a new MLReporter instance.
func NewMLReporter() MLReporter {
	class := getMLReporterClass()
	rv := objc.SendIfResponds[MLReporter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLReporter) LogMetric(metric objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("logMetric:"), metric)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLReporterClass MLReporterClass) Reporter() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLReporterClass.class), objc.Sel("reporter"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLReporter) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLReporter) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLReporter) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLReporter) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
