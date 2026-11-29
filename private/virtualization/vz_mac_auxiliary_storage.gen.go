// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"errors"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacAuxiliaryStorage extends [publicapi.VZMacAuxiliaryStorage] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacAuxiliaryStorage{VZMacAuxiliaryStorage: x}
//
// # Methods
//
//   - [VZMacAuxiliaryStorage._allNVRAMDataVariablesInPartitionError]
//   - [VZMacAuxiliaryStorage.AllNVRAMDataVariablesInPartitionError]
//   - [VZMacAuxiliaryStorage.CanAllNVRAMDataVariablesInPartitionError]
//   - [VZMacAuxiliaryStorage._allNVRAMDataVariablesWithError]
//   - [VZMacAuxiliaryStorage.AllNVRAMDataVariablesWithError]
//   - [VZMacAuxiliaryStorage.CanAllNVRAMDataVariablesWithError]
//   - [VZMacAuxiliaryStorage._allNVRAMVariablesInPartitionError]
//   - [VZMacAuxiliaryStorage.AllNVRAMVariablesInPartitionError]
//   - [VZMacAuxiliaryStorage.CanAllNVRAMVariablesInPartitionError]
//   - [VZMacAuxiliaryStorage._allNVRAMVariablesWithError]
//   - [VZMacAuxiliaryStorage.AllNVRAMVariablesWithError]
//   - [VZMacAuxiliaryStorage.CanAllNVRAMVariablesWithError]
//   - [VZMacAuxiliaryStorage._dataValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.DataValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.CanDataValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage._initializeUIDKeyWithWrappingKeyError]
//   - [VZMacAuxiliaryStorage.InitializeUIDKeyWithWrappingKeyError]
//   - [VZMacAuxiliaryStorage.CanInitializeUIDKeyWithWrappingKeyError]
//   - [VZMacAuxiliaryStorage._removeNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.RemoveNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.CanRemoveNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage._setDataValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.SetDataValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.CanSetDataValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage._setValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.SetValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.CanSetValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage._valueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.ValueForNVRAMVariableNamedError]
//   - [VZMacAuxiliaryStorage.CanValueForNVRAMVariableNamedError]
type VZMacAuxiliaryStorage struct {
	publicapi.VZMacAuxiliaryStorage
}

var _ publicapi.IVZMacAuxiliaryStorage = VZMacAuxiliaryStorage{}

func (v VZMacAuxiliaryStorage) _allNVRAMDataVariablesInPartitionError(partition uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_allNVRAMDataVariablesInPartition:error:"), partition, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// AllNVRAMDataVariablesInPartitionError is an exported wrapper for the private method _allNVRAMDataVariablesInPartitionError.
func (v VZMacAuxiliaryStorage) AllNVRAMDataVariablesInPartitionError(partition uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMDataVariablesInPartition:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allNVRAMDataVariablesInPartition:error:"}
		return nil, err
	}
	return v._allNVRAMDataVariablesInPartitionError(partition)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAllNVRAMDataVariablesInPartitionError reports whether the receiver responds to the private selector _allNVRAMDataVariablesInPartition:error:.
func (v VZMacAuxiliaryStorage) CanAllNVRAMDataVariablesInPartitionError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMDataVariablesInPartition:error:"))
}
func (v VZMacAuxiliaryStorage) _allNVRAMDataVariablesWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_allNVRAMDataVariablesWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// AllNVRAMDataVariablesWithError is an exported wrapper for the private method _allNVRAMDataVariablesWithError.
func (v VZMacAuxiliaryStorage) AllNVRAMDataVariablesWithError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMDataVariablesWithError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allNVRAMDataVariablesWithError:"}
		return nil, err
	}
	return v._allNVRAMDataVariablesWithError()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAllNVRAMDataVariablesWithError reports whether the receiver responds to the private selector _allNVRAMDataVariablesWithError:.
func (v VZMacAuxiliaryStorage) CanAllNVRAMDataVariablesWithError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMDataVariablesWithError:"))
}
func (v VZMacAuxiliaryStorage) _allNVRAMVariablesInPartitionError(partition uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_allNVRAMVariablesInPartition:error:"), partition, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// AllNVRAMVariablesInPartitionError is an exported wrapper for the private method _allNVRAMVariablesInPartitionError.
func (v VZMacAuxiliaryStorage) AllNVRAMVariablesInPartitionError(partition uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMVariablesInPartition:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allNVRAMVariablesInPartition:error:"}
		return nil, err
	}
	return v._allNVRAMVariablesInPartitionError(partition)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAllNVRAMVariablesInPartitionError reports whether the receiver responds to the private selector _allNVRAMVariablesInPartition:error:.
func (v VZMacAuxiliaryStorage) CanAllNVRAMVariablesInPartitionError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMVariablesInPartition:error:"))
}
func (v VZMacAuxiliaryStorage) _allNVRAMVariablesWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_allNVRAMVariablesWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// AllNVRAMVariablesWithError is an exported wrapper for the private method _allNVRAMVariablesWithError.
func (v VZMacAuxiliaryStorage) AllNVRAMVariablesWithError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMVariablesWithError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allNVRAMVariablesWithError:"}
		return nil, err
	}
	return v._allNVRAMVariablesWithError()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAllNVRAMVariablesWithError reports whether the receiver responds to the private selector _allNVRAMVariablesWithError:.
