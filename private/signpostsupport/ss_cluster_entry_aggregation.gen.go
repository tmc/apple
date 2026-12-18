// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSClusterEntryAggregation] class.
var (
	_SSClusterEntryAggregationClass     SSClusterEntryAggregationClass
	_SSClusterEntryAggregationClassOnce sync.Once
)

func getSSClusterEntryAggregationClass() SSClusterEntryAggregationClass {
	_SSClusterEntryAggregationClassOnce.Do(func() {
		_SSClusterEntryAggregationClass = SSClusterEntryAggregationClass{class: objc.GetClass("SSClusterEntryAggregation")}
	})
	return _SSClusterEntryAggregationClass
}

// GetSSClusterEntryAggregationClass returns the class object for SSClusterEntryAggregation.
func GetSSClusterEntryAggregationClass() SSClusterEntryAggregationClass {
	return getSSClusterEntryAggregationClass()
}

type SSClusterEntryAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSClusterEntryAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSClusterEntryAggregationClass) Alloc() SSClusterEntryAggregation {
	rv := objc.SendIfResponds[SSClusterEntryAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSClusterEntryAggregation._addClusterEntry]
//   - [SSClusterEntryAggregation._init]
//   - [SSClusterEntryAggregation._mutableLostPerfEntries]
//   - [SSClusterEntryAggregation.Set_mutableLostPerfEntries]
//   - [SSClusterEntryAggregation._mutableQosEntries]
//   - [SSClusterEntryAggregation.Set_mutableQosEntries]
//   - [SSClusterEntryAggregation.Deltas]
//   - [SSClusterEntryAggregation.SetDeltas]
//   - [SSClusterEntryAggregation.DictionaryRepresentation]
//   - [SSClusterEntryAggregation.JsonDescription]
//   - [SSClusterEntryAggregation.LostPerfEntries]
//   - [SSClusterEntryAggregation.QosEntries]
//   - [SSClusterEntryAggregation.ResidencyPercentAtOrAboveNonUI]
//   - [SSClusterEntryAggregation.ResidencyPercentAtOrAboveQoSClass]
//   - [SSClusterEntryAggregation.ResidencyPercentAtOrAboveUserInitiated]
//   - [SSClusterEntryAggregation.DebugDescription]
//   - [SSClusterEntryAggregation.Description]
//   - [SSClusterEntryAggregation.Hash]
//   - [SSClusterEntryAggregation.Superclass]
type SSClusterEntryAggregation struct {
	objectivec.Object
}

// SSClusterEntryAggregationFromID constructs a [SSClusterEntryAggregation] from an objc.ID.
func SSClusterEntryAggregationFromID(id objc.ID) SSClusterEntryAggregation {
	return SSClusterEntryAggregation{objectivec.Object{ID: id}}
}

// Ensure SSClusterEntryAggregation implements ISSClusterEntryAggregation.
var _ ISSClusterEntryAggregation = SSClusterEntryAggregation{}

// An interface definition for the [SSClusterEntryAggregation] class.
//
// # Methods
//
//   - [ISSClusterEntryAggregation._addClusterEntry]
//   - [ISSClusterEntryAggregation._init]
//   - [ISSClusterEntryAggregation._mutableLostPerfEntries]
//   - [ISSClusterEntryAggregation.Set_mutableLostPerfEntries]
//   - [ISSClusterEntryAggregation._mutableQosEntries]
//   - [ISSClusterEntryAggregation.Set_mutableQosEntries]
//   - [ISSClusterEntryAggregation.Deltas]
//   - [ISSClusterEntryAggregation.SetDeltas]
//   - [ISSClusterEntryAggregation.DictionaryRepresentation]
//   - [ISSClusterEntryAggregation.JsonDescription]
//   - [ISSClusterEntryAggregation.LostPerfEntries]
//   - [ISSClusterEntryAggregation.QosEntries]
//   - [ISSClusterEntryAggregation.ResidencyPercentAtOrAboveNonUI]
//   - [ISSClusterEntryAggregation.ResidencyPercentAtOrAboveQoSClass]
//   - [ISSClusterEntryAggregation.ResidencyPercentAtOrAboveUserInitiated]
//   - [ISSClusterEntryAggregation.DebugDescription]
//   - [ISSClusterEntryAggregation.Description]
//   - [ISSClusterEntryAggregation.Hash]
//   - [ISSClusterEntryAggregation.Superclass]
type ISSClusterEntryAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_addClusterEntry(entry objectivec.IObject)
	_init() objectivec.IObject
	_mutableLostPerfEntries() foundation.INSDictionary
	Set_mutableLostPerfEntries(value foundation.INSDictionary)
	_mutableQosEntries() foundation.INSDictionary
	Set_mutableQosEntries(value foundation.INSDictionary)
	Deltas() ISSClusterDeltasAggregation
	SetDeltas(value ISSClusterDeltasAggregation)
	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	LostPerfEntries() foundation.INSDictionary
	QosEntries() foundation.INSDictionary
	ResidencyPercentAtOrAboveNonUI() float64
	ResidencyPercentAtOrAboveQoSClass(sClass byte) float64
	ResidencyPercentAtOrAboveUserInitiated() float64
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSClusterEntryAggregation) Init() SSClusterEntryAggregation {
	rv := objc.SendIfResponds[SSClusterEntryAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSClusterEntryAggregation) Autorelease() SSClusterEntryAggregation {
	rv := objc.SendIfResponds[SSClusterEntryAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSClusterEntryAggregation creates a new SSClusterEntryAggregation instance.
func NewSSClusterEntryAggregation() SSClusterEntryAggregation {
	class := getSSClusterEntryAggregationClass()
	rv := objc.SendIfResponds[SSClusterEntryAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSClusterEntryAggregation) _addClusterEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addClusterEntry:"), entry)
}

// AddClusterEntry is an exported wrapper for the private method _addClusterEntry.
func (s SSClusterEntryAggregation) AddClusterEntry(entry objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addClusterEntry:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addClusterEntry:"}
		return err
	}
	s._addClusterEntry(entry)
	return nil
}

// CanAddClusterEntry reports whether the receiver responds to the private selector _addClusterEntry:.
func (s SSClusterEntryAggregation) CanAddClusterEntry() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addClusterEntry:"))
}
func (s SSClusterEntryAggregation) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (s SSClusterEntryAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSClusterEntryAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSClusterEntryAggregation) ResidencyPercentAtOrAboveQoSClass(sClass byte) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercentAtOrAboveQoSClass:"), sClass)
	return rv
}

