// Code generated from Apple documentation for vmnet. DO NOT EDIT.

package vmnet

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

type unavailableSymbolError struct {
	symbol     string
	introduced string
	cause      error
}

func (e *unavailableSymbolError) Error() string {
	if e == nil {
		return ""
	}
	if e.introduced != "" {
		return fmt.Sprintf("vmnet: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("vmnet: symbol %s unavailable on this system", e.symbol)
}

func (e *unavailableSymbolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func missingSymbolError(name, introduced string, cause error) error {
	return &unavailableSymbolError{
		symbol:     name,
		introduced: introduced,
		cause:      cause,
	}
}

func symbolCallError(name, introduced string, err error) error {
	if err != nil {
		return err
	}
	if frameworkHandle == 0 {
		return fmt.Errorf("vmnet: symbol %s unavailable because the framework could not be loaded", name)
	}
	return missingSymbolError(name, introduced, nil)
}

// registerFunc resolves a framework symbol and registers it as a Go function.
func registerFunc(fptr any, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			*errDst = fmt.Errorf("vmnet: register symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	*errDst = nil
}

// registerSymbol resolves a framework symbol and stores its raw address.
func registerSymbol(dst *uintptr, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	*dst = sym
	*errDst = nil
}

// SymbolAddress returns the address of name in vmnet, whether or not
// this package generated a binding for it.
//
// What is generated is bounded by what is documented, and for a private
// framework that is whatever a manifest happened to enumerate. The dylib
// usually exports far more. Without this, a symbol nobody wrote down is
// unreachable from a package that has already loaded the image holding it, and
// the generated surface becomes a ceiling instead of a floor.
//
// The lookup is scoped to this framework's handle, not RTLD_DEFAULT, so a
// symbol some other loaded image exports is not reported as this one's.
func SymbolAddress(name string) (uintptr, error) {
	if frameworkHandle == 0 {
		return 0, fmt.Errorf("vmnet: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the vmnet C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the vmnet C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the vmnet symbol name into fptr, which must be a
// pointer to a func variable.
//
// The caller supplies the signature, and nothing checks it. A dylib records no
// argument count or types for a C symbol, so a wrong signature here is not a
// type error: it is the wrong number of machine words moved on a live stack,
// and the failure surfaces somewhere else entirely. Prefer a generated binding,
// whose signature carries recorded evidence, and reach for this only for a
// symbol that has none.
// purego.RegisterFunc panics on a signature it cannot lower; that is recovered
// and returned, because an escape hatch that takes down the process on a
// mistyped experiment is not one anybody can experiment with.
func BindFunc(fptr any, name string) (err error) {
	sym, err := SymbolAddress(name)
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("vmnet: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _vmnet_copy_shared_interface_listSymbol uintptr
var _vmnet_copy_shared_interface_listErr error

// TryVmnet_copy_shared_interface_list is like [Vmnet_copy_shared_interface_list] but returns an error
// instead of panicking if vmnet_copy_shared_interface_list is unavailable at run time.
func TryVmnet_copy_shared_interface_list() (unsafe.Pointer, error) {
	if _vmnet_copy_shared_interface_listSymbol == 0 {
		return nil, symbolCallError("vmnet_copy_shared_interface_list", "10.15", _vmnet_copy_shared_interface_listErr)
	}
	_r1 := appleffi.Call0(_vmnet_copy_shared_interface_listSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Vmnet_copy_shared_interface_list.
//
// It panics if vmnet_copy_shared_interface_list is unavailable at run time;
// use [TryVmnet_copy_shared_interface_list] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_copy_shared_interface_list()
func Vmnet_copy_shared_interface_list() unsafe.Pointer {
	result, callErr := TryVmnet_copy_shared_interface_list()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_add_ip_port_forwarding_rule func(interface_ Interface_ref, protocol_ uint8, external_port uint16, address_family uint8, internal_address unsafe.Pointer, internal_port uint16, handler unsafe.Pointer) Vmnet_return_t
var _vmnet_interface_add_ip_port_forwarding_ruleErr error

// TryVmnet_interface_add_ip_port_forwarding_rule is like [Vmnet_interface_add_ip_port_forwarding_rule] but returns an error
// instead of panicking if vmnet_interface_add_ip_port_forwarding_rule is unavailable at run time.
func TryVmnet_interface_add_ip_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, address_family uint8, internal_address unsafe.Pointer, internal_port uint16, handler Vmnet_interface_completion_handler_t) (Vmnet_return_t, error) {
	if _vmnet_interface_add_ip_port_forwarding_rule == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_interface_add_ip_port_forwarding_rule", "11.0", _vmnet_interface_add_ip_port_forwarding_ruleErr)
	}
	var _block0 unsafe.Pointer
	if handler != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Vmnet_return_t) { handler(blockArg0) })
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _vmnet_interface_add_ip_port_forwarding_rule(interface_, protocol_, external_port, address_family, internal_address, internal_port, _block0), nil
}

// Vmnet_interface_add_ip_port_forwarding_rule.
//
// It panics if vmnet_interface_add_ip_port_forwarding_rule is unavailable at run time;
// use [TryVmnet_interface_add_ip_port_forwarding_rule] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_add_ip_port_forwarding_rule(_:_:_:_:_:_:_:)
func Vmnet_interface_add_ip_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, address_family uint8, internal_address unsafe.Pointer, internal_port uint16, handler Vmnet_interface_completion_handler_t) Vmnet_return_t {
	result, callErr := TryVmnet_interface_add_ip_port_forwarding_rule(interface_, protocol_, external_port, address_family, internal_address, internal_port, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_add_port_forwarding_rule func(interface_ Interface_ref, protocol_ uint8, external_port uint16, internal_address kernel.InAddr, internal_port uint16, handler unsafe.Pointer) Vmnet_return_t
var _vmnet_interface_add_port_forwarding_ruleErr error

// TryVmnet_interface_add_port_forwarding_rule is like [Vmnet_interface_add_port_forwarding_rule] but returns an error
// instead of panicking if vmnet_interface_add_port_forwarding_rule is unavailable at run time.
func TryVmnet_interface_add_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, internal_address kernel.InAddr, internal_port uint16, handler Vmnet_interface_completion_handler_t) (Vmnet_return_t, error) {
	if _vmnet_interface_add_port_forwarding_rule == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_interface_add_port_forwarding_rule", "10.15", _vmnet_interface_add_port_forwarding_ruleErr)
	}
	var _block0 unsafe.Pointer
	if handler != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Vmnet_return_t) { handler(blockArg0) })
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _vmnet_interface_add_port_forwarding_rule(interface_, protocol_, external_port, internal_address, internal_port, _block0), nil
}

// Vmnet_interface_add_port_forwarding_rule.
//
// It panics if vmnet_interface_add_port_forwarding_rule is unavailable at run time;
// use [TryVmnet_interface_add_port_forwarding_rule] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_add_port_forwarding_rule(_:_:_:_:_:_:)
func Vmnet_interface_add_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, internal_address kernel.InAddr, internal_port uint16, handler Vmnet_interface_completion_handler_t) Vmnet_return_t {
	result, callErr := TryVmnet_interface_add_port_forwarding_rule(interface_, protocol_, external_port, internal_address, internal_port, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_get_ip_port_forwarding_rules func(interface_ Interface_ref, address_family uint8, handler unsafe.Pointer) Vmnet_return_t
var _vmnet_interface_get_ip_port_forwarding_rulesErr error

// TryVmnet_interface_get_ip_port_forwarding_rules is like [Vmnet_interface_get_ip_port_forwarding_rules] but returns an error
// instead of panicking if vmnet_interface_get_ip_port_forwarding_rules is unavailable at run time.
func TryVmnet_interface_get_ip_port_forwarding_rules(interface_ Interface_ref, address_family uint8, handler Vmnet_interface_get_ip_port_forwarding_rules_handler_t) (Vmnet_return_t, error) {
	if _vmnet_interface_get_ip_port_forwarding_rules == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_interface_get_ip_port_forwarding_rules", "11.0", _vmnet_interface_get_ip_port_forwarding_rulesErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 objc.ID) { handler(objectivec.ObjectFromID(blockArg0)) })
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vmnet_interface_get_ip_port_forwarding_rules(interface_, address_family, _block0), nil
}

// Vmnet_interface_get_ip_port_forwarding_rules.
//
// It panics if vmnet_interface_get_ip_port_forwarding_rules is unavailable at run time;
// use [TryVmnet_interface_get_ip_port_forwarding_rules] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_get_ip_port_forwarding_rules(_:_:_:)
func Vmnet_interface_get_ip_port_forwarding_rules(interface_ Interface_ref, address_family uint8, handler Vmnet_interface_get_ip_port_forwarding_rules_handler_t) Vmnet_return_t {
	result, callErr := TryVmnet_interface_get_ip_port_forwarding_rules(interface_, address_family, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_get_port_forwarding_rules func(interface_ Interface_ref, handler unsafe.Pointer) Vmnet_return_t
var _vmnet_interface_get_port_forwarding_rulesErr error

// TryVmnet_interface_get_port_forwarding_rules is like [Vmnet_interface_get_port_forwarding_rules] but returns an error
// instead of panicking if vmnet_interface_get_port_forwarding_rules is unavailable at run time.
func TryVmnet_interface_get_port_forwarding_rules(interface_ Interface_ref, handler Vmnet_interface_get_port_forwarding_rules_handler_t) (Vmnet_return_t, error) {
	if _vmnet_interface_get_port_forwarding_rules == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_interface_get_port_forwarding_rules", "10.15", _vmnet_interface_get_port_forwarding_rulesErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 objc.ID) { handler(objectivec.ObjectFromID(blockArg0)) })
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vmnet_interface_get_port_forwarding_rules(interface_, _block0), nil
}

// Vmnet_interface_get_port_forwarding_rules.
//
// It panics if vmnet_interface_get_port_forwarding_rules is unavailable at run time;
// use [TryVmnet_interface_get_port_forwarding_rules] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_get_port_forwarding_rules(_:_:)
func Vmnet_interface_get_port_forwarding_rules(interface_ Interface_ref, handler Vmnet_interface_get_port_forwarding_rules_handler_t) Vmnet_return_t {
	result, callErr := TryVmnet_interface_get_port_forwarding_rules(interface_, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_remove_ip_port_forwarding_rule func(interface_ Interface_ref, protocol_ uint8, external_port uint16, address_family uint8, handler unsafe.Pointer) Vmnet_return_t
var _vmnet_interface_remove_ip_port_forwarding_ruleErr error

// TryVmnet_interface_remove_ip_port_forwarding_rule is like [Vmnet_interface_remove_ip_port_forwarding_rule] but returns an error
// instead of panicking if vmnet_interface_remove_ip_port_forwarding_rule is unavailable at run time.
func TryVmnet_interface_remove_ip_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, address_family uint8, handler Vmnet_interface_completion_handler_t) (Vmnet_return_t, error) {
	if _vmnet_interface_remove_ip_port_forwarding_rule == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_interface_remove_ip_port_forwarding_rule", "11.0", _vmnet_interface_remove_ip_port_forwarding_ruleErr)
	}
	var _block0 unsafe.Pointer
	if handler != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Vmnet_return_t) { handler(blockArg0) })
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _vmnet_interface_remove_ip_port_forwarding_rule(interface_, protocol_, external_port, address_family, _block0), nil
}

// Vmnet_interface_remove_ip_port_forwarding_rule.
//
// It panics if vmnet_interface_remove_ip_port_forwarding_rule is unavailable at run time;
// use [TryVmnet_interface_remove_ip_port_forwarding_rule] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_remove_ip_port_forwarding_rule(_:_:_:_:_:)
func Vmnet_interface_remove_ip_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, address_family uint8, handler Vmnet_interface_completion_handler_t) Vmnet_return_t {
	result, callErr := TryVmnet_interface_remove_ip_port_forwarding_rule(interface_, protocol_, external_port, address_family, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_remove_port_forwarding_rule func(interface_ Interface_ref, protocol_ uint8, external_port uint16, handler unsafe.Pointer) Vmnet_return_t
var _vmnet_interface_remove_port_forwarding_ruleErr error

// TryVmnet_interface_remove_port_forwarding_rule is like [Vmnet_interface_remove_port_forwarding_rule] but returns an error
// instead of panicking if vmnet_interface_remove_port_forwarding_rule is unavailable at run time.
func TryVmnet_interface_remove_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, handler Vmnet_interface_completion_handler_t) (Vmnet_return_t, error) {
	if _vmnet_interface_remove_port_forwarding_rule == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_interface_remove_port_forwarding_rule", "10.15", _vmnet_interface_remove_port_forwarding_ruleErr)
	}
	var _block0 unsafe.Pointer
	if handler != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Vmnet_return_t) { handler(blockArg0) })
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _vmnet_interface_remove_port_forwarding_rule(interface_, protocol_, external_port, _block0), nil
}

// Vmnet_interface_remove_port_forwarding_rule.
//
// It panics if vmnet_interface_remove_port_forwarding_rule is unavailable at run time;
// use [TryVmnet_interface_remove_port_forwarding_rule] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_remove_port_forwarding_rule(_:_:_:_:)
func Vmnet_interface_remove_port_forwarding_rule(interface_ Interface_ref, protocol_ uint8, external_port uint16, handler Vmnet_interface_completion_handler_t) Vmnet_return_t {
	result, callErr := TryVmnet_interface_remove_port_forwarding_rule(interface_, protocol_, external_port, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_set_event_callback func(interface_ Interface_ref, event_mask Interface_event_t, queue uintptr, callback unsafe.Pointer) Vmnet_return_t
var _vmnet_interface_set_event_callbackErr error

// TryVmnet_interface_set_event_callback is like [Vmnet_interface_set_event_callback] but returns an error
// instead of panicking if vmnet_interface_set_event_callback is unavailable at run time.
func TryVmnet_interface_set_event_callback(interface_ Interface_ref, event_mask Interface_event_t, queue dispatch.Queue, callback Vmnet_interface_event_callback_t) (Vmnet_return_t, error) {
	if _vmnet_interface_set_event_callback == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_interface_set_event_callback", "10.10", _vmnet_interface_set_event_callbackErr)
	}
	var _block0 unsafe.Pointer
	if callback != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Interface_event_t, blockArg1 objc.ID) {
			callback(blockArg0, objectivec.ObjectFromID(blockArg1))
		})
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _vmnet_interface_set_event_callback(interface_, event_mask, uintptr(queue.Handle()), _block0), nil
}

// Vmnet_interface_set_event_callback schedules a callback to be executed when events for the specified interface are received.
//
// It panics if vmnet_interface_set_event_callback is unavailable at run time;
// use [TryVmnet_interface_set_event_callback] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_set_event_callback(_:_:_:_:)
func Vmnet_interface_set_event_callback(interface_ Interface_ref, event_mask Interface_event_t, queue dispatch.Queue, callback Vmnet_interface_event_callback_t) Vmnet_return_t {
	result, callErr := TryVmnet_interface_set_event_callback(interface_, event_mask, queue, callback)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_interface_start_with_network func(network Vmnet_network_ref, interface_desc unsafe.Pointer, queue uintptr, start_block unsafe.Pointer) Interface_ref
var _vmnet_interface_start_with_networkErr error

// TryVmnet_interface_start_with_network is like [Vmnet_interface_start_with_network] but returns an error
// instead of panicking if vmnet_interface_start_with_network is unavailable at run time.
func TryVmnet_interface_start_with_network(network Vmnet_network_ref, interface_desc unsafe.Pointer, queue dispatch.Queue, start_block Vmnet_start_interface_completion_handler_t) (Interface_ref, error) {
	if _vmnet_interface_start_with_network == nil {
		return *new(Interface_ref), symbolCallError("vmnet_interface_start_with_network", "26.0", _vmnet_interface_start_with_networkErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Vmnet_return_t, blockArg1 objc.ID) {
		start_block(blockArg0, objectivec.ObjectFromID(blockArg1))
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vmnet_interface_start_with_network(network, interface_desc, uintptr(queue.Handle()), _block0), nil
}

// Vmnet_interface_start_with_network.
//
// It panics if vmnet_interface_start_with_network is unavailable at run time;
// use [TryVmnet_interface_start_with_network] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_start_with_network(_:_:_:_:)
func Vmnet_interface_start_with_network(network Vmnet_network_ref, interface_desc unsafe.Pointer, queue dispatch.Queue, start_block Vmnet_start_interface_completion_handler_t) Interface_ref {
	result, callErr := TryVmnet_interface_start_with_network(network, interface_desc, queue, start_block)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_ip_port_forwarding_rule_get_details func(rule unsafe.Pointer, protocol_ *byte, external_port *uint16, address_family uint8, internal_address unsafe.Pointer, internal_port *uint16) Vmnet_return_t
var _vmnet_ip_port_forwarding_rule_get_detailsErr error

// TryVmnet_ip_port_forwarding_rule_get_details is like [Vmnet_ip_port_forwarding_rule_get_details] but returns an error
// instead of panicking if vmnet_ip_port_forwarding_rule_get_details is unavailable at run time.
func TryVmnet_ip_port_forwarding_rule_get_details(rule unsafe.Pointer, protocol_ []byte, external_port *uint16, address_family uint8, internal_address unsafe.Pointer, internal_port *uint16) (Vmnet_return_t, error) {
	if _vmnet_ip_port_forwarding_rule_get_details == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_ip_port_forwarding_rule_get_details", "11.0", _vmnet_ip_port_forwarding_rule_get_detailsErr)
	}
	return _vmnet_ip_port_forwarding_rule_get_details(rule, unsafe.SliceData(protocol_), external_port, address_family, internal_address, internal_port), nil
}

// Vmnet_ip_port_forwarding_rule_get_details.
//
// It panics if vmnet_ip_port_forwarding_rule_get_details is unavailable at run time;
// use [TryVmnet_ip_port_forwarding_rule_get_details] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_ip_port_forwarding_rule_get_details(_:_:_:_:_:_:)
func Vmnet_ip_port_forwarding_rule_get_details(rule unsafe.Pointer, protocol_ []byte, external_port *uint16, address_family uint8, internal_address unsafe.Pointer, internal_port *uint16) Vmnet_return_t {
	result, callErr := TryVmnet_ip_port_forwarding_rule_get_details(rule, protocol_, external_port, address_family, internal_address, internal_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_configuration_add_dhcp_reservationSymbol uintptr
var _vmnet_network_configuration_add_dhcp_reservationErr error

// TryVmnet_network_configuration_add_dhcp_reservation is like [Vmnet_network_configuration_add_dhcp_reservation] but returns an error
// instead of panicking if vmnet_network_configuration_add_dhcp_reservation is unavailable at run time.
func TryVmnet_network_configuration_add_dhcp_reservation(config Vmnet_network_configuration_ref, client *[6]byte, reservation uintptr) (Vmnet_return_t, error) {
	if _vmnet_network_configuration_add_dhcp_reservationSymbol == 0 {
		return *new(Vmnet_return_t), symbolCallError("vmnet_network_configuration_add_dhcp_reservation", "26.0", _vmnet_network_configuration_add_dhcp_reservationErr)
	}
	_r1 := appleffi.Call3(_vmnet_network_configuration_add_dhcp_reservationSymbol, uintptr(config), uintptr(unsafe.Pointer(client)), reservation)
	return Vmnet_return_t(_r1), nil
}

// Vmnet_network_configuration_add_dhcp_reservation.
//
// It panics if vmnet_network_configuration_add_dhcp_reservation is unavailable at run time;
// use [TryVmnet_network_configuration_add_dhcp_reservation] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_add_dhcp_reservation(_:_:_:)
func Vmnet_network_configuration_add_dhcp_reservation(config Vmnet_network_configuration_ref, client *[6]byte, reservation uintptr) Vmnet_return_t {
	result, callErr := TryVmnet_network_configuration_add_dhcp_reservation(config, client, reservation)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_configuration_add_port_forwarding_ruleSymbol uintptr
var _vmnet_network_configuration_add_port_forwarding_ruleErr error

// TryVmnet_network_configuration_add_port_forwarding_rule is like [Vmnet_network_configuration_add_port_forwarding_rule] but returns an error
// instead of panicking if vmnet_network_configuration_add_port_forwarding_rule is unavailable at run time.
func TryVmnet_network_configuration_add_port_forwarding_rule(config Vmnet_network_configuration_ref, protocol_ uint8, address_family uint8, internal_port uint16, external_port uint16, internal_address unsafe.Pointer) (Vmnet_return_t, error) {
	if _vmnet_network_configuration_add_port_forwarding_ruleSymbol == 0 {
		return *new(Vmnet_return_t), symbolCallError("vmnet_network_configuration_add_port_forwarding_rule", "26.0", _vmnet_network_configuration_add_port_forwarding_ruleErr)
	}
	_r1 := appleffi.Call6(_vmnet_network_configuration_add_port_forwarding_ruleSymbol, uintptr(config), uintptr(protocol_), uintptr(address_family), uintptr(internal_port), uintptr(external_port), uintptr(internal_address))
	return Vmnet_return_t(_r1), nil
}

// Vmnet_network_configuration_add_port_forwarding_rule.
//
// It panics if vmnet_network_configuration_add_port_forwarding_rule is unavailable at run time;
// use [TryVmnet_network_configuration_add_port_forwarding_rule] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_add_port_forwarding_rule(_:_:_:_:_:_:)
func Vmnet_network_configuration_add_port_forwarding_rule(config Vmnet_network_configuration_ref, protocol_ uint8, address_family uint8, internal_port uint16, external_port uint16, internal_address unsafe.Pointer) Vmnet_return_t {
	result, callErr := TryVmnet_network_configuration_add_port_forwarding_rule(config, protocol_, address_family, internal_port, external_port, internal_address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_configuration_createSymbol uintptr
var _vmnet_network_configuration_createErr error

// TryVmnet_network_configuration_create is like [Vmnet_network_configuration_create] but returns an error
// instead of panicking if vmnet_network_configuration_create is unavailable at run time.
func TryVmnet_network_configuration_create(mode Operating_modes_t, status *Vmnet_return_t) (Vmnet_network_configuration_ref, error) {
	if _vmnet_network_configuration_createSymbol == 0 {
		return *new(Vmnet_network_configuration_ref), symbolCallError("vmnet_network_configuration_create", "26.0", _vmnet_network_configuration_createErr)
	}
	_r1 := appleffi.Call2(_vmnet_network_configuration_createSymbol, uintptr(mode), uintptr(unsafe.Pointer(status)))
	return Vmnet_network_configuration_ref(_r1), nil
}

// Vmnet_network_configuration_create.
//
// It panics if vmnet_network_configuration_create is unavailable at run time;
// use [TryVmnet_network_configuration_create] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_create(_:_:)
func Vmnet_network_configuration_create(mode Operating_modes_t, status *Vmnet_return_t) Vmnet_network_configuration_ref {
	result, callErr := TryVmnet_network_configuration_create(mode, status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_configuration_disable_dhcpSymbol uintptr
var _vmnet_network_configuration_disable_dhcpErr error

// TryVmnet_network_configuration_disable_dhcp is like [Vmnet_network_configuration_disable_dhcp] but returns an error
// instead of panicking if vmnet_network_configuration_disable_dhcp is unavailable at run time.
func TryVmnet_network_configuration_disable_dhcp(config Vmnet_network_configuration_ref) error {
	if _vmnet_network_configuration_disable_dhcpSymbol == 0 {
		return symbolCallError("vmnet_network_configuration_disable_dhcp", "26.0", _vmnet_network_configuration_disable_dhcpErr)
	}
	appleffi.Call1(_vmnet_network_configuration_disable_dhcpSymbol, uintptr(config))
	return nil
}

// Vmnet_network_configuration_disable_dhcp.
//
// It panics if vmnet_network_configuration_disable_dhcp is unavailable at run time;
// use [TryVmnet_network_configuration_disable_dhcp] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_disable_dhcp(_:)
func Vmnet_network_configuration_disable_dhcp(config Vmnet_network_configuration_ref) {
	if callErr := TryVmnet_network_configuration_disable_dhcp(config); callErr != nil {
		panic(callErr)
	}
}

var _vmnet_network_configuration_disable_dns_proxySymbol uintptr
var _vmnet_network_configuration_disable_dns_proxyErr error

// TryVmnet_network_configuration_disable_dns_proxy is like [Vmnet_network_configuration_disable_dns_proxy] but returns an error
// instead of panicking if vmnet_network_configuration_disable_dns_proxy is unavailable at run time.
func TryVmnet_network_configuration_disable_dns_proxy(config Vmnet_network_configuration_ref) error {
	if _vmnet_network_configuration_disable_dns_proxySymbol == 0 {
		return symbolCallError("vmnet_network_configuration_disable_dns_proxy", "26.0", _vmnet_network_configuration_disable_dns_proxyErr)
	}
	appleffi.Call1(_vmnet_network_configuration_disable_dns_proxySymbol, uintptr(config))
	return nil
}

// Vmnet_network_configuration_disable_dns_proxy.
//
// It panics if vmnet_network_configuration_disable_dns_proxy is unavailable at run time;
// use [TryVmnet_network_configuration_disable_dns_proxy] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_disable_dns_proxy(_:)
func Vmnet_network_configuration_disable_dns_proxy(config Vmnet_network_configuration_ref) {
	if callErr := TryVmnet_network_configuration_disable_dns_proxy(config); callErr != nil {
		panic(callErr)
	}
}

var _vmnet_network_configuration_disable_nat44Symbol uintptr
var _vmnet_network_configuration_disable_nat44Err error

// TryVmnet_network_configuration_disable_nat44 is like [Vmnet_network_configuration_disable_nat44] but returns an error
// instead of panicking if vmnet_network_configuration_disable_nat44 is unavailable at run time.
func TryVmnet_network_configuration_disable_nat44(config Vmnet_network_configuration_ref) error {
	if _vmnet_network_configuration_disable_nat44Symbol == 0 {
		return symbolCallError("vmnet_network_configuration_disable_nat44", "26.0", _vmnet_network_configuration_disable_nat44Err)
	}
	appleffi.Call1(_vmnet_network_configuration_disable_nat44Symbol, uintptr(config))
	return nil
}

// Vmnet_network_configuration_disable_nat44.
//
// It panics if vmnet_network_configuration_disable_nat44 is unavailable at run time;
// use [TryVmnet_network_configuration_disable_nat44] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_disable_nat44(_:)
func Vmnet_network_configuration_disable_nat44(config Vmnet_network_configuration_ref) {
	if callErr := TryVmnet_network_configuration_disable_nat44(config); callErr != nil {
		panic(callErr)
	}
}

var _vmnet_network_configuration_disable_nat66Symbol uintptr
var _vmnet_network_configuration_disable_nat66Err error

// TryVmnet_network_configuration_disable_nat66 is like [Vmnet_network_configuration_disable_nat66] but returns an error
// instead of panicking if vmnet_network_configuration_disable_nat66 is unavailable at run time.
func TryVmnet_network_configuration_disable_nat66(config Vmnet_network_configuration_ref) error {
	if _vmnet_network_configuration_disable_nat66Symbol == 0 {
		return symbolCallError("vmnet_network_configuration_disable_nat66", "26.0", _vmnet_network_configuration_disable_nat66Err)
	}
	appleffi.Call1(_vmnet_network_configuration_disable_nat66Symbol, uintptr(config))
	return nil
}

// Vmnet_network_configuration_disable_nat66.
//
// It panics if vmnet_network_configuration_disable_nat66 is unavailable at run time;
// use [TryVmnet_network_configuration_disable_nat66] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_disable_nat66(_:)
func Vmnet_network_configuration_disable_nat66(config Vmnet_network_configuration_ref) {
	if callErr := TryVmnet_network_configuration_disable_nat66(config); callErr != nil {
		panic(callErr)
	}
}

var _vmnet_network_configuration_disable_router_advertisementSymbol uintptr
var _vmnet_network_configuration_disable_router_advertisementErr error

// TryVmnet_network_configuration_disable_router_advertisement is like [Vmnet_network_configuration_disable_router_advertisement] but returns an error
// instead of panicking if vmnet_network_configuration_disable_router_advertisement is unavailable at run time.
func TryVmnet_network_configuration_disable_router_advertisement(config Vmnet_network_configuration_ref) error {
	if _vmnet_network_configuration_disable_router_advertisementSymbol == 0 {
		return symbolCallError("vmnet_network_configuration_disable_router_advertisement", "26.0", _vmnet_network_configuration_disable_router_advertisementErr)
	}
	appleffi.Call1(_vmnet_network_configuration_disable_router_advertisementSymbol, uintptr(config))
	return nil
}

// Vmnet_network_configuration_disable_router_advertisement.
//
// It panics if vmnet_network_configuration_disable_router_advertisement is unavailable at run time;
// use [TryVmnet_network_configuration_disable_router_advertisement] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_disable_router_advertisement(_:)
func Vmnet_network_configuration_disable_router_advertisement(config Vmnet_network_configuration_ref) {
	if callErr := TryVmnet_network_configuration_disable_router_advertisement(config); callErr != nil {
		panic(callErr)
	}
}

var _vmnet_network_configuration_set_external_interface func(config Vmnet_network_configuration_ref, interface_name string) Vmnet_return_t
var _vmnet_network_configuration_set_external_interfaceErr error

// TryVmnet_network_configuration_set_external_interface is like [Vmnet_network_configuration_set_external_interface] but returns an error
// instead of panicking if vmnet_network_configuration_set_external_interface is unavailable at run time.
func TryVmnet_network_configuration_set_external_interface(config Vmnet_network_configuration_ref, interface_name string) (Vmnet_return_t, error) {
	if _vmnet_network_configuration_set_external_interface == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_network_configuration_set_external_interface", "26.0", _vmnet_network_configuration_set_external_interfaceErr)
	}
	return _vmnet_network_configuration_set_external_interface(config, interface_name), nil
}

// Vmnet_network_configuration_set_external_interface.
//
// It panics if vmnet_network_configuration_set_external_interface is unavailable at run time;
// use [TryVmnet_network_configuration_set_external_interface] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_set_external_interface(_:_:)
func Vmnet_network_configuration_set_external_interface(config Vmnet_network_configuration_ref, interface_name string) Vmnet_return_t {
	result, callErr := TryVmnet_network_configuration_set_external_interface(config, interface_name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_configuration_set_ipv4_subnetSymbol uintptr
var _vmnet_network_configuration_set_ipv4_subnetErr error

// TryVmnet_network_configuration_set_ipv4_subnet is like [Vmnet_network_configuration_set_ipv4_subnet] but returns an error
// instead of panicking if vmnet_network_configuration_set_ipv4_subnet is unavailable at run time.
func TryVmnet_network_configuration_set_ipv4_subnet(config Vmnet_network_configuration_ref, subnet_addr uintptr, subnet_mask uintptr) (Vmnet_return_t, error) {
	if _vmnet_network_configuration_set_ipv4_subnetSymbol == 0 {
		return *new(Vmnet_return_t), symbolCallError("vmnet_network_configuration_set_ipv4_subnet", "26.0", _vmnet_network_configuration_set_ipv4_subnetErr)
	}
	_r1 := appleffi.Call3(_vmnet_network_configuration_set_ipv4_subnetSymbol, uintptr(config), subnet_addr, subnet_mask)
	return Vmnet_return_t(_r1), nil
}

// Vmnet_network_configuration_set_ipv4_subnet.
//
// It panics if vmnet_network_configuration_set_ipv4_subnet is unavailable at run time;
// use [TryVmnet_network_configuration_set_ipv4_subnet] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_set_ipv4_subnet(_:_:_:)
func Vmnet_network_configuration_set_ipv4_subnet(config Vmnet_network_configuration_ref, subnet_addr uintptr, subnet_mask uintptr) Vmnet_return_t {
	result, callErr := TryVmnet_network_configuration_set_ipv4_subnet(config, subnet_addr, subnet_mask)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_configuration_set_ipv6_prefixSymbol uintptr
var _vmnet_network_configuration_set_ipv6_prefixErr error

// TryVmnet_network_configuration_set_ipv6_prefix is like [Vmnet_network_configuration_set_ipv6_prefix] but returns an error
// instead of panicking if vmnet_network_configuration_set_ipv6_prefix is unavailable at run time.
func TryVmnet_network_configuration_set_ipv6_prefix(config Vmnet_network_configuration_ref, prefix uintptr, len_ uint8) (Vmnet_return_t, error) {
	if _vmnet_network_configuration_set_ipv6_prefixSymbol == 0 {
		return *new(Vmnet_return_t), symbolCallError("vmnet_network_configuration_set_ipv6_prefix", "26.0", _vmnet_network_configuration_set_ipv6_prefixErr)
	}
	_r1 := appleffi.Call3(_vmnet_network_configuration_set_ipv6_prefixSymbol, uintptr(config), prefix, uintptr(len_))
	return Vmnet_return_t(_r1), nil
}

// Vmnet_network_configuration_set_ipv6_prefix.
//
// It panics if vmnet_network_configuration_set_ipv6_prefix is unavailable at run time;
// use [TryVmnet_network_configuration_set_ipv6_prefix] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_set_ipv6_prefix(_:_:_:)
func Vmnet_network_configuration_set_ipv6_prefix(config Vmnet_network_configuration_ref, prefix uintptr, len_ uint8) Vmnet_return_t {
	result, callErr := TryVmnet_network_configuration_set_ipv6_prefix(config, prefix, len_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_configuration_set_mtuSymbol uintptr
var _vmnet_network_configuration_set_mtuErr error

// TryVmnet_network_configuration_set_mtu is like [Vmnet_network_configuration_set_mtu] but returns an error
// instead of panicking if vmnet_network_configuration_set_mtu is unavailable at run time.
func TryVmnet_network_configuration_set_mtu(config Vmnet_network_configuration_ref, mtu uint32) (Vmnet_return_t, error) {
	if _vmnet_network_configuration_set_mtuSymbol == 0 {
		return *new(Vmnet_return_t), symbolCallError("vmnet_network_configuration_set_mtu", "26.0", _vmnet_network_configuration_set_mtuErr)
	}
	_r1 := appleffi.Call2(_vmnet_network_configuration_set_mtuSymbol, uintptr(config), uintptr(mtu))
	return Vmnet_return_t(_r1), nil
}

// Vmnet_network_configuration_set_mtu.
//
// It panics if vmnet_network_configuration_set_mtu is unavailable at run time;
// use [TryVmnet_network_configuration_set_mtu] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_configuration_set_mtu(_:_:)
func Vmnet_network_configuration_set_mtu(config Vmnet_network_configuration_ref, mtu uint32) Vmnet_return_t {
	result, callErr := TryVmnet_network_configuration_set_mtu(config, mtu)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_copy_serializationSymbol uintptr
var _vmnet_network_copy_serializationErr error

// TryVmnet_network_copy_serialization is like [Vmnet_network_copy_serialization] but returns an error
// instead of panicking if vmnet_network_copy_serialization is unavailable at run time.
func TryVmnet_network_copy_serialization(network Vmnet_network_ref, status *Vmnet_return_t) (unsafe.Pointer, error) {
	if _vmnet_network_copy_serializationSymbol == 0 {
		return nil, symbolCallError("vmnet_network_copy_serialization", "26.0", _vmnet_network_copy_serializationErr)
	}
	_r1 := appleffi.Call2(_vmnet_network_copy_serializationSymbol, uintptr(network), uintptr(unsafe.Pointer(status)))
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// Vmnet_network_copy_serialization.
//
// It panics if vmnet_network_copy_serialization is unavailable at run time;
// use [TryVmnet_network_copy_serialization] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_copy_serialization(_:_:)
func Vmnet_network_copy_serialization(network Vmnet_network_ref, status *Vmnet_return_t) unsafe.Pointer {
	result, callErr := TryVmnet_network_copy_serialization(network, status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_createSymbol uintptr
var _vmnet_network_createErr error

// TryVmnet_network_create is like [Vmnet_network_create] but returns an error
// instead of panicking if vmnet_network_create is unavailable at run time.
func TryVmnet_network_create(configuration Vmnet_network_configuration_ref, status *Vmnet_return_t) (Vmnet_network_ref, error) {
	if _vmnet_network_createSymbol == 0 {
		return *new(Vmnet_network_ref), symbolCallError("vmnet_network_create", "26.0", _vmnet_network_createErr)
	}
	_r1 := appleffi.Call2(_vmnet_network_createSymbol, uintptr(configuration), uintptr(unsafe.Pointer(status)))
	return Vmnet_network_ref(_r1), nil
}

// Vmnet_network_create.
//
// It panics if vmnet_network_create is unavailable at run time;
// use [TryVmnet_network_create] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_create(_:_:)
func Vmnet_network_create(configuration Vmnet_network_configuration_ref, status *Vmnet_return_t) Vmnet_network_ref {
	result, callErr := TryVmnet_network_create(configuration, status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_create_with_serializationSymbol uintptr
var _vmnet_network_create_with_serializationErr error

// TryVmnet_network_create_with_serialization is like [Vmnet_network_create_with_serialization] but returns an error
// instead of panicking if vmnet_network_create_with_serialization is unavailable at run time.
func TryVmnet_network_create_with_serialization(network unsafe.Pointer, status *Vmnet_return_t) (Vmnet_network_ref, error) {
	if _vmnet_network_create_with_serializationSymbol == 0 {
		return *new(Vmnet_network_ref), symbolCallError("vmnet_network_create_with_serialization", "26.0", _vmnet_network_create_with_serializationErr)
	}
	_r1 := appleffi.Call2(_vmnet_network_create_with_serializationSymbol, uintptr(network), uintptr(unsafe.Pointer(status)))
	return Vmnet_network_ref(_r1), nil
}

// Vmnet_network_create_with_serialization.
//
// It panics if vmnet_network_create_with_serialization is unavailable at run time;
// use [TryVmnet_network_create_with_serialization] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_create_with_serialization(_:_:)
func Vmnet_network_create_with_serialization(network unsafe.Pointer, status *Vmnet_return_t) Vmnet_network_ref {
	result, callErr := TryVmnet_network_create_with_serialization(network, status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_network_get_ipv4_subnetSymbol uintptr
var _vmnet_network_get_ipv4_subnetErr error

// TryVmnet_network_get_ipv4_subnet is like [Vmnet_network_get_ipv4_subnet] but returns an error
// instead of panicking if vmnet_network_get_ipv4_subnet is unavailable at run time.
func TryVmnet_network_get_ipv4_subnet(network Vmnet_network_ref, subnet uintptr, mask uintptr) error {
	if _vmnet_network_get_ipv4_subnetSymbol == 0 {
		return symbolCallError("vmnet_network_get_ipv4_subnet", "26.0", _vmnet_network_get_ipv4_subnetErr)
	}
	appleffi.Call3(_vmnet_network_get_ipv4_subnetSymbol, uintptr(network), subnet, mask)
	return nil
}

// Vmnet_network_get_ipv4_subnet.
//
// It panics if vmnet_network_get_ipv4_subnet is unavailable at run time;
// use [TryVmnet_network_get_ipv4_subnet] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_get_ipv4_subnet(_:_:_:)
func Vmnet_network_get_ipv4_subnet(network Vmnet_network_ref, subnet uintptr, mask uintptr) {
	if callErr := TryVmnet_network_get_ipv4_subnet(network, subnet, mask); callErr != nil {
		panic(callErr)
	}
}

var _vmnet_network_get_ipv6_prefix func(network Vmnet_network_ref, prefix uintptr, prefix_len *byte)
var _vmnet_network_get_ipv6_prefixErr error

// TryVmnet_network_get_ipv6_prefix is like [Vmnet_network_get_ipv6_prefix] but returns an error
// instead of panicking if vmnet_network_get_ipv6_prefix is unavailable at run time.
func TryVmnet_network_get_ipv6_prefix(network Vmnet_network_ref, prefix uintptr, prefix_len []byte) error {
	if _vmnet_network_get_ipv6_prefix == nil {
		return symbolCallError("vmnet_network_get_ipv6_prefix", "26.0", _vmnet_network_get_ipv6_prefixErr)
	}
	_vmnet_network_get_ipv6_prefix(network, prefix, unsafe.SliceData(prefix_len))
	return nil
}

// Vmnet_network_get_ipv6_prefix.
//
// It panics if vmnet_network_get_ipv6_prefix is unavailable at run time;
// use [TryVmnet_network_get_ipv6_prefix] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_network_get_ipv6_prefix(_:_:_:)
func Vmnet_network_get_ipv6_prefix(network Vmnet_network_ref, prefix uintptr, prefix_len []byte) {
	if callErr := TryVmnet_network_get_ipv6_prefix(network, prefix, prefix_len); callErr != nil {
		panic(callErr)
	}
}

var _vmnet_port_forwarding_rule_get_details func(rule unsafe.Pointer, protocol_ *byte, external_port *uint16, internal_address uintptr, internal_port *uint16) Vmnet_return_t
var _vmnet_port_forwarding_rule_get_detailsErr error

// TryVmnet_port_forwarding_rule_get_details is like [Vmnet_port_forwarding_rule_get_details] but returns an error
// instead of panicking if vmnet_port_forwarding_rule_get_details is unavailable at run time.
func TryVmnet_port_forwarding_rule_get_details(rule unsafe.Pointer, protocol_ []byte, external_port *uint16, internal_address uintptr, internal_port *uint16) (Vmnet_return_t, error) {
	if _vmnet_port_forwarding_rule_get_details == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_port_forwarding_rule_get_details", "10.15", _vmnet_port_forwarding_rule_get_detailsErr)
	}
	return _vmnet_port_forwarding_rule_get_details(rule, unsafe.SliceData(protocol_), external_port, internal_address, internal_port), nil
}

// Vmnet_port_forwarding_rule_get_details.
//
// It panics if vmnet_port_forwarding_rule_get_details is unavailable at run time;
// use [TryVmnet_port_forwarding_rule_get_details] to get an error instead.
//
// Introduced in macOS 10.15.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_port_forwarding_rule_get_details(_:_:_:_:_:)
func Vmnet_port_forwarding_rule_get_details(rule unsafe.Pointer, protocol_ []byte, external_port *uint16, internal_address uintptr, internal_port *uint16) Vmnet_return_t {
	result, callErr := TryVmnet_port_forwarding_rule_get_details(rule, protocol_, external_port, internal_address, internal_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_readSymbol uintptr
var _vmnet_readErr error

// TryVmnet_read is like [Vmnet_read] but returns an error
// instead of panicking if vmnet_read is unavailable at run time.
func TryVmnet_read(interface_ Interface_ref, packets uintptr, pktcnt *int32) (Vmnet_return_t, error) {
	if _vmnet_readSymbol == 0 {
		return *new(Vmnet_return_t), symbolCallError("vmnet_read", "10.10", _vmnet_readErr)
	}
	_r1 := appleffi.Call3(_vmnet_readSymbol, uintptr(interface_), packets, uintptr(unsafe.Pointer(pktcnt)))
	return Vmnet_return_t(_r1), nil
}

// Vmnet_read attempts to read a specified number of packets from an interface.
//
// It panics if vmnet_read is unavailable at run time;
// use [TryVmnet_read] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_read(_:_:_:)
func Vmnet_read(interface_ Interface_ref, packets uintptr, pktcnt *int32) Vmnet_return_t {
	result, callErr := TryVmnet_read(interface_, packets, pktcnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_start_interface func(interface_desc unsafe.Pointer, queue uintptr, handler unsafe.Pointer) Interface_ref
var _vmnet_start_interfaceErr error

// TryVmnet_start_interface is like [Vmnet_start_interface] but returns an error
// instead of panicking if vmnet_start_interface is unavailable at run time.
func TryVmnet_start_interface(interface_desc unsafe.Pointer, queue dispatch.Queue, handler Vmnet_start_interface_completion_handler_t) (Interface_ref, error) {
	if _vmnet_start_interface == nil {
		return *new(Interface_ref), symbolCallError("vmnet_start_interface", "10.10", _vmnet_start_interfaceErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Vmnet_return_t, blockArg1 objc.ID) {
		handler(blockArg0, objectivec.ObjectFromID(blockArg1))
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vmnet_start_interface(interface_desc, uintptr(queue.Handle()), _block0), nil
}

// Vmnet_start_interface starts host or shared mode on an interface with a specified configuration.
//
// It panics if vmnet_start_interface is unavailable at run time;
// use [TryVmnet_start_interface] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_start_interface(_:_:_:)
func Vmnet_start_interface(interface_desc unsafe.Pointer, queue dispatch.Queue, handler Vmnet_start_interface_completion_handler_t) Interface_ref {
	result, callErr := TryVmnet_start_interface(interface_desc, queue, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_stop_interface func(interface_ Interface_ref, queue uintptr, handler unsafe.Pointer) Vmnet_return_t
var _vmnet_stop_interfaceErr error

// TryVmnet_stop_interface is like [Vmnet_stop_interface] but returns an error
// instead of panicking if vmnet_stop_interface is unavailable at run time.
func TryVmnet_stop_interface(interface_ Interface_ref, queue dispatch.Queue, handler Vmnet_interface_completion_handler_t) (Vmnet_return_t, error) {
	if _vmnet_stop_interface == nil {
		return *new(Vmnet_return_t), symbolCallError("vmnet_stop_interface", "10.10", _vmnet_stop_interfaceErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 Vmnet_return_t) { handler(blockArg0) })
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _vmnet_stop_interface(interface_, uintptr(queue.Handle()), _block0), nil
}

// Vmnet_stop_interface stops the interface.
//
// It panics if vmnet_stop_interface is unavailable at run time;
// use [TryVmnet_stop_interface] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_stop_interface(_:_:_:)
func Vmnet_stop_interface(interface_ Interface_ref, queue dispatch.Queue, handler Vmnet_interface_completion_handler_t) Vmnet_return_t {
	result, callErr := TryVmnet_stop_interface(interface_, queue, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vmnet_writeSymbol uintptr
var _vmnet_writeErr error

// TryVmnet_write is like [Vmnet_write] but returns an error
// instead of panicking if vmnet_write is unavailable at run time.
func TryVmnet_write(interface_ Interface_ref, packets uintptr, pktcnt *int32) (Vmnet_return_t, error) {
	if _vmnet_writeSymbol == 0 {
		return *new(Vmnet_return_t), symbolCallError("vmnet_write", "10.10", _vmnet_writeErr)
	}
	_r1 := appleffi.Call3(_vmnet_writeSymbol, uintptr(interface_), packets, uintptr(unsafe.Pointer(pktcnt)))
	return Vmnet_return_t(_r1), nil
}

// Vmnet_write attempts to write specified packets to an interface.
//
// It panics if vmnet_write is unavailable at run time;
// use [TryVmnet_write] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/vmnet/vmnet_write(_:_:_:)
func Vmnet_write(interface_ Interface_ref, packets uintptr, pktcnt *int32) Vmnet_return_t {
	result, callErr := TryVmnet_write(interface_, packets, pktcnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_vmnet_copy_shared_interface_listSymbol, &_vmnet_copy_shared_interface_listErr, frameworkHandle, "vmnet_copy_shared_interface_list", "10.15")
	registerFunc(&_vmnet_interface_add_ip_port_forwarding_rule, &_vmnet_interface_add_ip_port_forwarding_ruleErr, frameworkHandle, "vmnet_interface_add_ip_port_forwarding_rule", "11.0")
	registerFunc(&_vmnet_interface_add_port_forwarding_rule, &_vmnet_interface_add_port_forwarding_ruleErr, frameworkHandle, "vmnet_interface_add_port_forwarding_rule", "10.15")
	registerFunc(&_vmnet_interface_get_ip_port_forwarding_rules, &_vmnet_interface_get_ip_port_forwarding_rulesErr, frameworkHandle, "vmnet_interface_get_ip_port_forwarding_rules", "11.0")
	registerFunc(&_vmnet_interface_get_port_forwarding_rules, &_vmnet_interface_get_port_forwarding_rulesErr, frameworkHandle, "vmnet_interface_get_port_forwarding_rules", "10.15")
	registerFunc(&_vmnet_interface_remove_ip_port_forwarding_rule, &_vmnet_interface_remove_ip_port_forwarding_ruleErr, frameworkHandle, "vmnet_interface_remove_ip_port_forwarding_rule", "11.0")
	registerFunc(&_vmnet_interface_remove_port_forwarding_rule, &_vmnet_interface_remove_port_forwarding_ruleErr, frameworkHandle, "vmnet_interface_remove_port_forwarding_rule", "10.15")
	registerFunc(&_vmnet_interface_set_event_callback, &_vmnet_interface_set_event_callbackErr, frameworkHandle, "vmnet_interface_set_event_callback", "10.10")
	registerFunc(&_vmnet_interface_start_with_network, &_vmnet_interface_start_with_networkErr, frameworkHandle, "vmnet_interface_start_with_network", "26.0")
	registerFunc(&_vmnet_ip_port_forwarding_rule_get_details, &_vmnet_ip_port_forwarding_rule_get_detailsErr, frameworkHandle, "vmnet_ip_port_forwarding_rule_get_details", "11.0")
	registerSymbol(&_vmnet_network_configuration_add_dhcp_reservationSymbol, &_vmnet_network_configuration_add_dhcp_reservationErr, frameworkHandle, "vmnet_network_configuration_add_dhcp_reservation", "26.0")
	registerSymbol(&_vmnet_network_configuration_add_port_forwarding_ruleSymbol, &_vmnet_network_configuration_add_port_forwarding_ruleErr, frameworkHandle, "vmnet_network_configuration_add_port_forwarding_rule", "26.0")
	registerSymbol(&_vmnet_network_configuration_createSymbol, &_vmnet_network_configuration_createErr, frameworkHandle, "vmnet_network_configuration_create", "26.0")
	registerSymbol(&_vmnet_network_configuration_disable_dhcpSymbol, &_vmnet_network_configuration_disable_dhcpErr, frameworkHandle, "vmnet_network_configuration_disable_dhcp", "26.0")
	registerSymbol(&_vmnet_network_configuration_disable_dns_proxySymbol, &_vmnet_network_configuration_disable_dns_proxyErr, frameworkHandle, "vmnet_network_configuration_disable_dns_proxy", "26.0")
	registerSymbol(&_vmnet_network_configuration_disable_nat44Symbol, &_vmnet_network_configuration_disable_nat44Err, frameworkHandle, "vmnet_network_configuration_disable_nat44", "26.0")
	registerSymbol(&_vmnet_network_configuration_disable_nat66Symbol, &_vmnet_network_configuration_disable_nat66Err, frameworkHandle, "vmnet_network_configuration_disable_nat66", "26.0")
	registerSymbol(&_vmnet_network_configuration_disable_router_advertisementSymbol, &_vmnet_network_configuration_disable_router_advertisementErr, frameworkHandle, "vmnet_network_configuration_disable_router_advertisement", "26.0")
	registerFunc(&_vmnet_network_configuration_set_external_interface, &_vmnet_network_configuration_set_external_interfaceErr, frameworkHandle, "vmnet_network_configuration_set_external_interface", "26.0")
	registerSymbol(&_vmnet_network_configuration_set_ipv4_subnetSymbol, &_vmnet_network_configuration_set_ipv4_subnetErr, frameworkHandle, "vmnet_network_configuration_set_ipv4_subnet", "26.0")
	registerSymbol(&_vmnet_network_configuration_set_ipv6_prefixSymbol, &_vmnet_network_configuration_set_ipv6_prefixErr, frameworkHandle, "vmnet_network_configuration_set_ipv6_prefix", "26.0")
	registerSymbol(&_vmnet_network_configuration_set_mtuSymbol, &_vmnet_network_configuration_set_mtuErr, frameworkHandle, "vmnet_network_configuration_set_mtu", "26.0")
	registerSymbol(&_vmnet_network_copy_serializationSymbol, &_vmnet_network_copy_serializationErr, frameworkHandle, "vmnet_network_copy_serialization", "26.0")
	registerSymbol(&_vmnet_network_createSymbol, &_vmnet_network_createErr, frameworkHandle, "vmnet_network_create", "26.0")
	registerSymbol(&_vmnet_network_create_with_serializationSymbol, &_vmnet_network_create_with_serializationErr, frameworkHandle, "vmnet_network_create_with_serialization", "26.0")
	registerSymbol(&_vmnet_network_get_ipv4_subnetSymbol, &_vmnet_network_get_ipv4_subnetErr, frameworkHandle, "vmnet_network_get_ipv4_subnet", "26.0")
	registerFunc(&_vmnet_network_get_ipv6_prefix, &_vmnet_network_get_ipv6_prefixErr, frameworkHandle, "vmnet_network_get_ipv6_prefix", "26.0")
	registerFunc(&_vmnet_port_forwarding_rule_get_details, &_vmnet_port_forwarding_rule_get_detailsErr, frameworkHandle, "vmnet_port_forwarding_rule_get_details", "10.15")
	registerSymbol(&_vmnet_readSymbol, &_vmnet_readErr, frameworkHandle, "vmnet_read", "10.10")
	registerFunc(&_vmnet_start_interface, &_vmnet_start_interfaceErr, frameworkHandle, "vmnet_start_interface", "10.10")
	registerFunc(&_vmnet_stop_interface, &_vmnet_stop_interfaceErr, frameworkHandle, "vmnet_stop_interface", "10.10")
	registerSymbol(&_vmnet_writeSymbol, &_vmnet_writeErr, frameworkHandle, "vmnet_write", "10.10")
}
