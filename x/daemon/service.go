//go:build darwin

package daemon

import (
	"fmt"

	sm "github.com/tmc/apple/servicemanagement"
)

// Status describes the ServiceManagement registration state of a launch
// service or login item, corresponding to SMAppService.Status.
type Status int

const (
	// StatusNotRegistered indicates the service has not been registered.
	StatusNotRegistered Status = Status(sm.SMAppServiceStatusNotRegistered)

	// StatusEnabled indicates the service is registered and eligible to run.
	StatusEnabled Status = Status(sm.SMAppServiceStatusEnabled)

	// StatusRequiresApproval indicates the service is registered but requires
	// user approval in System Settings.
	StatusRequiresApproval Status = Status(sm.SMAppServiceStatusRequiresApproval)

	// StatusNotFound indicates ServiceManagement could not locate the service
	// (for example, when running as an unbundled CLI binary).
	StatusNotFound Status = Status(sm.SMAppServiceStatusNotFound)
)

// String returns a lowercase name for the service registration status.
func (s Status) String() string {
	switch s {
	case StatusNotRegistered:
		return "not-registered"
	case StatusEnabled:
		return "enabled"
	case StatusRequiresApproval:
		return "requires-approval"
	case StatusNotFound:
		return "not-found"
	default:
		return fmt.Sprintf("status(%d)", int(s))
	}
}

// ServiceStatus returns the SMAppService registration status of the current
// process's main application service. For unbundled CLI binaries, macOS
// typically reports [StatusNotFound].
func ServiceStatus() Status {
	svc := sm.GetSMAppServiceClass().MainAppService()
	if svc.ID == 0 {
		return StatusNotFound
	}
	return Status(svc.Status())
}

// AgentStatus returns the SMAppService registration status for a LaunchAgent
// property list name under Contents/Library/LaunchAgents.
func AgentStatus(plistName string) Status {
	if plistName == "" {
		return StatusNotFound
	}
	svc := sm.GetSMAppServiceClass().AgentServiceWithPlistName(plistName)
	if svc.ID == 0 {
		return StatusNotFound
	}
	return Status(svc.Status())
}

// DaemonStatus returns the SMAppService registration status for a LaunchDaemon
// property list name under Contents/Library/LaunchDaemons.
func DaemonStatus(plistName string) Status {
	if plistName == "" {
		return StatusNotFound
	}
	svc := sm.GetSMAppServiceClass().DaemonServiceWithPlistName(plistName)
	if svc.ID == 0 {
		return StatusNotFound
	}
	return Status(svc.Status())
}
