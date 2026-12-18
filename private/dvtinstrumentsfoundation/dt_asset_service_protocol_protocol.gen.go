// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTAssetServiceProtocol protocol.
type DTAssetServiceProtocol interface {
	objectivec.IObject

	// ClearBackgroundAssetsOverride protocol.
	ClearBackgroundAssetsOverride()

	// RegisterApplicationIdentifierManifest protocol.
	RegisterApplicationIdentifierManifest(identifier objectivec.IObject, manifest objectivec.IObject) objectivec.IObject

	// StartServer protocol.
	StartServer() objectivec.IObject

	// StartServerForApplicationWithDevicePath protocol.
	StartServerForApplicationWithDevicePath(path objectivec.IObject) objectivec.IObject

	// StartServerForBackgroundAssets protocol.
	StartServerForBackgroundAssets() objectivec.IObject
}

// DTAssetServiceProtocolObject wraps an existing Objective-C object that conforms to the DTAssetServiceProtocol protocol.
type DTAssetServiceProtocolObject struct {
	objectivec.Object
}

func (o DTAssetServiceProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTAssetServiceProtocolObjectFromID constructs a [DTAssetServiceProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTAssetServiceProtocolObjectFromID(id objc.ID) DTAssetServiceProtocolObject {
	return DTAssetServiceProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTAssetServiceProtocolObject) ClearBackgroundAssetsOverride() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("clearBackgroundAssetsOverride"))
}
func (o DTAssetServiceProtocolObject) RegisterApplicationIdentifierManifest(identifier objectivec.IObject, manifest objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("registerApplicationIdentifier:manifest:"), identifier, manifest)
	return objectivec.Object{ID: rv}
}
func (o DTAssetServiceProtocolObject) StartServer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("startServer"))
	return objectivec.Object{ID: rv}
}
func (o DTAssetServiceProtocolObject) StartServerForApplicationWithDevicePath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("startServerForApplicationWithDevicePath:"), path)
	return objectivec.Object{ID: rv}
}
func (o DTAssetServiceProtocolObject) StartServerForBackgroundAssets() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("startServerForBackgroundAssets"))
	return objectivec.Object{ID: rv}
}
