// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTApplicationWorkspaceClient protocol.
type DTApplicationWorkspaceClient interface {
	objectivec.IObject

	// ApplicationInstalled protocol.
	ApplicationInstalled(installed objectivec.IObject)

	// ApplicationUninstalled protocol.
	ApplicationUninstalled(uninstalled objectivec.IObject)
}

// DTApplicationWorkspaceClientObject wraps an existing Objective-C object that conforms to the DTApplicationWorkspaceClient protocol.
type DTApplicationWorkspaceClientObject struct {
	objectivec.Object
}

func (o DTApplicationWorkspaceClientObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTApplicationWorkspaceClientObjectFromID constructs a [DTApplicationWorkspaceClientObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTApplicationWorkspaceClientObjectFromID(id objc.ID) DTApplicationWorkspaceClientObject {
	return DTApplicationWorkspaceClientObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTApplicationWorkspaceClientObject) ApplicationInstalled(installed objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstalled:"), installed)
}
func (o DTApplicationWorkspaceClientObject) ApplicationUninstalled(uninstalled objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationUninstalled:"), uninstalled)
}
