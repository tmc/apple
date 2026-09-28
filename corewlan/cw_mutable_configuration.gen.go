// Code generated from Apple documentation for CoreWLAN. DO NOT EDIT.

package corewlan

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [CWMutableConfiguration] class.
var (
	_CWMutableConfigurationClass     CWMutableConfigurationClass
	_CWMutableConfigurationClassOnce sync.Once
)

func getCWMutableConfigurationClass() CWMutableConfigurationClass {
	_CWMutableConfigurationClassOnce.Do(func() {
		_CWMutableConfigurationClass = CWMutableConfigurationClass{class: objc.GetClass("CWMutableConfiguration")}
	})
	return _CWMutableConfigurationClass
}

// GetCWMutableConfigurationClass returns the class object for CWMutableConfiguration.
func GetCWMutableConfigurationClass() CWMutableConfigurationClass {
	return getCWMutableConfigurationClass()
}

type CWMutableConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CWMutableConfigurationClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CWMutableConfigurationClass) Alloc() CWMutableConfiguration {
	rv := objc.Send[CWMutableConfiguration](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// Encapsulates a mutable configuration for an AirPort WLAN interface.
//
// # Overview
//
// Use this class to change configuration settings or the preferred networks
// list. To commit configuration changes, use
// [CWInterface.CommitConfigurationAuthorizationError].
//
// # Configuring Preferred Networks
//
//   - [CWMutableConfiguration.SetNetworkProfiles]: The preferred networks list.
//
// # Configuring Settings
//
//   - [CWMutableConfiguration.SetRememberJoinedNetworks]: A Boolean value that determines whether to remember all joined Wi-Fi networks unless the user specifies otherwise when joining a particular Wi-Fi network.
//   - [CWMutableConfiguration.SetRequireAdministratorForAssociation]: A Boolean value that determines whether to require an administrator password to change networks.
//   - [CWMutableConfiguration.SetRequireAdministratorForPower]: A Boolean value that determines whether to require an administrator password to change the interface power state.
//   - [CWMutableConfiguration.SetRequireAdministratorForIBSSMode]: A Boolean value that determines whether to require an administrator password to create a computer-to-computer network.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMutableConfiguration
type CWMutableConfiguration struct {
	CWConfiguration
}

// CWMutableConfigurationFromID constructs a [CWMutableConfiguration] from an objc.ID.
//
// Encapsulates a mutable configuration for an AirPort WLAN interface.
func CWMutableConfigurationFromID(id objc.ID) CWMutableConfiguration {
	return CWMutableConfiguration{CWConfiguration: CWConfigurationFromID(id)}
}

// NOTE: CWMutableConfiguration adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CWMutableConfiguration] class.
//
// # Configuring Preferred Networks
//
//   - [ICWMutableConfiguration.SetNetworkProfiles]: The preferred networks list.
//
// # Configuring Settings
//
//   - [ICWMutableConfiguration.SetRememberJoinedNetworks]: A Boolean value that determines whether to remember all joined Wi-Fi networks unless the user specifies otherwise when joining a particular Wi-Fi network.
//   - [ICWMutableConfiguration.SetRequireAdministratorForAssociation]: A Boolean value that determines whether to require an administrator password to change networks.
//   - [ICWMutableConfiguration.SetRequireAdministratorForPower]: A Boolean value that determines whether to require an administrator password to change the interface power state.
//   - [ICWMutableConfiguration.SetRequireAdministratorForIBSSMode]: A Boolean value that determines whether to require an administrator password to create a computer-to-computer network.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMutableConfiguration
type ICWMutableConfiguration interface {
	ICWConfiguration

	// Topic: Configuring Preferred Networks

	// The preferred networks list.
	SetNetworkProfiles(value foundation.INSOrderedSet)

	// Topic: Configuring Settings

	// A Boolean value that determines whether to remember all joined Wi-Fi networks unless the user specifies otherwise when joining a particular Wi-Fi network.
	SetRememberJoinedNetworks(value bool)
	// A Boolean value that determines whether to require an administrator password to change networks.
	SetRequireAdministratorForAssociation(value bool)
	// A Boolean value that determines whether to require an administrator password to change the interface power state.
	SetRequireAdministratorForPower(value bool)
	// A Boolean value that determines whether to require an administrator password to create a computer-to-computer network.
	SetRequireAdministratorForIBSSMode(value bool)
}

// Init initializes the instance.
func (c CWMutableConfiguration) Init() CWMutableConfiguration {
	rv := objc.Send[CWMutableConfiguration](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CWMutableConfiguration) Autorelease() CWMutableConfiguration {
	rv := objc.Send[CWMutableConfiguration](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCWMutableConfiguration creates a new CWMutableConfiguration instance.
func NewCWMutableConfiguration() CWMutableConfiguration {
	class := getCWMutableConfigurationClass()
	rv := objc.Send[CWMutableConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/CoreWLAN/CWConfiguration/init(coder:)
func NewCWMutableConfigurationWithCoder(coder foundation.INSCoder) CWMutableConfiguration {
	instance := getCWMutableConfigurationClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return CWMutableConfigurationFromID(rv)
}

// Creates and returns a CWConfiguration object initialized with the given
// CWConfiguration object.
//
// configuration: The CWConfiguration object to use to initialize a new CWConfiguration
// object.
//
// # Return Value
//
// A CWConfiguration object.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWConfiguration/init(configuration:)
func NewCWMutableConfigurationWithConfiguration(configuration ICWConfiguration) CWMutableConfiguration {
	instance := getCWMutableConfigurationClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return CWMutableConfigurationFromID(rv)
}

// SetNetworkProfiles sets the networkProfiles property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMutableConfiguration/networkProfiles
func (c CWMutableConfiguration) SetNetworkProfiles(value foundation.INSOrderedSet) {
	objc.Send[struct{}](c.ID, objc.Sel("setNetworkProfiles:"), value)
}

// SetRememberJoinedNetworks sets the rememberJoinedNetworks property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMutableConfiguration/rememberJoinedNetworks
func (c CWMutableConfiguration) SetRememberJoinedNetworks(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setRememberJoinedNetworks:"), value)
}

// SetRequireAdministratorForAssociation sets the requireAdministratorForAssociation property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMutableConfiguration/requireAdministratorForAssociation
func (c CWMutableConfiguration) SetRequireAdministratorForAssociation(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setRequireAdministratorForAssociation:"), value)
}

// SetRequireAdministratorForPower sets the requireAdministratorForPower property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMutableConfiguration/requireAdministratorForPower
func (c CWMutableConfiguration) SetRequireAdministratorForPower(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setRequireAdministratorForPower:"), value)
}

// SetRequireAdministratorForIBSSMode sets the requireAdministratorForIBSSMode property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/CoreWLAN/CWMutableConfiguration/requireAdministratorForIBSSMode
func (c CWMutableConfiguration) SetRequireAdministratorForIBSSMode(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setRequireAdministratorForIBSSMode:"), value)
}
