//go:build darwin

package kernel

import (
	"testing"
	"unsafe"
)

// Check the errors recorded at init. Dlsym alone succeeds even when
// purego rejects the Go signature. Avoid calling stateful APIs here.
func TestFunctionRegistration(t *testing.T) {
	for _, tt := range []struct {
		name  string
		bound bool
		err   error
	}{
		{"MD5Final", _mD5Final != nil, _mD5FinalErr},
		{"clock_alarm", _clock_alarm != nil, _clock_alarmErr},
		{"clock_alarm_reply", _clock_alarm_reply != nil, _clock_alarm_replyErr},
		{"clock_set_time", _clock_set_time != nil, _clock_set_timeErr},
		{"host_create_mach_voucher", _host_create_mach_voucher != nil, _host_create_mach_voucherErr},
		{"host_create_mach_voucher_trap", _host_create_mach_voucher_trap != nil, _host_create_mach_voucher_trapErr},
		{"host_security_create_task_token", _host_security_create_task_token != nil, _host_security_create_task_tokenErr},
		{"host_security_set_task_token", _host_security_set_task_token != nil, _host_security_set_task_tokenErr},
		{"inet_aton", _inet_aton != nil, _inet_atonErr},
		{"mach_voucher_debug_info", _mach_voucher_debug_info != nil, _mach_voucher_debug_infoErr},
		{"mach_voucher_extract_all_attr_recipes", _mach_voucher_extract_all_attr_recipes != nil, _mach_voucher_extract_all_attr_recipesErr},
		{"mach_zone_get_btlog_records", _mach_zone_get_btlog_records != nil, _mach_zone_get_btlog_recordsErr},
		{"mach_zone_info_for_zone", _mach_zone_info_for_zone != nil, _mach_zone_info_for_zoneErr},
		{"mig_strncpy", _mig_strncpy != nil, _mig_strncpyErr},
		{"mig_strncpy_zerofill", _mig_strncpy_zerofill != nil, _mig_strncpy_zerofillErr},
		{"modf", _modf != nil, _modfErr},
		{"modff", _modff != nil, _modffErr},
		{"modfl", _modfl != nil, _modflErr},
		{"nan", _nan != nil, _nanErr},
		{"nanf", _nanf != nil, _nanfErr},
		{"nanl", _nanl != nil, _nanlErr},
		{"os_log_create", _os_log_create != nil, _os_log_createErr},
		{"signal", _signal != nil, _signalErr},
		{"strcasecmp", _strcasecmp != nil, _strcasecmpErr},
		{"strcat", _strcat != nil, _strcatErr},
		{"strchr", _strchr != nil, _strchrErr},
		{"strcmp", _strcmp != nil, _strcmpErr},
		{"strcpy", _strcpy != nil, _strcpyErr},
		{"strlcat", _strlcat != nil, _strlcatErr},
		{"strlcpy", _strlcpy != nil, _strlcpyErr},
		{"strlen", _strlen != nil, _strlenErr},
		{"strncasecmp", _strncasecmp != nil, _strncasecmpErr},
		{"strncat", _strncat != nil, _strncatErr},
		{"strncmp", _strncmp != nil, _strncmpErr},
		{"strncpy", _strncpy != nil, _strncpyErr},
		{"strnlen", _strnlen != nil, _strnlenErr},
		{"strnstr", _strnstr != nil, _strnstrErr},
		{"strsep", _strsep != nil, _strsepErr},
		{"strtol", _strtol != nil, _strtolErr},
		{"strtoq", _strtoq != nil, _strtoqErr},
		{"strtoul", _strtoul != nil, _strtoulErr},
		{"strtouq", _strtouq != nil, _strtouqErr},
		{"sysctlbyname", _sysctlbyname != nil, _sysctlbynameErr},
		{"task_register_dyld_shared_cache_image_info", _task_register_dyld_shared_cache_image_info != nil, _task_register_dyld_shared_cache_image_infoErr},
		{"uuid_clear", _uuid_clear != nil, _uuid_clearErr},
		{"uuid_compare", _uuid_compare != nil, _uuid_compareErr},
		{"uuid_copy", _uuid_copy != nil, _uuid_copyErr},
		{"uuid_generate", _uuid_generate != nil, _uuid_generateErr},
		{"uuid_generate_random", _uuid_generate_random != nil, _uuid_generate_randomErr},
		{"uuid_generate_time", _uuid_generate_time != nil, _uuid_generate_timeErr},
		{"uuid_is_null", _uuid_is_null != nil, _uuid_is_nullErr},
		{"uuid_parse", _uuid_parse != nil, _uuid_parseErr},
		{"uuid_unparse", _uuid_unparse != nil, _uuid_unparseErr},
		{"uuid_unparse_lower", _uuid_unparse_lower != nil, _uuid_unparse_lowerErr},
		{"uuid_unparse_upper", _uuid_unparse_upper != nil, _uuid_unparse_upperErr},
		{"vprintf", _vprintf != nil, _vprintfErr},
		{"vsnprintf", _vsnprintf != nil, _vsnprintfErr},
		{"vsprintf", _vsprintf != nil, _vsprintfErr},
		{"vsscanf", _vsscanf != nil, _vsscanfErr},
	} {
		if err := SymbolError(tt.name); err != nil {
			t.Errorf("%s lookup: %v", tt.name, err)
		} else if !tt.bound || tt.err != nil {
			t.Errorf("%s bound=%t, error=%v", tt.name, tt.bound, tt.err)
		}
	}
}

func TestFunctionBuffers(t *testing.T) {
	var dst [16]byte
	if p, err := TryStrcpy(&dst[0], "abc"); err != nil || p != &dst[0] || string(dst[:4]) != "abc\x00" {
		t.Fatalf("strcpy returned %p, %v and wrote %q", p, err, dst)
	}
	addr := [4]byte{127, 0, 0, 1}
	const afInet = 2
	if p, err := TryInet_ntop(afInet, unsafe.Pointer(&addr), &dst[0], uint32(len(dst))); err != nil || p != &dst[0] || string(dst[:10]) != "127.0.0.1\x00" {
		t.Fatalf("inet_ntop returned %p, %v and wrote %q", p, err, dst)
	}
	if rc, err := TryMemset_s(unsafe.Pointer(&dst), 16, 0, 16); err != nil || rc != 0 || dst != [16]byte{} {
		t.Fatalf("memset_s returned %d, %v and wrote %q", rc, err, dst)
	}
	var integer [1]float64
	if frac, err := TryModf(3.25, integer[:]); err != nil || frac != 0.25 || integer[0] != 3 {
		t.Fatalf("modf returned %v, %v and wrote %v", frac, err, integer[0])
	}
}
