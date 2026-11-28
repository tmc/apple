// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLOSMetricsUtilities] class.
var (
	_PLOSMetricsUtilitiesClass     PLOSMetricsUtilitiesClass
	_PLOSMetricsUtilitiesClassOnce sync.Once
)

func getPLOSMetricsUtilitiesClass() PLOSMetricsUtilitiesClass {
	_PLOSMetricsUtilitiesClassOnce.Do(func() {
		_PLOSMetricsUtilitiesClass = PLOSMetricsUtilitiesClass{class: objc.GetClass("PLOSMetricsUtilities")}
	})
	return _PLOSMetricsUtilitiesClass
}

// GetPLOSMetricsUtilitiesClass returns the class object for PLOSMetricsUtilities.
func GetPLOSMetricsUtilitiesClass() PLOSMetricsUtilitiesClass {
	return getPLOSMetricsUtilitiesClass()
}

type PLOSMetricsUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLOSMetricsUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLOSMetricsUtilitiesClass) Alloc() PLOSMetricsUtilities {
	rv := objc.SendIfResponds[PLOSMetricsUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLOSMetricsUtilities struct {
	objectivec.Object
}

// PLOSMetricsUtilitiesFromID constructs a [PLOSMetricsUtilities] from an objc.ID.
func PLOSMetricsUtilitiesFromID(id objc.ID) PLOSMetricsUtilities {
	return PLOSMetricsUtilities{objectivec.Object{ID: id}}
}

// Ensure PLOSMetricsUtilities implements IPLOSMetricsUtilities.
var _ IPLOSMetricsUtilities = PLOSMetricsUtilities{}

// An interface definition for the [PLOSMetricsUtilities] class.
type IPLOSMetricsUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLOSMetricsUtilities) Init() PLOSMetricsUtilities {
	rv := objc.SendIfResponds[PLOSMetricsUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLOSMetricsUtilities) Autorelease() PLOSMetricsUtilities {
	rv := objc.SendIfResponds[PLOSMetricsUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLOSMetricsUtilities creates a new PLOSMetricsUtilities instance.
func NewPLOSMetricsUtilities() PLOSMetricsUtilities {
	class := getPLOSMetricsUtilitiesClass()
	rv := objc.SendIfResponds[PLOSMetricsUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) AddCounterWithValue(counter objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("addCounter:withValue:"), counter, value)
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) AddDimensionsWithKeyWithValue(dimensions objectivec.IObject, key objectivec.IObject, value objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("addDimensions:withKey:withValue:"), dimensions, key, value)
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateCounterWithLabel(counter objectivec.IObject, label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createCounter:withLabel:"), counter, label)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateCounterWithLabelWithDimensionsWithFlags(counter objectivec.IObject, label objectivec.IObject, dimensions objectivec.IObject, flags byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createCounter:withLabel:withDimensions:withFlags:"), counter, label, dimensions, flags)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateDimensions(dimensions byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createDimensions:"), dimensions)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateGaugeWithLabel(gauge objectivec.IObject, label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createGauge:withLabel:"), gauge, label)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateGaugeWithLabelWithDimensionsWithLevelWithFlags(gauge objectivec.IObject, label objectivec.IObject, dimensions objectivec.IObject, level byte, flags byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createGauge:withLabel:withDimensions:withLevel:withFlags:"), gauge, label, dimensions, level, flags)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateHistogramWithLabelWithBinsWithInterval(histogram objectivec.IObject, label objectivec.IObject, bins byte, interval uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createHistogram:withLabel:withBins:withInterval:"), histogram, label, bins, interval)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateHistogramWithLabelWithDimensionsWithLevelWithBinsWithIntervalWithFlags(histogram objectivec.IObject, label objectivec.IObject, dimensions objectivec.IObject, level byte, bins byte, interval uint32, flags byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createHistogram:withLabel:withDimensions:withLevel:withBins:withInterval:withFlags:"), histogram, label, dimensions, level, bins, interval, flags)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) CreateMetricGroupWithDimensions(group objectivec.IObject, dimensions objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("createMetricGroup:withDimensions:"), group, dimensions)
	return objectivec.Object{ID: rv}
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) ResetCounter(counter objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("resetCounter:"), counter)
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) SetGaugeWithValue(gauge objectivec.IObject, value float64) {
	objc.SendIfResponds[struct{}](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("setGauge:withValue:"), gauge, value)
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) SetHistogramWithValue(histogram objectivec.IObject, value float64) {
	objc.SendIfResponds[struct{}](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("setHistogram:withValue:"), histogram, value)
}
func (_PLOSMetricsUtilitiesClass PLOSMetricsUtilitiesClass) SubtractCounterWithValue(counter objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](objc.ID(_PLOSMetricsUtilitiesClass.class), objc.Sel("subtractCounter:withValue:"), counter, value)
}
