// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSFileUtilities] class.
var (
	_PPSFileUtilitiesClass     PPSFileUtilitiesClass
	_PPSFileUtilitiesClassOnce sync.Once
)

func getPPSFileUtilitiesClass() PPSFileUtilitiesClass {
	_PPSFileUtilitiesClassOnce.Do(func() {
		_PPSFileUtilitiesClass = PPSFileUtilitiesClass{class: objc.GetClass("PPSFileUtilities")}
	})
	return _PPSFileUtilitiesClass
}

// GetPPSFileUtilitiesClass returns the class object for PPSFileUtilities.
func GetPPSFileUtilitiesClass() PPSFileUtilitiesClass {
	return getPPSFileUtilitiesClass()
}

type PPSFileUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSFileUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSFileUtilitiesClass) Alloc() PPSFileUtilities {
	rv := objc.SendIfResponds[PPSFileUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PPSFileUtilities struct {
	objectivec.Object
}

// PPSFileUtilitiesFromID constructs a [PPSFileUtilities] from an objc.ID.
func PPSFileUtilitiesFromID(id objc.ID) PPSFileUtilities {
	return PPSFileUtilities{objectivec.Object{ID: id}}
}

// Ensure PPSFileUtilities implements IPPSFileUtilities.
var _ IPPSFileUtilities = PPSFileUtilities{}

// An interface definition for the [PPSFileUtilities] class.
type IPPSFileUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PPSFileUtilities) Init() PPSFileUtilities {
	rv := objc.SendIfResponds[PPSFileUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSFileUtilities) Autorelease() PPSFileUtilities {
	rv := objc.SendIfResponds[PPSFileUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSFileUtilities creates a new PPSFileUtilities instance.
func NewPPSFileUtilities() PPSFileUtilities {
	class := getPPSFileUtilitiesClass()
	rv := objc.SendIfResponds[PPSFileUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) _debugStringForPurgeableLabel(label ApfsLabelPurgeableRequest) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("_debugStringForPurgeableLabel:"), label)
	return objectivec.Object{ID: rv}
}

// DebugStringForPurgeableLabel is an exported wrapper for the private method _debugStringForPurgeableLabel.
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) DebugStringForPurgeableLabel(label ApfsLabelPurgeableRequest) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("_debugStringForPurgeableLabel:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_debugStringForPurgeableLabel:"}
		return nil, err
	}
	return _PPSFileUtilitiesClass._debugStringForPurgeableLabel(label), nil
}

// CanDebugStringForPurgeableLabel reports whether the receiver responds to the private selector _debugStringForPurgeableLabel:.
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) CanDebugStringForPurgeableLabel() bool {
	return objc.RespondsToSelector(objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("_debugStringForPurgeableLabel:"))
}
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) _purgeableLabelWithUrgencyStartDate(urgency uint64, date objectivec.IObject) ApfsLabelPurgeableRequest {
	rv := objc.SendIfResponds[ApfsLabelPurgeableRequest](objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("_purgeableLabelWithUrgency:startDate:"), urgency, date)
	return ApfsLabelPurgeableRequest(rv)
}

// PurgeableLabelWithUrgencyStartDate is an exported wrapper for the private method _purgeableLabelWithUrgencyStartDate.
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) PurgeableLabelWithUrgencyStartDate(urgency uint64, date objectivec.IObject) (ApfsLabelPurgeableRequest, error) {
	if !objc.RespondsToSelector(objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("_purgeableLabelWithUrgency:startDate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_purgeableLabelWithUrgency:startDate:"}
		return *new(ApfsLabelPurgeableRequest), err
	}
	return _PPSFileUtilitiesClass._purgeableLabelWithUrgencyStartDate(urgency, date), nil
}

// CanPurgeableLabelWithUrgencyStartDate reports whether the receiver responds to the private selector _purgeableLabelWithUrgency:startDate:.
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) CanPurgeableLabelWithUrgencyStartDate() bool {
	return objc.RespondsToSelector(objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("_purgeableLabelWithUrgency:startDate:"))
}
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) ContainerPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("containerPath"))
	return objectivec.Object{ID: rv}
}
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) MarkAsPurgeableLabel(purgeable objectivec.IObject, label ApfsLabelPurgeableRequest) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("markAsPurgeable:label:"), purgeable, label)
	return rv
}
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) MarkAsPurgeableUrgencyStartDate(purgeable objectivec.IObject, urgency uint64, date objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("markAsPurgeable:urgency:startDate:"), purgeable, urgency, date)
	return rv
}
func (_PPSFileUtilitiesClass PPSFileUtilitiesClass) SupportsEnhancedAPFS() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSFileUtilitiesClass.class), objc.Sel("supportsEnhancedAPFS"))
	return rv
}
