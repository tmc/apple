package vmnet

import "testing"

func TestVmnetKeyGlobalsNonEmptyASCII(t *testing.T) {
	keys := []struct {
		name string
		val  string
	}{
		{"vmnet_operation_mode_key", vmnet_operation_mode_key},
		{"vmnet_allocate_mac_address_key", vmnet_allocate_mac_address_key},
		{"vmnet_interface_id_key", vmnet_interface_id_key},
		{"vmnet_mac_address_key", vmnet_mac_address_key},
		{"vmnet_mtu_key", vmnet_mtu_key},
		{"vmnet_start_address_key", vmnet_start_address_key},
		{"vmnet_end_address_key", vmnet_end_address_key},
		{"vmnet_subnet_mask_key", vmnet_subnet_mask_key},
		{"vmnet_shared_interface_name_key", vmnet_shared_interface_name_key},
	}

	seen := make(map[string]string, len(keys))
	for _, k := range keys {
		if k.val == "" {
			t.Errorf("%s is empty, want non-empty C string", k.name)
			continue
		}
		for i := 0; i < len(k.val); i++ {
			if k.val[i] < 0x20 || k.val[i] > 0x7e {
				t.Errorf("%s = %q contains non-printable ASCII byte 0x%02x at index %d", k.name, k.val, k.val[i], i)
				break
			}
		}
		if prev, dup := seen[k.val]; dup {
			t.Errorf("%s and %s resolved to identical string %q", prev, k.name, k.val)
		}
		seen[k.val] = k.name
		t.Logf("%s = %q", k.name, k.val)
	}
}
