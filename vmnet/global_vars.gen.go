// Code generated from Apple documentation. DO NOT EDIT.

package vmnet

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
)

var (
	// See: https://developer.apple.com/documentation/vmnet/vmnet_allocate_mac_address_key
	vmnet_allocate_mac_address_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_enable_checksum_offload_key
	vmnet_enable_checksum_offload_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_enable_isolation_key
	vmnet_enable_isolation_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_enable_tso_key
	vmnet_enable_tso_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_enable_virtio_header_key-swift.var
	vmnet_enable_virtio_header_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_end_address_key
	vmnet_end_address_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_estimated_packets_available_key
	vmnet_estimated_packets_available_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_host_ip_address_key
	vmnet_host_ip_address_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_host_ipv6_address_key
	vmnet_host_ipv6_address_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_host_subnet_mask_key
	vmnet_host_subnet_mask_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_interface_id_key
	vmnet_interface_id_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_mac_address_key
	vmnet_mac_address_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_max_packet_size_key
	vmnet_max_packet_size_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_mtu_key
	vmnet_mtu_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_nat66_prefix_key
	vmnet_nat66_prefix_key string
	//
	// Deprecated: Deprecated since macOS 11.0.
	//
	// See: https://developer.apple.com/documentation/vmnet/vmnet_nat66_prefix_length_key
	vmnet_nat66_prefix_length_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_network_identifier_key
	vmnet_network_identifier_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_operation_mode_key
	vmnet_operation_mode_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_read_max_packets_key
	vmnet_read_max_packets_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_shared_interface_name_key
	vmnet_shared_interface_name_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_start_address_key
	vmnet_start_address_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_subnet_mask_key
	vmnet_subnet_mask_key string
	// See: https://developer.apple.com/documentation/vmnet/vmnet_write_max_packets_key
	vmnet_write_max_packets_key string
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_allocate_mac_address_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_allocate_mac_address_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_enable_checksum_offload_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_enable_checksum_offload_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_enable_isolation_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_enable_isolation_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_enable_tso_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_enable_tso_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_enable_virtio_header_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_enable_virtio_header_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_end_address_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_end_address_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_estimated_packets_available_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_estimated_packets_available_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_host_ip_address_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_host_ip_address_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_host_ipv6_address_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_host_ipv6_address_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_host_subnet_mask_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_host_subnet_mask_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_interface_id_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_interface_id_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_mac_address_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_mac_address_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_max_packet_size_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_max_packet_size_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_mtu_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_mtu_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_nat66_prefix_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_nat66_prefix_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_nat66_prefix_length_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_nat66_prefix_length_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_network_identifier_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_network_identifier_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_operation_mode_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_operation_mode_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_read_max_packets_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_read_max_packets_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_shared_interface_name_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_shared_interface_name_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_start_address_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_start_address_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_subnet_mask_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_subnet_mask_key = objc.GoString(cstr)
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "vmnet_write_max_packets_key"); err == nil && ptr != 0 {
		if cstr := objc.ValueAt[*byte](ptr); cstr != nil {
			vmnet_write_max_packets_key = objc.GoString(cstr)
		}
	}

}