func (v VZMacAuxiliaryStorage) CanAllNVRAMVariablesWithError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_allNVRAMVariablesWithError:"))
}
func (v VZMacAuxiliaryStorage) _dataValueForNVRAMVariableNamedError(named objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_dataValueForNVRAMVariableNamed:error:"), named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// DataValueForNVRAMVariableNamedError is an exported wrapper for the private method _dataValueForNVRAMVariableNamedError.
func (v VZMacAuxiliaryStorage) DataValueForNVRAMVariableNamedError(named objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_dataValueForNVRAMVariableNamed:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dataValueForNVRAMVariableNamed:error:"}
		return nil, err
	}
	return v._dataValueForNVRAMVariableNamedError(named)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDataValueForNVRAMVariableNamedError reports whether the receiver responds to the private selector _dataValueForNVRAMVariableNamed:error:.
func (v VZMacAuxiliaryStorage) CanDataValueForNVRAMVariableNamedError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_dataValueForNVRAMVariableNamed:error:"))
}
func (v VZMacAuxiliaryStorage) _initializeUIDKeyWithWrappingKeyError(key objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_initializeUIDKeyWithWrappingKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_initializeUIDKeyWithWrappingKey:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitializeUIDKeyWithWrappingKeyError is an exported wrapper for the private method _initializeUIDKeyWithWrappingKeyError.
func (v VZMacAuxiliaryStorage) InitializeUIDKeyWithWrappingKeyError(key objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initializeUIDKeyWithWrappingKey:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeUIDKeyWithWrappingKey:error:"}
		return false, err
	}
	return v._initializeUIDKeyWithWrappingKeyError(key)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitializeUIDKeyWithWrappingKeyError reports whether the receiver responds to the private selector _initializeUIDKeyWithWrappingKey:error:.
func (v VZMacAuxiliaryStorage) CanInitializeUIDKeyWithWrappingKeyError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initializeUIDKeyWithWrappingKey:error:"))
}
func (v VZMacAuxiliaryStorage) _removeNVRAMVariableNamedError(named objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_removeNVRAMVariableNamed:error:"), named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_removeNVRAMVariableNamed:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// RemoveNVRAMVariableNamedError is an exported wrapper for the private method _removeNVRAMVariableNamedError.
func (v VZMacAuxiliaryStorage) RemoveNVRAMVariableNamedError(named objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_removeNVRAMVariableNamed:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeNVRAMVariableNamed:error:"}
		return false, err
	}
	return v._removeNVRAMVariableNamedError(named)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanRemoveNVRAMVariableNamedError reports whether the receiver responds to the private selector _removeNVRAMVariableNamed:error:.
func (v VZMacAuxiliaryStorage) CanRemoveNVRAMVariableNamedError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_removeNVRAMVariableNamed:error:"))
}
func (v VZMacAuxiliaryStorage) _setDataValueForNVRAMVariableNamedError(value objectivec.IObject, named objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_setDataValue:forNVRAMVariableNamed:error:"), value, named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_setDataValue:forNVRAMVariableNamed:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDataValueForNVRAMVariableNamedError is an exported wrapper for the private method _setDataValueForNVRAMVariableNamedError.
func (v VZMacAuxiliaryStorage) SetDataValueForNVRAMVariableNamedError(value objectivec.IObject, named objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDataValue:forNVRAMVariableNamed:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDataValue:forNVRAMVariableNamed:error:"}
		return false, err
	}
	return v._setDataValueForNVRAMVariableNamedError(value, named)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDataValueForNVRAMVariableNamedError reports whether the receiver responds to the private selector _setDataValue:forNVRAMVariableNamed:error:.
func (v VZMacAuxiliaryStorage) CanSetDataValueForNVRAMVariableNamedError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDataValue:forNVRAMVariableNamed:error:"))
}
func (v VZMacAuxiliaryStorage) _setValueForNVRAMVariableNamedError(value objectivec.IObject, named objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_setValue:forNVRAMVariableNamed:error:"), value, named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_setValue:forNVRAMVariableNamed:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetValueForNVRAMVariableNamedError is an exported wrapper for the private method _setValueForNVRAMVariableNamedError.
func (v VZMacAuxiliaryStorage) SetValueForNVRAMVariableNamedError(value objectivec.IObject, named objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setValue:forNVRAMVariableNamed:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setValue:forNVRAMVariableNamed:error:"}
		return false, err
	}
	return v._setValueForNVRAMVariableNamedError(value, named)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetValueForNVRAMVariableNamedError reports whether the receiver responds to the private selector _setValue:forNVRAMVariableNamed:error:.
func (v VZMacAuxiliaryStorage) CanSetValueForNVRAMVariableNamedError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setValue:forNVRAMVariableNamed:error:"))
}
func (v VZMacAuxiliaryStorage) _valueForNVRAMVariableNamedError(named objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_valueForNVRAMVariableNamed:error:"), named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// ValueForNVRAMVariableNamedError is an exported wrapper for the private method _valueForNVRAMVariableNamedError.
func (v VZMacAuxiliaryStorage) ValueForNVRAMVariableNamedError(named objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_valueForNVRAMVariableNamed:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_valueForNVRAMVariableNamed:error:"}
		return nil, err
	}
	return v._valueForNVRAMVariableNamedError(named)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanValueForNVRAMVariableNamedError reports whether the receiver responds to the private selector _valueForNVRAMVariableNamed:error:.
func (v VZMacAuxiliaryStorage) CanValueForNVRAMVariableNamedError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_valueForNVRAMVariableNamed:error:"))
}
