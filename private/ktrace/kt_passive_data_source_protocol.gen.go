// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"unsafe"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// KTPassiveDataSource protocol.
type KTPassiveDataSource interface {
	objectivec.IObject

	// AvailableDataCategories protocol.
	AvailableDataCategories(categories *kernel.ID) objectivec.IObject

	// DataSourceName protocol.
	DataSourceName() objectivec.IObject

	// CollectToFileStartDateEndDateError protocol.
	CollectToFileStartDateEndDateError(file *kernel.ID, date objectivec.IObject, date2 objectivec.IObject) (bool, error)

	// ConfigureWithLoggerMachineOptionsDataCategoriesError protocol.
	ConfigureWithLoggerMachineOptionsDataCategoriesError(logger objectivec.IObject, machine *kernel.ID, options objectivec.IObject, categories objectivec.IObject) (bool, error)
}

// KTPassiveDataSourceObject wraps an existing Objective-C object that conforms to the KTPassiveDataSource protocol.
type KTPassiveDataSourceObject struct {
	objectivec.Object
}

func (o KTPassiveDataSourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// KTPassiveDataSourceObjectFromID constructs a [KTPassiveDataSourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func KTPassiveDataSourceObjectFromID(id objc.ID) KTPassiveDataSourceObject {
	return KTPassiveDataSourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o KTPassiveDataSourceObject) AvailableDataCategories(categories *kernel.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableDataCategories:"), unsafe.Pointer(categories))
	return objectivec.Object{ID: rv}
}
func (o KTPassiveDataSourceObject) DataSourceName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dataSourceName"))
	return objectivec.Object{ID: rv}
}
func (o KTPassiveDataSourceObject) CollectToFileStartDateEndDateError(file *kernel.ID, date objectivec.IObject, date2 objectivec.IObject) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("collectToFile:startDate:endDate:error:"), unsafe.Pointer(file), date, date2)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o KTPassiveDataSourceObject) ConfigureWithLoggerMachineOptionsDataCategoriesError(logger objectivec.IObject, machine *kernel.ID, options objectivec.IObject, categories objectivec.IObject) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("configureWithLogger:machine:options:dataCategories:error:"), logger, unsafe.Pointer(machine), options, categories)
	if err != nil {
		return false, err
	}
	return rv, nil
}
