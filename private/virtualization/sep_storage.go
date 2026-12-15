package virtualization

import "github.com/tmc/apple/objc"

// CanStorageSize reports whether this concrete storage implements _storageSize.
// The abstract _VZCoprocessorStorage responds to that selector but raises an
// exception if called. Check the receiver class as well as the selector.
func (v VZSEPStorage) CanStorageSize() bool {
	class := GetVZSEPStorageClass().Class()
	return class != 0 && objc.RespondsToSelector(v.ID, objc.Sel("_storageSize")) &&
		objc.Send[bool](v.ID, objc.Sel("isKindOfClass:"), class)
}

// StorageSize returns the size in bytes of the SEP storage.
func (v VZSEPStorage) StorageSize() (uint64, error) {
	if !v.CanStorageSize() {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_storageSize"}
	}
	return objc.Send[uint64](v.ID, objc.Sel("_storageSize")), nil
}
