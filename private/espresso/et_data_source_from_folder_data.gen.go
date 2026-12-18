// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ETDataSourceFromFolderData] class.
var (
	_ETDataSourceFromFolderDataClass     ETDataSourceFromFolderDataClass
	_ETDataSourceFromFolderDataClassOnce sync.Once
)

func getETDataSourceFromFolderDataClass() ETDataSourceFromFolderDataClass {
	_ETDataSourceFromFolderDataClassOnce.Do(func() {
		_ETDataSourceFromFolderDataClass = ETDataSourceFromFolderDataClass{class: objc.GetClass("ETDataSourceFromFolderData")}
	})
	return _ETDataSourceFromFolderDataClass
}

// GetETDataSourceFromFolderDataClass returns the class object for ETDataSourceFromFolderData.
func GetETDataSourceFromFolderDataClass() ETDataSourceFromFolderDataClass {
	return getETDataSourceFromFolderDataClass()
}

type ETDataSourceFromFolderDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec ETDataSourceFromFolderDataClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec ETDataSourceFromFolderDataClass) Alloc() ETDataSourceFromFolderData {
	rv := objc.SendIfResponds[ETDataSourceFromFolderData](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ETDataSourceFromFolderData.BalanceClassesForTraining]
//   - [ETDataSourceFromFolderData.SetBalanceClassesForTraining]
//   - [ETDataSourceFromFolderData.BufferWithPath]
//   - [ETDataSourceFromFolderData.ClassNames]
//   - [ETDataSourceFromFolderData.SetClassNames]
//   - [ETDataSourceFromFolderData.DataPointAtIndex]
//   - [ETDataSourceFromFolderData.FolderToImages]
//   - [ETDataSourceFromFolderData.SetFolderToImages]
//   - [ETDataSourceFromFolderData.ImageFileNames]
//   - [ETDataSourceFromFolderData.SetImageFileNames]
//   - [ETDataSourceFromFolderData.ImagesDir]
//   - [ETDataSourceFromFolderData.SetImagesDir]
//   - [ETDataSourceFromFolderData.NumberOfClasses]
//   - [ETDataSourceFromFolderData.SetNumberOfClasses]
//   - [ETDataSourceFromFolderData.NumberOfDataPoints]
//   - [ETDataSourceFromFolderData.PathToClassIndex]
//   - [ETDataSourceFromFolderData.SetPathToClassIndex]
//   - [ETDataSourceFromFolderData.InitWithFolderBalanceClassesForTraining]
type ETDataSourceFromFolderData struct {
	objectivec.Object
}

// ETDataSourceFromFolderDataFromID constructs a [ETDataSourceFromFolderData] from an objc.ID.
func ETDataSourceFromFolderDataFromID(id objc.ID) ETDataSourceFromFolderData {
	return ETDataSourceFromFolderData{objectivec.Object{ID: id}}
}

// Ensure ETDataSourceFromFolderData implements IETDataSourceFromFolderData.
var _ IETDataSourceFromFolderData = ETDataSourceFromFolderData{}

// An interface definition for the [ETDataSourceFromFolderData] class.
//
// # Methods
//
//   - [IETDataSourceFromFolderData.BalanceClassesForTraining]
//   - [IETDataSourceFromFolderData.SetBalanceClassesForTraining]
//   - [IETDataSourceFromFolderData.BufferWithPath]
//   - [IETDataSourceFromFolderData.ClassNames]
//   - [IETDataSourceFromFolderData.SetClassNames]
//   - [IETDataSourceFromFolderData.DataPointAtIndex]
//   - [IETDataSourceFromFolderData.FolderToImages]
//   - [IETDataSourceFromFolderData.SetFolderToImages]
//   - [IETDataSourceFromFolderData.ImageFileNames]
//   - [IETDataSourceFromFolderData.SetImageFileNames]
//   - [IETDataSourceFromFolderData.ImagesDir]
//   - [IETDataSourceFromFolderData.SetImagesDir]
//   - [IETDataSourceFromFolderData.NumberOfClasses]
//   - [IETDataSourceFromFolderData.SetNumberOfClasses]
//   - [IETDataSourceFromFolderData.NumberOfDataPoints]
//   - [IETDataSourceFromFolderData.PathToClassIndex]
//   - [IETDataSourceFromFolderData.SetPathToClassIndex]
//   - [IETDataSourceFromFolderData.InitWithFolderBalanceClassesForTraining]
type IETDataSourceFromFolderData interface {
	objectivec.IObject

	// Topic: Methods

	BalanceClassesForTraining() bool
	SetBalanceClassesForTraining(value bool)
	BufferWithPath(path objectivec.IObject) VImageBuffer
	ClassNames() foundation.INSArray
	SetClassNames(value foundation.INSArray)
	DataPointAtIndex(index int32) objectivec.IObject
	FolderToImages() foundation.INSDictionary
	SetFolderToImages(value foundation.INSDictionary)
	ImageFileNames() foundation.INSArray
	SetImageFileNames(value foundation.INSArray)
	ImagesDir() string
	SetImagesDir(value string)
	NumberOfClasses() int32
	SetNumberOfClasses(value int32)
	NumberOfDataPoints() int32
	PathToClassIndex() foundation.INSDictionary
	SetPathToClassIndex(value foundation.INSDictionary)
	InitWithFolderBalanceClassesForTraining(folder objectivec.IObject, training bool) ETDataSourceFromFolderData
}

// Init initializes the instance.
func (e ETDataSourceFromFolderData) Init() ETDataSourceFromFolderData {
	rv := objc.SendIfResponds[ETDataSourceFromFolderData](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e ETDataSourceFromFolderData) Autorelease() ETDataSourceFromFolderData {
	rv := objc.SendIfResponds[ETDataSourceFromFolderData](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewETDataSourceFromFolderData creates a new ETDataSourceFromFolderData instance.
func NewETDataSourceFromFolderData() ETDataSourceFromFolderData {
	class := getETDataSourceFromFolderDataClass()
	rv := objc.SendIfResponds[ETDataSourceFromFolderData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewETDataSourceFromFolderDataWithFolderBalanceClassesForTraining(folder objectivec.IObject, training bool) ETDataSourceFromFolderData {
	instance := getETDataSourceFromFolderDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFolder:balanceClassesForTraining:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ETDataSourceFromFolderData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFolder:balanceClassesForTraining:"), folder, training)
	return ETDataSourceFromFolderDataFromID(rv)
}

func (e ETDataSourceFromFolderData) BufferWithPath(path objectivec.IObject) VImageBuffer {
	rv := objc.SendIfResponds[VImageBuffer](e.ID, objc.Sel("bufferWithPath:"), path)
	return VImageBuffer(rv)
}
func (e ETDataSourceFromFolderData) DataPointAtIndex(index int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("dataPointAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (e ETDataSourceFromFolderData) NumberOfDataPoints() int32 {
	rv := objc.SendIfResponds[int32](e.ID, objc.Sel("numberOfDataPoints"))
	return rv
}
func (e ETDataSourceFromFolderData) InitWithFolderBalanceClassesForTraining(folder objectivec.IObject, training bool) ETDataSourceFromFolderData {
	rv := objc.SendIfResponds[ETDataSourceFromFolderData](e.ID, objc.Sel("initWithFolder:balanceClassesForTraining:"), folder, training)
	return rv
}

func (e ETDataSourceFromFolderData) BalanceClassesForTraining() bool {
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("balanceClassesForTraining"))
	return rv
}
func (e ETDataSourceFromFolderData) SetBalanceClassesForTraining(value bool) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setBalanceClassesForTraining:"), value)
}
func (e ETDataSourceFromFolderData) ClassNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("classNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (e ETDataSourceFromFolderData) SetClassNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setClassNames:"), value)
}
func (e ETDataSourceFromFolderData) FolderToImages() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("folderToImages"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (e ETDataSourceFromFolderData) SetFolderToImages(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setFolderToImages:"), value)
}
func (e ETDataSourceFromFolderData) ImageFileNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("imageFileNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (e ETDataSourceFromFolderData) SetImageFileNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setImageFileNames:"), value)
}
func (e ETDataSourceFromFolderData) ImagesDir() string {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("imagesDir"))
	return foundation.NSStringFromID(rv).String()
}
func (e ETDataSourceFromFolderData) SetImagesDir(value string) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setImagesDir:"), objc.String(value))
}
func (e ETDataSourceFromFolderData) NumberOfClasses() int32 {
	rv := objc.SendIfResponds[int32](e.ID, objc.Sel("numberOfClasses"))
	return rv
}
func (e ETDataSourceFromFolderData) SetNumberOfClasses(value int32) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setNumberOfClasses:"), value)
}
func (e ETDataSourceFromFolderData) PathToClassIndex() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("pathToClassIndex"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (e ETDataSourceFromFolderData) SetPathToClassIndex(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setPathToClassIndex:"), value)
}
