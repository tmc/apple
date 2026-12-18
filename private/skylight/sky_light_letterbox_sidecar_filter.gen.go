// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SkyLightLetterboxSidecarFilter] class.
var (
	_SkyLightLetterboxSidecarFilterClass     SkyLightLetterboxSidecarFilterClass
	_SkyLightLetterboxSidecarFilterClassOnce sync.Once
)

func getSkyLightLetterboxSidecarFilterClass() SkyLightLetterboxSidecarFilterClass {
	_SkyLightLetterboxSidecarFilterClassOnce.Do(func() {
		_SkyLightLetterboxSidecarFilterClass = SkyLightLetterboxSidecarFilterClass{class: objc.GetClass("SkyLight.LetterboxSidecarFilter")}
	})
	return _SkyLightLetterboxSidecarFilterClass
}

// GetSkyLightLetterboxSidecarFilterClass returns the class object for SkyLight.LetterboxSidecarFilter.
func GetSkyLightLetterboxSidecarFilterClass() SkyLightLetterboxSidecarFilterClass {
	return getSkyLightLetterboxSidecarFilterClass()
}

type SkyLightLetterboxSidecarFilterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SkyLightLetterboxSidecarFilterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SkyLightLetterboxSidecarFilterClass) Alloc() SkyLightLetterboxSidecarFilter {
	rv := objc.SendIfResponds[SkyLightLetterboxSidecarFilter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SkyLightLetterboxSidecarFilter struct {
	objectivec.Object
}

// SkyLightLetterboxSidecarFilterFromID constructs a [SkyLightLetterboxSidecarFilter] from an objc.ID.
func SkyLightLetterboxSidecarFilterFromID(id objc.ID) SkyLightLetterboxSidecarFilter {
	return SkyLightLetterboxSidecarFilter{objectivec.Object{ID: id}}
}

// Ensure SkyLightLetterboxSidecarFilter implements ISkyLightLetterboxSidecarFilter.
var _ ISkyLightLetterboxSidecarFilter = SkyLightLetterboxSidecarFilter{}

// An interface definition for the [SkyLightLetterboxSidecarFilter] class.
type ISkyLightLetterboxSidecarFilter interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SkyLightLetterboxSidecarFilter) Autorelease() SkyLightLetterboxSidecarFilter {
	rv := objc.SendIfResponds[SkyLightLetterboxSidecarFilter](s.ID, objc.Sel("autorelease"))
	return rv
}
