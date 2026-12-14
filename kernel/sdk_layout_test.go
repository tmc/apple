//go:build darwin && kernelsdk

package kernel

import (
	"fmt"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// TestSDKLayouts compares manual records and records that need mutually
// incompatible SDK headers. It compiles assertions without running C code.
func TestSDKLayouts(t *testing.T) {
	sdk, err := exec.Command("xcrun", "--sdk", "macosx", "--show-sdk-path").Output()
	if err != nil {
		t.Fatal(err)
	}
	root := strings.TrimSpace(string(sdk))
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x86_64"
	}
	check := func(t *testing.T, headers string, args []string, records ...any) {
		var src strings.Builder
		for _, h := range strings.Fields(headers) {
			fmt.Fprintf(&src, "#include <%s>\n", h)
		}
		for _, rec := range records {
			typ := reflect.TypeOf(rec)
			name := "struct " + strings.ToLower(typ.Name())
			switch rec.(type) {
			case Key, KeyAttribute, IOExternalMethodArguments, IOUserClientMethodArguments:
				name = typ.Name()
			case MachMsgHdr:
				name = "mach_msg_header_t"
			case Mach_msg_body_t, Mach_msg_type_descriptor_t, Mach_msg_port_descriptor_t, Mach_msg_ool_descriptor_t, Mach_msg_trailer_t, Mach_msg_audit_trailer_t:
				name = strings.ToLower(typ.Name())
			case Stat64:
				name = "struct stat"
			}
			fmt.Fprintf(&src, "_Static_assert(sizeof(%s)==%d, \"%s size\");\n", name, typ.Size(), name)
			align := typ.Align()
			// Mach uses four-byte packing. The Go pointer is more strictly aligned.
			if _, ok := rec.(Mach_msg_ool_descriptor_t); ok {
				align = 4
			}
			fmt.Fprintf(&src, "_Static_assert(_Alignof(%s)==%d, \"%s alignment\");\n", name, align, name)
			for i := 0; i < typ.NumField(); i++ {
				f := typ.Field(i)
				if strings.HasPrefix(f.Name, "padding") || f.Name == "_" {
					continue
				}
				field := strings.ToLower(f.Name)
				switch rec.(type) {
				case IOExternalMethodArguments, IOUserClientMethodArguments:
					field = strings.ToLower(f.Name[:1]) + f.Name[1:]
					if strings.HasPrefix(field, "reserved") {
						field = "__" + field
					}
				case MachMsgHdr:
					field = "msgh_" + strings.ReplaceAll(field, "port", "_port")
				case Mach_msg_type_descriptor_t:
					if field == "pad3" {
						continue
					}
				case Mach_msg_port_descriptor_t:
					if field == "pad2" {
						continue
					}
				case Mach_msg_ool_descriptor_t:
					if field == "flags" {
						continue
					}
				case Nextvend:
					if field == "nv_u" {
						field = "nv_U"
					}
				}
				fmt.Fprintf(&src, "_Static_assert(sizeof(((%s*)0)->%s)==%d, \"%s.%s width\");\n", name, field, f.Type.Size(), name, field)
				fmt.Fprintf(&src, "_Static_assert(__builtin_offsetof(%s,%s)==%d, \"%s.%s\");\n", name, field, f.Offset, name, field)
			}
		}
		flags := []string{"clang", "-arch", arch, "-isysroot", root, "-fsyntax-only", "-x", "c"}
		flags = append(flags, args...)
		cmd := exec.Command("xcrun", append(flags, "-")...)
		cmd.Stdin = strings.NewReader(src.String())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%v\n%s", err, out)
		}
	}
	t.Run("public", func(t *testing.T) {
		check(t, "sys/types.h sys/socket.h net/if.h netinet/in.h netinet6/in6_var.h sys/mount.h nfs/nfs.h mach-o/nlist.h mach/message.h sys/stat.h netinet/bootp.h", nil,
			MachMsgHdr{}, Mach_msg_body_t{}, Mach_msg_type_descriptor_t{}, Mach_msg_port_descriptor_t{}, Mach_msg_ool_descriptor_t{}, Mach_msg_trailer_t{}, Mach_msg_audit_trailer_t{}, Stat64{}, Nextvend{}, Nlist{}, In6_aliasreq{}, Nfs_args{}, Nfs_export_args{}, Nfsd_args{})
	})
	kernelFlags := []string{"-DKERNEL", "-I" + root + "/System/Library/Frameworks/Kernel.framework/Headers"}
	t.Run("kernel", func(t *testing.T) {
		check(t, "sys/types.h sys/sysctl.h sys/msg.h sys/imgact.h netinet/in.h netinet/tcp_var.h", kernelFlags,
			Image_params{}, Sysctl_oid{}, Sysctl_oid_list{}, Tcpstat{}, User32_msqid_ds{}, User64_msqid_ds{})
	})
	cxx := append(kernelFlags, "-x", "objective-c++", "-std=c++17")
	t.Run("IOKit", func(t *testing.T) {
		check(t, "Kernel/IOKit/IOUserClient.h", cxx, IOExternalMethodArguments{})
	})
	t.Run("DriverKit", func(t *testing.T) {
		check(t, "Kernel/DriverKit/IOUserClient.h", cxx, IOUserClientMethodArguments{})
	})
	t.Run("HID", func(t *testing.T) {
		check(t, "Kernel/IOKit/hidevent/IOHIDUtility.h", cxx, Key{}, KeyAttribute{})
	})
}
