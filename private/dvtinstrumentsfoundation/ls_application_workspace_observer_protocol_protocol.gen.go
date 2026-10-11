// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// LSApplicationWorkspaceObserverProtocol protocol.
type LSApplicationWorkspaceObserverProtocol interface {
	objectivec.IObject

	// ApplicationIconDidChange protocol.
	ApplicationIconDidChange(change objectivec.IObject)

	// ApplicationInstallsArePrioritizedArePaused protocol.
	ApplicationInstallsArePrioritizedArePaused(prioritized objectivec.IObject, paused objectivec.IObject)

	// ApplicationInstallsDidCancel protocol.
	ApplicationInstallsDidCancel(cancel objectivec.IObject)

	// ApplicationInstallsDidChange protocol.
	ApplicationInstallsDidChange(change objectivec.IObject)

	// ApplicationInstallsDidPause protocol.
	ApplicationInstallsDidPause(pause objectivec.IObject)

	// ApplicationInstallsDidPrioritize protocol.
	ApplicationInstallsDidPrioritize(prioritize objectivec.IObject)

	// ApplicationInstallsDidResume protocol.
	ApplicationInstallsDidResume(resume objectivec.IObject)

	// ApplicationInstallsDidStart protocol.
	ApplicationInstallsDidStart(start objectivec.IObject)

	// ApplicationInstallsDidUpdateIcon protocol.
	ApplicationInstallsDidUpdateIcon(icon objectivec.IObject)

	// ApplicationStateDidChange protocol.
	ApplicationStateDidChange(change objectivec.IObject)

	// ApplicationsDidChangePersonas protocol.
	ApplicationsDidChangePersonas(personas objectivec.IObject)

	// ApplicationsDidFailToInstall protocol.
	ApplicationsDidFailToInstall(install objectivec.IObject)

	// ApplicationsDidFailToUninstall protocol.
	ApplicationsDidFailToUninstall(uninstall objectivec.IObject)

	// ApplicationsDidInstall protocol.
	ApplicationsDidInstall(install objectivec.IObject)

	// ApplicationsDidUninstall protocol.
	ApplicationsDidUninstall(uninstall objectivec.IObject)

	// ApplicationsDidUpdateMetadata protocol.
	ApplicationsDidUpdateMetadata(metadata objectivec.IObject)

	// ApplicationsWillInstall protocol.
	ApplicationsWillInstall(install objectivec.IObject)

	// ApplicationsWillUninstall protocol.
	ApplicationsWillUninstall(uninstall objectivec.IObject)

	// DatabaseWasRebuilt protocol.
	DatabaseWasRebuilt()

	// DeviceManagementPolicyDidChange protocol.
	DeviceManagementPolicyDidChange(change objectivec.IObject)

	// HelperPlaceholdersInstalled protocol.
	HelperPlaceholdersInstalled(installed objectivec.IObject)

	// HelperPlaceholdersUninstalled protocol.
	HelperPlaceholdersUninstalled(uninstalled objectivec.IObject)

	// NetworkUsageChanged protocol.
	NetworkUsageChanged(changed bool)

	// ObserveLaunchProhibitedApps protocol.
	ObserveLaunchProhibitedApps() bool

	// PluginsDidInstall protocol.
	PluginsDidInstall(install objectivec.IObject)

	// PluginsDidUninstall protocol.
	PluginsDidUninstall(uninstall objectivec.IObject)

	// PluginsWillUninstall protocol.
	PluginsWillUninstall(uninstall objectivec.IObject)
}

// LSApplicationWorkspaceObserverProtocolObject wraps an existing Objective-C object that conforms to the LSApplicationWorkspaceObserverProtocol protocol.
type LSApplicationWorkspaceObserverProtocolObject struct {
	objectivec.Object
}

func (o LSApplicationWorkspaceObserverProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// LSApplicationWorkspaceObserverProtocolObjectFromID constructs a [LSApplicationWorkspaceObserverProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func LSApplicationWorkspaceObserverProtocolObjectFromID(id objc.ID) LSApplicationWorkspaceObserverProtocolObject {
	return LSApplicationWorkspaceObserverProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationIconDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationIconDidChange:"), change)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsArePrioritizedArePaused(prioritized objectivec.IObject, paused objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsArePrioritized:arePaused:"), prioritized, paused)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsDidCancel(cancel objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsDidCancel:"), cancel)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsDidChange:"), change)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsDidPause(pause objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsDidPause:"), pause)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsDidPrioritize(prioritize objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsDidPrioritize:"), prioritize)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsDidResume(resume objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsDidResume:"), resume)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsDidStart(start objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsDidStart:"), start)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationInstallsDidUpdateIcon(icon objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationInstallsDidUpdateIcon:"), icon)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationStateDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationStateDidChange:"), change)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsDidChangePersonas(personas objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsDidChangePersonas:"), personas)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsDidFailToInstall(install objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsDidFailToInstall:"), install)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsDidFailToUninstall(uninstall objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsDidFailToUninstall:"), uninstall)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsDidInstall(install objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsDidInstall:"), install)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsDidUninstall(uninstall objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsDidUninstall:"), uninstall)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsDidUpdateMetadata(metadata objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsDidUpdateMetadata:"), metadata)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsWillInstall(install objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsWillInstall:"), install)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ApplicationsWillUninstall(uninstall objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applicationsWillUninstall:"), uninstall)
}
func (o LSApplicationWorkspaceObserverProtocolObject) DatabaseWasRebuilt() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("databaseWasRebuilt"))
}
func (o LSApplicationWorkspaceObserverProtocolObject) DeviceManagementPolicyDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deviceManagementPolicyDidChange:"), change)
}
func (o LSApplicationWorkspaceObserverProtocolObject) HelperPlaceholdersInstalled(installed objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("helperPlaceholdersInstalled:"), installed)
}
func (o LSApplicationWorkspaceObserverProtocolObject) HelperPlaceholdersUninstalled(uninstalled objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("helperPlaceholdersUninstalled:"), uninstalled)
}
func (o LSApplicationWorkspaceObserverProtocolObject) NetworkUsageChanged(changed bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("networkUsageChanged:"), changed)
}
func (o LSApplicationWorkspaceObserverProtocolObject) ObserveLaunchProhibitedApps() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("observeLaunchProhibitedApps"))
	return rv
}
func (o LSApplicationWorkspaceObserverProtocolObject) PluginsDidInstall(install objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pluginsDidInstall:"), install)
}
func (o LSApplicationWorkspaceObserverProtocolObject) PluginsDidUninstall(uninstall objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pluginsDidUninstall:"), uninstall)
}
func (o LSApplicationWorkspaceObserverProtocolObject) PluginsWillUninstall(uninstall objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pluginsWillUninstall:"), uninstall)
}