func (s SSClusterEntryAggregation) _mutableLostPerfEntries() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableLostPerfEntries"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// CanMutableLostPerfEntries reports whether the receiver responds to the private selector _mutableLostPerfEntries.
func (s SSClusterEntryAggregation) CanMutableLostPerfEntries() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableLostPerfEntries"))
}

// MutableLostPerfEntries is an exported wrapper for the private property _mutableLostPerfEntries.
func (s SSClusterEntryAggregation) MutableLostPerfEntries() (foundation.INSDictionary, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableLostPerfEntries")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableLostPerfEntries"}
	}
	return s._mutableLostPerfEntries(), nil
}
func (s SSClusterEntryAggregation) Set_mutableLostPerfEntries(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableLostPerfEntries:"), value)
}
func (s SSClusterEntryAggregation) _mutableQosEntries() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableQosEntries"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// CanMutableQosEntries reports whether the receiver responds to the private selector _mutableQosEntries.
func (s SSClusterEntryAggregation) CanMutableQosEntries() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableQosEntries"))
}

// MutableQosEntries is an exported wrapper for the private property _mutableQosEntries.
func (s SSClusterEntryAggregation) MutableQosEntries() (foundation.INSDictionary, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableQosEntries")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableQosEntries"}
	}
	return s._mutableQosEntries(), nil
}
func (s SSClusterEntryAggregation) Set_mutableQosEntries(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableQosEntries:"), value)
}
func (s SSClusterEntryAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterEntryAggregation) Deltas() ISSClusterDeltasAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("deltas"))
	return SSClusterDeltasAggregationFromID(objc.ID(rv))
}
func (s SSClusterEntryAggregation) SetDeltas(value ISSClusterDeltasAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeltas:"), value)
}
func (s SSClusterEntryAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSClusterEntryAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSClusterEntryAggregation) LostPerfEntries() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lostPerfEntries"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSClusterEntryAggregation) QosEntries() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("qosEntries"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSClusterEntryAggregation) ResidencyPercentAtOrAboveNonUI() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercentAtOrAboveNonUI"))
	return rv
}
func (s SSClusterEntryAggregation) ResidencyPercentAtOrAboveUserInitiated() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("residencyPercentAtOrAboveUserInitiated"))
	return rv
}
func (s SSClusterEntryAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
