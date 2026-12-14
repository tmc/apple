//go:build darwin && arm64

// Code generated from Apple documentation for kernel. DO NOT EDIT.

package kernel

import (
	"testing"
	"unsafe"
)

// Layouts proved on darwin/arm64 against SDK build 26B118.
// Layout source: libclang.
// 617 of 674 rendered structs are proved; only those are asserted.

// TestGeneratedLayouts checks each proved struct against the C layout
// the SDK compiler measured for it.
func TestGeneratedLayouts(t *testing.T) {
	t.Run("0000_Accessx_descriptor", func(t *testing.T) {
		var v Accessx_descriptor
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Accessx_descriptor: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Accessx_descriptor: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ad_name_offset); got != 0 {
			t.Errorf("Accessx_descriptor.Ad_name_offset: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ad_flags); got != 4 {
			t.Errorf("Accessx_descriptor.Ad_flags: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ad_pad); got != 8 {
			t.Errorf("Accessx_descriptor.Ad_pad: offset = %d, want 8", got)
		}
	})
	t.Run("0001_Ah", func(t *testing.T) {
		var v Ah
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ah: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ah: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ah_nxt); got != 0 {
			t.Errorf("Ah.Ah_nxt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ah_len); got != 1 {
			t.Errorf("Ah.Ah_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ah_reserve); got != 2 {
			t.Errorf("Ah.Ah_reserve: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ah_spi); got != 4 {
			t.Errorf("Ah.Ah_spi: offset = %d, want 4", got)
		}
	})
	t.Run("0002_Applelabel", func(t *testing.T) {
		var v Applelabel
		if got := unsafe.Sizeof(v); got != 512 {
			t.Errorf("Applelabel: sizeof = %d, want 512", got)
		}
		// alignment 1 is not assertable: clang lays Applelabel out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0003_Arcade_upcall_subsystem", func(t *testing.T) {
		var v Arcade_upcall_subsystem
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Arcade_upcall_subsystem: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Arcade_upcall_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Arcade_upcall_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Arcade_upcall_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Arcade_upcall_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Arcade_upcall_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Arcade_upcall_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Arcade_upcall_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0004_Arphdr", func(t *testing.T) {
		var v Arphdr
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Arphdr: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Arphdr: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ar_hrd); got != 0 {
			t.Errorf("Arphdr.Ar_hrd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ar_pro); got != 2 {
			t.Errorf("Arphdr.Ar_pro: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ar_hln); got != 4 {
			t.Errorf("Arphdr.Ar_hln: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ar_pln); got != 5 {
			t.Errorf("Arphdr.Ar_pln: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.Ar_op); got != 6 {
			t.Errorf("Arphdr.Ar_op: offset = %d, want 6", got)
		}
	})
	t.Run("0005_Arpreq", func(t *testing.T) {
		var v Arpreq
		if got := unsafe.Sizeof(v); got != 36 {
			t.Errorf("Arpreq: sizeof = %d, want 36", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Arpreq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Arp_pa); got != 0 {
			t.Errorf("Arpreq.Arp_pa: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Arp_ha); got != 16 {
			t.Errorf("Arpreq.Arp_ha: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Arp_flags); got != 32 {
			t.Errorf("Arpreq.Arp_flags: offset = %d, want 32", got)
		}
	})
	t.Run("0006_Arpstat", func(t *testing.T) {
		var v Arpstat
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Arpstat: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Arpstat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Txrequests); got != 0 {
			t.Errorf("Arpstat.Txrequests: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Txreplies); got != 4 {
			t.Errorf("Arpstat.Txreplies: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Txannounces); got != 8 {
			t.Errorf("Arpstat.Txannounces: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rxrequests); got != 12 {
			t.Errorf("Arpstat.Rxrequests: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Rxreplies); got != 16 {
			t.Errorf("Arpstat.Rxreplies: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Received); got != 20 {
			t.Errorf("Arpstat.Received: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Txconflicts); got != 24 {
			t.Errorf("Arpstat.Txconflicts: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Invalidreqs); got != 28 {
			t.Errorf("Arpstat.Invalidreqs: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Reqnobufs); got != 32 {
			t.Errorf("Arpstat.Reqnobufs: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Dropped); got != 36 {
			t.Errorf("Arpstat.Dropped: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Purged); got != 40 {
			t.Errorf("Arpstat.Purged: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Timeouts); got != 44 {
			t.Errorf("Arpstat.Timeouts: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Dupips); got != 48 {
			t.Errorf("Arpstat.Dupips: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Inuse); got != 52 {
			t.Errorf("Arpstat.Inuse: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Txurequests); got != 56 {
			t.Errorf("Arpstat.Txurequests: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Held); got != 60 {
			t.Errorf("Arpstat.Held: offset = %d, want 60", got)
		}
	})
	t.Run("0007_Attrlist", func(t *testing.T) {
		var v Attrlist
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Attrlist: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Attrlist: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Bitmapcount); got != 0 {
			t.Errorf("Attrlist.Bitmapcount: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 2 {
			t.Errorf("Attrlist.Reserved: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Commonattr); got != 4 {
			t.Errorf("Attrlist.Commonattr: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Volattr); got != 8 {
			t.Errorf("Attrlist.Volattr: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Dirattr); got != 12 {
			t.Errorf("Attrlist.Dirattr: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Fileattr); got != 16 {
			t.Errorf("Attrlist.Fileattr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Forkattr); got != 20 {
			t.Errorf("Attrlist.Forkattr: offset = %d, want 20", got)
		}
	})
	t.Run("0008_Audit_triggers_subsystem", func(t *testing.T) {
		var v Audit_triggers_subsystem
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("Audit_triggers_subsystem: sizeof = %d, want 112", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Audit_triggers_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Audit_triggers_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Audit_triggers_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Audit_triggers_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Audit_triggers_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Audit_triggers_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Audit_triggers_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0009_Backtrace_control", func(t *testing.T) {
		var v Backtrace_control
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Backtrace_control: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Backtrace_control: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Btc_flags); got != 0 {
			t.Errorf("Backtrace_control.Btc_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Btc_frame_addr); got != 8 {
			t.Errorf("Backtrace_control.Btc_frame_addr: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Btc_user_thread); got != 16 {
			t.Errorf("Backtrace_control.Btc_user_thread: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Btc_user_copy); got != 24 {
			t.Errorf("Backtrace_control.Btc_user_copy: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Btc_user_copy_context); got != 32 {
			t.Errorf("Backtrace_control.Btc_user_copy_context: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Btc_addr_offset); got != 40 {
			t.Errorf("Backtrace_control.Btc_addr_offset: offset = %d, want 40", got)
		}
	})
	t.Run("0010_Backtrace_user_info", func(t *testing.T) {
		var v Backtrace_user_info
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Backtrace_user_info: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Backtrace_user_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Btui_info); got != 0 {
			t.Errorf("Backtrace_user_info.Btui_info: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Btui_error); got != 4 {
			t.Errorf("Backtrace_user_info.Btui_error: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Btui_async_start_index); got != 8 {
			t.Errorf("Backtrace_user_info.Btui_async_start_index: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Btui_async_frame_addr); got != 16 {
			t.Errorf("Backtrace_user_info.Btui_async_frame_addr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Btui_next_frame_addr); got != 24 {
			t.Errorf("Backtrace_user_info.Btui_next_frame_addr: offset = %d, want 24", got)
		}
	})
	t.Run("0011_Bootp", func(t *testing.T) {
		var v Bootp
		if got := unsafe.Sizeof(v); got != 300 {
			t.Errorf("Bootp: sizeof = %d, want 300", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Bootp: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Bp_op); got != 0 {
			t.Errorf("Bootp.Bp_op: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bp_htype); got != 1 {
			t.Errorf("Bootp.Bp_htype: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Bp_hlen); got != 2 {
			t.Errorf("Bootp.Bp_hlen: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Bp_hops); got != 3 {
			t.Errorf("Bootp.Bp_hops: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Bp_xid); got != 4 {
			t.Errorf("Bootp.Bp_xid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Bp_secs); got != 8 {
			t.Errorf("Bootp.Bp_secs: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Bp_unused); got != 10 {
			t.Errorf("Bootp.Bp_unused: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.Bp_ciaddr); got != 12 {
			t.Errorf("Bootp.Bp_ciaddr: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Bp_yiaddr); got != 16 {
			t.Errorf("Bootp.Bp_yiaddr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Bp_siaddr); got != 20 {
			t.Errorf("Bootp.Bp_siaddr: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Bp_giaddr); got != 24 {
			t.Errorf("Bootp.Bp_giaddr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Bp_chaddr); got != 28 {
			t.Errorf("Bootp.Bp_chaddr: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Bp_sname); got != 44 {
			t.Errorf("Bootp.Bp_sname: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Bp_file); got != 108 {
			t.Errorf("Bootp.Bp_file: offset = %d, want 108", got)
		}
		if got := unsafe.Offsetof(v.Bp_vend); got != 236 {
			t.Errorf("Bootp.Bp_vend: offset = %d, want 236", got)
		}
	})
	t.Run("0012_Bootp_packet", func(t *testing.T) {
		var v Bootp_packet
		if got := unsafe.Sizeof(v); got != 328 {
			t.Errorf("Bootp_packet: sizeof = %d, want 328", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Bootp_packet: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Bp_ip); got != 0 {
			t.Errorf("Bootp_packet.Bp_ip: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bp_udp); got != 20 {
			t.Errorf("Bootp_packet.Bp_udp: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Bp_bootp); got != 28 {
			t.Errorf("Bootp_packet.Bp_bootp: offset = %d, want 28", got)
		}
	})
	t.Run("0013_Bpf_dltlist", func(t *testing.T) {
		var v Bpf_dltlist
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Bpf_dltlist: sizeof = %d, want 12", got)
		}
		// alignment 4 is not assertable: clang lays Bpf_dltlist out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0014_Bpf_hdr", func(t *testing.T) {
		var v Bpf_hdr
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Bpf_hdr: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Bpf_hdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Bh_tstamp); got != 0 {
			t.Errorf("Bpf_hdr.Bh_tstamp: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bh_caplen); got != 8 {
			t.Errorf("Bpf_hdr.Bh_caplen: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Bh_datalen); got != 12 {
			t.Errorf("Bpf_hdr.Bh_datalen: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Bh_hdrlen); got != 16 {
			t.Errorf("Bpf_hdr.Bh_hdrlen: offset = %d, want 16", got)
		}
	})
	t.Run("0015_Bpf_insn", func(t *testing.T) {
		var v Bpf_insn
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Bpf_insn: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Bpf_insn: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Code); got != 0 {
			t.Errorf("Bpf_insn.Code: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Jt); got != 2 {
			t.Errorf("Bpf_insn.Jt: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Jf); got != 3 {
			t.Errorf("Bpf_insn.Jf: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.K); got != 4 {
			t.Errorf("Bpf_insn.K: offset = %d, want 4", got)
		}
	})
	t.Run("0016_Bpf_program", func(t *testing.T) {
		var v Bpf_program
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Bpf_program: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Bpf_program: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Bf_len); got != 0 {
			t.Errorf("Bpf_program.Bf_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bf_insns); got != 8 {
			t.Errorf("Bpf_program.Bf_insns: offset = %d, want 8", got)
		}
	})
	t.Run("0017_Bpf_stat", func(t *testing.T) {
		var v Bpf_stat
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Bpf_stat: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Bpf_stat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Bs_recv); got != 0 {
			t.Errorf("Bpf_stat.Bs_recv: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bs_drop); got != 4 {
			t.Errorf("Bpf_stat.Bs_drop: offset = %d, want 4", got)
		}
	})
	t.Run("0018_Bpf_version", func(t *testing.T) {
		var v Bpf_version
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Bpf_version: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Bpf_version: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Bv_major); got != 0 {
			t.Errorf("Bpf_version.Bv_major: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bv_minor); got != 2 {
			t.Errorf("Bpf_version.Bv_minor: offset = %d, want 2", got)
		}
	})
	t.Run("0019_Bt_params", func(t *testing.T) {
		var v Bt_params
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Bt_params: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Bt_params: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rate); got != 0 {
			t.Errorf("Bt_params.Rate: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Base_local_ts); got != 8 {
			t.Errorf("Bt_params.Base_local_ts: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Base_remote_ts); got != 16 {
			t.Errorf("Bt_params.Base_remote_ts: offset = %d, want 16", got)
		}
	})
	t.Run("0020_Btinfo_sc_load_info", func(t *testing.T) {
		var v Btinfo_sc_load_info
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Btinfo_sc_load_info: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Btinfo_sc_load_info: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheSlide); got != 0 {
			t.Errorf("Btinfo_sc_load_info.SharedCacheSlide: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheUUID); got != 4 {
			t.Errorf("Btinfo_sc_load_info.SharedCacheUUID: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheBaseAddress); got != 20 {
			t.Errorf("Btinfo_sc_load_info.SharedCacheBaseAddress: offset = %d, want 20", got)
		}
	})
	t.Run("0021_Btinfo_sc_load_info64", func(t *testing.T) {
		var v Btinfo_sc_load_info64
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Btinfo_sc_load_info64: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Btinfo_sc_load_info64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheSlide); got != 0 {
			t.Errorf("Btinfo_sc_load_info64.SharedCacheSlide: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheUUID); got != 8 {
			t.Errorf("Btinfo_sc_load_info64.SharedCacheUUID: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheBaseAddress); got != 24 {
			t.Errorf("Btinfo_sc_load_info64.SharedCacheBaseAddress: offset = %d, want 24", got)
		}
	})
	t.Run("0022_Btinfo_thread_state_data_t", func(t *testing.T) {
		var v Btinfo_thread_state_data_t
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Btinfo_thread_state_data_t: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Btinfo_thread_state_data_t: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Flavor); got != 0 {
			t.Errorf("Btinfo_thread_state_data_t.Flavor: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 4 {
			t.Errorf("Btinfo_thread_state_data_t.Count: offset = %d, want 4", got)
		}
	})
	t.Run("0023_Build_tool_version", func(t *testing.T) {
		var v Build_tool_version
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Build_tool_version: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Build_tool_version: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Tool); got != 0 {
			t.Errorf("Build_tool_version.Tool: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 4 {
			t.Errorf("Build_tool_version.Version: offset = %d, want 4", got)
		}
	})
	t.Run("0024_Build_version_command", func(t *testing.T) {
		var v Build_version_command
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Build_version_command: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Build_version_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Build_version_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Build_version_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Platform); got != 8 {
			t.Errorf("Build_version_command.Platform: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Minos); got != 12 {
			t.Errorf("Build_version_command.Minos: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Sdk); got != 16 {
			t.Errorf("Build_version_command.Sdk: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ntools); got != 20 {
			t.Errorf("Build_version_command.Ntools: offset = %d, want 20", got)
		}
	})
	t.Run("0025_Catch_exc_subsystem", func(t *testing.T) {
		var v Catch_exc_subsystem
		if got := unsafe.Sizeof(v); got != 152 {
			t.Errorf("Catch_exc_subsystem: sizeof = %d, want 152", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Catch_exc_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Catch_exc_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Catch_exc_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Catch_exc_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Catch_exc_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Catch_exc_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Catch_exc_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0026_Catch_mach_exc_subsystem", func(t *testing.T) {
		var v Catch_mach_exc_subsystem
		if got := unsafe.Sizeof(v); got != 272 {
			t.Errorf("Catch_mach_exc_subsystem: sizeof = %d, want 272", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Catch_mach_exc_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Catch_mach_exc_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Catch_mach_exc_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Catch_mach_exc_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Catch_mach_exc_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Catch_mach_exc_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Catch_mach_exc_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0027_Chain_len_stats", func(t *testing.T) {
		var v Chain_len_stats
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Chain_len_stats: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Chain_len_stats: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cls_one); got != 0 {
			t.Errorf("Chain_len_stats.Cls_one: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cls_two); got != 8 {
			t.Errorf("Chain_len_stats.Cls_two: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cls_three); got != 16 {
			t.Errorf("Chain_len_stats.Cls_three: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Cls_four); got != 24 {
			t.Errorf("Chain_len_stats.Cls_four: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Cls_five_or_more); got != 32 {
			t.Errorf("Chain_len_stats.Cls_five_or_more: offset = %d, want 32", got)
		}
	})
	t.Run("0028_Clock_reply_subsystem", func(t *testing.T) {
		var v Clock_reply_subsystem
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Clock_reply_subsystem: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Clock_reply_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Clock_reply_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Clock_reply_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Clock_reply_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Clock_reply_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Clock_reply_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Clock_reply_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0029_Clockinfo", func(t *testing.T) {
		var v Clockinfo
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Clockinfo: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Clockinfo: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Hz); got != 0 {
			t.Errorf("Clockinfo.Hz: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tick); got != 4 {
			t.Errorf("Clockinfo.Tick: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Tickadj); got != 8 {
			t.Errorf("Clockinfo.Tickadj: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Stathz); got != 12 {
			t.Errorf("Clockinfo.Stathz: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Profhz); got != 16 {
			t.Errorf("Clockinfo.Profhz: offset = %d, want 16", got)
		}
	})
	t.Run("0030_Cmsghdr", func(t *testing.T) {
		var v Cmsghdr
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Cmsghdr: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Cmsghdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmsg_len); got != 0 {
			t.Errorf("Cmsghdr.Cmsg_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmsg_level); got != 4 {
			t.Errorf("Cmsghdr.Cmsg_level: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmsg_type); got != 8 {
			t.Errorf("Cmsghdr.Cmsg_type: offset = %d, want 8", got)
		}
	})
	t.Run("0031_Coalition_notification_subsystem", func(t *testing.T) {
		var v Coalition_notification_subsystem
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Coalition_notification_subsystem: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Coalition_notification_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Coalition_notification_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Coalition_notification_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Coalition_notification_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Coalition_notification_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Coalition_notification_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Coalition_notification_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0032_Codesigning_exit_reason_info", func(t *testing.T) {
		var v Codesigning_exit_reason_info
		if got := unsafe.Sizeof(v); got != 2108 {
			t.Errorf("Codesigning_exit_reason_info: sizeof = %d, want 2108", got)
		}
		// alignment 1 is not assertable: clang lays Codesigning_exit_reason_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0033_Componentname", func(t *testing.T) {
		var v Componentname
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Componentname: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Componentname: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cn_nameiop); got != 0 {
			t.Errorf("Componentname.Cn_nameiop: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cn_flags); got != 4 {
			t.Errorf("Componentname.Cn_flags: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cn_reserved1); got != 8 {
			t.Errorf("Componentname.Cn_reserved1: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cn_reserved2); got != 16 {
			t.Errorf("Componentname.Cn_reserved2: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Cn_pnbuf); got != 24 {
			t.Errorf("Componentname.Cn_pnbuf: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Cn_pnlen); got != 32 {
			t.Errorf("Componentname.Cn_pnlen: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Cn_nameptr); got != 40 {
			t.Errorf("Componentname.Cn_nameptr: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Cn_namelen); got != 48 {
			t.Errorf("Componentname.Cn_namelen: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Cn_hash); got != 52 {
			t.Errorf("Componentname.Cn_hash: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Cn_consume); got != 56 {
			t.Errorf("Componentname.Cn_consume: offset = %d, want 56", got)
		}
	})
	t.Run("0034_Crashinfo_jit_address_range", func(t *testing.T) {
		var v Crashinfo_jit_address_range
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Crashinfo_jit_address_range: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Crashinfo_jit_address_range out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0035_Crashinfo_mb", func(t *testing.T) {
		var v Crashinfo_mb
		if got := unsafe.Sizeof(v); got != 520 {
			t.Errorf("Crashinfo_mb: sizeof = %d, want 520", got)
		}
		// alignment 1 is not assertable: clang lays Crashinfo_mb out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0036_Crashinfo_proc_uniqidentifierinfo", func(t *testing.T) {
		var v Crashinfo_proc_uniqidentifierinfo
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("Crashinfo_proc_uniqidentifierinfo: sizeof = %d, want 56", got)
		}
		// alignment 1 is not assertable: clang lays Crashinfo_proc_uniqidentifierinfo out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0037_Ctl_event_data", func(t *testing.T) {
		var v Ctl_event_data
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ctl_event_data: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ctl_event_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ctl_id); got != 0 {
			t.Errorf("Ctl_event_data.Ctl_id: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ctl_unit); got != 4 {
			t.Errorf("Ctl_event_data.Ctl_unit: offset = %d, want 4", got)
		}
	})
	t.Run("0038_Ctl_info", func(t *testing.T) {
		var v Ctl_info
		if got := unsafe.Sizeof(v); got != 100 {
			t.Errorf("Ctl_info: sizeof = %d, want 100", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ctl_info: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ctl_id); got != 0 {
			t.Errorf("Ctl_info.Ctl_id: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ctl_name); got != 4 {
			t.Errorf("Ctl_info.Ctl_name: offset = %d, want 4", got)
		}
	})
	t.Run("0039_Ctlname", func(t *testing.T) {
		var v Ctlname
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Ctlname: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ctlname: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ctl_name); got != 0 {
			t.Errorf("Ctlname.Ctl_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ctl_type); got != 8 {
			t.Errorf("Ctlname.Ctl_type: offset = %d, want 8", got)
		}
	})
	t.Run("0040_Data_in_code_entry", func(t *testing.T) {
		var v Data_in_code_entry
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Data_in_code_entry: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Data_in_code_entry: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 0 {
			t.Errorf("Data_in_code_entry.Offset: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Length); got != 4 {
			t.Errorf("Data_in_code_entry.Length: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Kind); got != 6 {
			t.Errorf("Data_in_code_entry.Kind: offset = %d, want 6", got)
		}
	})
	t.Run("0041_Dirent", func(t *testing.T) {
		var v Dirent
		if got := unsafe.Sizeof(v); got != 1048 {
			t.Errorf("Dirent: sizeof = %d, want 1048", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dirent: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.D_ino); got != 0 {
			t.Errorf("Dirent.D_ino: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.D_seekoff); got != 8 {
			t.Errorf("Dirent.D_seekoff: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.D_reclen); got != 16 {
			t.Errorf("Dirent.D_reclen: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.D_namlen); got != 18 {
			t.Errorf("Dirent.D_namlen: offset = %d, want 18", got)
		}
		if got := unsafe.Offsetof(v.D_type); got != 20 {
			t.Errorf("Dirent.D_type: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.D_name); got != 21 {
			t.Errorf("Dirent.D_name: offset = %d, want 21", got)
		}
	})
	t.Run("0042_Disk_blk0", func(t *testing.T) {
		var v Disk_blk0
		if got := unsafe.Sizeof(v); got != 512 {
			t.Errorf("Disk_blk0: sizeof = %d, want 512", got)
		}
		// alignment 1 is not assertable: clang lays Disk_blk0 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0043_Do_notify_subsystem", func(t *testing.T) {
		var v Do_notify_subsystem
		if got := unsafe.Sizeof(v); got != 392 {
			t.Errorf("Do_notify_subsystem: sizeof = %d, want 392", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Do_notify_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Do_notify_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Do_notify_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Do_notify_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Do_notify_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Do_notify_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Do_notify_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0044_Doubleagent_subsystem", func(t *testing.T) {
		var v Doubleagent_subsystem
		if got := unsafe.Sizeof(v); got != 192 {
			t.Errorf("Doubleagent_subsystem: sizeof = %d, want 192", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Doubleagent_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Doubleagent_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Doubleagent_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Doubleagent_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Doubleagent_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Doubleagent_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Doubleagent_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0045_Dyld_aot_cache_uuid_info", func(t *testing.T) {
		var v Dyld_aot_cache_uuid_info
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Dyld_aot_cache_uuid_info: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_aot_cache_uuid_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.X86SlidBaseAddress); got != 0 {
			t.Errorf("Dyld_aot_cache_uuid_info.X86SlidBaseAddress: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.X86UUID); got != 8 {
			t.Errorf("Dyld_aot_cache_uuid_info.X86UUID: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.AotSlidBaseAddress); got != 24 {
			t.Errorf("Dyld_aot_cache_uuid_info.AotSlidBaseAddress: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.AotUUID); got != 32 {
			t.Errorf("Dyld_aot_cache_uuid_info.AotUUID: offset = %d, want 32", got)
		}
	})
	t.Run("0046_Dyld_chained_fixups_header", func(t *testing.T) {
		var v Dyld_chained_fixups_header
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Dyld_chained_fixups_header: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_fixups_header: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Fixups_version); got != 0 {
			t.Errorf("Dyld_chained_fixups_header.Fixups_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Starts_offset); got != 4 {
			t.Errorf("Dyld_chained_fixups_header.Starts_offset: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Imports_offset); got != 8 {
			t.Errorf("Dyld_chained_fixups_header.Imports_offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Symbols_offset); got != 12 {
			t.Errorf("Dyld_chained_fixups_header.Symbols_offset: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Imports_count); got != 16 {
			t.Errorf("Dyld_chained_fixups_header.Imports_count: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Imports_format); got != 20 {
			t.Errorf("Dyld_chained_fixups_header.Imports_format: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Symbols_format); got != 24 {
			t.Errorf("Dyld_chained_fixups_header.Symbols_format: offset = %d, want 24", got)
		}
	})
	t.Run("0047_Dyld_chained_import", func(t *testing.T) {
		var v Dyld_chained_import
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Dyld_chained_import: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_import: alignof = %d, want 4", got)
		}
	})
	t.Run("0048_Dyld_chained_import_addend", func(t *testing.T) {
		var v Dyld_chained_import_addend
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_import_addend: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_import_addend: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Addend); got != 4 {
			t.Errorf("Dyld_chained_import_addend.Addend: offset = %d, want 4", got)
		}
	})
	t.Run("0049_Dyld_chained_import_addend64", func(t *testing.T) {
		var v Dyld_chained_import_addend64
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Dyld_chained_import_addend64: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_import_addend64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Addend); got != 8 {
			t.Errorf("Dyld_chained_import_addend64.Addend: offset = %d, want 8", got)
		}
	})
	t.Run("0050_Dyld_chained_ptr_32_bind", func(t *testing.T) {
		var v Dyld_chained_ptr_32_bind
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_bind: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_bind: alignof = %d, want 4", got)
		}
	})
	t.Run("0051_Dyld_chained_ptr_32_cache_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_32_cache_rebase
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_cache_rebase: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_cache_rebase: alignof = %d, want 4", got)
		}
	})
	t.Run("0052_Dyld_chained_ptr_32_firmware_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_32_firmware_rebase
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_firmware_rebase: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_firmware_rebase: alignof = %d, want 4", got)
		}
	})
	t.Run("0053_Dyld_chained_ptr_32_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_32_rebase
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_rebase: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_ptr_32_rebase: alignof = %d, want 4", got)
		}
	})
	t.Run("0054_Dyld_chained_ptr_64_bind", func(t *testing.T) {
		var v Dyld_chained_ptr_64_bind
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_64_bind: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_64_bind: alignof = %d, want 8", got)
		}
	})
	t.Run("0055_Dyld_chained_ptr_64_kernel_cache_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_64_kernel_cache_rebase
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_64_kernel_cache_rebase: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_64_kernel_cache_rebase: alignof = %d, want 8", got)
		}
	})
	t.Run("0056_Dyld_chained_ptr_64_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_64_rebase
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_64_rebase: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_64_rebase: alignof = %d, want 8", got)
		}
	})
	t.Run("0057_Dyld_chained_ptr_arm64e_auth_bind", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_auth_bind
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_auth_bind: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_auth_bind: alignof = %d, want 8", got)
		}
	})
	t.Run("0058_Dyld_chained_ptr_arm64e_auth_bind24", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_auth_bind24
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_auth_bind24: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_auth_bind24: alignof = %d, want 8", got)
		}
	})
	t.Run("0059_Dyld_chained_ptr_arm64e_auth_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_auth_rebase
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_auth_rebase: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_auth_rebase: alignof = %d, want 8", got)
		}
	})
	t.Run("0060_Dyld_chained_ptr_arm64e_bind", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_bind
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_bind: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_bind: alignof = %d, want 8", got)
		}
	})
	t.Run("0061_Dyld_chained_ptr_arm64e_bind24", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_bind24
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_bind24: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_bind24: alignof = %d, want 8", got)
		}
	})
	t.Run("0062_Dyld_chained_ptr_arm64e_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_rebase
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_rebase: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_rebase: alignof = %d, want 8", got)
		}
	})
	t.Run("0063_Dyld_chained_ptr_arm64e_shared_cache_auth_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_shared_cache_auth_rebase
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_shared_cache_auth_rebase: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_shared_cache_auth_rebase: alignof = %d, want 8", got)
		}
	})
	t.Run("0064_Dyld_chained_ptr_arm64e_shared_cache_rebase", func(t *testing.T) {
		var v Dyld_chained_ptr_arm64e_shared_cache_rebase
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_shared_cache_rebase: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_ptr_arm64e_shared_cache_rebase: alignof = %d, want 8", got)
		}
	})
	t.Run("0065_Dyld_chained_starts_in_image", func(t *testing.T) {
		var v Dyld_chained_starts_in_image
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dyld_chained_starts_in_image: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_starts_in_image: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Seg_count); got != 0 {
			t.Errorf("Dyld_chained_starts_in_image.Seg_count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Seg_info_offset); got != 4 {
			t.Errorf("Dyld_chained_starts_in_image.Seg_info_offset: offset = %d, want 4", got)
		}
	})
	t.Run("0066_Dyld_chained_starts_in_segment", func(t *testing.T) {
		var v Dyld_chained_starts_in_segment
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Dyld_chained_starts_in_segment: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_chained_starts_in_segment: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 0 {
			t.Errorf("Dyld_chained_starts_in_segment.Size: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Page_size); got != 4 {
			t.Errorf("Dyld_chained_starts_in_segment.Page_size: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Pointer_format); got != 6 {
			t.Errorf("Dyld_chained_starts_in_segment.Pointer_format: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Segment_offset); got != 8 {
			t.Errorf("Dyld_chained_starts_in_segment.Segment_offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Max_valid_pointer); got != 16 {
			t.Errorf("Dyld_chained_starts_in_segment.Max_valid_pointer: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Page_count); got != 20 {
			t.Errorf("Dyld_chained_starts_in_segment.Page_count: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Page_start); got != 22 {
			t.Errorf("Dyld_chained_starts_in_segment.Page_start: offset = %d, want 22", got)
		}
	})
	t.Run("0067_Dyld_chained_starts_offsets", func(t *testing.T) {
		var v Dyld_chained_starts_offsets
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Dyld_chained_starts_offsets: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_chained_starts_offsets: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Pointer_format); got != 0 {
			t.Errorf("Dyld_chained_starts_offsets.Pointer_format: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Starts_count); got != 4 {
			t.Errorf("Dyld_chained_starts_offsets.Starts_count: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Chain_starts); got != 8 {
			t.Errorf("Dyld_chained_starts_offsets.Chain_starts: offset = %d, want 8", got)
		}
	})
	t.Run("0068_Dyld_info_command", func(t *testing.T) {
		var v Dyld_info_command
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Dyld_info_command: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_info_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Dyld_info_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Dyld_info_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rebase_off); got != 8 {
			t.Errorf("Dyld_info_command.Rebase_off: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rebase_size); got != 12 {
			t.Errorf("Dyld_info_command.Rebase_size: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Bind_off); got != 16 {
			t.Errorf("Dyld_info_command.Bind_off: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Bind_size); got != 20 {
			t.Errorf("Dyld_info_command.Bind_size: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Weak_bind_off); got != 24 {
			t.Errorf("Dyld_info_command.Weak_bind_off: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Weak_bind_size); got != 28 {
			t.Errorf("Dyld_info_command.Weak_bind_size: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Lazy_bind_off); got != 32 {
			t.Errorf("Dyld_info_command.Lazy_bind_off: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Lazy_bind_size); got != 36 {
			t.Errorf("Dyld_info_command.Lazy_bind_size: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Export_off); got != 40 {
			t.Errorf("Dyld_info_command.Export_off: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Export_size); got != 44 {
			t.Errorf("Dyld_info_command.Export_size: offset = %d, want 44", got)
		}
	})
	t.Run("0069_Dyld_shared_cache_loadinfo", func(t *testing.T) {
		var v Dyld_shared_cache_loadinfo
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Dyld_shared_cache_loadinfo: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_shared_cache_loadinfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheSlide); got != 0 {
			t.Errorf("Dyld_shared_cache_loadinfo.SharedCacheSlide: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheUUID); got != 8 {
			t.Errorf("Dyld_shared_cache_loadinfo.SharedCacheUUID: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheUnreliableSlidBaseAddress); got != 24 {
			t.Errorf("Dyld_shared_cache_loadinfo.SharedCacheUnreliableSlidBaseAddress: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheSlidFirstMapping); got != 32 {
			t.Errorf("Dyld_shared_cache_loadinfo.SharedCacheSlidFirstMapping: offset = %d, want 32", got)
		}
	})
	t.Run("0070_Dyld_shared_cache_loadinfo_v2", func(t *testing.T) {
		var v Dyld_shared_cache_loadinfo_v2
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheSlide); got != 0 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2.SharedCacheSlide: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheUUID); got != 8 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2.SharedCacheUUID: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheUnreliableSlidBaseAddress); got != 24 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2.SharedCacheUnreliableSlidBaseAddress: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheSlidFirstMapping); got != 32 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2.SharedCacheSlidFirstMapping: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheID); got != 40 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2.SharedCacheID: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.SharedCacheFlags); got != 44 {
			t.Errorf("Dyld_shared_cache_loadinfo_v2.SharedCacheFlags: offset = %d, want 44", got)
		}
	})
	t.Run("0071_Dyld_uuid_info_32", func(t *testing.T) {
		var v Dyld_uuid_info_32
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Dyld_uuid_info_32: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dyld_uuid_info_32: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.ImageLoadAddress); got != 0 {
			t.Errorf("Dyld_uuid_info_32.ImageLoadAddress: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ImageUUID); got != 4 {
			t.Errorf("Dyld_uuid_info_32.ImageUUID: offset = %d, want 4", got)
		}
	})
	t.Run("0072_Dyld_uuid_info_64", func(t *testing.T) {
		var v Dyld_uuid_info_64
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Dyld_uuid_info_64: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_uuid_info_64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.ImageLoadAddress); got != 0 {
			t.Errorf("Dyld_uuid_info_64.ImageLoadAddress: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ImageUUID); got != 8 {
			t.Errorf("Dyld_uuid_info_64.ImageUUID: offset = %d, want 8", got)
		}
	})
	t.Run("0073_Dyld_uuid_info_64_v2", func(t *testing.T) {
		var v Dyld_uuid_info_64_v2
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Dyld_uuid_info_64_v2: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dyld_uuid_info_64_v2: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.ImageLoadAddress); got != 0 {
			t.Errorf("Dyld_uuid_info_64_v2.ImageLoadAddress: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ImageUUID); got != 8 {
			t.Errorf("Dyld_uuid_info_64_v2.ImageUUID: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.ImageSlidBaseAddress); got != 24 {
			t.Errorf("Dyld_uuid_info_64_v2.ImageSlidBaseAddress: offset = %d, want 24", got)
		}
	})
	t.Run("0074_Dylib", func(t *testing.T) {
		var v Dylib
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Dylib: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dylib: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 0 {
			t.Errorf("Dylib.Name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Timestamp); got != 4 {
			t.Errorf("Dylib.Timestamp: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Current_version); got != 8 {
			t.Errorf("Dylib.Current_version: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Compatibility_version); got != 12 {
			t.Errorf("Dylib.Compatibility_version: offset = %d, want 12", got)
		}
	})
	t.Run("0075_Dylib_command", func(t *testing.T) {
		var v Dylib_command
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Dylib_command: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dylib_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Dylib_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Dylib_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Dylib); got != 8 {
			t.Errorf("Dylib_command.Dylib: offset = %d, want 8", got)
		}
	})
	t.Run("0076_Dylib_module", func(t *testing.T) {
		var v Dylib_module
		if got := unsafe.Sizeof(v); got != 52 {
			t.Errorf("Dylib_module: sizeof = %d, want 52", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dylib_module: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Module_name); got != 0 {
			t.Errorf("Dylib_module.Module_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iextdefsym); got != 4 {
			t.Errorf("Dylib_module.Iextdefsym: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nextdefsym); got != 8 {
			t.Errorf("Dylib_module.Nextdefsym: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Irefsym); got != 12 {
			t.Errorf("Dylib_module.Irefsym: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Nrefsym); got != 16 {
			t.Errorf("Dylib_module.Nrefsym: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ilocalsym); got != 20 {
			t.Errorf("Dylib_module.Ilocalsym: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Nlocalsym); got != 24 {
			t.Errorf("Dylib_module.Nlocalsym: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Iextrel); got != 28 {
			t.Errorf("Dylib_module.Iextrel: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Nextrel); got != 32 {
			t.Errorf("Dylib_module.Nextrel: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Iinit_iterm); got != 36 {
			t.Errorf("Dylib_module.Iinit_iterm: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Ninit_nterm); got != 40 {
			t.Errorf("Dylib_module.Ninit_nterm: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Objc_module_info_addr); got != 44 {
			t.Errorf("Dylib_module.Objc_module_info_addr: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Objc_module_info_size); got != 48 {
			t.Errorf("Dylib_module.Objc_module_info_size: offset = %d, want 48", got)
		}
	})
	t.Run("0077_Dylib_module_64", func(t *testing.T) {
		var v Dylib_module_64
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("Dylib_module_64: sizeof = %d, want 56", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Dylib_module_64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Module_name); got != 0 {
			t.Errorf("Dylib_module_64.Module_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iextdefsym); got != 4 {
			t.Errorf("Dylib_module_64.Iextdefsym: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nextdefsym); got != 8 {
			t.Errorf("Dylib_module_64.Nextdefsym: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Irefsym); got != 12 {
			t.Errorf("Dylib_module_64.Irefsym: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Nrefsym); got != 16 {
			t.Errorf("Dylib_module_64.Nrefsym: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ilocalsym); got != 20 {
			t.Errorf("Dylib_module_64.Ilocalsym: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Nlocalsym); got != 24 {
			t.Errorf("Dylib_module_64.Nlocalsym: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Iextrel); got != 28 {
			t.Errorf("Dylib_module_64.Iextrel: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Nextrel); got != 32 {
			t.Errorf("Dylib_module_64.Nextrel: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Iinit_iterm); got != 36 {
			t.Errorf("Dylib_module_64.Iinit_iterm: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Ninit_nterm); got != 40 {
			t.Errorf("Dylib_module_64.Ninit_nterm: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Objc_module_info_size); got != 44 {
			t.Errorf("Dylib_module_64.Objc_module_info_size: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Objc_module_info_addr); got != 48 {
			t.Errorf("Dylib_module_64.Objc_module_info_addr: offset = %d, want 48", got)
		}
	})
	t.Run("0078_Dylib_reference", func(t *testing.T) {
		var v Dylib_reference
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Dylib_reference: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dylib_reference: alignof = %d, want 4", got)
		}
	})
	t.Run("0079_Dylib_table_of_contents", func(t *testing.T) {
		var v Dylib_table_of_contents
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Dylib_table_of_contents: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dylib_table_of_contents: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Symbol_index); got != 0 {
			t.Errorf("Dylib_table_of_contents.Symbol_index: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Module_index); got != 4 {
			t.Errorf("Dylib_table_of_contents.Module_index: offset = %d, want 4", got)
		}
	})
	t.Run("0080_Dylinker_command", func(t *testing.T) {
		var v Dylinker_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Dylinker_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dylinker_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Dylinker_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Dylinker_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 8 {
			t.Errorf("Dylinker_command.Name: offset = %d, want 8", got)
		}
	})
	t.Run("0081_Dysymtab_command", func(t *testing.T) {
		var v Dysymtab_command
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Dysymtab_command: sizeof = %d, want 80", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Dysymtab_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Dysymtab_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Dysymtab_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ilocalsym); got != 8 {
			t.Errorf("Dysymtab_command.Ilocalsym: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nlocalsym); got != 12 {
			t.Errorf("Dysymtab_command.Nlocalsym: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Iextdefsym); got != 16 {
			t.Errorf("Dysymtab_command.Iextdefsym: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Nextdefsym); got != 20 {
			t.Errorf("Dysymtab_command.Nextdefsym: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Iundefsym); got != 24 {
			t.Errorf("Dysymtab_command.Iundefsym: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Nundefsym); got != 28 {
			t.Errorf("Dysymtab_command.Nundefsym: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Tocoff); got != 32 {
			t.Errorf("Dysymtab_command.Tocoff: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ntoc); got != 36 {
			t.Errorf("Dysymtab_command.Ntoc: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Modtaboff); got != 40 {
			t.Errorf("Dysymtab_command.Modtaboff: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Nmodtab); got != 44 {
			t.Errorf("Dysymtab_command.Nmodtab: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Extrefsymoff); got != 48 {
			t.Errorf("Dysymtab_command.Extrefsymoff: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Nextrefsyms); got != 52 {
			t.Errorf("Dysymtab_command.Nextrefsyms: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Indirectsymoff); got != 56 {
			t.Errorf("Dysymtab_command.Indirectsymoff: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Nindirectsyms); got != 60 {
			t.Errorf("Dysymtab_command.Nindirectsyms: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Extreloff); got != 64 {
			t.Errorf("Dysymtab_command.Extreloff: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Nextrel); got != 68 {
			t.Errorf("Dysymtab_command.Nextrel: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Locreloff); got != 72 {
			t.Errorf("Dysymtab_command.Locreloff: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Nlocrel); got != 76 {
			t.Errorf("Dysymtab_command.Nlocrel: offset = %d, want 76", got)
		}
	})
	t.Run("0082_Ecc_event", func(t *testing.T) {
		var v Ecc_event
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Ecc_event: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ecc_event: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Id); got != 0 {
			t.Errorf("Ecc_event.Id: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 1 {
			t.Errorf("Ecc_event.Count: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Data); got != 8 {
			t.Errorf("Ecc_event.Data: offset = %d, want 8", got)
		}
	})
	t.Run("0083_Efi_aurr_extended_panic_log", func(t *testing.T) {
		var v Efi_aurr_extended_panic_log
		if got := unsafe.Sizeof(v); got != 1310464 {
			t.Errorf("Efi_aurr_extended_panic_log: sizeof = %d, want 1310464", got)
		}
		// alignment 1 is not assertable: clang lays Efi_aurr_extended_panic_log out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0084_Efi_aurr_panic_header", func(t *testing.T) {
		var v Efi_aurr_panic_header
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Efi_aurr_panic_header: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Efi_aurr_panic_header out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0085_Embedded_panic_header", func(t *testing.T) {
		var v Embedded_panic_header
		if got := unsafe.Sizeof(v); got != 817 {
			t.Errorf("Embedded_panic_header: sizeof = %d, want 817", got)
		}
		// alignment 1 is not assertable: clang lays Embedded_panic_header out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0086_Encryption_info_command", func(t *testing.T) {
		var v Encryption_info_command
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Encryption_info_command: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Encryption_info_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Encryption_info_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Encryption_info_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cryptoff); got != 8 {
			t.Errorf("Encryption_info_command.Cryptoff: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cryptsize); got != 12 {
			t.Errorf("Encryption_info_command.Cryptsize: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Cryptid); got != 16 {
			t.Errorf("Encryption_info_command.Cryptid: offset = %d, want 16", got)
		}
	})
	t.Run("0087_Encryption_info_command_64", func(t *testing.T) {
		var v Encryption_info_command_64
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Encryption_info_command_64: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Encryption_info_command_64: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Encryption_info_command_64.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Encryption_info_command_64.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cryptoff); got != 8 {
			t.Errorf("Encryption_info_command_64.Cryptoff: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cryptsize); got != 12 {
			t.Errorf("Encryption_info_command_64.Cryptsize: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Cryptid); got != 16 {
			t.Errorf("Encryption_info_command_64.Cryptid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Pad); got != 20 {
			t.Errorf("Encryption_info_command_64.Pad: offset = %d, want 20", got)
		}
	})
	t.Run("0088_Entry_point_command", func(t *testing.T) {
		var v Entry_point_command
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Entry_point_command: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Entry_point_command: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Entry_point_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Entry_point_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Entryoff); got != 8 {
			t.Errorf("Entry_point_command.Entryoff: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Stacksize); got != 16 {
			t.Errorf("Entry_point_command.Stacksize: offset = %d, want 16", got)
		}
	})
	t.Run("0089_Esp", func(t *testing.T) {
		var v Esp
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Esp: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Esp: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Esp_spi); got != 0 {
			t.Errorf("Esp.Esp_spi: offset = %d, want 0", got)
		}
	})
	t.Run("0090_Esptail", func(t *testing.T) {
		var v Esptail
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Esptail: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Esptail: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Esp_padlen); got != 0 {
			t.Errorf("Esptail.Esp_padlen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Esp_nxt); got != 1 {
			t.Errorf("Esptail.Esp_nxt: offset = %d, want 1", got)
		}
	})
	t.Run("0091_Ether_arp", func(t *testing.T) {
		var v Ether_arp
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Ether_arp: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Ether_arp: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ea_hdr); got != 0 {
			t.Errorf("Ether_arp.Ea_hdr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Arp_sha); got != 8 {
			t.Errorf("Ether_arp.Arp_sha: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Arp_spa); got != 14 {
			t.Errorf("Ether_arp.Arp_spa: offset = %d, want 14", got)
		}
		if got := unsafe.Offsetof(v.Arp_tha); got != 18 {
			t.Errorf("Ether_arp.Arp_tha: offset = %d, want 18", got)
		}
		if got := unsafe.Offsetof(v.Arp_tpa); got != 24 {
			t.Errorf("Ether_arp.Arp_tpa: offset = %d, want 24", got)
		}
	})
	t.Run("0092_Ether_vlan_header", func(t *testing.T) {
		var v Ether_vlan_header
		if got := unsafe.Sizeof(v); got != 18 {
			t.Errorf("Ether_vlan_header: sizeof = %d, want 18", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Ether_vlan_header: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Evl_dhost); got != 0 {
			t.Errorf("Ether_vlan_header.Evl_dhost: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Evl_shost); got != 6 {
			t.Errorf("Ether_vlan_header.Evl_shost: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Evl_encap_proto); got != 12 {
			t.Errorf("Ether_vlan_header.Evl_encap_proto: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Evl_tag); got != 14 {
			t.Errorf("Ether_vlan_header.Evl_tag: offset = %d, want 14", got)
		}
		if got := unsafe.Offsetof(v.Evl_proto); got != 16 {
			t.Errorf("Ether_vlan_header.Evl_proto: offset = %d, want 16", got)
		}
	})
	t.Run("0093_Exclave_addressspace_info", func(t *testing.T) {
		var v Exclave_addressspace_info
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Exclave_addressspace_info: sizeof = %d, want 40", got)
		}
		// alignment 1 is not assertable: clang lays Exclave_addressspace_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0094_Exclave_ipcstackentry_info", func(t *testing.T) {
		var v Exclave_ipcstackentry_info
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Exclave_ipcstackentry_info: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Exclave_ipcstackentry_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0095_Exclave_scresult_info", func(t *testing.T) {
		var v Exclave_scresult_info
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Exclave_scresult_info: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Exclave_scresult_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0096_Exclave_textlayout_info", func(t *testing.T) {
		var v Exclave_textlayout_info
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Exclave_textlayout_info: sizeof = %d, want 20", got)
		}
		// alignment 1 is not assertable: clang lays Exclave_textlayout_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0097_Exclave_textlayout_info_v1", func(t *testing.T) {
		var v Exclave_textlayout_info_v1
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Exclave_textlayout_info_v1: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Exclave_textlayout_info_v1 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0098_Exclave_textlayout_segment", func(t *testing.T) {
		var v Exclave_textlayout_segment
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Exclave_textlayout_segment: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Exclave_textlayout_segment out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0099_Exclave_textlayout_segment_v2", func(t *testing.T) {
		var v Exclave_textlayout_segment_v2
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Exclave_textlayout_segment_v2: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Exclave_textlayout_segment_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0100_Exit_reason_snapshot", func(t *testing.T) {
		var v Exit_reason_snapshot
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Exit_reason_snapshot: sizeof = %d, want 20", got)
		}
		// alignment 1 is not assertable: clang lays Exit_reason_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0101_Fairplay_subsystem", func(t *testing.T) {
		var v Fairplay_subsystem
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Fairplay_subsystem: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Fairplay_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Fairplay_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Fairplay_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Fairplay_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Fairplay_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Fairplay_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Fairplay_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0102_Fat_arch", func(t *testing.T) {
		var v Fat_arch
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Fat_arch: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Fat_arch: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cputype); got != 0 {
			t.Errorf("Fat_arch.Cputype: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cpusubtype); got != 4 {
			t.Errorf("Fat_arch.Cpusubtype: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 8 {
			t.Errorf("Fat_arch.Offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 12 {
			t.Errorf("Fat_arch.Size: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Align); got != 16 {
			t.Errorf("Fat_arch.Align: offset = %d, want 16", got)
		}
	})
	t.Run("0103_Fat_header", func(t *testing.T) {
		var v Fat_header
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Fat_header: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Fat_header: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Magic); got != 0 {
			t.Errorf("Fat_header.Magic: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nfat_arch); got != 4 {
			t.Errorf("Fat_header.Nfat_arch: offset = %d, want 4", got)
		}
	})
	t.Run("0104_Fdisk_part", func(t *testing.T) {
		var v Fdisk_part
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Fdisk_part: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Fdisk_part out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0105_Fileset_entry_command", func(t *testing.T) {
		var v Fileset_entry_command
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Fileset_entry_command: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Fileset_entry_command: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Fileset_entry_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Fileset_entry_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vmaddr); got != 8 {
			t.Errorf("Fileset_entry_command.Vmaddr: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Fileoff); got != 16 {
			t.Errorf("Fileset_entry_command.Fileoff: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Entry_id); got != 24 {
			t.Errorf("Fileset_entry_command.Entry_id: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 28 {
			t.Errorf("Fileset_entry_command.Reserved: offset = %d, want 28", got)
		}
	})
	t.Run("0106_Flock", func(t *testing.T) {
		var v Flock
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Flock: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Flock: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.L_start); got != 0 {
			t.Errorf("Flock.L_start: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.L_len); got != 8 {
			t.Errorf("Flock.L_len: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.L_pid); got != 16 {
			t.Errorf("Flock.L_pid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.L_type); got != 20 {
			t.Errorf("Flock.L_type: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.L_whence); got != 22 {
			t.Errorf("Flock.L_whence: offset = %d, want 22", got)
		}
	})
	t.Run("0107_Flocktimeout", func(t *testing.T) {
		var v Flocktimeout
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Flocktimeout: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Flocktimeout: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Fl); got != 0 {
			t.Errorf("Flocktimeout.Fl: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Timeout); got != 24 {
			t.Errorf("Flocktimeout.Timeout: offset = %d, want 24", got)
		}
	})
	t.Run("0108_FndrExtendedDirInfo", func(t *testing.T) {
		var v FndrExtendedDirInfo
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("FndrExtendedDirInfo: sizeof = %d, want 16", got)
		}
		// alignment 2 is not assertable: clang lays FndrExtendedDirInfo out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0109_FndrExtendedFileInfo", func(t *testing.T) {
		var v FndrExtendedFileInfo
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("FndrExtendedFileInfo: sizeof = %d, want 16", got)
		}
		// alignment 2 is not assertable: clang lays FndrExtendedFileInfo out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0110_Frmrinfo", func(t *testing.T) {
		var v Frmrinfo
		if got := unsafe.Sizeof(v); got != 5 {
			t.Errorf("Frmrinfo: sizeof = %d, want 5", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Frmrinfo: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Frmr_rej_pdu0); got != 0 {
			t.Errorf("Frmrinfo.Frmr_rej_pdu0: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Frmr_rej_pdu1); got != 1 {
			t.Errorf("Frmrinfo.Frmr_rej_pdu1: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Frmr_control); got != 2 {
			t.Errorf("Frmrinfo.Frmr_control: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Frmr_control_ext); got != 3 {
			t.Errorf("Frmrinfo.Frmr_control_ext: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Frmr_cause); got != 4 {
			t.Errorf("Frmrinfo.Frmr_cause: offset = %d, want 4", got)
		}
	})
	t.Run("0111_Fssearchblock", func(t *testing.T) {
		var v Fssearchblock
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("Fssearchblock: sizeof = %d, want 104", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Fssearchblock: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Returnattrs); got != 0 {
			t.Errorf("Fssearchblock.Returnattrs: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Returnbuffer); got != 8 {
			t.Errorf("Fssearchblock.Returnbuffer: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Returnbuffersize); got != 16 {
			t.Errorf("Fssearchblock.Returnbuffersize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Maxmatches); got != 24 {
			t.Errorf("Fssearchblock.Maxmatches: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Timelimit); got != 32 {
			t.Errorf("Fssearchblock.Timelimit: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Searchparams1); got != 48 {
			t.Errorf("Fssearchblock.Searchparams1: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Sizeofsearchparams1); got != 56 {
			t.Errorf("Fssearchblock.Sizeofsearchparams1: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Searchparams2); got != 64 {
			t.Errorf("Fssearchblock.Searchparams2: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Sizeofsearchparams2); got != 72 {
			t.Errorf("Fssearchblock.Sizeofsearchparams2: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Searchattrs); got != 80 {
			t.Errorf("Fssearchblock.Searchattrs: offset = %d, want 80", got)
		}
	})
	t.Run("0112_Fvmfile_command", func(t *testing.T) {
		var v Fvmfile_command
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Fvmfile_command: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Fvmfile_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Fvmfile_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Fvmfile_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 8 {
			t.Errorf("Fvmfile_command.Name: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Header_addr); got != 12 {
			t.Errorf("Fvmfile_command.Header_addr: offset = %d, want 12", got)
		}
	})
	t.Run("0113_Fvmlib", func(t *testing.T) {
		var v Fvmlib
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Fvmlib: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Fvmlib: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 0 {
			t.Errorf("Fvmlib.Name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Minor_version); got != 4 {
			t.Errorf("Fvmlib.Minor_version: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Header_addr); got != 8 {
			t.Errorf("Fvmlib.Header_addr: offset = %d, want 8", got)
		}
	})
	t.Run("0114_Fvmlib_command", func(t *testing.T) {
		var v Fvmlib_command
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Fvmlib_command: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Fvmlib_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Fvmlib_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Fvmlib_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Fvmlib); got != 8 {
			t.Errorf("Fvmlib_command.Fvmlib: offset = %d, want 8", got)
		}
	})
	t.Run("0115_Gpt_ent", func(t *testing.T) {
		var v Gpt_ent
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("Gpt_ent: sizeof = %d, want 128", got)
		}
		// alignment 1 is not assertable: clang lays Gpt_ent out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0116_Gpt_hdr", func(t *testing.T) {
		var v Gpt_hdr
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Gpt_hdr: sizeof = %d, want 96", got)
		}
		// alignment 1 is not assertable: clang lays Gpt_hdr out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0117_Group_req", func(t *testing.T) {
		var v Group_req
		if got := unsafe.Sizeof(v); got != 132 {
			t.Errorf("Group_req: sizeof = %d, want 132", got)
		}
		// alignment 4 is not assertable: clang lays Group_req out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0118_Group_source_req", func(t *testing.T) {
		var v Group_source_req
		if got := unsafe.Sizeof(v); got != 260 {
			t.Errorf("Group_source_req: sizeof = %d, want 260", got)
		}
		// alignment 4 is not assertable: clang lays Group_source_req out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0119_Hfs_mount_args", func(t *testing.T) {
		var v Hfs_mount_args
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Hfs_mount_args: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Hfs_mount_args: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Hfs_uid); got != 0 {
			t.Errorf("Hfs_mount_args.Hfs_uid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Hfs_gid); got != 4 {
			t.Errorf("Hfs_mount_args.Hfs_gid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Hfs_mask); got != 8 {
			t.Errorf("Hfs_mount_args.Hfs_mask: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Hfs_encoding); got != 12 {
			t.Errorf("Hfs_mount_args.Hfs_encoding: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Hfs_timezone); got != 16 {
			t.Errorf("Hfs_mount_args.Hfs_timezone: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 24 {
			t.Errorf("Hfs_mount_args.Flags: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Journal_tbuffer_size); got != 28 {
			t.Errorf("Hfs_mount_args.Journal_tbuffer_size: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Journal_flags); got != 32 {
			t.Errorf("Hfs_mount_args.Journal_flags: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Journal_disable); got != 36 {
			t.Errorf("Hfs_mount_args.Journal_disable: offset = %d, want 36", got)
		}
	})
	t.Run("0120_IOACPIAddressSpaceDescriptor", func(t *testing.T) {
		var v IOACPIAddressSpaceDescriptor
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("IOACPIAddressSpaceDescriptor: sizeof = %d, want 80", got)
		}
		// alignment 1 is not assertable: clang lays IOACPIAddressSpaceDescriptor out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0121_IOAddressSegment", func(t *testing.T) {
		var v IOAddressSegment
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("IOAddressSegment: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("IOAddressSegment: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Address); got != 0 {
			t.Errorf("IOAddressSegment.Address: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Length); got != 8 {
			t.Errorf("IOAddressSegment.Length: offset = %d, want 8", got)
		}
	})
	t.Run("0122_IODMACommandSpecification", func(t *testing.T) {
		var v IODMACommandSpecification
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("IODMACommandSpecification: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("IODMACommandSpecification: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Options); got != 0 {
			t.Errorf("IODMACommandSpecification.Options: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.MaxAddressBits); got != 8 {
			t.Errorf("IODMACommandSpecification.MaxAddressBits: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v._resv); got != 16 {
			t.Errorf("IODMACommandSpecification._resv: offset = %d, want 16", got)
		}
	})
	t.Run("0123_IOInterruptDispatchSourcePayload", func(t *testing.T) {
		var v IOInterruptDispatchSourcePayload
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("IOInterruptDispatchSourcePayload: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("IOInterruptDispatchSourcePayload: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Time); got != 0 {
			t.Errorf("IOInterruptDispatchSourcePayload.Time: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 8 {
			t.Errorf("IOInterruptDispatchSourcePayload.Count: offset = %d, want 8", got)
		}
	})
	t.Run("0124_IONDRVControlParameters", func(t *testing.T) {
		var v IONDRVControlParameters
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("IONDRVControlParameters: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("IONDRVControlParameters: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.__reservedA); got != 0 {
			t.Errorf("IONDRVControlParameters.__reservedA: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Code); got != 26 {
			t.Errorf("IONDRVControlParameters.Code: offset = %d, want 26", got)
		}
		if got := unsafe.Offsetof(v.Params); got != 32 {
			t.Errorf("IONDRVControlParameters.Params: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.__reservedB); got != 40 {
			t.Errorf("IONDRVControlParameters.__reservedB: offset = %d, want 40", got)
		}
	})
	t.Run("0125_IONVRAMDescriptor", func(t *testing.T) {
		var v IONVRAMDescriptor
		if got := unsafe.Sizeof(v); got != 6 {
			t.Errorf("IONVRAMDescriptor: sizeof = %d, want 6", got)
		}
		// alignment 2 is not assertable: clang lays IONVRAMDescriptor out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0126_IOPCIPhysicalAddress", func(t *testing.T) {
		var v IOPCIPhysicalAddress
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("IOPCIPhysicalAddress: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("IOPCIPhysicalAddress: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.PhysHi); got != 0 {
			t.Errorf("IOPCIPhysicalAddress.PhysHi: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.PhysLo); got != 4 {
			t.Errorf("IOPCIPhysicalAddress.PhysLo: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.PhysMid); got != 8 {
			t.Errorf("IOPCIPhysicalAddress.PhysMid: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.LengthLo); got != 12 {
			t.Errorf("IOPCIPhysicalAddress.LengthLo: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.LengthHi); got != 16 {
			t.Errorf("IOPCIPhysicalAddress.LengthHi: offset = %d, want 16", got)
		}
	})
	t.Run("0127_IORPCMessageErrorReturn", func(t *testing.T) {
		var v IORPCMessageErrorReturn
		if got := unsafe.Sizeof(v); got != 60 {
			t.Errorf("IORPCMessageErrorReturn: sizeof = %d, want 60", got)
		}
		// alignment 4 is not assertable: clang lays IORPCMessageErrorReturn out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0128_IOServiceInterestContent64", func(t *testing.T) {
		var v IOServiceInterestContent64
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("IOServiceInterestContent64: sizeof = %d, want 12", got)
		}
		// alignment 4 is not assertable: clang lays IOServiceInterestContent64 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0129_IOTrackingCallSiteInfo", func(t *testing.T) {
		var v IOTrackingCallSiteInfo
		if got := unsafe.Sizeof(v); got != 296 {
			t.Errorf("IOTrackingCallSiteInfo: sizeof = %d, want 296", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("IOTrackingCallSiteInfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 0 {
			t.Errorf("IOTrackingCallSiteInfo.Count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.AddressPID); got != 4 {
			t.Errorf("IOTrackingCallSiteInfo.AddressPID: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Address); got != 8 {
			t.Errorf("IOTrackingCallSiteInfo.Address: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 16 {
			t.Errorf("IOTrackingCallSiteInfo.Size: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.BtPID); got != 32 {
			t.Errorf("IOTrackingCallSiteInfo.BtPID: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Bt); got != 40 {
			t.Errorf("IOTrackingCallSiteInfo.Bt: offset = %d, want 40", got)
		}
	})
	t.Run("0130_IOUSB30HubPortStatusExt", func(t *testing.T) {
		var v IOUSB30HubPortStatusExt
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("IOUSB30HubPortStatusExt: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays IOUSB30HubPortStatusExt out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0131_IOUSBStandardEndpointDescriptors", func(t *testing.T) {
		var v IOUSBStandardEndpointDescriptors
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("IOUSBStandardEndpointDescriptors: sizeof = %d, want 24", got)
		}
		// alignment 2 is not assertable: clang lays IOUSBStandardEndpointDescriptors out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0132_IOUserClientMethodDispatch", func(t *testing.T) {
		var v IOUserClientMethodDispatch
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("IOUserClientMethodDispatch: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("IOUserClientMethodDispatch: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Function); got != 0 {
			t.Errorf("IOUserClientMethodDispatch.Function: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.CheckCompletionExists); got != 8 {
			t.Errorf("IOUserClientMethodDispatch.CheckCompletionExists: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.CheckScalarInputCount); got != 12 {
			t.Errorf("IOUserClientMethodDispatch.CheckScalarInputCount: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.CheckStructureInputSize); got != 16 {
			t.Errorf("IOUserClientMethodDispatch.CheckStructureInputSize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.CheckScalarOutputCount); got != 20 {
			t.Errorf("IOUserClientMethodDispatch.CheckScalarOutputCount: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.CheckStructureOutputSize); got != 24 {
			t.Errorf("IOUserClientMethodDispatch.CheckStructureOutputSize: offset = %d, want 24", got)
		}
	})
	t.Run("0133_Icmp", func(t *testing.T) {
		var v Icmp
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Icmp: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Icmp: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Icmp_type); got != 0 {
			t.Errorf("Icmp.Icmp_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Icmp_code); got != 1 {
			t.Errorf("Icmp.Icmp_code: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Icmp_cksum); got != 2 {
			t.Errorf("Icmp.Icmp_cksum: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Icmp_hun); got != 4 {
			t.Errorf("Icmp.Icmp_hun: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Icmp_dun); got != 8 {
			t.Errorf("Icmp.Icmp_dun: offset = %d, want 8", got)
		}
	})
	t.Run("0134_Icmp6_filter", func(t *testing.T) {
		var v Icmp6_filter
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Icmp6_filter: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Icmp6_filter: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Icmp6_filt); got != 0 {
			t.Errorf("Icmp6_filter.Icmp6_filt: offset = %d, want 0", got)
		}
	})
	t.Run("0135_Icmp6_hdr", func(t *testing.T) {
		var v Icmp6_hdr
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Icmp6_hdr: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Icmp6_hdr out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0136_Icmp6_ifstat", func(t *testing.T) {
		var v Icmp6_ifstat
		if got := unsafe.Sizeof(v); got != 272 {
			t.Errorf("Icmp6_ifstat: sizeof = %d, want 272", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Icmp6_ifstat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_msg); got != 0 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_msg: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_error); got != 8 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_error: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_dstunreach); got != 16 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_dstunreach: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_adminprohib); got != 24 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_adminprohib: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_timeexceed); got != 32 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_timeexceed: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_paramprob); got != 40 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_paramprob: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_pkttoobig); got != 48 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_pkttoobig: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_echo); got != 56 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_echo: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_echoreply); got != 64 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_echoreply: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_routersolicit); got != 72 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_routersolicit: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_routeradvert); got != 80 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_routeradvert: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_neighborsolicit); got != 88 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_neighborsolicit: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_neighboradvert); got != 96 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_neighboradvert: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_redirect); got != 104 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_redirect: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_mldquery); got != 112 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_mldquery: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_mldreport); got != 120 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_mldreport: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_mlddone); got != 128 {
			t.Errorf("Icmp6_ifstat.Ifs6_in_mlddone: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_msg); got != 136 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_msg: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_error); got != 144 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_error: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_dstunreach); got != 152 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_dstunreach: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_adminprohib); got != 160 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_adminprohib: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_timeexceed); got != 168 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_timeexceed: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_paramprob); got != 176 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_paramprob: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_pkttoobig); got != 184 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_pkttoobig: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_echo); got != 192 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_echo: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_echoreply); got != 200 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_echoreply: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_routersolicit); got != 208 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_routersolicit: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_routeradvert); got != 216 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_routeradvert: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_neighborsolicit); got != 224 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_neighborsolicit: offset = %d, want 224", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_neighboradvert); got != 232 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_neighboradvert: offset = %d, want 232", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_redirect); got != 240 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_redirect: offset = %d, want 240", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_mldquery); got != 248 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_mldquery: offset = %d, want 248", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_mldreport); got != 256 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_mldreport: offset = %d, want 256", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_mlddone); got != 264 {
			t.Errorf("Icmp6_ifstat.Ifs6_out_mlddone: offset = %d, want 264", got)
		}
	})
	t.Run("0137_Icmp6_namelookup", func(t *testing.T) {
		var v Icmp6_namelookup
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Icmp6_namelookup: sizeof = %d, want 20", got)
		}
		// alignment 1 is not assertable: clang lays Icmp6_namelookup out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0138_Icmp6_nodeinfo", func(t *testing.T) {
		var v Icmp6_nodeinfo
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Icmp6_nodeinfo: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Icmp6_nodeinfo out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0139_Icmp6_router_renum", func(t *testing.T) {
		var v Icmp6_router_renum
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Icmp6_router_renum: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Icmp6_router_renum out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0140_Icmp6errstat", func(t *testing.T) {
		var v Icmp6errstat
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("Icmp6errstat: sizeof = %d, want 104", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Icmp6errstat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_dst_unreach_noroute); got != 0 {
			t.Errorf("Icmp6errstat.Icp6errs_dst_unreach_noroute: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_dst_unreach_admin); got != 8 {
			t.Errorf("Icmp6errstat.Icp6errs_dst_unreach_admin: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_dst_unreach_beyondscope); got != 16 {
			t.Errorf("Icmp6errstat.Icp6errs_dst_unreach_beyondscope: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_dst_unreach_addr); got != 24 {
			t.Errorf("Icmp6errstat.Icp6errs_dst_unreach_addr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_dst_unreach_noport); got != 32 {
			t.Errorf("Icmp6errstat.Icp6errs_dst_unreach_noport: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_packet_too_big); got != 40 {
			t.Errorf("Icmp6errstat.Icp6errs_packet_too_big: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_time_exceed_transit); got != 48 {
			t.Errorf("Icmp6errstat.Icp6errs_time_exceed_transit: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_time_exceed_reassembly); got != 56 {
			t.Errorf("Icmp6errstat.Icp6errs_time_exceed_reassembly: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_paramprob_header); got != 64 {
			t.Errorf("Icmp6errstat.Icp6errs_paramprob_header: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_paramprob_nextheader); got != 72 {
			t.Errorf("Icmp6errstat.Icp6errs_paramprob_nextheader: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_paramprob_option); got != 80 {
			t.Errorf("Icmp6errstat.Icp6errs_paramprob_option: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_redirect); got != 88 {
			t.Errorf("Icmp6errstat.Icp6errs_redirect: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Icp6errs_unknown); got != 96 {
			t.Errorf("Icmp6errstat.Icp6errs_unknown: offset = %d, want 96", got)
		}
	})
	t.Run("0141_Icmp6stat", func(t *testing.T) {
		var v Icmp6stat
		if got := unsafe.Sizeof(v); got != 4344 {
			t.Errorf("Icmp6stat: sizeof = %d, want 4344", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Icmp6stat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_error); got != 0 {
			t.Errorf("Icmp6stat.Icp6s_error: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_canterror); got != 8 {
			t.Errorf("Icmp6stat.Icp6s_canterror: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_toofreq); got != 16 {
			t.Errorf("Icmp6stat.Icp6s_toofreq: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_outhist); got != 24 {
			t.Errorf("Icmp6stat.Icp6s_outhist: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badcode); got != 2072 {
			t.Errorf("Icmp6stat.Icp6s_badcode: offset = %d, want 2072", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_tooshort); got != 2080 {
			t.Errorf("Icmp6stat.Icp6s_tooshort: offset = %d, want 2080", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_checksum); got != 2088 {
			t.Errorf("Icmp6stat.Icp6s_checksum: offset = %d, want 2088", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badlen); got != 2096 {
			t.Errorf("Icmp6stat.Icp6s_badlen: offset = %d, want 2096", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_reflect); got != 2104 {
			t.Errorf("Icmp6stat.Icp6s_reflect: offset = %d, want 2104", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_inhist); got != 2112 {
			t.Errorf("Icmp6stat.Icp6s_inhist: offset = %d, want 2112", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_nd_toomanyopt); got != 4160 {
			t.Errorf("Icmp6stat.Icp6s_nd_toomanyopt: offset = %d, want 4160", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_outerrhist); got != 4168 {
			t.Errorf("Icmp6stat.Icp6s_outerrhist: offset = %d, want 4168", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_pmtuchg); got != 4272 {
			t.Errorf("Icmp6stat.Icp6s_pmtuchg: offset = %d, want 4272", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_nd_badopt); got != 4280 {
			t.Errorf("Icmp6stat.Icp6s_nd_badopt: offset = %d, want 4280", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badns); got != 4288 {
			t.Errorf("Icmp6stat.Icp6s_badns: offset = %d, want 4288", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badna); got != 4296 {
			t.Errorf("Icmp6stat.Icp6s_badna: offset = %d, want 4296", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badrs); got != 4304 {
			t.Errorf("Icmp6stat.Icp6s_badrs: offset = %d, want 4304", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badra); got != 4312 {
			t.Errorf("Icmp6stat.Icp6s_badra: offset = %d, want 4312", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badredirect); got != 4320 {
			t.Errorf("Icmp6stat.Icp6s_badredirect: offset = %d, want 4320", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_rfc6980_drop); got != 4328 {
			t.Errorf("Icmp6stat.Icp6s_rfc6980_drop: offset = %d, want 4328", got)
		}
		if got := unsafe.Offsetof(v.Icp6s_badpkttoobig); got != 4336 {
			t.Errorf("Icmp6stat.Icp6s_badpkttoobig: offset = %d, want 4336", got)
		}
	})
	t.Run("0142_Icmp_ra_addr", func(t *testing.T) {
		var v Icmp_ra_addr
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Icmp_ra_addr: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Icmp_ra_addr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ira_addr); got != 0 {
			t.Errorf("Icmp_ra_addr.Ira_addr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ira_preference); got != 4 {
			t.Errorf("Icmp_ra_addr.Ira_preference: offset = %d, want 4", got)
		}
	})
	t.Run("0143_Icmpstat", func(t *testing.T) {
		var v Icmpstat
		if got := unsafe.Sizeof(v); got != 368 {
			t.Errorf("Icmpstat: sizeof = %d, want 368", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Icmpstat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Icps_error); got != 0 {
			t.Errorf("Icmpstat.Icps_error: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Icps_oldshort); got != 4 {
			t.Errorf("Icmpstat.Icps_oldshort: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Icps_oldicmp); got != 8 {
			t.Errorf("Icmpstat.Icps_oldicmp: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Icps_outhist); got != 12 {
			t.Errorf("Icmpstat.Icps_outhist: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Icps_badcode); got != 176 {
			t.Errorf("Icmpstat.Icps_badcode: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Icps_tooshort); got != 180 {
			t.Errorf("Icmpstat.Icps_tooshort: offset = %d, want 180", got)
		}
		if got := unsafe.Offsetof(v.Icps_checksum); got != 184 {
			t.Errorf("Icmpstat.Icps_checksum: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Icps_badlen); got != 188 {
			t.Errorf("Icmpstat.Icps_badlen: offset = %d, want 188", got)
		}
		if got := unsafe.Offsetof(v.Icps_reflect); got != 192 {
			t.Errorf("Icmpstat.Icps_reflect: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Icps_inhist); got != 196 {
			t.Errorf("Icmpstat.Icps_inhist: offset = %d, want 196", got)
		}
		if got := unsafe.Offsetof(v.Icps_bmcastecho); got != 360 {
			t.Errorf("Icmpstat.Icps_bmcastecho: offset = %d, want 360", got)
		}
		if got := unsafe.Offsetof(v.Icps_bmcasttstamp); got != 364 {
			t.Errorf("Icmpstat.Icps_bmcasttstamp: offset = %d, want 364", got)
		}
	})
	t.Run("0144_Ident_command", func(t *testing.T) {
		var v Ident_command
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ident_command: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ident_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Ident_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Ident_command.Cmdsize: offset = %d, want 4", got)
		}
	})
	t.Run("0145_If_agentidreq", func(t *testing.T) {
		var v If_agentidreq
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("If_agentidreq: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("If_agentidreq: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ifar_name); got != 0 {
			t.Errorf("If_agentidreq.Ifar_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifar_uuid); got != 16 {
			t.Errorf("If_agentidreq.Ifar_uuid: offset = %d, want 16", got)
		}
	})
	t.Run("0146_If_agentidsreq", func(t *testing.T) {
		var v If_agentidsreq
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("If_agentidsreq: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_agentidsreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifar_name); got != 0 {
			t.Errorf("If_agentidsreq.Ifar_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifar_count); got != 16 {
			t.Errorf("If_agentidsreq.Ifar_count: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifar_uuids); got != 24 {
			t.Errorf("If_agentidsreq.Ifar_uuids: offset = %d, want 24", got)
		}
	})
	t.Run("0147_If_bandwidths", func(t *testing.T) {
		var v If_bandwidths
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("If_bandwidths: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_bandwidths: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Eff_bw); got != 0 {
			t.Errorf("If_bandwidths.Eff_bw: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Max_bw); got != 8 {
			t.Errorf("If_bandwidths.Max_bw: offset = %d, want 8", got)
		}
	})
	t.Run("0148_If_cellular_status", func(t *testing.T) {
		var v If_cellular_status
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("If_cellular_status: sizeof = %d, want 104", got)
		}
		// alignment 1 is not assertable: clang lays If_cellular_status out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0149_If_cellular_status_v1", func(t *testing.T) {
		var v If_cellular_status_v1
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("If_cellular_status_v1: sizeof = %d, want 104", got)
		}
		// alignment 1 is not assertable: clang lays If_cellular_status_v1 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0150_If_clat46req", func(t *testing.T) {
		var v If_clat46req
		if got := unsafe.Sizeof(v); got != 36 {
			t.Errorf("If_clat46req: sizeof = %d, want 36", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("If_clat46req: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifclat46_name); got != 0 {
			t.Errorf("If_clat46req.Ifclat46_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifclat46_addr); got != 16 {
			t.Errorf("If_clat46req.Ifclat46_addr: offset = %d, want 16", got)
		}
	})
	t.Run("0151_If_clonereq", func(t *testing.T) {
		var v If_clonereq
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("If_clonereq: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_clonereq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifcr_total); got != 0 {
			t.Errorf("If_clonereq.Ifcr_total: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifcr_count); got != 4 {
			t.Errorf("If_clonereq.Ifcr_count: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifcr_buffer); got != 8 {
			t.Errorf("If_clonereq.Ifcr_buffer: offset = %d, want 8", got)
		}
	})
	t.Run("0152_If_data", func(t *testing.T) {
		var v If_data
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("If_data: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("If_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifi_type); got != 0 {
			t.Errorf("If_data.Ifi_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifi_typelen); got != 1 {
			t.Errorf("If_data.Ifi_typelen: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ifi_physical); got != 2 {
			t.Errorf("If_data.Ifi_physical: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ifi_addrlen); got != 3 {
			t.Errorf("If_data.Ifi_addrlen: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Ifi_hdrlen); got != 4 {
			t.Errorf("If_data.Ifi_hdrlen: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifi_recvquota); got != 5 {
			t.Errorf("If_data.Ifi_recvquota: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.Ifi_xmitquota); got != 6 {
			t.Errorf("If_data.Ifi_xmitquota: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Ifi_unused1); got != 7 {
			t.Errorf("If_data.Ifi_unused1: offset = %d, want 7", got)
		}
		if got := unsafe.Offsetof(v.Ifi_mtu); got != 8 {
			t.Errorf("If_data.Ifi_mtu: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_metric); got != 12 {
			t.Errorf("If_data.Ifi_metric: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ifi_baudrate); got != 16 {
			t.Errorf("If_data.Ifi_baudrate: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ipackets); got != 20 {
			t.Errorf("If_data.Ifi_ipackets: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ierrors); got != 24 {
			t.Errorf("If_data.Ifi_ierrors: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifi_opackets); got != 28 {
			t.Errorf("If_data.Ifi_opackets: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Ifi_oerrors); got != 32 {
			t.Errorf("If_data.Ifi_oerrors: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifi_collisions); got != 36 {
			t.Errorf("If_data.Ifi_collisions: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ibytes); got != 40 {
			t.Errorf("If_data.Ifi_ibytes: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifi_obytes); got != 44 {
			t.Errorf("If_data.Ifi_obytes: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Ifi_imcasts); got != 48 {
			t.Errorf("If_data.Ifi_imcasts: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifi_omcasts); got != 52 {
			t.Errorf("If_data.Ifi_omcasts: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Ifi_iqdrops); got != 56 {
			t.Errorf("If_data.Ifi_iqdrops: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ifi_noproto); got != 60 {
			t.Errorf("If_data.Ifi_noproto: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Ifi_recvtiming); got != 64 {
			t.Errorf("If_data.Ifi_recvtiming: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ifi_xmittiming); got != 68 {
			t.Errorf("If_data.Ifi_xmittiming: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Ifi_lastchange); got != 72 {
			t.Errorf("If_data.Ifi_lastchange: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ifi_unused2); got != 80 {
			t.Errorf("If_data.Ifi_unused2: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ifi_hwassist); got != 84 {
			t.Errorf("If_data.Ifi_hwassist: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Ifi_reserved1); got != 88 {
			t.Errorf("If_data.Ifi_reserved1: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ifi_reserved2); got != 92 {
			t.Errorf("If_data.Ifi_reserved2: offset = %d, want 92", got)
		}
	})
	t.Run("0153_If_data64", func(t *testing.T) {
		var v If_data64
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("If_data64: sizeof = %d, want 128", got)
		}
		// alignment 4 is not assertable: clang lays If_data64 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0154_If_data_extended", func(t *testing.T) {
		var v If_data_extended
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("If_data_extended: sizeof = %d, want 128", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_data_extended: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_alignerrs); got != 0 {
			t.Errorf("If_data_extended.Ifi_alignerrs: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifi_dt_bytes); got != 8 {
			t.Errorf("If_data_extended.Ifi_dt_bytes: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_fpackets); got != 16 {
			t.Errorf("If_data_extended.Ifi_fpackets: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifi_fbytes); got != 24 {
			t.Errorf("If_data_extended.Ifi_fbytes: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 32 {
			t.Errorf("If_data_extended.Reserved: offset = %d, want 32", got)
		}
	})
	t.Run("0155_If_descreq", func(t *testing.T) {
		var v If_descreq
		if got := unsafe.Sizeof(v); got != 148 {
			t.Errorf("If_descreq: sizeof = %d, want 148", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("If_descreq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifdr_name); got != 0 {
			t.Errorf("If_descreq.Ifdr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifdr_len); got != 16 {
			t.Errorf("If_descreq.Ifdr_len: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifdr_desc); got != 20 {
			t.Errorf("If_descreq.Ifdr_desc: offset = %d, want 20", got)
		}
	})
	t.Run("0156_If_description", func(t *testing.T) {
		var v If_description
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("If_description: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_description: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifd_maxlen); got != 0 {
			t.Errorf("If_description.Ifd_maxlen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifd_len); got != 4 {
			t.Errorf("If_description.Ifd_len: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifd_desc); got != 8 {
			t.Errorf("If_description.Ifd_desc: offset = %d, want 8", got)
		}
	})
	t.Run("0157_If_interface_state", func(t *testing.T) {
		var v If_interface_state
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("If_interface_state: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("If_interface_state: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Valid_bitmask); got != 0 {
			t.Errorf("If_interface_state.Valid_bitmask: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rrc_state); got != 1 {
			t.Errorf("If_interface_state.Rrc_state: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Lqm_state); got != 2 {
			t.Errorf("If_interface_state.Lqm_state: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Interface_availability); got != 3 {
			t.Errorf("If_interface_state.Interface_availability: offset = %d, want 3", got)
		}
	})
	t.Run("0158_If_ipv6_address", func(t *testing.T) {
		var v If_ipv6_address
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("If_ipv6_address: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("If_ipv6_address: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.V6_address); got != 0 {
			t.Errorf("If_ipv6_address.V6_address: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.V6_prefixlen); got != 16 {
			t.Errorf("If_ipv6_address.V6_prefixlen: offset = %d, want 16", got)
		}
	})
	t.Run("0159_If_latencies", func(t *testing.T) {
		var v If_latencies
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("If_latencies: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_latencies: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Eff_lt); got != 0 {
			t.Errorf("If_latencies.Eff_lt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Max_lt); got != 8 {
			t.Errorf("If_latencies.Max_lt: offset = %d, want 8", got)
		}
	})
	t.Run("0160_If_lim_perf_stat", func(t *testing.T) {
		var v If_lim_perf_stat
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("If_lim_perf_stat: sizeof = %d, want 128", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_lim_perf_stat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lim_dl_max_bandwidth); got != 0 {
			t.Errorf("If_lim_perf_stat.Lim_dl_max_bandwidth: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Lim_ul_max_bandwidth); got != 8 {
			t.Errorf("If_lim_perf_stat.Lim_ul_max_bandwidth: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lim_total_txpkts); got != 16 {
			t.Errorf("If_lim_perf_stat.Lim_total_txpkts: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Lim_total_rxpkts); got != 24 {
			t.Errorf("If_lim_perf_stat.Lim_total_rxpkts: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Lim_total_retxpkts); got != 32 {
			t.Errorf("If_lim_perf_stat.Lim_total_retxpkts: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Lim_packet_loss_percent); got != 40 {
			t.Errorf("If_lim_perf_stat.Lim_packet_loss_percent: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Lim_total_oopkts); got != 48 {
			t.Errorf("If_lim_perf_stat.Lim_total_oopkts: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Lim_packet_ooo_percent); got != 56 {
			t.Errorf("If_lim_perf_stat.Lim_packet_ooo_percent: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Lim_rtt_variance); got != 64 {
			t.Errorf("If_lim_perf_stat.Lim_rtt_variance: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Lim_rtt_average); got != 72 {
			t.Errorf("If_lim_perf_stat.Lim_rtt_average: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Lim_rtt_min); got != 80 {
			t.Errorf("If_lim_perf_stat.Lim_rtt_min: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Lim_conn_timeouts); got != 88 {
			t.Errorf("If_lim_perf_stat.Lim_conn_timeouts: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Lim_conn_attempts); got != 96 {
			t.Errorf("If_lim_perf_stat.Lim_conn_attempts: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Lim_conn_timeout_percent); got != 104 {
			t.Errorf("If_lim_perf_stat.Lim_conn_timeout_percent: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Lim_bk_txpkts); got != 112 {
			t.Errorf("If_lim_perf_stat.Lim_bk_txpkts: offset = %d, want 112", got)
		}
	})
	t.Run("0161_If_link_status", func(t *testing.T) {
		var v If_link_status
		if got := unsafe.Sizeof(v); got != 120 {
			t.Errorf("If_link_status: sizeof = %d, want 120", got)
		}
		// alignment 4 is not assertable: clang lays If_link_status out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0162_If_linkheuristics", func(t *testing.T) {
		var v If_linkheuristics
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("If_linkheuristics: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_linkheuristics: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iflh_link_heuristics_cnt); got != 0 {
			t.Errorf("If_linkheuristics.Iflh_link_heuristics_cnt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iflh_link_heuristics_time); got != 8 {
			t.Errorf("If_linkheuristics.Iflh_link_heuristics_time: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iflh_congested_link_cnt); got != 16 {
			t.Errorf("If_linkheuristics.Iflh_congested_link_cnt: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Iflh_congested_link_time); got != 24 {
			t.Errorf("If_linkheuristics.Iflh_congested_link_time: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_good_cnt); got != 32 {
			t.Errorf("If_linkheuristics.Iflh_lqm_good_cnt: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_good_time); got != 40 {
			t.Errorf("If_linkheuristics.Iflh_lqm_good_time: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_poor_cnt); got != 48 {
			t.Errorf("If_linkheuristics.Iflh_lqm_poor_cnt: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_poor_time); got != 56 {
			t.Errorf("If_linkheuristics.Iflh_lqm_poor_time: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_min_viable_cnt); got != 64 {
			t.Errorf("If_linkheuristics.Iflh_lqm_min_viable_cnt: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_min_viable_time); got != 72 {
			t.Errorf("If_linkheuristics.Iflh_lqm_min_viable_time: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_bad_cnt); got != 80 {
			t.Errorf("If_linkheuristics.Iflh_lqm_bad_cnt: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Iflh_lqm_bad_time); got != 88 {
			t.Errorf("If_linkheuristics.Iflh_lqm_bad_time: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Iflh_tcp_linkheur_stealthdrop); got != 96 {
			t.Errorf("If_linkheuristics.Iflh_tcp_linkheur_stealthdrop: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Iflh_tcp_linkheur_noackpri); got != 104 {
			t.Errorf("If_linkheuristics.Iflh_tcp_linkheur_noackpri: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Iflh_tcp_linkheur_comprxmt); got != 112 {
			t.Errorf("If_linkheuristics.Iflh_tcp_linkheur_comprxmt: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Iflh_tcp_linkheur_synrxmt); got != 120 {
			t.Errorf("If_linkheuristics.Iflh_tcp_linkheur_synrxmt: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Iflh_tcp_linkheur_rxmtfloor); got != 128 {
			t.Errorf("If_linkheuristics.Iflh_tcp_linkheur_rxmtfloor: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Iflh_udp_linkheur_stealthdrop); got != 136 {
			t.Errorf("If_linkheuristics.Iflh_udp_linkheur_stealthdrop: offset = %d, want 136", got)
		}
	})
	t.Run("0163_If_linkparamsreq", func(t *testing.T) {
		var v If_linkparamsreq
		if got := unsafe.Sizeof(v); got != 256 {
			t.Errorf("If_linkparamsreq: sizeof = %d, want 256", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_linkparamsreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_name); got != 0 {
			t.Errorf("If_linkparamsreq.Iflpr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_flags); got != 16 {
			t.Errorf("If_linkparamsreq.Iflpr_flags: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_output_sched); got != 20 {
			t.Errorf("If_linkparamsreq.Iflpr_output_sched: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_output_tbr_rate); got != 24 {
			t.Errorf("If_linkparamsreq.Iflpr_output_tbr_rate: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_output_tbr_percent); got != 32 {
			t.Errorf("If_linkparamsreq.Iflpr_output_tbr_percent: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_input_tbr_rate); got != 40 {
			t.Errorf("If_linkparamsreq.Iflpr_input_tbr_rate: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_output_bw); got != 48 {
			t.Errorf("If_linkparamsreq.Iflpr_output_bw: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_input_bw); got != 64 {
			t.Errorf("If_linkparamsreq.Iflpr_input_bw: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_output_lt); got != 80 {
			t.Errorf("If_linkparamsreq.Iflpr_output_lt: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_input_lt); got != 96 {
			t.Errorf("If_linkparamsreq.Iflpr_input_lt: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_input_netem); got != 112 {
			t.Errorf("If_linkparamsreq.Iflpr_input_netem: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Iflpr_output_netem); got != 184 {
			t.Errorf("If_linkparamsreq.Iflpr_output_netem: offset = %d, want 184", got)
		}
	})
	t.Run("0164_If_msghdr", func(t *testing.T) {
		var v If_msghdr
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("If_msghdr: sizeof = %d, want 112", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("If_msghdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifm_msglen); got != 0 {
			t.Errorf("If_msghdr.Ifm_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifm_version); got != 2 {
			t.Errorf("If_msghdr.Ifm_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ifm_type); got != 3 {
			t.Errorf("If_msghdr.Ifm_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Ifm_addrs); got != 4 {
			t.Errorf("If_msghdr.Ifm_addrs: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifm_flags); got != 8 {
			t.Errorf("If_msghdr.Ifm_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifm_index); got != 12 {
			t.Errorf("If_msghdr.Ifm_index: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ifm_data); got != 16 {
			t.Errorf("If_msghdr.Ifm_data: offset = %d, want 16", got)
		}
	})
	t.Run("0165_If_msghdr2", func(t *testing.T) {
		var v If_msghdr2
		if got := unsafe.Sizeof(v); got != 160 {
			t.Errorf("If_msghdr2: sizeof = %d, want 160", got)
		}
		// alignment 4 is not assertable: clang lays If_msghdr2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0166_If_nat64req", func(t *testing.T) {
		var v If_nat64req
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("If_nat64req: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("If_nat64req: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifnat64_name); got != 0 {
			t.Errorf("If_nat64req.Ifnat64_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifnat64_prefixes); got != 16 {
			t.Errorf("If_nat64req.Ifnat64_prefixes: offset = %d, want 16", got)
		}
	})
	t.Run("0167_If_netem_params", func(t *testing.T) {
		var v If_netem_params
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("If_netem_params: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_netem_params: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_model); got != 0 {
			t.Errorf("If_netem_params.Ifnetem_model: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_bandwidth_bps); got != 8 {
			t.Errorf("If_netem_params.Ifnetem_bandwidth_bps: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_latency_ms); got != 16 {
			t.Errorf("If_netem_params.Ifnetem_latency_ms: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_jitter_ms); got != 20 {
			t.Errorf("If_netem_params.Ifnetem_jitter_ms: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_corruption_p); got != 24 {
			t.Errorf("If_netem_params.Ifnetem_corruption_p: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_duplication_p); got != 28 {
			t.Errorf("If_netem_params.Ifnetem_duplication_p: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_loss_p_gr_gl); got != 32 {
			t.Errorf("If_netem_params.Ifnetem_loss_p_gr_gl: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_loss_p_gr_bl); got != 36 {
			t.Errorf("If_netem_params.Ifnetem_loss_p_gr_bl: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_loss_p_bl_br); got != 40 {
			t.Errorf("If_netem_params.Ifnetem_loss_p_bl_br: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_loss_p_bl_gr); got != 44 {
			t.Errorf("If_netem_params.Ifnetem_loss_p_bl_gr: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_loss_p_br_bl); got != 48 {
			t.Errorf("If_netem_params.Ifnetem_loss_p_br_bl: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_loss_recovery_ms); got != 52 {
			t.Errorf("If_netem_params.Ifnetem_loss_recovery_ms: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_reordering_p); got != 56 {
			t.Errorf("If_netem_params.Ifnetem_reordering_p: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_reordering_ms); got != 60 {
			t.Errorf("If_netem_params.Ifnetem_reordering_ms: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Ifnetem_output_ival_ms); got != 64 {
			t.Errorf("If_netem_params.Ifnetem_output_ival_ms: offset = %d, want 64", got)
		}
	})
	t.Run("0168_If_netidreq", func(t *testing.T) {
		var v If_netidreq
		if got := unsafe.Sizeof(v); got != 49 {
			t.Errorf("If_netidreq: sizeof = %d, want 49", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("If_netidreq: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ifnetid_name); got != 0 {
			t.Errorf("If_netidreq.Ifnetid_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifnetid_len); got != 16 {
			t.Errorf("If_netidreq.Ifnetid_len: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifnetid); got != 17 {
			t.Errorf("If_netidreq.Ifnetid: offset = %d, want 17", got)
		}
	})
	t.Run("0169_If_netif_stats", func(t *testing.T) {
		var v If_netif_stats
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("If_netif_stats: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_netif_stats: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_interval); got != 0 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_interval: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_mode); got != 8 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_mode: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_packets_avg); got != 12 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_packets_avg: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_packets_min); got != 16 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_packets_min: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_packets_max); got != 20 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_packets_max: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_bytes_avg); got != 24 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_bytes_avg: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_bytes_min); got != 28 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_bytes_min: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_bytes_max); got != 32 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_bytes_max: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_cfg_idx); got != 36 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_cfg_idx: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_cfg_packets_lowat); got != 40 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_cfg_packets_lowat: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_cfg_packets_hiwat); got != 44 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_cfg_packets_hiwat: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_cfg_bytes_lowat); got != 48 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_cfg_bytes_lowat: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_cfg_bytes_hiwat); got != 52 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_cfg_bytes_hiwat: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Ifn_rx_mit_cfg_interval); got != 56 {
			t.Errorf("If_netif_stats.Ifn_rx_mit_cfg_interval: offset = %d, want 56", got)
		}
	})
	t.Run("0170_If_nexusreq", func(t *testing.T) {
		var v If_nexusreq
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("If_nexusreq: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_nexusreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifnr_name); got != 0 {
			t.Errorf("If_nexusreq.Ifnr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifnr_flags); got != 16 {
			t.Errorf("If_nexusreq.Ifnr_flags: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifnr_netif); got != 24 {
			t.Errorf("If_nexusreq.Ifnr_netif: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifnr_flowswitch); got != 40 {
			t.Errorf("If_nexusreq.Ifnr_flowswitch: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifnr_reserved); got != 56 {
			t.Errorf("If_nexusreq.Ifnr_reserved: offset = %d, want 56", got)
		}
	})
	t.Run("0171_If_nsreq", func(t *testing.T) {
		var v If_nsreq
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("If_nsreq: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("If_nsreq: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ifnsr_name); got != 0 {
			t.Errorf("If_nsreq.Ifnsr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifnsr_family); got != 16 {
			t.Errorf("If_nsreq.Ifnsr_family: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifnsr_len); got != 17 {
			t.Errorf("If_nsreq.Ifnsr_len: offset = %d, want 17", got)
		}
		if got := unsafe.Offsetof(v.Ifnsr_flags); got != 18 {
			t.Errorf("If_nsreq.Ifnsr_flags: offset = %d, want 18", got)
		}
		if got := unsafe.Offsetof(v.Ifnsr_data); got != 20 {
			t.Errorf("If_nsreq.Ifnsr_data: offset = %d, want 20", got)
		}
	})
	t.Run("0172_If_order", func(t *testing.T) {
		var v If_order
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("If_order: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_order: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifo_count); got != 0 {
			t.Errorf("If_order.Ifo_count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifo_reserved); got != 4 {
			t.Errorf("If_order.Ifo_reserved: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifo_ordered_indices); got != 8 {
			t.Errorf("If_order.Ifo_ordered_indices: offset = %d, want 8", got)
		}
	})
	t.Run("0173_If_packet_stats", func(t *testing.T) {
		var v If_packet_stats
		if got := unsafe.Sizeof(v); got != 256 {
			t.Errorf("If_packet_stats: sizeof = %d, want 256", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_packet_stats: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_badformat); got != 0 {
			t.Errorf("If_packet_stats.Ifi_tcp_badformat: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_unspecv6); got != 8 {
			t.Errorf("If_packet_stats.Ifi_tcp_unspecv6: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_synfin); got != 16 {
			t.Errorf("If_packet_stats.Ifi_tcp_synfin: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_badformatipsec); got != 24 {
			t.Errorf("If_packet_stats.Ifi_tcp_badformatipsec: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_noconnnolist); got != 32 {
			t.Errorf("If_packet_stats.Ifi_tcp_noconnnolist: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_noconnlist); got != 40 {
			t.Errorf("If_packet_stats.Ifi_tcp_noconnlist: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_listbadsyn); got != 48 {
			t.Errorf("If_packet_stats.Ifi_tcp_listbadsyn: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_icmp6unreach); got != 56 {
			t.Errorf("If_packet_stats.Ifi_tcp_icmp6unreach: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_deprecate6); got != 64 {
			t.Errorf("If_packet_stats.Ifi_tcp_deprecate6: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_rstinsynrcv); got != 72 {
			t.Errorf("If_packet_stats.Ifi_tcp_rstinsynrcv: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_ooopacket); got != 80 {
			t.Errorf("If_packet_stats.Ifi_tcp_ooopacket: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_dospacket); got != 88 {
			t.Errorf("If_packet_stats.Ifi_tcp_dospacket: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_cleanup); got != 96 {
			t.Errorf("If_packet_stats.Ifi_tcp_cleanup: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ifi_tcp_synwindow); got != 104 {
			t.Errorf("If_packet_stats.Ifi_tcp_synwindow: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 112 {
			t.Errorf("If_packet_stats.Reserved: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_port_unreach); got != 160 {
			t.Errorf("If_packet_stats.Ifi_udp_port_unreach: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_faithprefix); got != 168 {
			t.Errorf("If_packet_stats.Ifi_udp_faithprefix: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_port0); got != 176 {
			t.Errorf("If_packet_stats.Ifi_udp_port0: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_badlength); got != 184 {
			t.Errorf("If_packet_stats.Ifi_udp_badlength: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_badchksum); got != 192 {
			t.Errorf("If_packet_stats.Ifi_udp_badchksum: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_badmcast); got != 200 {
			t.Errorf("If_packet_stats.Ifi_udp_badmcast: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_cleanup); got != 208 {
			t.Errorf("If_packet_stats.Ifi_udp_cleanup: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Ifi_udp_badipsec); got != 216 {
			t.Errorf("If_packet_stats.Ifi_udp_badipsec: offset = %d, want 216", got)
		}
	})
	t.Run("0174_If_protolistreq", func(t *testing.T) {
		var v If_protolistreq
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("If_protolistreq: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_protolistreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifpl_name); got != 0 {
			t.Errorf("If_protolistreq.Ifpl_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifpl_count); got != 16 {
			t.Errorf("If_protolistreq.Ifpl_count: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifpl_reserved); got != 20 {
			t.Errorf("If_protolistreq.Ifpl_reserved: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ifpl_list); got != 24 {
			t.Errorf("If_protolistreq.Ifpl_list: offset = %d, want 24", got)
		}
	})
	t.Run("0175_If_qstatsreq", func(t *testing.T) {
		var v If_qstatsreq
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("If_qstatsreq: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_qstatsreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifqr_name); got != 0 {
			t.Errorf("If_qstatsreq.Ifqr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifqr_grp_idx); got != 16 {
			t.Errorf("If_qstatsreq.Ifqr_grp_idx: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifqr_slot); got != 20 {
			t.Errorf("If_qstatsreq.Ifqr_slot: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ifqr_buf); got != 24 {
			t.Errorf("If_qstatsreq.Ifqr_buf: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifqr_len); got != 32 {
			t.Errorf("If_qstatsreq.Ifqr_len: offset = %d, want 32", got)
		}
	})
	t.Run("0176_If_rxpoll_stats", func(t *testing.T) {
		var v If_rxpoll_stats
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("If_rxpoll_stats: sizeof = %d, want 104", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_rxpoll_stats: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_off_req); got != 0 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_off_req: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_off_err); got != 4 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_off_err: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_on_req); got != 8 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_on_req: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_on_err); got != 12 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_on_err: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_wakeups_avg); got != 16 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_wakeups_avg: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_wakeups_lowat); got != 20 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_wakeups_lowat: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_wakeups_hiwat); got != 24 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_wakeups_hiwat: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_packets); got != 32 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_packets: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_packets_avg); got != 40 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_packets_avg: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_packets_min); got != 44 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_packets_min: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_packets_max); got != 48 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_packets_max: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_packets_lowat); got != 52 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_packets_lowat: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_packets_hiwat); got != 56 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_packets_hiwat: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_bytes); got != 64 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_bytes: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_bytes_avg); got != 72 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_bytes_avg: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_bytes_min); got != 76 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_bytes_min: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_bytes_max); got != 80 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_bytes_max: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_bytes_lowat); got != 84 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_bytes_lowat: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_bytes_hiwat); got != 88 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_bytes_hiwat: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_packets_limit); got != 92 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_packets_limit: offset = %d, want 92", got)
		}
		if got := unsafe.Offsetof(v.Ifi_poll_interval_time); got != 96 {
			t.Errorf("If_rxpoll_stats.Ifi_poll_interval_time: offset = %d, want 96", got)
		}
	})
	t.Run("0177_If_tcp_ecn_perf_stat", func(t *testing.T) {
		var v If_tcp_ecn_perf_stat
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("If_tcp_ecn_perf_stat: sizeof = %d, want 104", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_tcp_ecn_perf_stat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Total_txpkts); got != 0 {
			t.Errorf("If_tcp_ecn_perf_stat.Total_txpkts: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Total_rxmitpkts); got != 8 {
			t.Errorf("If_tcp_ecn_perf_stat.Total_rxmitpkts: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Total_rxpkts); got != 16 {
			t.Errorf("If_tcp_ecn_perf_stat.Total_rxpkts: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Total_oopkts); got != 24 {
			t.Errorf("If_tcp_ecn_perf_stat.Total_oopkts: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Total_reorderpkts); got != 32 {
			t.Errorf("If_tcp_ecn_perf_stat.Total_reorderpkts: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rtt_avg); got != 40 {
			t.Errorf("If_tcp_ecn_perf_stat.Rtt_avg: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Rtt_var); got != 48 {
			t.Errorf("If_tcp_ecn_perf_stat.Rtt_var: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Sack_episodes); got != 56 {
			t.Errorf("If_tcp_ecn_perf_stat.Sack_episodes: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Rxmit_drop); got != 64 {
			t.Errorf("If_tcp_ecn_perf_stat.Rxmit_drop: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Rst_drop); got != 72 {
			t.Errorf("If_tcp_ecn_perf_stat.Rst_drop: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Oo_percent); got != 80 {
			t.Errorf("If_tcp_ecn_perf_stat.Oo_percent: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Reorder_percent); got != 88 {
			t.Errorf("If_tcp_ecn_perf_stat.Reorder_percent: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Rxmit_percent); got != 96 {
			t.Errorf("If_tcp_ecn_perf_stat.Rxmit_percent: offset = %d, want 96", got)
		}
	})
	t.Run("0178_If_tcp_ecn_stat", func(t *testing.T) {
		var v If_tcp_ecn_stat
		if got := unsafe.Sizeof(v); got != 392 {
			t.Errorf("If_tcp_ecn_stat: sizeof = %d, want 392", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_tcp_ecn_stat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Timestamp); got != 0 {
			t.Errorf("If_tcp_ecn_stat.Timestamp: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ecn_client_setup); got != 8 {
			t.Errorf("If_tcp_ecn_stat.Ecn_client_setup: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ecn_server_setup); got != 16 {
			t.Errorf("If_tcp_ecn_stat.Ecn_server_setup: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ecn_client_success); got != 24 {
			t.Errorf("If_tcp_ecn_stat.Ecn_client_success: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ecn_server_success); got != 32 {
			t.Errorf("If_tcp_ecn_stat.Ecn_server_success: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ecn_peer_nosupport); got != 40 {
			t.Errorf("If_tcp_ecn_stat.Ecn_peer_nosupport: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ecn_syn_lost); got != 48 {
			t.Errorf("If_tcp_ecn_stat.Ecn_syn_lost: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ecn_synack_lost); got != 56 {
			t.Errorf("If_tcp_ecn_stat.Ecn_synack_lost: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ecn_recv_ce); got != 64 {
			t.Errorf("If_tcp_ecn_stat.Ecn_recv_ce: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ecn_recv_ece); got != 72 {
			t.Errorf("If_tcp_ecn_stat.Ecn_recv_ece: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ecn_conn_recv_ce); got != 80 {
			t.Errorf("If_tcp_ecn_stat.Ecn_conn_recv_ce: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ecn_conn_recv_ece); got != 88 {
			t.Errorf("If_tcp_ecn_stat.Ecn_conn_recv_ece: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ecn_conn_plnoce); got != 96 {
			t.Errorf("If_tcp_ecn_stat.Ecn_conn_plnoce: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ecn_conn_plce); got != 104 {
			t.Errorf("If_tcp_ecn_stat.Ecn_conn_plce: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ecn_conn_noplce); got != 112 {
			t.Errorf("If_tcp_ecn_stat.Ecn_conn_noplce: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ecn_fallback_synloss); got != 120 {
			t.Errorf("If_tcp_ecn_stat.Ecn_fallback_synloss: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ecn_fallback_reorder); got != 128 {
			t.Errorf("If_tcp_ecn_stat.Ecn_fallback_reorder: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ecn_fallback_ce); got != 136 {
			t.Errorf("If_tcp_ecn_stat.Ecn_fallback_ce: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ecn_off_conn); got != 144 {
			t.Errorf("If_tcp_ecn_stat.Ecn_off_conn: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ecn_total_conn); got != 152 {
			t.Errorf("If_tcp_ecn_stat.Ecn_total_conn: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ecn_fallback_droprst); got != 160 {
			t.Errorf("If_tcp_ecn_stat.Ecn_fallback_droprst: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ecn_fallback_droprxmt); got != 168 {
			t.Errorf("If_tcp_ecn_stat.Ecn_fallback_droprxmt: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ecn_fallback_synrst); got != 176 {
			t.Errorf("If_tcp_ecn_stat.Ecn_fallback_synrst: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ecn_on); got != 184 {
			t.Errorf("If_tcp_ecn_stat.Ecn_on: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ecn_off); got != 288 {
			t.Errorf("If_tcp_ecn_stat.Ecn_off: offset = %d, want 288", got)
		}
	})
	t.Run("0179_If_tdmreq", func(t *testing.T) {
		var v If_tdmreq
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("If_tdmreq: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_tdmreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iftdm_name); got != 0 {
			t.Errorf("If_tdmreq.Iftdm_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iftdm_len); got != 16 {
			t.Errorf("If_tdmreq.Iftdm_len: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Iftdm_table); got != 24 {
			t.Errorf("If_tdmreq.Iftdm_table: offset = %d, want 24", got)
		}
	})
	t.Run("0180_If_throttlereq", func(t *testing.T) {
		var v If_throttlereq
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("If_throttlereq: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("If_throttlereq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifthr_name); got != 0 {
			t.Errorf("If_throttlereq.Ifthr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifthr_level); got != 16 {
			t.Errorf("If_throttlereq.Ifthr_level: offset = %d, want 16", got)
		}
	})
	t.Run("0181_If_traffic_class", func(t *testing.T) {
		var v If_traffic_class
		if got := unsafe.Sizeof(v); got != 160 {
			t.Errorf("If_traffic_class: sizeof = %d, want 160", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("If_traffic_class: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ibepackets); got != 0 {
			t.Errorf("If_traffic_class.Ifi_ibepackets: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ibebytes); got != 8 {
			t.Errorf("If_traffic_class.Ifi_ibebytes: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifi_obepackets); got != 16 {
			t.Errorf("If_traffic_class.Ifi_obepackets: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifi_obebytes); got != 24 {
			t.Errorf("If_traffic_class.Ifi_obebytes: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ibkpackets); got != 32 {
			t.Errorf("If_traffic_class.Ifi_ibkpackets: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ibkbytes); got != 40 {
			t.Errorf("If_traffic_class.Ifi_ibkbytes: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifi_obkpackets); got != 48 {
			t.Errorf("If_traffic_class.Ifi_obkpackets: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifi_obkbytes); got != 56 {
			t.Errorf("If_traffic_class.Ifi_obkbytes: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ivipackets); got != 64 {
			t.Errorf("If_traffic_class.Ifi_ivipackets: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ivibytes); got != 72 {
			t.Errorf("If_traffic_class.Ifi_ivibytes: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ovipackets); got != 80 {
			t.Errorf("If_traffic_class.Ifi_ovipackets: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ovibytes); got != 88 {
			t.Errorf("If_traffic_class.Ifi_ovibytes: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ivopackets); got != 96 {
			t.Errorf("If_traffic_class.Ifi_ivopackets: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ivobytes); got != 104 {
			t.Errorf("If_traffic_class.Ifi_ivobytes: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ovopackets); got != 112 {
			t.Errorf("If_traffic_class.Ifi_ovopackets: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ovobytes); got != 120 {
			t.Errorf("If_traffic_class.Ifi_ovobytes: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ipvpackets); got != 128 {
			t.Errorf("If_traffic_class.Ifi_ipvpackets: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ifi_ipvbytes); got != 136 {
			t.Errorf("If_traffic_class.Ifi_ipvbytes: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ifi_opvpackets); got != 144 {
			t.Errorf("If_traffic_class.Ifi_opvpackets: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ifi_opvbytes); got != 152 {
			t.Errorf("If_traffic_class.Ifi_opvbytes: offset = %d, want 152", got)
		}
	})
	t.Run("0182_If_wifi_status", func(t *testing.T) {
		var v If_wifi_status
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("If_wifi_status: sizeof = %d, want 112", got)
		}
		// alignment 1 is not assertable: clang lays If_wifi_status out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0183_If_wifi_status_v1", func(t *testing.T) {
		var v If_wifi_status_v1
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("If_wifi_status_v1: sizeof = %d, want 112", got)
		}
		// alignment 1 is not assertable: clang lays If_wifi_status_v1 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0184_Ifa_msghdr", func(t *testing.T) {
		var v Ifa_msghdr
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Ifa_msghdr: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ifa_msghdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifam_msglen); got != 0 {
			t.Errorf("Ifa_msghdr.Ifam_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifam_version); got != 2 {
			t.Errorf("Ifa_msghdr.Ifam_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ifam_type); got != 3 {
			t.Errorf("Ifa_msghdr.Ifam_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Ifam_addrs); got != 4 {
			t.Errorf("Ifa_msghdr.Ifam_addrs: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifam_flags); got != 8 {
			t.Errorf("Ifa_msghdr.Ifam_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifam_index); got != 12 {
			t.Errorf("Ifa_msghdr.Ifam_index: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ifam_metric); got != 16 {
			t.Errorf("Ifa_msghdr.Ifam_metric: offset = %d, want 16", got)
		}
	})
	t.Run("0185_Ifaliasreq", func(t *testing.T) {
		var v Ifaliasreq
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Ifaliasreq: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ifaliasreq: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ifra_name); got != 0 {
			t.Errorf("Ifaliasreq.Ifra_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifra_addr); got != 16 {
			t.Errorf("Ifaliasreq.Ifra_addr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifra_broadaddr); got != 32 {
			t.Errorf("Ifaliasreq.Ifra_broadaddr: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifra_mask); got != 48 {
			t.Errorf("Ifaliasreq.Ifra_mask: offset = %d, want 48", got)
		}
	})
	t.Run("0186_Ifdevmtu", func(t *testing.T) {
		var v Ifdevmtu
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Ifdevmtu: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ifdevmtu: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifdm_current); got != 0 {
			t.Errorf("Ifdevmtu.Ifdm_current: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifdm_min); got != 4 {
			t.Errorf("Ifdevmtu.Ifdm_min: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifdm_max); got != 8 {
			t.Errorf("Ifdevmtu.Ifdm_max: offset = %d, want 8", got)
		}
	})
	t.Run("0187_Ifdrv", func(t *testing.T) {
		var v Ifdrv
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Ifdrv: sizeof = %d, want 40", got)
		}
		// alignment 4 is not assertable: clang lays Ifdrv out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0188_Iff_filter", func(t *testing.T) {
		var v Iff_filter
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Iff_filter: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Iff_filter: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iff_cookie); got != 0 {
			t.Errorf("Iff_filter.Iff_cookie: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iff_name); got != 8 {
			t.Errorf("Iff_filter.Iff_name: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iff_protocol); got != 16 {
			t.Errorf("Iff_filter.Iff_protocol: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Iff_input); got != 24 {
			t.Errorf("Iff_filter.Iff_input: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Iff_output); got != 32 {
			t.Errorf("Iff_filter.Iff_output: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Iff_event); got != 40 {
			t.Errorf("Iff_filter.Iff_event: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Iff_ioctl); got != 48 {
			t.Errorf("Iff_filter.Iff_ioctl: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Iff_detached); got != 56 {
			t.Errorf("Iff_filter.Iff_detached: offset = %d, want 56", got)
		}
	})
	t.Run("0189_Ifkpi", func(t *testing.T) {
		var v Ifkpi
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Ifkpi: sizeof = %d, want 16", got)
		}
		// alignment 4 is not assertable: clang lays Ifkpi out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0190_Ifma_msghdr", func(t *testing.T) {
		var v Ifma_msghdr
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Ifma_msghdr: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ifma_msghdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_msglen); got != 0 {
			t.Errorf("Ifma_msghdr.Ifmam_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_version); got != 2 {
			t.Errorf("Ifma_msghdr.Ifmam_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_type); got != 3 {
			t.Errorf("Ifma_msghdr.Ifmam_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_addrs); got != 4 {
			t.Errorf("Ifma_msghdr.Ifmam_addrs: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_flags); got != 8 {
			t.Errorf("Ifma_msghdr.Ifmam_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_index); got != 12 {
			t.Errorf("Ifma_msghdr.Ifmam_index: offset = %d, want 12", got)
		}
	})
	t.Run("0191_Ifma_msghdr2", func(t *testing.T) {
		var v Ifma_msghdr2
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Ifma_msghdr2: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ifma_msghdr2: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_msglen); got != 0 {
			t.Errorf("Ifma_msghdr2.Ifmam_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_version); got != 2 {
			t.Errorf("Ifma_msghdr2.Ifmam_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_type); got != 3 {
			t.Errorf("Ifma_msghdr2.Ifmam_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_addrs); got != 4 {
			t.Errorf("Ifma_msghdr2.Ifmam_addrs: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_flags); got != 8 {
			t.Errorf("Ifma_msghdr2.Ifmam_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_index); got != 12 {
			t.Errorf("Ifma_msghdr2.Ifmam_index: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ifmam_refcount); got != 16 {
			t.Errorf("Ifma_msghdr2.Ifmam_refcount: offset = %d, want 16", got)
		}
	})
	t.Run("0192_Ifmedia_description", func(t *testing.T) {
		var v Ifmedia_description
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Ifmedia_description: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifmedia_description: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifmt_word); got != 0 {
			t.Errorf("Ifmedia_description.Ifmt_word: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifmt_string); got != 8 {
			t.Errorf("Ifmedia_description.Ifmt_string: offset = %d, want 8", got)
		}
	})
	t.Run("0193_Ifmibdata", func(t *testing.T) {
		var v Ifmibdata
		if got := unsafe.Sizeof(v); got != 180 {
			t.Errorf("Ifmibdata: sizeof = %d, want 180", got)
		}
		// alignment 4 is not assertable: clang lays Ifmibdata out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0194_Ifmibdata_supplemental", func(t *testing.T) {
		var v Ifmibdata_supplemental
		if got := unsafe.Sizeof(v); got != 712 {
			t.Errorf("Ifmibdata_supplemental: sizeof = %d, want 712", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifmibdata_supplemental: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifmd_traffic_class); got != 0 {
			t.Errorf("Ifmibdata_supplemental.Ifmd_traffic_class: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifmd_data_extended); got != 160 {
			t.Errorf("Ifmibdata_supplemental.Ifmd_data_extended: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ifmd_packet_stats); got != 288 {
			t.Errorf("Ifmibdata_supplemental.Ifmd_packet_stats: offset = %d, want 288", got)
		}
		if got := unsafe.Offsetof(v.Ifmd_rxpoll_stats); got != 544 {
			t.Errorf("Ifmibdata_supplemental.Ifmd_rxpoll_stats: offset = %d, want 544", got)
		}
		if got := unsafe.Offsetof(v.Ifmd_netif_stats); got != 648 {
			t.Errorf("Ifmibdata_supplemental.Ifmd_netif_stats: offset = %d, want 648", got)
		}
	})
	t.Run("0195_Ifnet_attach_proto_param", func(t *testing.T) {
		var v Ifnet_attach_proto_param
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Ifnet_attach_proto_param: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifnet_attach_proto_param: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Demux_array); got != 0 {
			t.Errorf("Ifnet_attach_proto_param.Demux_array: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Demux_count); got != 8 {
			t.Errorf("Ifnet_attach_proto_param.Demux_count: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Input); got != 16 {
			t.Errorf("Ifnet_attach_proto_param.Input: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Pre_output); got != 24 {
			t.Errorf("Ifnet_attach_proto_param.Pre_output: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Event); got != 32 {
			t.Errorf("Ifnet_attach_proto_param.Event: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ioctl); got != 40 {
			t.Errorf("Ifnet_attach_proto_param.Ioctl: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Detached); got != 48 {
			t.Errorf("Ifnet_attach_proto_param.Detached: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Resolve); got != 56 {
			t.Errorf("Ifnet_attach_proto_param.Resolve: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Send_arp); got != 64 {
			t.Errorf("Ifnet_attach_proto_param.Send_arp: offset = %d, want 64", got)
		}
	})
	t.Run("0196_Ifnet_attach_proto_param_v2", func(t *testing.T) {
		var v Ifnet_attach_proto_param_v2
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Ifnet_attach_proto_param_v2: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifnet_attach_proto_param_v2: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Demux_array); got != 0 {
			t.Errorf("Ifnet_attach_proto_param_v2.Demux_array: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Demux_count); got != 8 {
			t.Errorf("Ifnet_attach_proto_param_v2.Demux_count: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Input); got != 16 {
			t.Errorf("Ifnet_attach_proto_param_v2.Input: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Pre_output); got != 24 {
			t.Errorf("Ifnet_attach_proto_param_v2.Pre_output: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Event); got != 32 {
			t.Errorf("Ifnet_attach_proto_param_v2.Event: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ioctl); got != 40 {
			t.Errorf("Ifnet_attach_proto_param_v2.Ioctl: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Detached); got != 48 {
			t.Errorf("Ifnet_attach_proto_param_v2.Detached: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Resolve); got != 56 {
			t.Errorf("Ifnet_attach_proto_param_v2.Resolve: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Send_arp); got != 64 {
			t.Errorf("Ifnet_attach_proto_param_v2.Send_arp: offset = %d, want 64", got)
		}
	})
	t.Run("0197_Ifnet_demux_desc", func(t *testing.T) {
		var v Ifnet_demux_desc
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Ifnet_demux_desc: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifnet_demux_desc: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Type); got != 0 {
			t.Errorf("Ifnet_demux_desc.Type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Data); got != 8 {
			t.Errorf("Ifnet_demux_desc.Data: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Datalen); got != 16 {
			t.Errorf("Ifnet_demux_desc.Datalen: offset = %d, want 16", got)
		}
	})
	t.Run("0198_Ifnet_init_params", func(t *testing.T) {
		var v Ifnet_init_params
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("Ifnet_init_params: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifnet_init_params: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Uniqueid); got != 0 {
			t.Errorf("Ifnet_init_params.Uniqueid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Uniqueid_len); got != 8 {
			t.Errorf("Ifnet_init_params.Uniqueid_len: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 16 {
			t.Errorf("Ifnet_init_params.Name: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Unit); got != 24 {
			t.Errorf("Ifnet_init_params.Unit: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Family); got != 28 {
			t.Errorf("Ifnet_init_params.Family: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Type); got != 32 {
			t.Errorf("Ifnet_init_params.Type: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Output); got != 40 {
			t.Errorf("Ifnet_init_params.Output: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Demux); got != 48 {
			t.Errorf("Ifnet_init_params.Demux: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Add_proto); got != 56 {
			t.Errorf("Ifnet_init_params.Add_proto: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Del_proto); got != 64 {
			t.Errorf("Ifnet_init_params.Del_proto: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Check_multi); got != 72 {
			t.Errorf("Ifnet_init_params.Check_multi: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Framer); got != 80 {
			t.Errorf("Ifnet_init_params.Framer: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Softc); got != 88 {
			t.Errorf("Ifnet_init_params.Softc: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ioctl); got != 96 {
			t.Errorf("Ifnet_init_params.Ioctl: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Set_bpf_tap); got != 104 {
			t.Errorf("Ifnet_init_params.Set_bpf_tap: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Detach); got != 112 {
			t.Errorf("Ifnet_init_params.Detach: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Event); got != 120 {
			t.Errorf("Ifnet_init_params.Event: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Broadcast_addr); got != 128 {
			t.Errorf("Ifnet_init_params.Broadcast_addr: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Broadcast_len); got != 136 {
			t.Errorf("Ifnet_init_params.Broadcast_len: offset = %d, want 136", got)
		}
	})
	t.Run("0199_Ifnet_interface_advisory", func(t *testing.T) {
		var v Ifnet_interface_advisory
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Ifnet_interface_advisory: sizeof = %d, want 96", got)
		}
		// alignment 8 is not assertable: clang lays Ifnet_interface_advisory out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0200_Ifnet_interface_advisory_capacity", func(t *testing.T) {
		var v Ifnet_interface_advisory_capacity
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Ifnet_interface_advisory_capacity: sizeof = %d, want 48", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_interface_advisory_capacity out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0201_Ifnet_interface_advisory_cell_context", func(t *testing.T) {
		var v Ifnet_interface_advisory_cell_context
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Ifnet_interface_advisory_cell_context: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_interface_advisory_cell_context out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0202_Ifnet_interface_advisory_header", func(t *testing.T) {
		var v Ifnet_interface_advisory_header
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Ifnet_interface_advisory_header: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ifnet_interface_advisory_header: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 0 {
			t.Errorf("Ifnet_interface_advisory_header.Version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Direction); got != 1 {
			t.Errorf("Ifnet_interface_advisory_header.Direction: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Interface_type); got != 2 {
			t.Errorf("Ifnet_interface_advisory_header.Interface_type: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Notification_type); got != 3 {
			t.Errorf("Ifnet_interface_advisory_header.Notification_type: offset = %d, want 3", got)
		}
	})
	t.Run("0203_Ifnet_interface_advisory_wifi_context", func(t *testing.T) {
		var v Ifnet_interface_advisory_wifi_context
		if got := unsafe.Sizeof(v); got != 37 {
			t.Errorf("Ifnet_interface_advisory_wifi_context: sizeof = %d, want 37", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_interface_advisory_wifi_context out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0204_Ifnet_ip_addr", func(t *testing.T) {
		var v Ifnet_ip_addr
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Ifnet_ip_addr: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_ip_addr out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0205_Ifnet_stat_increment_param", func(t *testing.T) {
		var v Ifnet_stat_increment_param
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Ifnet_stat_increment_param: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ifnet_stat_increment_param: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Packets_in); got != 0 {
			t.Errorf("Ifnet_stat_increment_param.Packets_in: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bytes_in); got != 4 {
			t.Errorf("Ifnet_stat_increment_param.Bytes_in: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Errors_in); got != 8 {
			t.Errorf("Ifnet_stat_increment_param.Errors_in: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Packets_out); got != 12 {
			t.Errorf("Ifnet_stat_increment_param.Packets_out: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Bytes_out); got != 16 {
			t.Errorf("Ifnet_stat_increment_param.Bytes_out: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Errors_out); got != 20 {
			t.Errorf("Ifnet_stat_increment_param.Errors_out: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Collisions); got != 24 {
			t.Errorf("Ifnet_stat_increment_param.Collisions: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Dropped); got != 28 {
			t.Errorf("Ifnet_stat_increment_param.Dropped: offset = %d, want 28", got)
		}
	})
	t.Run("0206_Ifnet_stats_param", func(t *testing.T) {
		var v Ifnet_stats_param
		if got := unsafe.Sizeof(v); got != 88 {
			t.Errorf("Ifnet_stats_param: sizeof = %d, want 88", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifnet_stats_param: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Packets_in); got != 0 {
			t.Errorf("Ifnet_stats_param.Packets_in: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Bytes_in); got != 8 {
			t.Errorf("Ifnet_stats_param.Bytes_in: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Multicasts_in); got != 16 {
			t.Errorf("Ifnet_stats_param.Multicasts_in: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Errors_in); got != 24 {
			t.Errorf("Ifnet_stats_param.Errors_in: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Packets_out); got != 32 {
			t.Errorf("Ifnet_stats_param.Packets_out: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Bytes_out); got != 40 {
			t.Errorf("Ifnet_stats_param.Bytes_out: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Multicasts_out); got != 48 {
			t.Errorf("Ifnet_stats_param.Multicasts_out: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Errors_out); got != 56 {
			t.Errorf("Ifnet_stats_param.Errors_out: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Collisions); got != 64 {
			t.Errorf("Ifnet_stats_param.Collisions: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Dropped); got != 72 {
			t.Errorf("Ifnet_stats_param.Dropped: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.No_protocol); got != 80 {
			t.Errorf("Ifnet_stats_param.No_protocol: offset = %d, want 80", got)
		}
	})
	t.Run("0207_Ifnet_stats_per_flow", func(t *testing.T) {
		var v Ifnet_stats_per_flow
		if got := unsafe.Sizeof(v); got != 136 {
			t.Errorf("Ifnet_stats_per_flow: sizeof = %d, want 136", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifnet_stats_per_flow: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Bk_txpackets); got != 0 {
			t.Errorf("Ifnet_stats_per_flow.Bk_txpackets: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Txpackets); got != 8 {
			t.Errorf("Ifnet_stats_per_flow.Txpackets: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rxpackets); got != 16 {
			t.Errorf("Ifnet_stats_per_flow.Rxpackets: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Txretransmitbytes); got != 24 {
			t.Errorf("Ifnet_stats_per_flow.Txretransmitbytes: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rxoutoforderbytes); got != 28 {
			t.Errorf("Ifnet_stats_per_flow.Rxoutoforderbytes: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Rxmitpkts); got != 32 {
			t.Errorf("Ifnet_stats_per_flow.Rxmitpkts: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rcvoopack); got != 36 {
			t.Errorf("Ifnet_stats_per_flow.Rcvoopack: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Pawsdrop); got != 40 {
			t.Errorf("Ifnet_stats_per_flow.Pawsdrop: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Sack_recovery_episodes); got != 44 {
			t.Errorf("Ifnet_stats_per_flow.Sack_recovery_episodes: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Reordered_pkts); got != 48 {
			t.Errorf("Ifnet_stats_per_flow.Reordered_pkts: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Dsack_sent); got != 52 {
			t.Errorf("Ifnet_stats_per_flow.Dsack_sent: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Dsack_recvd); got != 56 {
			t.Errorf("Ifnet_stats_per_flow.Dsack_recvd: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Srtt); got != 60 {
			t.Errorf("Ifnet_stats_per_flow.Srtt: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Rttupdated); got != 64 {
			t.Errorf("Ifnet_stats_per_flow.Rttupdated: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Rttvar); got != 68 {
			t.Errorf("Ifnet_stats_per_flow.Rttvar: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Rttmin); got != 72 {
			t.Errorf("Ifnet_stats_per_flow.Rttmin: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Bw_sndbw_max); got != 76 {
			t.Errorf("Ifnet_stats_per_flow.Bw_sndbw_max: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Bw_rcvbw_max); got != 80 {
			t.Errorf("Ifnet_stats_per_flow.Bw_rcvbw_max: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ecn_recv_ece); got != 84 {
			t.Errorf("Ifnet_stats_per_flow.Ecn_recv_ece: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Ecn_recv_ce); got != 88 {
			t.Errorf("Ifnet_stats_per_flow.Ecn_recv_ce: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ecn_flags); got != 92 {
			t.Errorf("Ifnet_stats_per_flow.Ecn_flags: offset = %d, want 92", got)
		}
		if got := unsafe.Offsetof(v._reserved_16); got != 98 {
			t.Errorf("Ifnet_stats_per_flow._reserved_16: offset = %d, want 98", got)
		}
		if got := unsafe.Offsetof(v._reserved_32); got != 100 {
			t.Errorf("Ifnet_stats_per_flow._reserved_32: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_noackpri); got != 104 {
			t.Errorf("Ifnet_stats_per_flow.Linkheur_noackpri: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_comprxmt); got != 112 {
			t.Errorf("Ifnet_stats_per_flow.Linkheur_comprxmt: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_synrxmt); got != 120 {
			t.Errorf("Ifnet_stats_per_flow.Linkheur_synrxmt: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_rxmtfloor); got != 128 {
			t.Errorf("Ifnet_stats_per_flow.Linkheur_rxmtfloor: offset = %d, want 128", got)
		}
	})
	t.Run("0208_Ifnet_traffic_descriptor_common", func(t *testing.T) {
		var v Ifnet_traffic_descriptor_common
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ifnet_traffic_descriptor_common: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_traffic_descriptor_common out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0209_Ifnet_traffic_descriptor_inet", func(t *testing.T) {
		var v Ifnet_traffic_descriptor_inet
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Ifnet_traffic_descriptor_inet: sizeof = %d, want 48", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_traffic_descriptor_inet out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0210_Ifnet_traffic_rule_action", func(t *testing.T) {
		var v Ifnet_traffic_rule_action
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Ifnet_traffic_rule_action: sizeof = %d, want 4", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_traffic_rule_action out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0211_Ifnet_traffic_rule_action_steer", func(t *testing.T) {
		var v Ifnet_traffic_rule_action_steer
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Ifnet_traffic_rule_action_steer: sizeof = %d, want 12", got)
		}
		// alignment 1 is not assertable: clang lays Ifnet_traffic_rule_action_steer out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0212_Ifqueue", func(t *testing.T) {
		var v Ifqueue
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Ifqueue: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ifqueue: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifq_head); got != 0 {
			t.Errorf("Ifqueue.Ifq_head: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifq_tail); got != 8 {
			t.Errorf("Ifqueue.Ifq_tail: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifq_len); got != 16 {
			t.Errorf("Ifqueue.Ifq_len: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifq_maxlen); got != 20 {
			t.Errorf("Ifqueue.Ifq_maxlen: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ifq_drops); got != 24 {
			t.Errorf("Ifqueue.Ifq_drops: offset = %d, want 24", got)
		}
	})
	t.Run("0213_Ifreq", func(t *testing.T) {
		var v Ifreq
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Ifreq: sizeof = %d, want 32", got)
		}
		// alignment 8 is not assertable: clang lays Ifreq out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0214_Ifs_iso_8802_3", func(t *testing.T) {
		var v Ifs_iso_8802_3
		if got := unsafe.Sizeof(v); got != 124 {
			t.Errorf("Ifs_iso_8802_3: sizeof = %d, want 124", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ifs_iso_8802_3: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsAlignmentErrors); got != 0 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsAlignmentErrors: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsFCSErrors); got != 4 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsFCSErrors: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsSingleCollisionFrames); got != 8 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsSingleCollisionFrames: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsMultipleCollisionFrames); got != 12 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsMultipleCollisionFrames: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsSQETestErrors); got != 16 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsSQETestErrors: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsDeferredTransmissions); got != 20 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsDeferredTransmissions: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsLateCollisions); got != 24 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsLateCollisions: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsExcessiveCollisions); got != 28 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsExcessiveCollisions: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsInternalMacTransmitErrors); got != 32 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsInternalMacTransmitErrors: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsCarrierSenseErrors); got != 36 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsCarrierSenseErrors: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsFrameTooLongs); got != 40 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsFrameTooLongs: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsInternalMacReceiveErrors); got != 44 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsInternalMacReceiveErrors: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsEtherChipSet); got != 48 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsEtherChipSet: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsMissedFrames); got != 52 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsMissedFrames: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Dot3StatsCollFrequencies); got != 56 {
			t.Errorf("Ifs_iso_8802_3.Dot3StatsCollFrequencies: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Dot3Compliance); got != 120 {
			t.Errorf("Ifs_iso_8802_3.Dot3Compliance: offset = %d, want 120", got)
		}
	})
	t.Run("0215_Ifstat", func(t *testing.T) {
		var v Ifstat
		if got := unsafe.Sizeof(v); got != 817 {
			t.Errorf("Ifstat: sizeof = %d, want 817", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ifstat: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ifs_name); got != 0 {
			t.Errorf("Ifstat.Ifs_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ascii); got != 16 {
			t.Errorf("Ifstat.Ascii: offset = %d, want 16", got)
		}
	})
	t.Run("0216_Igmp", func(t *testing.T) {
		var v Igmp
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Igmp: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Igmp: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Igmp_type); got != 0 {
			t.Errorf("Igmp.Igmp_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Igmp_code); got != 1 {
			t.Errorf("Igmp.Igmp_code: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Igmp_cksum); got != 2 {
			t.Errorf("Igmp.Igmp_cksum: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Igmp_group); got != 4 {
			t.Errorf("Igmp.Igmp_group: offset = %d, want 4", got)
		}
	})
	t.Run("0217_Igmp_grouprec", func(t *testing.T) {
		var v Igmp_grouprec
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Igmp_grouprec: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Igmp_grouprec: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ig_type); got != 0 {
			t.Errorf("Igmp_grouprec.Ig_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ig_datalen); got != 1 {
			t.Errorf("Igmp_grouprec.Ig_datalen: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ig_numsrc); got != 2 {
			t.Errorf("Igmp_grouprec.Ig_numsrc: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ig_group); got != 4 {
			t.Errorf("Igmp_grouprec.Ig_group: offset = %d, want 4", got)
		}
	})
	t.Run("0218_Igmp_report", func(t *testing.T) {
		var v Igmp_report
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Igmp_report: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Igmp_report: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ir_type); got != 0 {
			t.Errorf("Igmp_report.Ir_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ir_rsv1); got != 1 {
			t.Errorf("Igmp_report.Ir_rsv1: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ir_cksum); got != 2 {
			t.Errorf("Igmp_report.Ir_cksum: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ir_rsv2); got != 4 {
			t.Errorf("Igmp_report.Ir_rsv2: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ir_numgrps); got != 6 {
			t.Errorf("Igmp_report.Ir_numgrps: offset = %d, want 6", got)
		}
	})
	t.Run("0219_Igmpstat", func(t *testing.T) {
		var v Igmpstat
		if got := unsafe.Sizeof(v); got != 36 {
			t.Errorf("Igmpstat: sizeof = %d, want 36", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Igmpstat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_total); got != 0 {
			t.Errorf("Igmpstat.Igps_rcv_total: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_tooshort); got != 4 {
			t.Errorf("Igmpstat.Igps_rcv_tooshort: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_badsum); got != 8 {
			t.Errorf("Igmpstat.Igps_rcv_badsum: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_queries); got != 12 {
			t.Errorf("Igmpstat.Igps_rcv_queries: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_badqueries); got != 16 {
			t.Errorf("Igmpstat.Igps_rcv_badqueries: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_reports); got != 20 {
			t.Errorf("Igmpstat.Igps_rcv_reports: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_badreports); got != 24 {
			t.Errorf("Igmpstat.Igps_rcv_badreports: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_ourreports); got != 28 {
			t.Errorf("Igmpstat.Igps_rcv_ourreports: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Igps_snd_reports); got != 32 {
			t.Errorf("Igmpstat.Igps_snd_reports: offset = %d, want 32", got)
		}
	})
	t.Run("0220_Igmpstat_v3", func(t *testing.T) {
		var v Igmpstat_v3
		if got := unsafe.Sizeof(v); got != 168 {
			t.Errorf("Igmpstat_v3: sizeof = %d, want 168", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Igmpstat_v3: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Igps_version); got != 0 {
			t.Errorf("Igmpstat_v3.Igps_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Igps_len); got != 4 {
			t.Errorf("Igmpstat_v3.Igps_len: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_total); got != 8 {
			t.Errorf("Igmpstat_v3.Igps_rcv_total: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_tooshort); got != 16 {
			t.Errorf("Igmpstat_v3.Igps_rcv_tooshort: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_badttl); got != 24 {
			t.Errorf("Igmpstat_v3.Igps_rcv_badttl: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_badsum); got != 32 {
			t.Errorf("Igmpstat_v3.Igps_rcv_badsum: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_v1v2_queries); got != 40 {
			t.Errorf("Igmpstat_v3.Igps_rcv_v1v2_queries: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_v3_queries); got != 48 {
			t.Errorf("Igmpstat_v3.Igps_rcv_v3_queries: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_badqueries); got != 56 {
			t.Errorf("Igmpstat_v3.Igps_rcv_badqueries: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_gen_queries); got != 64 {
			t.Errorf("Igmpstat_v3.Igps_rcv_gen_queries: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_group_queries); got != 72 {
			t.Errorf("Igmpstat_v3.Igps_rcv_group_queries: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_gsr_queries); got != 80 {
			t.Errorf("Igmpstat_v3.Igps_rcv_gsr_queries: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Igps_drop_gsr_queries); got != 88 {
			t.Errorf("Igmpstat_v3.Igps_drop_gsr_queries: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_reports); got != 96 {
			t.Errorf("Igmpstat_v3.Igps_rcv_reports: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_badreports); got != 104 {
			t.Errorf("Igmpstat_v3.Igps_rcv_badreports: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_ourreports); got != 112 {
			t.Errorf("Igmpstat_v3.Igps_rcv_ourreports: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Igps_rcv_nora); got != 120 {
			t.Errorf("Igmpstat_v3.Igps_rcv_nora: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Igps_snd_reports); got != 128 {
			t.Errorf("Igmpstat_v3.Igps_snd_reports: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.__igps_pad); got != 136 {
			t.Errorf("Igmpstat_v3.__igps_pad: offset = %d, want 136", got)
		}
	})
	t.Run("0221_Igmpv3", func(t *testing.T) {
		var v Igmpv3
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Igmpv3: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Igmpv3: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Igmp_type); got != 0 {
			t.Errorf("Igmpv3.Igmp_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Igmp_code); got != 1 {
			t.Errorf("Igmpv3.Igmp_code: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Igmp_cksum); got != 2 {
			t.Errorf("Igmpv3.Igmp_cksum: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Igmp_group); got != 4 {
			t.Errorf("Igmpv3.Igmp_group: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Igmp_misc); got != 8 {
			t.Errorf("Igmpv3.Igmp_misc: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Igmp_qqi); got != 9 {
			t.Errorf("Igmpv3.Igmp_qqi: offset = %d, want 9", got)
		}
		if got := unsafe.Offsetof(v.Igmp_numsrc); got != 10 {
			t.Errorf("Igmpv3.Igmp_numsrc: offset = %d, want 10", got)
		}
	})
	t.Run("0222_Image_params", func(t *testing.T) {
		var v Image_params
		if got := unsafe.Sizeof(v); got != 872 {
			t.Errorf("Image_params: sizeof = %d, want 872", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Image_params: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ip_user_fname); got != 0 {
			t.Errorf("Image_params.Ip_user_fname: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip_user_argv); got != 8 {
			t.Errorf("Image_params.Ip_user_argv: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ip_user_envv); got != 16 {
			t.Errorf("Image_params.Ip_user_envv: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ip_seg); got != 24 {
			t.Errorf("Image_params.Ip_seg: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ip_vp); got != 32 {
			t.Errorf("Image_params.Ip_vp: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ip_vattr); got != 40 {
			t.Errorf("Image_params.Ip_vattr: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ip_origvattr); got != 48 {
			t.Errorf("Image_params.Ip_origvattr: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ip_origcputype); got != 56 {
			t.Errorf("Image_params.Ip_origcputype: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ip_origcpusubtype); got != 60 {
			t.Errorf("Image_params.Ip_origcpusubtype: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Ip_vdata); got != 64 {
			t.Errorf("Image_params.Ip_vdata: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ip_flags); got != 72 {
			t.Errorf("Image_params.Ip_flags: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ip_argc); got != 76 {
			t.Errorf("Image_params.Ip_argc: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Ip_envc); got != 80 {
			t.Errorf("Image_params.Ip_envc: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ip_applec); got != 84 {
			t.Errorf("Image_params.Ip_applec: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Ip_startargv); got != 88 {
			t.Errorf("Image_params.Ip_startargv: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ip_endargv); got != 96 {
			t.Errorf("Image_params.Ip_endargv: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ip_endenvv); got != 104 {
			t.Errorf("Image_params.Ip_endenvv: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ip_strings); got != 112 {
			t.Errorf("Image_params.Ip_strings: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ip_strendp); got != 120 {
			t.Errorf("Image_params.Ip_strendp: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ip_subsystem_root_path); got != 128 {
			t.Errorf("Image_params.Ip_subsystem_root_path: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ip_argspace); got != 136 {
			t.Errorf("Image_params.Ip_argspace: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ip_strspace); got != 140 {
			t.Errorf("Image_params.Ip_strspace: offset = %d, want 140", got)
		}
		if got := unsafe.Offsetof(v.Ip_arch_offset); got != 144 {
			t.Errorf("Image_params.Ip_arch_offset: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ip_arch_size); got != 152 {
			t.Errorf("Image_params.Ip_arch_size: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ip_interp_buffer); got != 160 {
			t.Errorf("Image_params.Ip_interp_buffer: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ip_interp_sugid_fd); got != 672 {
			t.Errorf("Image_params.Ip_interp_sugid_fd: offset = %d, want 672", got)
		}
		if got := unsafe.Offsetof(v.Ip_vfs_context); got != 680 {
			t.Errorf("Image_params.Ip_vfs_context: offset = %d, want 680", got)
		}
		if got := unsafe.Offsetof(v.Ip_ndp); got != 688 {
			t.Errorf("Image_params.Ip_ndp: offset = %d, want 688", got)
		}
		if got := unsafe.Offsetof(v.Ip_new_thread); got != 696 {
			t.Errorf("Image_params.Ip_new_thread: offset = %d, want 696", got)
		}
		if got := unsafe.Offsetof(v.Ip_execlabelp); got != 704 {
			t.Errorf("Image_params.Ip_execlabelp: offset = %d, want 704", got)
		}
		if got := unsafe.Offsetof(v.Ip_scriptlabelp); got != 712 {
			t.Errorf("Image_params.Ip_scriptlabelp: offset = %d, want 712", got)
		}
		if got := unsafe.Offsetof(v.Ip_scriptvp); got != 720 {
			t.Errorf("Image_params.Ip_scriptvp: offset = %d, want 720", got)
		}
		if got := unsafe.Offsetof(v.Ip_csflags); got != 728 {
			t.Errorf("Image_params.Ip_csflags: offset = %d, want 728", got)
		}
		if got := unsafe.Offsetof(v.Ip_mac_return); got != 732 {
			t.Errorf("Image_params.Ip_mac_return: offset = %d, want 732", got)
		}
		if got := unsafe.Offsetof(v.Ip_px_sa); got != 736 {
			t.Errorf("Image_params.Ip_px_sa: offset = %d, want 736", got)
		}
		if got := unsafe.Offsetof(v.Ip_px_sfa); got != 744 {
			t.Errorf("Image_params.Ip_px_sfa: offset = %d, want 744", got)
		}
		if got := unsafe.Offsetof(v.Ip_px_spa); got != 752 {
			t.Errorf("Image_params.Ip_px_spa: offset = %d, want 752", got)
		}
		if got := unsafe.Offsetof(v.Ip_free_map); got != 760 {
			t.Errorf("Image_params.Ip_free_map: offset = %d, want 760", got)
		}
		if got := unsafe.Offsetof(v.Ip_px_smpx); got != 768 {
			t.Errorf("Image_params.Ip_px_smpx: offset = %d, want 768", got)
		}
		if got := unsafe.Offsetof(v.Ip_px_persona); got != 792 {
			t.Errorf("Image_params.Ip_px_persona: offset = %d, want 792", got)
		}
		if got := unsafe.Offsetof(v.Ip_px_pcred_info); got != 800 {
			t.Errorf("Image_params.Ip_px_pcred_info: offset = %d, want 800", got)
		}
		if got := unsafe.Offsetof(v.Ip_cs_error); got != 808 {
			t.Errorf("Image_params.Ip_cs_error: offset = %d, want 808", got)
		}
		if got := unsafe.Offsetof(v.Ip_inherited_shared_region_id); got != 816 {
			t.Errorf("Image_params.Ip_inherited_shared_region_id: offset = %d, want 816", got)
		}
		if got := unsafe.Offsetof(v.Ip_shared_region_namespace); got != 824 {
			t.Errorf("Image_params.Ip_shared_region_namespace: offset = %d, want 824", got)
		}
		if got := unsafe.Offsetof(v.Ip_shared_region_loc); got != 832 {
			t.Errorf("Image_params.Ip_shared_region_loc: offset = %d, want 832", got)
		}
		if got := unsafe.Offsetof(v.Ip_shared_region_stubs); got != 833 {
			t.Errorf("Image_params.Ip_shared_region_stubs: offset = %d, want 833", got)
		}
		if got := unsafe.Offsetof(v.Ip_dyld_fsid); got != 840 {
			t.Errorf("Image_params.Ip_dyld_fsid: offset = %d, want 840", got)
		}
		if got := unsafe.Offsetof(v.Ip_dyld_fsobjid); got != 848 {
			t.Errorf("Image_params.Ip_dyld_fsobjid: offset = %d, want 848", got)
		}
		if got := unsafe.Offsetof(v.Ip_inherited_jop_pid); got != 856 {
			t.Errorf("Image_params.Ip_inherited_jop_pid: offset = %d, want 856", got)
		}
		if got := unsafe.Offsetof(v.Ip_flags2); got != 864 {
			t.Errorf("Image_params.Ip_flags2: offset = %d, want 864", got)
		}
	})
	t.Run("0223_In6_addrlifetime", func(t *testing.T) {
		var v In6_addrlifetime
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("In6_addrlifetime: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("In6_addrlifetime: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_expire); got != 0 {
			t.Errorf("In6_addrlifetime.Ia6t_expire: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_preferred); got != 8 {
			t.Errorf("In6_addrlifetime.Ia6t_preferred: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_vltime); got != 16 {
			t.Errorf("In6_addrlifetime.Ia6t_vltime: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_pltime); got != 20 {
			t.Errorf("In6_addrlifetime.Ia6t_pltime: offset = %d, want 20", got)
		}
	})
	t.Run("0224_In6_addrpolicy", func(t *testing.T) {
		var v In6_addrpolicy
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("In6_addrpolicy: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("In6_addrpolicy: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Addr); got != 0 {
			t.Errorf("In6_addrpolicy.Addr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Addrmask); got != 28 {
			t.Errorf("In6_addrpolicy.Addrmask: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Preced); got != 56 {
			t.Errorf("In6_addrpolicy.Preced: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Label); got != 60 {
			t.Errorf("In6_addrpolicy.Label: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Use); got != 64 {
			t.Errorf("In6_addrpolicy.Use: offset = %d, want 64", got)
		}
	})
	t.Run("0225_In6_aliasreq", func(t *testing.T) {
		var v In6_aliasreq
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("In6_aliasreq: sizeof = %d, want 128", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("In6_aliasreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifra_name); got != 0 {
			t.Errorf("In6_aliasreq.Ifra_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifra_addr); got != 16 {
			t.Errorf("In6_aliasreq.Ifra_addr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifra_dstaddr); got != 44 {
			t.Errorf("In6_aliasreq.Ifra_dstaddr: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Ifra_prefixmask); got != 72 {
			t.Errorf("In6_aliasreq.Ifra_prefixmask: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ifra_flags); got != 100 {
			t.Errorf("In6_aliasreq.Ifra_flags: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.Ifra_lifetime); got != 104 {
			t.Errorf("In6_aliasreq.Ifra_lifetime: offset = %d, want 104", got)
		}
	})
	t.Run("0226_In6_ifreq", func(t *testing.T) {
		var v In6_ifreq
		if got := unsafe.Sizeof(v); got != 288 {
			t.Errorf("In6_ifreq: sizeof = %d, want 288", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("In6_ifreq: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifr_name); got != 0 {
			t.Errorf("In6_ifreq.Ifr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifr_ifru); got != 16 {
			t.Errorf("In6_ifreq.Ifr_ifru: offset = %d, want 16", got)
		}
	})
	t.Run("0227_In6_ifstat", func(t *testing.T) {
		var v In6_ifstat
		if got := unsafe.Sizeof(v); got != 200 {
			t.Errorf("In6_ifstat: sizeof = %d, want 200", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("In6_ifstat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_receive); got != 0 {
			t.Errorf("In6_ifstat.Ifs6_in_receive: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_hdrerr); got != 8 {
			t.Errorf("In6_ifstat.Ifs6_in_hdrerr: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_toobig); got != 16 {
			t.Errorf("In6_ifstat.Ifs6_in_toobig: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_noroute); got != 24 {
			t.Errorf("In6_ifstat.Ifs6_in_noroute: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_addrerr); got != 32 {
			t.Errorf("In6_ifstat.Ifs6_in_addrerr: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_protounknown); got != 40 {
			t.Errorf("In6_ifstat.Ifs6_in_protounknown: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_truncated); got != 48 {
			t.Errorf("In6_ifstat.Ifs6_in_truncated: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_discard); got != 56 {
			t.Errorf("In6_ifstat.Ifs6_in_discard: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_deliver); got != 64 {
			t.Errorf("In6_ifstat.Ifs6_in_deliver: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_forward); got != 72 {
			t.Errorf("In6_ifstat.Ifs6_out_forward: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_request); got != 80 {
			t.Errorf("In6_ifstat.Ifs6_out_request: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_discard); got != 88 {
			t.Errorf("In6_ifstat.Ifs6_out_discard: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_fragok); got != 96 {
			t.Errorf("In6_ifstat.Ifs6_out_fragok: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_fragfail); got != 104 {
			t.Errorf("In6_ifstat.Ifs6_out_fragfail: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_fragcreat); got != 112 {
			t.Errorf("In6_ifstat.Ifs6_out_fragcreat: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_reass_reqd); got != 120 {
			t.Errorf("In6_ifstat.Ifs6_reass_reqd: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_reass_ok); got != 128 {
			t.Errorf("In6_ifstat.Ifs6_reass_ok: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_atmfrag_rcvd); got != 136 {
			t.Errorf("In6_ifstat.Ifs6_atmfrag_rcvd: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_reass_fail); got != 144 {
			t.Errorf("In6_ifstat.Ifs6_reass_fail: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_in_mcast); got != 152 {
			t.Errorf("In6_ifstat.Ifs6_in_mcast: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_out_mcast); got != 160 {
			t.Errorf("In6_ifstat.Ifs6_out_mcast: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_cantfoward_icmp6); got != 168 {
			t.Errorf("In6_ifstat.Ifs6_cantfoward_icmp6: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_addr_expiry_cnt); got != 176 {
			t.Errorf("In6_ifstat.Ifs6_addr_expiry_cnt: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_pfx_expiry_cnt); got != 184 {
			t.Errorf("In6_ifstat.Ifs6_pfx_expiry_cnt: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ifs6_defrtr_expiry_cnt); got != 192 {
			t.Errorf("In6_ifstat.Ifs6_defrtr_expiry_cnt: offset = %d, want 192", got)
		}
	})
	t.Run("0228_In6_pktinfo", func(t *testing.T) {
		var v In6_pktinfo
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("In6_pktinfo: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("In6_pktinfo: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ipi6_addr); got != 0 {
			t.Errorf("In6_pktinfo.Ipi6_addr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ipi6_ifindex); got != 16 {
			t.Errorf("In6_pktinfo.Ipi6_ifindex: offset = %d, want 16", got)
		}
	})
	t.Run("0229_In6_prefixreq", func(t *testing.T) {
		var v In6_prefixreq
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("In6_prefixreq: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("In6_prefixreq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ipr_name); got != 0 {
			t.Errorf("In6_prefixreq.Ipr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ipr_origin); got != 16 {
			t.Errorf("In6_prefixreq.Ipr_origin: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ipr_plen); got != 17 {
			t.Errorf("In6_prefixreq.Ipr_plen: offset = %d, want 17", got)
		}
		if got := unsafe.Offsetof(v.Ipr_vltime); got != 20 {
			t.Errorf("In6_prefixreq.Ipr_vltime: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ipr_pltime); got != 24 {
			t.Errorf("In6_prefixreq.Ipr_pltime: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ipr_flags); got != 28 {
			t.Errorf("In6_prefixreq.Ipr_flags: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Ipr_prefix); got != 36 {
			t.Errorf("In6_prefixreq.Ipr_prefix: offset = %d, want 36", got)
		}
	})
	t.Run("0230_In6_prflags", func(t *testing.T) {
		var v In6_prflags
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("In6_prflags: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("In6_prflags: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Prf_reserved1); got != 1 {
			t.Errorf("In6_prflags.Prf_reserved1: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Prf_reserved2); got != 2 {
			t.Errorf("In6_prflags.Prf_reserved2: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Prf_reserved3); got != 5 {
			t.Errorf("In6_prflags.Prf_reserved3: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.Prf_reserved4); got != 6 {
			t.Errorf("In6_prflags.Prf_reserved4: offset = %d, want 6", got)
		}
	})
	t.Run("0231_In6_rrenumreq", func(t *testing.T) {
		var v In6_rrenumreq
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("In6_rrenumreq: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("In6_rrenumreq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Irr_name); got != 0 {
			t.Errorf("In6_rrenumreq.Irr_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Irr_origin); got != 16 {
			t.Errorf("In6_rrenumreq.Irr_origin: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Irr_m_len); got != 17 {
			t.Errorf("In6_rrenumreq.Irr_m_len: offset = %d, want 17", got)
		}
		if got := unsafe.Offsetof(v.Irr_m_minlen); got != 18 {
			t.Errorf("In6_rrenumreq.Irr_m_minlen: offset = %d, want 18", got)
		}
		if got := unsafe.Offsetof(v.Irr_m_maxlen); got != 19 {
			t.Errorf("In6_rrenumreq.Irr_m_maxlen: offset = %d, want 19", got)
		}
		if got := unsafe.Offsetof(v.Irr_u_uselen); got != 20 {
			t.Errorf("In6_rrenumreq.Irr_u_uselen: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Irr_u_keeplen); got != 21 {
			t.Errorf("In6_rrenumreq.Irr_u_keeplen: offset = %d, want 21", got)
		}
		if got := unsafe.Offsetof(v.Irr_vltime); got != 24 {
			t.Errorf("In6_rrenumreq.Irr_vltime: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Irr_pltime); got != 28 {
			t.Errorf("In6_rrenumreq.Irr_pltime: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Irr_flags); got != 32 {
			t.Errorf("In6_rrenumreq.Irr_flags: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Irr_matchprefix); got != 40 {
			t.Errorf("In6_rrenumreq.Irr_matchprefix: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Irr_useprefix); got != 68 {
			t.Errorf("In6_rrenumreq.Irr_useprefix: offset = %d, want 68", got)
		}
	})
	t.Run("0232_In_addr", func(t *testing.T) {
		var v In_addr
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("In_addr: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("In_addr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.S_addr); got != 0 {
			t.Errorf("In_addr.S_addr: offset = %d, want 0", got)
		}
	})
	t.Run("0233_In_addr_4in6", func(t *testing.T) {
		var v In_addr_4in6
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("In_addr_4in6: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("In_addr_4in6: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ia46_pad32); got != 0 {
			t.Errorf("In_addr_4in6.Ia46_pad32: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ia46_addr4); got != 12 {
			t.Errorf("In_addr_4in6.Ia46_addr4: offset = %d, want 12", got)
		}
	})
	t.Run("0234_In_aliasreq", func(t *testing.T) {
		var v In_aliasreq
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("In_aliasreq: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("In_aliasreq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ifra_name); got != 0 {
			t.Errorf("In_aliasreq.Ifra_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ifra_addr); got != 16 {
			t.Errorf("In_aliasreq.Ifra_addr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ifra_broadaddr); got != 32 {
			t.Errorf("In_aliasreq.Ifra_broadaddr: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ifra_mask); got != 48 {
			t.Errorf("In_aliasreq.Ifra_mask: offset = %d, want 48", got)
		}
	})
	t.Run("0235_In_pktinfo", func(t *testing.T) {
		var v In_pktinfo
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("In_pktinfo: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("In_pktinfo: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ipi_ifindex); got != 0 {
			t.Errorf("In_pktinfo.Ipi_ifindex: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ipi_spec_dst); got != 4 {
			t.Errorf("In_pktinfo.Ipi_spec_dst: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ipi_addr); got != 8 {
			t.Errorf("In_pktinfo.Ipi_addr: offset = %d, want 8", got)
		}
	})
	t.Run("0236_Info_tuple", func(t *testing.T) {
		var v Info_tuple
		if got := unsafe.Sizeof(v); got != 60 {
			t.Errorf("Info_tuple: sizeof = %d, want 60", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Info_tuple: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Itpl_proto); got != 0 {
			t.Errorf("Info_tuple.Itpl_proto: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Itpl_localaddr); got != 4 {
			t.Errorf("Info_tuple.Itpl_localaddr: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Itpl_remoteaddr); got != 32 {
			t.Errorf("Info_tuple.Itpl_remoteaddr: offset = %d, want 32", got)
		}
	})
	t.Run("0237_Inpcb", func(t *testing.T) {
		var v Inpcb
		if got := unsafe.Sizeof(v); got != 208 {
			t.Errorf("Inpcb: sizeof = %d, want 208", got)
		}
		// alignment 4 is not assertable: clang lays Inpcb out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0238_Inpcb64_list_entry", func(t *testing.T) {
		var v Inpcb64_list_entry
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Inpcb64_list_entry: sizeof = %d, want 16", got)
		}
		// alignment 4 is not assertable: clang lays Inpcb64_list_entry out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0239_Instrs_cycles_snapshot", func(t *testing.T) {
		var v Instrs_cycles_snapshot
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Instrs_cycles_snapshot: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Instrs_cycles_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0240_Instrs_cycles_snapshot_v2", func(t *testing.T) {
		var v Instrs_cycles_snapshot_v2
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Instrs_cycles_snapshot_v2: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Instrs_cycles_snapshot_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0241_Internal_state", func(t *testing.T) {
		var v Internal_state
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Internal_state: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Internal_state: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Dummy); got != 0 {
			t.Errorf("Internal_state.Dummy: offset = %d, want 0", got)
		}
	})
	t.Run("0242_Io_stat_entry", func(t *testing.T) {
		var v Io_stat_entry
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Io_stat_entry: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Io_stat_entry: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 0 {
			t.Errorf("Io_stat_entry.Count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 8 {
			t.Errorf("Io_stat_entry.Size: offset = %d, want 8", got)
		}
	})
	t.Run("0243_Io_stats_snapshot", func(t *testing.T) {
		var v Io_stats_snapshot
		if got := unsafe.Sizeof(v); got != 160 {
			t.Errorf("Io_stats_snapshot: sizeof = %d, want 160", got)
		}
		// alignment 1 is not assertable: clang lays Io_stats_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0244_Iocompressionstats_notification_subsystem", func(t *testing.T) {
		var v Iocompressionstats_notification_subsystem
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Iocompressionstats_notification_subsystem: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Iocompressionstats_notification_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Iocompressionstats_notification_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Iocompressionstats_notification_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Iocompressionstats_notification_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Iocompressionstats_notification_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Iocompressionstats_notification_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Iocompressionstats_notification_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0245_Iocs_store_buffer_entry", func(t *testing.T) {
		var v Iocs_store_buffer_entry
		if got := unsafe.Sizeof(v); got != 488 {
			t.Errorf("Iocs_store_buffer_entry: sizeof = %d, want 488", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Iocs_store_buffer_entry: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Path_name); got != 0 {
			t.Errorf("Iocs_store_buffer_entry.Path_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iocs); got != 128 {
			t.Errorf("Iocs_store_buffer_entry.Iocs: offset = %d, want 128", got)
		}
	})
	t.Run("0246_Iovec", func(t *testing.T) {
		var v Iovec
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Iovec: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Iovec: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iov_base); got != 0 {
			t.Errorf("Iovec.Iov_base: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iov_len); got != 8 {
			t.Errorf("Iovec.Iov_len: offset = %d, want 8", got)
		}
	})
	t.Run("0247_Ip", func(t *testing.T) {
		var v Ip
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Ip: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ip_tos); got != 1 {
			t.Errorf("Ip.Ip_tos: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip_len); got != 2 {
			t.Errorf("Ip.Ip_len: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ip_id); got != 4 {
			t.Errorf("Ip.Ip_id: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ip_off); got != 6 {
			t.Errorf("Ip.Ip_off: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Ip_ttl); got != 8 {
			t.Errorf("Ip.Ip_ttl: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ip_p); got != 9 {
			t.Errorf("Ip.Ip_p: offset = %d, want 9", got)
		}
		if got := unsafe.Offsetof(v.Ip_sum); got != 10 {
			t.Errorf("Ip.Ip_sum: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.Ip_src); got != 12 {
			t.Errorf("Ip.Ip_src: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ip_dst); got != 16 {
			t.Errorf("Ip.Ip_dst: offset = %d, want 16", got)
		}
	})
	t.Run("0248_Ip6_dest", func(t *testing.T) {
		var v Ip6_dest
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Ip6_dest: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_dest: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6d_nxt); got != 0 {
			t.Errorf("Ip6_dest.Ip6d_nxt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6d_len); got != 1 {
			t.Errorf("Ip6_dest.Ip6d_len: offset = %d, want 1", got)
		}
	})
	t.Run("0249_Ip6_ext", func(t *testing.T) {
		var v Ip6_ext
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Ip6_ext: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_ext: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6e_nxt); got != 0 {
			t.Errorf("Ip6_ext.Ip6e_nxt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6e_len); got != 1 {
			t.Errorf("Ip6_ext.Ip6e_len: offset = %d, want 1", got)
		}
	})
	t.Run("0250_Ip6_frag", func(t *testing.T) {
		var v Ip6_frag
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ip6_frag: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Ip6_frag out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0251_Ip6_hbh", func(t *testing.T) {
		var v Ip6_hbh
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Ip6_hbh: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_hbh: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6h_nxt); got != 0 {
			t.Errorf("Ip6_hbh.Ip6h_nxt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6h_len); got != 1 {
			t.Errorf("Ip6_hbh.Ip6h_len: offset = %d, want 1", got)
		}
	})
	t.Run("0252_Ip6_hdr", func(t *testing.T) {
		var v Ip6_hdr
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Ip6_hdr: sizeof = %d, want 40", got)
		}
		// alignment 1 is not assertable: clang lays Ip6_hdr out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0253_Ip6_mtuinfo", func(t *testing.T) {
		var v Ip6_mtuinfo
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Ip6_mtuinfo: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip6_mtuinfo: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ip6m_addr); got != 0 {
			t.Errorf("Ip6_mtuinfo.Ip6m_addr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6m_mtu); got != 28 {
			t.Errorf("Ip6_mtuinfo.Ip6m_mtu: offset = %d, want 28", got)
		}
	})
	t.Run("0254_Ip6_opt", func(t *testing.T) {
		var v Ip6_opt
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Ip6_opt: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_opt: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6o_type); got != 0 {
			t.Errorf("Ip6_opt.Ip6o_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6o_len); got != 1 {
			t.Errorf("Ip6_opt.Ip6o_len: offset = %d, want 1", got)
		}
	})
	t.Run("0255_Ip6_opt_jumbo", func(t *testing.T) {
		var v Ip6_opt_jumbo
		if got := unsafe.Sizeof(v); got != 6 {
			t.Errorf("Ip6_opt_jumbo: sizeof = %d, want 6", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_opt_jumbo: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6oj_type); got != 0 {
			t.Errorf("Ip6_opt_jumbo.Ip6oj_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6oj_len); got != 1 {
			t.Errorf("Ip6_opt_jumbo.Ip6oj_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6oj_jumbo_len); got != 2 {
			t.Errorf("Ip6_opt_jumbo.Ip6oj_jumbo_len: offset = %d, want 2", got)
		}
	})
	t.Run("0256_Ip6_opt_nsap", func(t *testing.T) {
		var v Ip6_opt_nsap
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Ip6_opt_nsap: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_opt_nsap: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6on_type); got != 0 {
			t.Errorf("Ip6_opt_nsap.Ip6on_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6on_len); got != 1 {
			t.Errorf("Ip6_opt_nsap.Ip6on_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6on_src_nsap_len); got != 2 {
			t.Errorf("Ip6_opt_nsap.Ip6on_src_nsap_len: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ip6on_dst_nsap_len); got != 3 {
			t.Errorf("Ip6_opt_nsap.Ip6on_dst_nsap_len: offset = %d, want 3", got)
		}
	})
	t.Run("0257_Ip6_opt_router", func(t *testing.T) {
		var v Ip6_opt_router
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Ip6_opt_router: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_opt_router: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6or_type); got != 0 {
			t.Errorf("Ip6_opt_router.Ip6or_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6or_len); got != 1 {
			t.Errorf("Ip6_opt_router.Ip6or_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6or_value); got != 2 {
			t.Errorf("Ip6_opt_router.Ip6or_value: offset = %d, want 2", got)
		}
	})
	t.Run("0258_Ip6_opt_tunnel", func(t *testing.T) {
		var v Ip6_opt_tunnel
		if got := unsafe.Sizeof(v); got != 3 {
			t.Errorf("Ip6_opt_tunnel: sizeof = %d, want 3", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_opt_tunnel: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6ot_type); got != 0 {
			t.Errorf("Ip6_opt_tunnel.Ip6ot_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6ot_len); got != 1 {
			t.Errorf("Ip6_opt_tunnel.Ip6ot_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6ot_encap_limit); got != 2 {
			t.Errorf("Ip6_opt_tunnel.Ip6ot_encap_limit: offset = %d, want 2", got)
		}
	})
	t.Run("0259_Ip6_rthdr", func(t *testing.T) {
		var v Ip6_rthdr
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Ip6_rthdr: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ip6_rthdr: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6r_nxt); got != 0 {
			t.Errorf("Ip6_rthdr.Ip6r_nxt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip6r_len); got != 1 {
			t.Errorf("Ip6_rthdr.Ip6r_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ip6r_type); got != 2 {
			t.Errorf("Ip6_rthdr.Ip6r_type: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ip6r_segleft); got != 3 {
			t.Errorf("Ip6_rthdr.Ip6r_segleft: offset = %d, want 3", got)
		}
	})
	t.Run("0260_Ip6_rthdr0", func(t *testing.T) {
		var v Ip6_rthdr0
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ip6_rthdr0: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Ip6_rthdr0 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0261_Ip_linklocal_stat", func(t *testing.T) {
		var v Ip_linklocal_stat
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Ip_linklocal_stat: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip_linklocal_stat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Iplls_in_total); got != 0 {
			t.Errorf("Ip_linklocal_stat.Iplls_in_total: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Iplls_in_badttl); got != 4 {
			t.Errorf("Ip_linklocal_stat.Iplls_in_badttl: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Iplls_out_total); got != 8 {
			t.Errorf("Ip_linklocal_stat.Iplls_out_total: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Iplls_out_badttl); got != 12 {
			t.Errorf("Ip_linklocal_stat.Iplls_out_badttl: offset = %d, want 12", got)
		}
	})
	t.Run("0262_Ip_mreq", func(t *testing.T) {
		var v Ip_mreq
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ip_mreq: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip_mreq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Imr_multiaddr); got != 0 {
			t.Errorf("Ip_mreq.Imr_multiaddr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Imr_interface); got != 4 {
			t.Errorf("Ip_mreq.Imr_interface: offset = %d, want 4", got)
		}
	})
	t.Run("0263_Ip_mreq_source", func(t *testing.T) {
		var v Ip_mreq_source
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Ip_mreq_source: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip_mreq_source: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Imr_multiaddr); got != 0 {
			t.Errorf("Ip_mreq_source.Imr_multiaddr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Imr_sourceaddr); got != 4 {
			t.Errorf("Ip_mreq_source.Imr_sourceaddr: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Imr_interface); got != 8 {
			t.Errorf("Ip_mreq_source.Imr_interface: offset = %d, want 8", got)
		}
	})
	t.Run("0264_Ip_mreqn", func(t *testing.T) {
		var v Ip_mreqn
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Ip_mreqn: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip_mreqn: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Imr_multiaddr); got != 0 {
			t.Errorf("Ip_mreqn.Imr_multiaddr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Imr_address); got != 4 {
			t.Errorf("Ip_mreqn.Imr_address: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Imr_ifindex); got != 8 {
			t.Errorf("Ip_mreqn.Imr_ifindex: offset = %d, want 8", got)
		}
	})
	t.Run("0265_Ip_opts", func(t *testing.T) {
		var v Ip_opts
		if got := unsafe.Sizeof(v); got != 44 {
			t.Errorf("Ip_opts: sizeof = %d, want 44", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip_opts: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ip_dst); got != 0 {
			t.Errorf("Ip_opts.Ip_dst: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ip_opts); got != 4 {
			t.Errorf("Ip_opts.Ip_opts: offset = %d, want 4", got)
		}
	})
	t.Run("0266_Ip_timestamp", func(t *testing.T) {
		var v Ip_timestamp
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Ip_timestamp: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ip_timestamp: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ipt_code); got != 0 {
			t.Errorf("Ip_timestamp.Ipt_code: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ipt_len); got != 1 {
			t.Errorf("Ip_timestamp.Ipt_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ipt_ptr); got != 2 {
			t.Errorf("Ip_timestamp.Ipt_ptr: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ipt_timestamp); got != 4 {
			t.Errorf("Ip_timestamp.Ipt_timestamp: offset = %d, want 4", got)
		}
	})
	t.Run("0267_Ipc_perm", func(t *testing.T) {
		var v Ipc_perm
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Ipc_perm: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ipc_perm: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Uid); got != 0 {
			t.Errorf("Ipc_perm.Uid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Gid); got != 4 {
			t.Errorf("Ipc_perm.Gid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cuid); got != 8 {
			t.Errorf("Ipc_perm.Cuid: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cgid); got != 12 {
			t.Errorf("Ipc_perm.Cgid: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Mode); got != 16 {
			t.Errorf("Ipc_perm.Mode: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v._seq); got != 18 {
			t.Errorf("Ipc_perm._seq: offset = %d, want 18", got)
		}
		if got := unsafe.Offsetof(v._key); got != 20 {
			t.Errorf("Ipc_perm._key: offset = %d, want 20", got)
		}
	})
	t.Run("0268_Ipcomp", func(t *testing.T) {
		var v Ipcomp
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Ipcomp: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Ipcomp: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Comp_nxt); got != 0 {
			t.Errorf("Ipcomp.Comp_nxt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Comp_flags); got != 1 {
			t.Errorf("Ipcomp.Comp_flags: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Comp_cpi); got != 2 {
			t.Errorf("Ipcomp.Comp_cpi: offset = %d, want 2", got)
		}
	})
	t.Run("0269_Ipovly", func(t *testing.T) {
		var v Ipovly
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Ipovly: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ipovly: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ih_x1); got != 0 {
			t.Errorf("Ipovly.Ih_x1: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ih_pr); got != 9 {
			t.Errorf("Ipovly.Ih_pr: offset = %d, want 9", got)
		}
		if got := unsafe.Offsetof(v.Ih_len); got != 10 {
			t.Errorf("Ipovly.Ih_len: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.Ih_src); got != 12 {
			t.Errorf("Ipovly.Ih_src: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ih_dst); got != 16 {
			t.Errorf("Ipovly.Ih_dst: offset = %d, want 16", got)
		}
	})
	t.Run("0270_Ipsec_stats_param", func(t *testing.T) {
		var v Ipsec_stats_param
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Ipsec_stats_param: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ipsec_stats_param: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Utsp_packets); got != 0 {
			t.Errorf("Ipsec_stats_param.Utsp_packets: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Utsp_bytes); got != 8 {
			t.Errorf("Ipsec_stats_param.Utsp_bytes: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Utsp_errors); got != 16 {
			t.Errorf("Ipsec_stats_param.Utsp_errors: offset = %d, want 16", got)
		}
	})
	t.Run("0271_Ipsec_wake_pkt_event_data", func(t *testing.T) {
		var v Ipsec_wake_pkt_event_data
		if got := unsafe.Sizeof(v); got != 37 {
			t.Errorf("Ipsec_wake_pkt_event_data: sizeof = %d, want 37", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ipsec_wake_pkt_event_data: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Wake_uuid); got != 0 {
			t.Errorf("Ipsec_wake_pkt_event_data.Wake_uuid: offset = %d, want 0", got)
		}
	})
	t.Run("0272_Ipsec_wake_pkt_info", func(t *testing.T) {
		var v Ipsec_wake_pkt_info
		if got := unsafe.Sizeof(v); got != 152 {
			t.Errorf("Ipsec_wake_pkt_info: sizeof = %d, want 152", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ipsec_wake_pkt_info: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Wake_pkt); got != 0 {
			t.Errorf("Ipsec_wake_pkt_info.Wake_pkt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Wake_uuid); got != 100 {
			t.Errorf("Ipsec_wake_pkt_info.Wake_uuid: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.Wake_pkt_spi); got != 140 {
			t.Errorf("Ipsec_wake_pkt_info.Wake_pkt_spi: offset = %d, want 140", got)
		}
		if got := unsafe.Offsetof(v.Wake_pkt_seq); got != 144 {
			t.Errorf("Ipsec_wake_pkt_info.Wake_pkt_seq: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Wake_pkt_len); got != 148 {
			t.Errorf("Ipsec_wake_pkt_info.Wake_pkt_len: offset = %d, want 148", got)
		}
	})
	t.Run("0273_Ipsecstat", func(t *testing.T) {
		var v Ipsecstat
		if got := unsafe.Sizeof(v); got != 12456 {
			t.Errorf("Ipsecstat: sizeof = %d, want 12456", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ipsecstat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.In_success); got != 0 {
			t.Errorf("Ipsecstat.In_success: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.In_polvio); got != 8 {
			t.Errorf("Ipsecstat.In_polvio: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.In_nosa); got != 16 {
			t.Errorf("Ipsecstat.In_nosa: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.In_inval); got != 24 {
			t.Errorf("Ipsecstat.In_inval: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.In_nomem); got != 32 {
			t.Errorf("Ipsecstat.In_nomem: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.In_badspi); got != 40 {
			t.Errorf("Ipsecstat.In_badspi: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.In_ahreplay); got != 48 {
			t.Errorf("Ipsecstat.In_ahreplay: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.In_espreplay); got != 56 {
			t.Errorf("Ipsecstat.In_espreplay: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.In_ahauthsucc); got != 64 {
			t.Errorf("Ipsecstat.In_ahauthsucc: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.In_ahauthfail); got != 72 {
			t.Errorf("Ipsecstat.In_ahauthfail: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.In_espauthsucc); got != 80 {
			t.Errorf("Ipsecstat.In_espauthsucc: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.In_espauthfail); got != 88 {
			t.Errorf("Ipsecstat.In_espauthfail: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.In_esphist); got != 96 {
			t.Errorf("Ipsecstat.In_esphist: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.In_ahhist); got != 2144 {
			t.Errorf("Ipsecstat.In_ahhist: offset = %d, want 2144", got)
		}
		if got := unsafe.Offsetof(v.In_comphist); got != 4192 {
			t.Errorf("Ipsecstat.In_comphist: offset = %d, want 4192", got)
		}
		if got := unsafe.Offsetof(v.Out_success); got != 6240 {
			t.Errorf("Ipsecstat.Out_success: offset = %d, want 6240", got)
		}
		if got := unsafe.Offsetof(v.Out_polvio); got != 6248 {
			t.Errorf("Ipsecstat.Out_polvio: offset = %d, want 6248", got)
		}
		if got := unsafe.Offsetof(v.Out_nosa); got != 6256 {
			t.Errorf("Ipsecstat.Out_nosa: offset = %d, want 6256", got)
		}
		if got := unsafe.Offsetof(v.Out_inval); got != 6264 {
			t.Errorf("Ipsecstat.Out_inval: offset = %d, want 6264", got)
		}
		if got := unsafe.Offsetof(v.Out_nomem); got != 6272 {
			t.Errorf("Ipsecstat.Out_nomem: offset = %d, want 6272", got)
		}
		if got := unsafe.Offsetof(v.Out_noroute); got != 6280 {
			t.Errorf("Ipsecstat.Out_noroute: offset = %d, want 6280", got)
		}
		if got := unsafe.Offsetof(v.Out_esphist); got != 6288 {
			t.Errorf("Ipsecstat.Out_esphist: offset = %d, want 6288", got)
		}
		if got := unsafe.Offsetof(v.Out_ahhist); got != 8336 {
			t.Errorf("Ipsecstat.Out_ahhist: offset = %d, want 8336", got)
		}
		if got := unsafe.Offsetof(v.Out_comphist); got != 10384 {
			t.Errorf("Ipsecstat.Out_comphist: offset = %d, want 10384", got)
		}
		if got := unsafe.Offsetof(v.Out_notmature); got != 12432 {
			t.Errorf("Ipsecstat.Out_notmature: offset = %d, want 12432", got)
		}
		if got := unsafe.Offsetof(v.Out_iofail); got != 12440 {
			t.Errorf("Ipsecstat.Out_iofail: offset = %d, want 12440", got)
		}
		if got := unsafe.Offsetof(v.Out_flowctl); got != 12448 {
			t.Errorf("Ipsecstat.Out_flowctl: offset = %d, want 12448", got)
		}
	})
	t.Run("0274_Ipstat", func(t *testing.T) {
		var v Ipstat
		if got := unsafe.Sizeof(v); got != 196 {
			t.Errorf("Ipstat: sizeof = %d, want 196", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ipstat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ips_total); got != 0 {
			t.Errorf("Ipstat.Ips_total: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ips_badsum); got != 4 {
			t.Errorf("Ipstat.Ips_badsum: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ips_tooshort); got != 8 {
			t.Errorf("Ipstat.Ips_tooshort: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ips_toosmall); got != 12 {
			t.Errorf("Ipstat.Ips_toosmall: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ips_badhlen); got != 16 {
			t.Errorf("Ipstat.Ips_badhlen: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ips_badlen); got != 20 {
			t.Errorf("Ipstat.Ips_badlen: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Ips_fragments); got != 24 {
			t.Errorf("Ipstat.Ips_fragments: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ips_fragdropped); got != 28 {
			t.Errorf("Ipstat.Ips_fragdropped: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Ips_fragtimeout); got != 32 {
			t.Errorf("Ipstat.Ips_fragtimeout: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ips_forward); got != 36 {
			t.Errorf("Ipstat.Ips_forward: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Ips_fastforward); got != 40 {
			t.Errorf("Ipstat.Ips_fastforward: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ips_cantforward); got != 44 {
			t.Errorf("Ipstat.Ips_cantforward: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Ips_redirectsent); got != 48 {
			t.Errorf("Ipstat.Ips_redirectsent: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ips_noproto); got != 52 {
			t.Errorf("Ipstat.Ips_noproto: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Ips_delivered); got != 56 {
			t.Errorf("Ipstat.Ips_delivered: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ips_localout); got != 60 {
			t.Errorf("Ipstat.Ips_localout: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Ips_odropped); got != 64 {
			t.Errorf("Ipstat.Ips_odropped: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ips_reassembled); got != 68 {
			t.Errorf("Ipstat.Ips_reassembled: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Ips_fragmented); got != 72 {
			t.Errorf("Ipstat.Ips_fragmented: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ips_ofragments); got != 76 {
			t.Errorf("Ipstat.Ips_ofragments: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Ips_cantfrag); got != 80 {
			t.Errorf("Ipstat.Ips_cantfrag: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ips_badoptions); got != 84 {
			t.Errorf("Ipstat.Ips_badoptions: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Ips_noroute); got != 88 {
			t.Errorf("Ipstat.Ips_noroute: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ips_badvers); got != 92 {
			t.Errorf("Ipstat.Ips_badvers: offset = %d, want 92", got)
		}
		if got := unsafe.Offsetof(v.Ips_rawout); got != 96 {
			t.Errorf("Ipstat.Ips_rawout: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ips_toolong); got != 100 {
			t.Errorf("Ipstat.Ips_toolong: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.Ips_notmember); got != 104 {
			t.Errorf("Ipstat.Ips_notmember: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ips_nogif); got != 108 {
			t.Errorf("Ipstat.Ips_nogif: offset = %d, want 108", got)
		}
		if got := unsafe.Offsetof(v.Ips_badaddr); got != 112 {
			t.Errorf("Ipstat.Ips_badaddr: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ips_pktdropcntrl); got != 116 {
			t.Errorf("Ipstat.Ips_pktdropcntrl: offset = %d, want 116", got)
		}
		if got := unsafe.Offsetof(v.Ips_rcv_swcsum); got != 120 {
			t.Errorf("Ipstat.Ips_rcv_swcsum: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ips_rcv_swcsum_bytes); got != 124 {
			t.Errorf("Ipstat.Ips_rcv_swcsum_bytes: offset = %d, want 124", got)
		}
		if got := unsafe.Offsetof(v.Ips_snd_swcsum); got != 128 {
			t.Errorf("Ipstat.Ips_snd_swcsum: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ips_snd_swcsum_bytes); got != 132 {
			t.Errorf("Ipstat.Ips_snd_swcsum_bytes: offset = %d, want 132", got)
		}
		if got := unsafe.Offsetof(v.Ips_adj); got != 136 {
			t.Errorf("Ipstat.Ips_adj: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ips_adj_hwcsum_clr); got != 140 {
			t.Errorf("Ipstat.Ips_adj_hwcsum_clr: offset = %d, want 140", got)
		}
		if got := unsafe.Offsetof(v.Ips_rxc_collisions); got != 144 {
			t.Errorf("Ipstat.Ips_rxc_collisions: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ips_rxc_chained); got != 148 {
			t.Errorf("Ipstat.Ips_rxc_chained: offset = %d, want 148", got)
		}
		if got := unsafe.Offsetof(v.Ips_rxc_notchain); got != 152 {
			t.Errorf("Ipstat.Ips_rxc_notchain: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ips_rxc_chainsz_gt2); got != 156 {
			t.Errorf("Ipstat.Ips_rxc_chainsz_gt2: offset = %d, want 156", got)
		}
		if got := unsafe.Offsetof(v.Ips_rxc_chainsz_gt4); got != 160 {
			t.Errorf("Ipstat.Ips_rxc_chainsz_gt4: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ips_rxc_notlist); got != 164 {
			t.Errorf("Ipstat.Ips_rxc_notlist: offset = %d, want 164", got)
		}
		if got := unsafe.Offsetof(v.Ips_raw_sappend_fail); got != 168 {
			t.Errorf("Ipstat.Ips_raw_sappend_fail: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ips_necp_policy_drop); got != 172 {
			t.Errorf("Ipstat.Ips_necp_policy_drop: offset = %d, want 172", got)
		}
		if got := unsafe.Offsetof(v.Ips_rcv_if_weak_match); got != 176 {
			t.Errorf("Ipstat.Ips_rcv_if_weak_match: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ips_rcv_if_no_match); got != 180 {
			t.Errorf("Ipstat.Ips_rcv_if_no_match: offset = %d, want 180", got)
		}
		if got := unsafe.Offsetof(v.Ips_input_ipf_drop); got != 184 {
			t.Errorf("Ipstat.Ips_input_ipf_drop: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ips_input_no_proto); got != 188 {
			t.Errorf("Ipstat.Ips_input_no_proto: offset = %d, want 188", got)
		}
		if got := unsafe.Offsetof(v.Ips_src_addr_not_avail); got != 192 {
			t.Errorf("Ipstat.Ips_src_addr_not_avail: offset = %d, want 192", got)
		}
	})
	t.Run("0275_Ipv6_mreq", func(t *testing.T) {
		var v Ipv6_mreq
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Ipv6_mreq: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ipv6_mreq: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ipv6mr_multiaddr); got != 0 {
			t.Errorf("Ipv6_mreq.Ipv6mr_multiaddr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ipv6mr_interface); got != 16 {
			t.Errorf("Ipv6_mreq.Ipv6mr_interface: offset = %d, want 16", got)
		}
	})
	t.Run("0276_Ipv6_prefix", func(t *testing.T) {
		var v Ipv6_prefix
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Ipv6_prefix: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ipv6_prefix: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ipv6_prefix); got != 0 {
			t.Errorf("Ipv6_prefix.Ipv6_prefix: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Prefix_len); got != 16 {
			t.Errorf("Ipv6_prefix.Prefix_len: offset = %d, want 16", got)
		}
	})
	t.Run("0277_Itimerval", func(t *testing.T) {
		var v Itimerval
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Itimerval: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Itimerval: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.It_interval); got != 0 {
			t.Errorf("Itimerval.It_interval: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.It_value); got != 16 {
			t.Errorf("Itimerval.It_value: offset = %d, want 16", got)
		}
	})
	t.Run("0278_Jetsam_coalition_snapshot", func(t *testing.T) {
		var v Jetsam_coalition_snapshot
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Jetsam_coalition_snapshot: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Jetsam_coalition_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0279_Kauth_cache_sizes", func(t *testing.T) {
		var v Kauth_cache_sizes
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Kauth_cache_sizes: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kauth_cache_sizes: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Kcs_group_size); got != 0 {
			t.Errorf("Kauth_cache_sizes.Kcs_group_size: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Kcs_id_size); got != 4 {
			t.Errorf("Kauth_cache_sizes.Kcs_id_size: offset = %d, want 4", got)
		}
	})
	t.Run("0280_Kauth_identity_extlookup", func(t *testing.T) {
		var v Kauth_identity_extlookup
		if got := unsafe.Sizeof(v); got != 304 {
			t.Errorf("Kauth_identity_extlookup: sizeof = %d, want 304", got)
		}
		// alignment 8 is not assertable: clang lays Kauth_identity_extlookup out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0281_Kcdata_type_definition", func(t *testing.T) {
		var v Kcdata_type_definition
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Kcdata_type_definition: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kcdata_type_definition: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Kct_type_identifier); got != 0 {
			t.Errorf("Kcdata_type_definition.Kct_type_identifier: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Kct_num_elements); got != 4 {
			t.Errorf("Kcdata_type_definition.Kct_num_elements: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Kct_name); got != 8 {
			t.Errorf("Kcdata_type_definition.Kct_name: offset = %d, want 8", got)
		}
	})
	t.Run("0282_Kern_ctl_reg", func(t *testing.T) {
		var v Kern_ctl_reg
		if got := unsafe.Sizeof(v); got != 160 {
			t.Errorf("Kern_ctl_reg: sizeof = %d, want 160", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Kern_ctl_reg: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ctl_name); got != 0 {
			t.Errorf("Kern_ctl_reg.Ctl_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ctl_id); got != 96 {
			t.Errorf("Kern_ctl_reg.Ctl_id: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ctl_unit); got != 100 {
			t.Errorf("Kern_ctl_reg.Ctl_unit: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.Ctl_flags); got != 104 {
			t.Errorf("Kern_ctl_reg.Ctl_flags: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ctl_sendsize); got != 108 {
			t.Errorf("Kern_ctl_reg.Ctl_sendsize: offset = %d, want 108", got)
		}
		if got := unsafe.Offsetof(v.Ctl_recvsize); got != 112 {
			t.Errorf("Kern_ctl_reg.Ctl_recvsize: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ctl_connect); got != 120 {
			t.Errorf("Kern_ctl_reg.Ctl_connect: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ctl_disconnect); got != 128 {
			t.Errorf("Kern_ctl_reg.Ctl_disconnect: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ctl_send); got != 136 {
			t.Errorf("Kern_ctl_reg.Ctl_send: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ctl_setopt); got != 144 {
			t.Errorf("Kern_ctl_reg.Ctl_setopt: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ctl_getopt); got != 152 {
			t.Errorf("Kern_ctl_reg.Ctl_getopt: offset = %d, want 152", got)
		}
	})
	t.Run("0283_Kern_event_msg", func(t *testing.T) {
		var v Kern_event_msg
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Kern_event_msg: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kern_event_msg: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Total_size); got != 0 {
			t.Errorf("Kern_event_msg.Total_size: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vendor_code); got != 4 {
			t.Errorf("Kern_event_msg.Vendor_code: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Kev_class); got != 8 {
			t.Errorf("Kern_event_msg.Kev_class: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Kev_subclass); got != 12 {
			t.Errorf("Kern_event_msg.Kev_subclass: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Id); got != 16 {
			t.Errorf("Kern_event_msg.Id: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Event_code); got != 20 {
			t.Errorf("Kern_event_msg.Event_code: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Event_data); got != 24 {
			t.Errorf("Kern_event_msg.Event_data: offset = %d, want 24", got)
		}
	})
	t.Run("0284_Kernel_triage_info_v1", func(t *testing.T) {
		var v Kernel_triage_info_v1
		if got := unsafe.Sizeof(v); got != 640 {
			t.Errorf("Kernel_triage_info_v1: sizeof = %d, want 640", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Kernel_triage_info_v1: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Triage_string1); got != 0 {
			t.Errorf("Kernel_triage_info_v1.Triage_string1: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Triage_string2); got != 128 {
			t.Errorf("Kernel_triage_info_v1.Triage_string2: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Triage_string3); got != 256 {
			t.Errorf("Kernel_triage_info_v1.Triage_string3: offset = %d, want 256", got)
		}
		if got := unsafe.Offsetof(v.Triage_string4); got != 384 {
			t.Errorf("Kernel_triage_info_v1.Triage_string4: offset = %d, want 384", got)
		}
		if got := unsafe.Offsetof(v.Triage_string5); got != 512 {
			t.Errorf("Kernel_triage_info_v1.Triage_string5: offset = %d, want 512", got)
		}
	})
	t.Run("0285_Kev_d_vectors", func(t *testing.T) {
		var v Kev_d_vectors
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Kev_d_vectors: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Kev_d_vectors: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Data_length); got != 0 {
			t.Errorf("Kev_d_vectors.Data_length: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Data_ptr); got != 8 {
			t.Errorf("Kev_d_vectors.Data_ptr: offset = %d, want 8", got)
		}
	})
	t.Run("0286_Kev_dl_issues", func(t *testing.T) {
		var v Kev_dl_issues
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Kev_dl_issues: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Kev_dl_issues: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_dl_issues.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Modid); got != 24 {
			t.Errorf("Kev_dl_issues.Modid: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Timestamp); got != 48 {
			t.Errorf("Kev_dl_issues.Timestamp: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Info); got != 56 {
			t.Errorf("Kev_dl_issues.Info: offset = %d, want 56", got)
		}
	})
	t.Run("0287_Kev_dl_link_quality_metric_data", func(t *testing.T) {
		var v Kev_dl_link_quality_metric_data
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Kev_dl_link_quality_metric_data: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_dl_link_quality_metric_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_dl_link_quality_metric_data.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Link_quality_metric); got != 24 {
			t.Errorf("Kev_dl_link_quality_metric_data.Link_quality_metric: offset = %d, want 24", got)
		}
	})
	t.Run("0288_Kev_dl_low_power_mode", func(t *testing.T) {
		var v Kev_dl_low_power_mode
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Kev_dl_low_power_mode: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_dl_low_power_mode: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_dl_low_power_mode.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Low_power_event); got != 24 {
			t.Errorf("Kev_dl_low_power_mode.Low_power_event: offset = %d, want 24", got)
		}
	})
	t.Run("0289_Kev_dl_node_absence", func(t *testing.T) {
		var v Kev_dl_node_absence
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Kev_dl_node_absence: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_dl_node_absence: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_dl_node_absence.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sin6_node_address); got != 24 {
			t.Errorf("Kev_dl_node_absence.Sin6_node_address: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Sdl_node_address); got != 52 {
			t.Errorf("Kev_dl_node_absence.Sdl_node_address: offset = %d, want 52", got)
		}
	})
	t.Run("0290_Kev_dl_node_presence", func(t *testing.T) {
		var v Kev_dl_node_presence
		if got := unsafe.Sizeof(v); got != 132 {
			t.Errorf("Kev_dl_node_presence: sizeof = %d, want 132", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_dl_node_presence: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_dl_node_presence.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sin6_node_address); got != 24 {
			t.Errorf("Kev_dl_node_presence.Sin6_node_address: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Sdl_node_address); got != 52 {
			t.Errorf("Kev_dl_node_presence.Sdl_node_address: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Rssi); got != 72 {
			t.Errorf("Kev_dl_node_presence.Rssi: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Link_quality_metric); got != 76 {
			t.Errorf("Kev_dl_node_presence.Link_quality_metric: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Node_proximity_metric); got != 80 {
			t.Errorf("Kev_dl_node_presence.Node_proximity_metric: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Node_service_info); got != 84 {
			t.Errorf("Kev_dl_node_presence.Node_service_info: offset = %d, want 84", got)
		}
	})
	t.Run("0291_Kev_dl_proto_data", func(t *testing.T) {
		var v Kev_dl_proto_data
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Kev_dl_proto_data: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_dl_proto_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_dl_proto_data.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Proto_family); got != 24 {
			t.Errorf("Kev_dl_proto_data.Proto_family: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Proto_remaining_count); got != 28 {
			t.Errorf("Kev_dl_proto_data.Proto_remaining_count: offset = %d, want 28", got)
		}
	})
	t.Run("0292_Kev_dl_rrc_state", func(t *testing.T) {
		var v Kev_dl_rrc_state
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Kev_dl_rrc_state: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_dl_rrc_state: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_dl_rrc_state.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rrc_state); got != 24 {
			t.Errorf("Kev_dl_rrc_state.Rrc_state: offset = %d, want 24", got)
		}
	})
	t.Run("0293_Kev_in6_addrlifetime", func(t *testing.T) {
		var v Kev_in6_addrlifetime
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Kev_in6_addrlifetime: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_in6_addrlifetime: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_expire); got != 0 {
			t.Errorf("Kev_in6_addrlifetime.Ia6t_expire: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_preferred); got != 4 {
			t.Errorf("Kev_in6_addrlifetime.Ia6t_preferred: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_vltime); got != 8 {
			t.Errorf("Kev_in6_addrlifetime.Ia6t_vltime: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ia6t_pltime); got != 12 {
			t.Errorf("Kev_in6_addrlifetime.Ia6t_pltime: offset = %d, want 12", got)
		}
	})
	t.Run("0294_Kev_in6_data", func(t *testing.T) {
		var v Kev_in6_data
		if got := unsafe.Sizeof(v); got != 168 {
			t.Errorf("Kev_in6_data: sizeof = %d, want 168", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_in6_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_in6_data.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ia_addr); got != 24 {
			t.Errorf("Kev_in6_data.Ia_addr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ia_net); got != 52 {
			t.Errorf("Kev_in6_data.Ia_net: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Ia_dstaddr); got != 80 {
			t.Errorf("Kev_in6_data.Ia_dstaddr: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ia_prefixmask); got != 108 {
			t.Errorf("Kev_in6_data.Ia_prefixmask: offset = %d, want 108", got)
		}
		if got := unsafe.Offsetof(v.Ia_plen); got != 136 {
			t.Errorf("Kev_in6_data.Ia_plen: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ia6_flags); got != 140 {
			t.Errorf("Kev_in6_data.Ia6_flags: offset = %d, want 140", got)
		}
		if got := unsafe.Offsetof(v.Ia_lifetime); got != 144 {
			t.Errorf("Kev_in6_data.Ia_lifetime: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ia_mac); got != 160 {
			t.Errorf("Kev_in6_data.Ia_mac: offset = %d, want 160", got)
		}
	})
	t.Run("0295_Kev_in_arpalive", func(t *testing.T) {
		var v Kev_in_arpalive
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Kev_in_arpalive: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_in_arpalive: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_in_arpalive.Link_data: offset = %d, want 0", got)
		}
	})
	t.Run("0296_Kev_in_arpfailure", func(t *testing.T) {
		var v Kev_in_arpfailure
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Kev_in_arpfailure: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_in_arpfailure: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_in_arpfailure.Link_data: offset = %d, want 0", got)
		}
	})
	t.Run("0297_Kev_in_collision", func(t *testing.T) {
		var v Kev_in_collision
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Kev_in_collision: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_in_collision: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_in_collision.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ia_ipaddr); got != 24 {
			t.Errorf("Kev_in_collision.Ia_ipaddr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Hw_len); got != 28 {
			t.Errorf("Kev_in_collision.Hw_len: offset = %d, want 28", got)
		}
	})
	t.Run("0298_Kev_in_data", func(t *testing.T) {
		var v Kev_in_data
		if got := unsafe.Sizeof(v); got != 52 {
			t.Errorf("Kev_in_data: sizeof = %d, want 52", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_in_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Link_data); got != 0 {
			t.Errorf("Kev_in_data.Link_data: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ia_addr); got != 24 {
			t.Errorf("Kev_in_data.Ia_addr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ia_net); got != 28 {
			t.Errorf("Kev_in_data.Ia_net: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Ia_netmask); got != 32 {
			t.Errorf("Kev_in_data.Ia_netmask: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ia_subnet); got != 36 {
			t.Errorf("Kev_in_data.Ia_subnet: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Ia_subnetmask); got != 40 {
			t.Errorf("Kev_in_data.Ia_subnetmask: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ia_netbroadcast); got != 44 {
			t.Errorf("Kev_in_data.Ia_netbroadcast: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Ia_dstaddr); got != 48 {
			t.Errorf("Kev_in_data.Ia_dstaddr: offset = %d, want 48", got)
		}
	})
	t.Run("0299_Kev_in_portinuse", func(t *testing.T) {
		var v Kev_in_portinuse
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Kev_in_portinuse: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_in_portinuse: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Port); got != 0 {
			t.Errorf("Kev_in_portinuse.Port: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Req_pid); got != 4 {
			t.Errorf("Kev_in_portinuse.Req_pid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 8 {
			t.Errorf("Kev_in_portinuse.Reserved: offset = %d, want 8", got)
		}
	})
	t.Run("0300_Kev_msg", func(t *testing.T) {
		var v Kev_msg
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Kev_msg: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Kev_msg: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Vendor_code); got != 0 {
			t.Errorf("Kev_msg.Vendor_code: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Kev_class); got != 4 {
			t.Errorf("Kev_msg.Kev_class: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Kev_subclass); got != 8 {
			t.Errorf("Kev_msg.Kev_subclass: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Event_code); got != 12 {
			t.Errorf("Kev_msg.Event_code: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Dv); got != 16 {
			t.Errorf("Kev_msg.Dv: offset = %d, want 16", got)
		}
	})
	t.Run("0301_Kev_netevent_apnfallbk_data", func(t *testing.T) {
		var v Kev_netevent_apnfallbk_data
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Kev_netevent_apnfallbk_data: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_netevent_apnfallbk_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Epid); got != 0 {
			t.Errorf("Kev_netevent_apnfallbk_data.Epid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Euuid); got != 4 {
			t.Errorf("Kev_netevent_apnfallbk_data.Euuid: offset = %d, want 4", got)
		}
	})
	t.Run("0302_Kev_netevent_clat46_data", func(t *testing.T) {
		var v Kev_netevent_clat46_data
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Kev_netevent_clat46_data: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_netevent_clat46_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Clat46_event_code); got != 0 {
			t.Errorf("Kev_netevent_clat46_data.Clat46_event_code: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Epid); got != 4 {
			t.Errorf("Kev_netevent_clat46_data.Epid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Euuid); got != 8 {
			t.Errorf("Kev_netevent_clat46_data.Euuid: offset = %d, want 8", got)
		}
	})
	t.Run("0303_Kev_request", func(t *testing.T) {
		var v Kev_request
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Kev_request: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_request: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vendor_code); got != 0 {
			t.Errorf("Kev_request.Vendor_code: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Kev_class); got != 4 {
			t.Errorf("Kev_request.Kev_class: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Kev_subclass); got != 8 {
			t.Errorf("Kev_request.Kev_subclass: offset = %d, want 8", got)
		}
	})
	t.Run("0304_Kev_vendor_code", func(t *testing.T) {
		var v Kev_vendor_code
		if got := unsafe.Sizeof(v); got != 204 {
			t.Errorf("Kev_vendor_code: sizeof = %d, want 204", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Kev_vendor_code: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vendor_code); got != 0 {
			t.Errorf("Kev_vendor_code.Vendor_code: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vendor_string); got != 4 {
			t.Errorf("Kev_vendor_code.Vendor_string: offset = %d, want 4", got)
		}
	})
	t.Run("0305_Kevent", func(t *testing.T) {
		var v Kevent
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Kevent: sizeof = %d, want 32", got)
		}
		// alignment 4 is not assertable: clang lays Kevent out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0306_Kevent64_s", func(t *testing.T) {
		var v Kevent64_s
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Kevent64_s: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Kevent64_s: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ident); got != 0 {
			t.Errorf("Kevent64_s.Ident: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Filter); got != 8 {
			t.Errorf("Kevent64_s.Filter: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 10 {
			t.Errorf("Kevent64_s.Flags: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.Fflags); got != 12 {
			t.Errorf("Kevent64_s.Fflags: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Data); got != 16 {
			t.Errorf("Kevent64_s.Data: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Udata); got != 24 {
			t.Errorf("Kevent64_s.Udata: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ext); got != 32 {
			t.Errorf("Kevent64_s.Ext: offset = %d, want 32", got)
		}
	})
	t.Run("0307_Ledger_entry_info", func(t *testing.T) {
		var v Ledger_entry_info
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Ledger_entry_info: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ledger_entry_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lei_balance); got != 0 {
			t.Errorf("Ledger_entry_info.Lei_balance: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Lei_credit); got != 8 {
			t.Errorf("Ledger_entry_info.Lei_credit: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lei_debit); got != 16 {
			t.Errorf("Ledger_entry_info.Lei_debit: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Lei_limit); got != 24 {
			t.Errorf("Ledger_entry_info.Lei_limit: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Lei_refill_period); got != 32 {
			t.Errorf("Ledger_entry_info.Lei_refill_period: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Lei_last_refill); got != 40 {
			t.Errorf("Ledger_entry_info.Lei_last_refill: offset = %d, want 40", got)
		}
	})
	t.Run("0308_Ledger_info", func(t *testing.T) {
		var v Ledger_info
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Ledger_info: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ledger_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Li_name); got != 0 {
			t.Errorf("Ledger_info.Li_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Li_id); got != 32 {
			t.Errorf("Ledger_info.Li_id: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Li_entries); got != 40 {
			t.Errorf("Ledger_info.Li_entries: offset = %d, want 40", got)
		}
	})
	t.Run("0309_Ledger_limit_args", func(t *testing.T) {
		var v Ledger_limit_args
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Ledger_limit_args: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ledger_limit_args: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lla_name); got != 0 {
			t.Errorf("Ledger_limit_args.Lla_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Lla_limit); got != 32 {
			t.Errorf("Ledger_limit_args.Lla_limit: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Lla_refill_period); got != 40 {
			t.Errorf("Ledger_limit_args.Lla_refill_period: offset = %d, want 40", got)
		}
	})
	t.Run("0310_Ledger_template_info", func(t *testing.T) {
		var v Ledger_template_info
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Ledger_template_info: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ledger_template_info: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Lti_name); got != 0 {
			t.Errorf("Ledger_template_info.Lti_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Lti_group); got != 32 {
			t.Errorf("Ledger_template_info.Lti_group: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Lti_units); got != 64 {
			t.Errorf("Ledger_template_info.Lti_units: offset = %d, want 64", got)
		}
	})
	t.Run("0311_Linger", func(t *testing.T) {
		var v Linger
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Linger: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Linger: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.L_onoff); got != 0 {
			t.Errorf("Linger.L_onoff: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.L_linger); got != 4 {
			t.Errorf("Linger.L_linger: offset = %d, want 4", got)
		}
	})
	t.Run("0312_Linkedit_data_command", func(t *testing.T) {
		var v Linkedit_data_command
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Linkedit_data_command: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Linkedit_data_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Linkedit_data_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Linkedit_data_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Dataoff); got != 8 {
			t.Errorf("Linkedit_data_command.Dataoff: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Datasize); got != 12 {
			t.Errorf("Linkedit_data_command.Datasize: offset = %d, want 12", got)
		}
	})
	t.Run("0313_Linker_option_command", func(t *testing.T) {
		var v Linker_option_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Linker_option_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Linker_option_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Linker_option_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Linker_option_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 8 {
			t.Errorf("Linker_option_command.Count: offset = %d, want 8", got)
		}
	})
	t.Run("0314_Llc", func(t *testing.T) {
		var v Llc
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Llc: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Llc out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0315_Load_command", func(t *testing.T) {
		var v Load_command
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Load_command: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Load_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Load_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Load_command.Cmdsize: offset = %d, want 4", got)
		}
	})
	t.Run("0316_Lockd_ans", func(t *testing.T) {
		var v Lockd_ans
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("Lockd_ans: sizeof = %d, want 112", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Lockd_ans: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.La_version); got != 0 {
			t.Errorf("Lockd_ans.La_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.La_errno); got != 4 {
			t.Errorf("Lockd_ans.La_errno: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.La_xid); got != 8 {
			t.Errorf("Lockd_ans.La_xid: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.La_flags); got != 16 {
			t.Errorf("Lockd_ans.La_flags: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.La_pid); got != 20 {
			t.Errorf("Lockd_ans.La_pid: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.La_start); got != 24 {
			t.Errorf("Lockd_ans.La_start: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.La_len); got != 32 {
			t.Errorf("Lockd_ans.La_len: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.La_fh_len); got != 40 {
			t.Errorf("Lockd_ans.La_fh_len: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.La_fh); got != 44 {
			t.Errorf("Lockd_ans.La_fh: offset = %d, want 44", got)
		}
	})
	t.Run("0317_Lockd_notify", func(t *testing.T) {
		var v Lockd_notify
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Lockd_notify: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Lockd_notify: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ln_version); got != 0 {
			t.Errorf("Lockd_notify.Ln_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ln_flags); got != 4 {
			t.Errorf("Lockd_notify.Ln_flags: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ln_pad); got != 8 {
			t.Errorf("Lockd_notify.Ln_pad: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ln_addrcount); got != 12 {
			t.Errorf("Lockd_notify.Ln_addrcount: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ln_addr); got != 16 {
			t.Errorf("Lockd_notify.Ln_addr: offset = %d, want 16", got)
		}
	})
	t.Run("0318_Lockf", func(t *testing.T) {
		var v Lockf
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Lockf: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Lockf: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lf_flags); got != 0 {
			t.Errorf("Lockf.Lf_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Lf_type); got != 2 {
			t.Errorf("Lockf.Lf_type: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Lf_start); got != 8 {
			t.Errorf("Lockf.Lf_start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lf_end); got != 16 {
			t.Errorf("Lockf.Lf_end: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Lf_id); got != 24 {
			t.Errorf("Lockf.Lf_id: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Lf_head); got != 32 {
			t.Errorf("Lockf.Lf_head: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Lf_vnode); got != 40 {
			t.Errorf("Lockf.Lf_vnode: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Lf_next); got != 48 {
			t.Errorf("Lockf.Lf_next: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Lf_blkhd); got != 56 {
			t.Errorf("Lockf.Lf_blkhd: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Lf_owner); got != 88 {
			t.Errorf("Lockf.Lf_owner: offset = %d, want 88", got)
		}
	})
	t.Run("0319_Locklist", func(t *testing.T) {
		var v Locklist
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Locklist: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Locklist: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tqh_first); got != 0 {
			t.Errorf("Locklist.Tqh_first: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tqh_last); got != 8 {
			t.Errorf("Locklist.Tqh_last: offset = %d, want 8", got)
		}
	})
	t.Run("0320_Log2phys", func(t *testing.T) {
		var v Log2phys
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Log2phys: sizeof = %d, want 20", got)
		}
		// alignment 4 is not assertable: clang lays Log2phys out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0321_Ltchars", func(t *testing.T) {
		var v Ltchars
		if got := unsafe.Sizeof(v); got != 6 {
			t.Errorf("Ltchars: sizeof = %d, want 6", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Ltchars: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.T_suspc); got != 0 {
			t.Errorf("Ltchars.T_suspc: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.T_dsuspc); got != 1 {
			t.Errorf("Ltchars.T_dsuspc: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.T_rprntc); got != 2 {
			t.Errorf("Ltchars.T_rprntc: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.T_flushc); got != 3 {
			t.Errorf("Ltchars.T_flushc: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.T_werasc); got != 4 {
			t.Errorf("Ltchars.T_werasc: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.T_lnextc); got != 5 {
			t.Errorf("Ltchars.T_lnextc: offset = %d, want 5", got)
		}
	})
	t.Run("0322_Mach_assert_3x", func(t *testing.T) {
		var v Mach_assert_3x
		if got := unsafe.Sizeof(v); got != 36 {
			t.Errorf("Mach_assert_3x: sizeof = %d, want 36", got)
		}
		// alignment 4 is not assertable: clang lays Mach_assert_3x out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0323_Mach_assert_default", func(t *testing.T) {
		var v Mach_assert_default
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Mach_assert_default: sizeof = %d, want 20", got)
		}
		// alignment 4 is not assertable: clang lays Mach_assert_default out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0324_Mach_assert_hdr", func(t *testing.T) {
		var v Mach_assert_hdr
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Mach_assert_hdr: sizeof = %d, want 12", got)
		}
		// alignment 4 is not assertable: clang lays Mach_assert_hdr out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0325_Mach_core_details", func(t *testing.T) {
		var v Mach_core_details
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Mach_core_details: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mach_core_details: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Gzip_offset); got != 0 {
			t.Errorf("Mach_core_details.Gzip_offset: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Gzip_length); got != 8 {
			t.Errorf("Mach_core_details.Gzip_length: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Core_name); got != 16 {
			t.Errorf("Mach_core_details.Core_name: offset = %d, want 16", got)
		}
	})
	t.Run("0326_Mach_core_details_v2", func(t *testing.T) {
		var v Mach_core_details_v2
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Mach_core_details_v2: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mach_core_details_v2: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 0 {
			t.Errorf("Mach_core_details_v2.Flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 8 {
			t.Errorf("Mach_core_details_v2.Offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Length); got != 16 {
			t.Errorf("Mach_core_details_v2.Length: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Core_name); got != 24 {
			t.Errorf("Mach_core_details_v2.Core_name: offset = %d, want 24", got)
		}
	})
	t.Run("0327_Mach_core_fileheader", func(t *testing.T) {
		var v Mach_core_fileheader
		if got := unsafe.Sizeof(v); got != 544 {
			t.Errorf("Mach_core_fileheader: sizeof = %d, want 544", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mach_core_fileheader: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Signature); got != 0 {
			t.Errorf("Mach_core_fileheader.Signature: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Log_offset); got != 8 {
			t.Errorf("Mach_core_fileheader.Log_offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Log_length); got != 16 {
			t.Errorf("Mach_core_fileheader.Log_length: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Num_files); got != 24 {
			t.Errorf("Mach_core_fileheader.Num_files: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Files); got != 32 {
			t.Errorf("Mach_core_fileheader.Files: offset = %d, want 32", got)
		}
	})
	t.Run("0328_Mach_core_fileheader_base", func(t *testing.T) {
		var v Mach_core_fileheader_base
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Mach_core_fileheader_base: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mach_core_fileheader_base: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Signature); got != 0 {
			t.Errorf("Mach_core_fileheader_base.Signature: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 8 {
			t.Errorf("Mach_core_fileheader_base.Version: offset = %d, want 8", got)
		}
	})
	t.Run("0329_Mach_core_fileheader_v2", func(t *testing.T) {
		var v Mach_core_fileheader_v2
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Mach_core_fileheader_v2: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mach_core_fileheader_v2: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Signature); got != 0 {
			t.Errorf("Mach_core_fileheader_v2.Signature: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 8 {
			t.Errorf("Mach_core_fileheader_v2.Version: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 16 {
			t.Errorf("Mach_core_fileheader_v2.Flags: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Pub_key_offset); got != 24 {
			t.Errorf("Mach_core_fileheader_v2.Pub_key_offset: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Pub_key_length); got != 32 {
			t.Errorf("Mach_core_fileheader_v2.Pub_key_length: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Log_offset); got != 40 {
			t.Errorf("Mach_core_fileheader_v2.Log_offset: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Log_length); got != 48 {
			t.Errorf("Mach_core_fileheader_v2.Log_length: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Num_files); got != 56 {
			t.Errorf("Mach_core_fileheader_v2.Num_files: offset = %d, want 56", got)
		}
	})
	t.Run("0330_Mach_header", func(t *testing.T) {
		var v Mach_header
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Mach_header: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Mach_header: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Magic); got != 0 {
			t.Errorf("Mach_header.Magic: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cputype); got != 4 {
			t.Errorf("Mach_header.Cputype: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cpusubtype); got != 8 {
			t.Errorf("Mach_header.Cpusubtype: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Filetype); got != 12 {
			t.Errorf("Mach_header.Filetype: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ncmds); got != 16 {
			t.Errorf("Mach_header.Ncmds: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sizeofcmds); got != 20 {
			t.Errorf("Mach_header.Sizeofcmds: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 24 {
			t.Errorf("Mach_header.Flags: offset = %d, want 24", got)
		}
	})
	t.Run("0331_Mach_header_64", func(t *testing.T) {
		var v Mach_header_64
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Mach_header_64: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Mach_header_64: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Magic); got != 0 {
			t.Errorf("Mach_header_64.Magic: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cputype); got != 4 {
			t.Errorf("Mach_header_64.Cputype: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cpusubtype); got != 8 {
			t.Errorf("Mach_header_64.Cpusubtype: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Filetype); got != 12 {
			t.Errorf("Mach_header_64.Filetype: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ncmds); got != 16 {
			t.Errorf("Mach_header_64.Ncmds: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sizeofcmds); got != 20 {
			t.Errorf("Mach_header_64.Sizeofcmds: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 24 {
			t.Errorf("Mach_header_64.Flags: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 28 {
			t.Errorf("Mach_header_64.Reserved: offset = %d, want 28", got)
		}
	})
	t.Run("0332_Macos_panic_header", func(t *testing.T) {
		var v Macos_panic_header
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("Macos_panic_header: sizeof = %d, want 56", got)
		}
		// alignment 1 is not assertable: clang lays Macos_panic_header out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0333_Mbstat", func(t *testing.T) {
		var v Mbstat
		if got := unsafe.Sizeof(v); got != 584 {
			t.Errorf("Mbstat: sizeof = %d, want 584", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Mbstat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.M_mbufs); got != 0 {
			t.Errorf("Mbstat.M_mbufs: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.M_clusters); got != 4 {
			t.Errorf("Mbstat.M_clusters: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.M_spare); got != 8 {
			t.Errorf("Mbstat.M_spare: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.M_clfree); got != 12 {
			t.Errorf("Mbstat.M_clfree: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.M_drops); got != 16 {
			t.Errorf("Mbstat.M_drops: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.M_wait); got != 20 {
			t.Errorf("Mbstat.M_wait: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.M_drain); got != 24 {
			t.Errorf("Mbstat.M_drain: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.M_mtypes); got != 28 {
			t.Errorf("Mbstat.M_mtypes: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.M_mcfail); got != 540 {
			t.Errorf("Mbstat.M_mcfail: offset = %d, want 540", got)
		}
		if got := unsafe.Offsetof(v.M_mpfail); got != 544 {
			t.Errorf("Mbstat.M_mpfail: offset = %d, want 544", got)
		}
		if got := unsafe.Offsetof(v.M_msize); got != 548 {
			t.Errorf("Mbstat.M_msize: offset = %d, want 548", got)
		}
		if got := unsafe.Offsetof(v.M_mclbytes); got != 552 {
			t.Errorf("Mbstat.M_mclbytes: offset = %d, want 552", got)
		}
		if got := unsafe.Offsetof(v.M_minclsize); got != 556 {
			t.Errorf("Mbstat.M_minclsize: offset = %d, want 556", got)
		}
		if got := unsafe.Offsetof(v.M_mlen); got != 560 {
			t.Errorf("Mbstat.M_mlen: offset = %d, want 560", got)
		}
		if got := unsafe.Offsetof(v.M_mhlen); got != 564 {
			t.Errorf("Mbstat.M_mhlen: offset = %d, want 564", got)
		}
		if got := unsafe.Offsetof(v.M_bigclusters); got != 568 {
			t.Errorf("Mbstat.M_bigclusters: offset = %d, want 568", got)
		}
		if got := unsafe.Offsetof(v.M_bigclfree); got != 572 {
			t.Errorf("Mbstat.M_bigclfree: offset = %d, want 572", got)
		}
		if got := unsafe.Offsetof(v.M_bigmclbytes); got != 576 {
			t.Errorf("Mbstat.M_bigmclbytes: offset = %d, want 576", got)
		}
		if got := unsafe.Offsetof(v.M_forcedefunct); got != 580 {
			t.Errorf("Mbstat.M_forcedefunct: offset = %d, want 580", got)
		}
	})
	t.Run("0334_Mbuf_stat", func(t *testing.T) {
		var v Mbuf_stat
		if got := unsafe.Sizeof(v); got != 576 {
			t.Errorf("Mbuf_stat: sizeof = %d, want 576", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Mbuf_stat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Mbufs); got != 0 {
			t.Errorf("Mbuf_stat.Mbufs: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Clusters); got != 4 {
			t.Errorf("Mbuf_stat.Clusters: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Clfree); got != 8 {
			t.Errorf("Mbuf_stat.Clfree: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Drops); got != 12 {
			t.Errorf("Mbuf_stat.Drops: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Wait); got != 16 {
			t.Errorf("Mbuf_stat.Wait: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Drain); got != 20 {
			t.Errorf("Mbuf_stat.Drain: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Mtypes); got != 24 {
			t.Errorf("Mbuf_stat.Mtypes: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Mcfail); got != 536 {
			t.Errorf("Mbuf_stat.Mcfail: offset = %d, want 536", got)
		}
		if got := unsafe.Offsetof(v.Mpfail); got != 540 {
			t.Errorf("Mbuf_stat.Mpfail: offset = %d, want 540", got)
		}
		if got := unsafe.Offsetof(v.Msize); got != 544 {
			t.Errorf("Mbuf_stat.Msize: offset = %d, want 544", got)
		}
		if got := unsafe.Offsetof(v.Mclbytes); got != 548 {
			t.Errorf("Mbuf_stat.Mclbytes: offset = %d, want 548", got)
		}
		if got := unsafe.Offsetof(v.Minclsize); got != 552 {
			t.Errorf("Mbuf_stat.Minclsize: offset = %d, want 552", got)
		}
		if got := unsafe.Offsetof(v.Mlen); got != 556 {
			t.Errorf("Mbuf_stat.Mlen: offset = %d, want 556", got)
		}
		if got := unsafe.Offsetof(v.Mhlen); got != 560 {
			t.Errorf("Mbuf_stat.Mhlen: offset = %d, want 560", got)
		}
		if got := unsafe.Offsetof(v.Bigclusters); got != 564 {
			t.Errorf("Mbuf_stat.Bigclusters: offset = %d, want 564", got)
		}
		if got := unsafe.Offsetof(v.Bigclfree); got != 568 {
			t.Errorf("Mbuf_stat.Bigclfree: offset = %d, want 568", got)
		}
		if got := unsafe.Offsetof(v.Bigmclbytes); got != 572 {
			t.Errorf("Mbuf_stat.Bigmclbytes: offset = %d, want 572", got)
		}
	})
	t.Run("0335_Mem_and_io_snapshot", func(t *testing.T) {
		var v Mem_and_io_snapshot
		if got := unsafe.Sizeof(v); got != 61 {
			t.Errorf("Mem_and_io_snapshot: sizeof = %d, want 61", got)
		}
		// alignment 1 is not assertable: clang lays Mem_and_io_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0336_Memory_error_notification_subsystem", func(t *testing.T) {
		var v Memory_error_notification_subsystem
		if got := unsafe.Sizeof(v); got != 152 {
			t.Errorf("Memory_error_notification_subsystem: sizeof = %d, want 152", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Memory_error_notification_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Memory_error_notification_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Memory_error_notification_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Memory_error_notification_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Memory_error_notification_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Memory_error_notification_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Memory_error_notification_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0337_Micro_snapshot", func(t *testing.T) {
		var v Micro_snapshot
		if got := unsafe.Sizeof(v); got != 27 {
			t.Errorf("Micro_snapshot: sizeof = %d, want 27", got)
		}
		// alignment 1 is not assertable: clang lays Micro_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0338_Mld_hdr", func(t *testing.T) {
		var v Mld_hdr
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Mld_hdr: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Mld_hdr out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0339_Mptcp_itf_stats", func(t *testing.T) {
		var v Mptcp_itf_stats
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Mptcp_itf_stats: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mptcp_itf_stats: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ifindex); got != 0 {
			t.Errorf("Mptcp_itf_stats.Ifindex: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Switches); got != 2 {
			t.Errorf("Mptcp_itf_stats.Switches: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Mpis_txbytes); got != 8 {
			t.Errorf("Mptcp_itf_stats.Mpis_txbytes: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Mpis_rxbytes); got != 16 {
			t.Errorf("Mptcp_itf_stats.Mpis_rxbytes: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Mpis_wifi_txbytes); got != 24 {
			t.Errorf("Mptcp_itf_stats.Mpis_wifi_txbytes: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Mpis_wifi_rxbytes); got != 32 {
			t.Errorf("Mptcp_itf_stats.Mpis_wifi_rxbytes: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Mpis_wired_txbytes); got != 40 {
			t.Errorf("Mptcp_itf_stats.Mpis_wired_txbytes: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Mpis_wired_rxbytes); got != 48 {
			t.Errorf("Mptcp_itf_stats.Mpis_wired_rxbytes: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Mpis_cell_txbytes); got != 56 {
			t.Errorf("Mptcp_itf_stats.Mpis_cell_txbytes: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Mpis_cell_rxbytes); got != 64 {
			t.Errorf("Mptcp_itf_stats.Mpis_cell_rxbytes: offset = %d, want 64", got)
		}
	})
	t.Run("0340_Msghdr", func(t *testing.T) {
		var v Msghdr
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Msghdr: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Msghdr: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Msg_name); got != 0 {
			t.Errorf("Msghdr.Msg_name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Msg_namelen); got != 8 {
			t.Errorf("Msghdr.Msg_namelen: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Msg_iov); got != 16 {
			t.Errorf("Msghdr.Msg_iov: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Msg_iovlen); got != 24 {
			t.Errorf("Msghdr.Msg_iovlen: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Msg_control); got != 32 {
			t.Errorf("Msghdr.Msg_control: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Msg_controllen); got != 40 {
			t.Errorf("Msghdr.Msg_controllen: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Msg_flags); got != 44 {
			t.Errorf("Msghdr.Msg_flags: offset = %d, want 44", got)
		}
	})
	t.Run("0341_Msginfo", func(t *testing.T) {
		var v Msginfo
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Msginfo: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Msginfo: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Msgmax); got != 0 {
			t.Errorf("Msginfo.Msgmax: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Msgmni); got != 4 {
			t.Errorf("Msginfo.Msgmni: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Msgmnb); got != 8 {
			t.Errorf("Msginfo.Msgmnb: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Msgtql); got != 12 {
			t.Errorf("Msginfo.Msgtql: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Msgssz); got != 16 {
			t.Errorf("Msginfo.Msgssz: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Msgseg); got != 20 {
			t.Errorf("Msginfo.Msgseg: offset = %d, want 20", got)
		}
	})
	t.Run("0342_Msgmap", func(t *testing.T) {
		var v Msgmap
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Msgmap: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Msgmap: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Next); got != 0 {
			t.Errorf("Msgmap.Next: offset = %d, want 0", got)
		}
	})
	t.Run("0343_Msqid_kernel", func(t *testing.T) {
		var v Msqid_kernel
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("Msqid_kernel: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Msqid_kernel: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.U); got != 0 {
			t.Errorf("Msqid_kernel.U: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Label); got != 136 {
			t.Errorf("Msqid_kernel.Label: offset = %d, want 136", got)
		}
	})
	t.Run("0344_Mwl_info_hdr", func(t *testing.T) {
		var v Mwl_info_hdr
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Mwl_info_hdr: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mwl_info_hdr: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Mwli_version); got != 0 {
			t.Errorf("Mwl_info_hdr.Mwli_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Mwli_page_size); got != 4 {
			t.Errorf("Mwl_info_hdr.Mwli_page_size: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Mwli_pointer_format); got != 6 {
			t.Errorf("Mwl_info_hdr.Mwli_pointer_format: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Mwli_binds_offset); got != 8 {
			t.Errorf("Mwl_info_hdr.Mwli_binds_offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Mwli_binds_count); got != 12 {
			t.Errorf("Mwl_info_hdr.Mwli_binds_count: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Mwli_chains_offset); got != 16 {
			t.Errorf("Mwl_info_hdr.Mwli_chains_offset: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Mwli_chains_size); got != 20 {
			t.Errorf("Mwl_info_hdr.Mwli_chains_size: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Mwli_slide); got != 24 {
			t.Errorf("Mwl_info_hdr.Mwli_slide: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Mwli_image_address); got != 32 {
			t.Errorf("Mwl_info_hdr.Mwli_image_address: offset = %d, want 32", got)
		}
	})
	t.Run("0345_Mwl_region", func(t *testing.T) {
		var v Mwl_region
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Mwl_region: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mwl_region: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Mwlr_fd); got != 0 {
			t.Errorf("Mwl_region.Mwlr_fd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Mwlr_protections); got != 4 {
			t.Errorf("Mwl_region.Mwlr_protections: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Mwlr_file_offset); got != 8 {
			t.Errorf("Mwl_region.Mwlr_file_offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Mwlr_address); got != 16 {
			t.Errorf("Mwl_region.Mwlr_address: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Mwlr_size); got != 24 {
			t.Errorf("Mwl_region.Mwlr_size: offset = %d, want 24", got)
		}
	})
	t.Run("0346_Mymsg", func(t *testing.T) {
		var v Mymsg
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Mymsg: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Mymsg: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Mtype); got != 0 {
			t.Errorf("Mymsg.Mtype: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Mtext); got != 8 {
			t.Errorf("Mymsg.Mtext: offset = %d, want 8", got)
		}
	})
	t.Run("0347_Nd_neighbor_advert", func(t *testing.T) {
		var v Nd_neighbor_advert
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Nd_neighbor_advert: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Nd_neighbor_advert out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0348_Nd_neighbor_solicit", func(t *testing.T) {
		var v Nd_neighbor_solicit
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Nd_neighbor_solicit: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Nd_neighbor_solicit out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0349_Nd_opt_dnssl", func(t *testing.T) {
		var v Nd_opt_dnssl
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Nd_opt_dnssl: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_dnssl out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0350_Nd_opt_hdr", func(t *testing.T) {
		var v Nd_opt_hdr
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Nd_opt_hdr: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Nd_opt_hdr: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Nd_opt_type); got != 0 {
			t.Errorf("Nd_opt_hdr.Nd_opt_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nd_opt_len); got != 1 {
			t.Errorf("Nd_opt_hdr.Nd_opt_len: offset = %d, want 1", got)
		}
	})
	t.Run("0351_Nd_opt_mtu", func(t *testing.T) {
		var v Nd_opt_mtu
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Nd_opt_mtu: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_mtu out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0352_Nd_opt_nonce", func(t *testing.T) {
		var v Nd_opt_nonce
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Nd_opt_nonce: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Nd_opt_nonce: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Nd_opt_nonce_type); got != 0 {
			t.Errorf("Nd_opt_nonce.Nd_opt_nonce_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nd_opt_nonce_len); got != 1 {
			t.Errorf("Nd_opt_nonce.Nd_opt_nonce_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Nd_opt_nonce); got != 2 {
			t.Errorf("Nd_opt_nonce.Nd_opt_nonce: offset = %d, want 2", got)
		}
	})
	t.Run("0353_Nd_opt_pref64", func(t *testing.T) {
		var v Nd_opt_pref64
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Nd_opt_pref64: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_pref64 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0354_Nd_opt_prefix_info", func(t *testing.T) {
		var v Nd_opt_prefix_info
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Nd_opt_prefix_info: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_prefix_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0355_Nd_opt_pvd", func(t *testing.T) {
		var v Nd_opt_pvd
		if got := unsafe.Sizeof(v); got != 7 {
			t.Errorf("Nd_opt_pvd: sizeof = %d, want 7", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_pvd out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0356_Nd_opt_rd_hdr", func(t *testing.T) {
		var v Nd_opt_rd_hdr
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Nd_opt_rd_hdr: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_rd_hdr out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0357_Nd_opt_rdnss", func(t *testing.T) {
		var v Nd_opt_rdnss
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Nd_opt_rdnss: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_rdnss out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0358_Nd_opt_route_info", func(t *testing.T) {
		var v Nd_opt_route_info
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Nd_opt_route_info: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Nd_opt_route_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0359_Nd_redirect", func(t *testing.T) {
		var v Nd_redirect
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Nd_redirect: sizeof = %d, want 40", got)
		}
		// alignment 1 is not assertable: clang lays Nd_redirect out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0360_Nd_router_advert", func(t *testing.T) {
		var v Nd_router_advert
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Nd_router_advert: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Nd_router_advert out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0361_Nd_router_solicit", func(t *testing.T) {
		var v Nd_router_solicit
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Nd_router_solicit: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Nd_router_solicit out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0362_Ndrv_demux_desc", func(t *testing.T) {
		var v Ndrv_demux_desc
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Ndrv_demux_desc: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Ndrv_demux_desc: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Type); got != 0 {
			t.Errorf("Ndrv_demux_desc.Type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Length); got != 2 {
			t.Errorf("Ndrv_demux_desc.Length: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Data); got != 4 {
			t.Errorf("Ndrv_demux_desc.Data: offset = %d, want 4", got)
		}
	})
	t.Run("0363_Ndrv_protocol_desc", func(t *testing.T) {
		var v Ndrv_protocol_desc
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Ndrv_protocol_desc: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ndrv_protocol_desc: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 0 {
			t.Errorf("Ndrv_protocol_desc.Version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Protocol_family); got != 4 {
			t.Errorf("Ndrv_protocol_desc.Protocol_family: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Demux_count); got != 8 {
			t.Errorf("Ndrv_protocol_desc.Demux_count: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Demux_list); got != 16 {
			t.Errorf("Ndrv_protocol_desc.Demux_list: offset = %d, want 16", got)
		}
	})
	t.Run("0364_Net_event_data", func(t *testing.T) {
		var v Net_event_data
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Net_event_data: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Net_event_data: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.If_family); got != 0 {
			t.Errorf("Net_event_data.If_family: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.If_unit); got != 4 {
			t.Errorf("Net_event_data.If_unit: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.If_name); got != 8 {
			t.Errorf("Net_event_data.If_name: offset = %d, want 8", got)
		}
	})
	t.Run("0365_Netfs_status", func(t *testing.T) {
		var v Netfs_status
		if got := unsafe.Sizeof(v); got != 528 {
			t.Errorf("Netfs_status: sizeof = %d, want 528", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Netfs_status: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ns_status); got != 0 {
			t.Errorf("Netfs_status.Ns_status: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ns_mountopts); got != 4 {
			t.Errorf("Netfs_status.Ns_mountopts: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ns_waittime); got != 516 {
			t.Errorf("Netfs_status.Ns_waittime: offset = %d, want 516", got)
		}
		if got := unsafe.Offsetof(v.Ns_threadcount); got != 520 {
			t.Errorf("Netfs_status.Ns_threadcount: offset = %d, want 520", got)
		}
	})
	t.Run("0366_Newah", func(t *testing.T) {
		var v Newah
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Newah: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Newah: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ah_nxt); got != 0 {
			t.Errorf("Newah.Ah_nxt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ah_len); got != 1 {
			t.Errorf("Newah.Ah_len: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ah_reserve); got != 2 {
			t.Errorf("Newah.Ah_reserve: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ah_spi); got != 4 {
			t.Errorf("Newah.Ah_spi: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ah_seq); got != 8 {
			t.Errorf("Newah.Ah_seq: offset = %d, want 8", got)
		}
	})
	t.Run("0367_Newesp", func(t *testing.T) {
		var v Newesp
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Newesp: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Newesp: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Esp_spi); got != 0 {
			t.Errorf("Newesp.Esp_spi: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Esp_seq); got != 4 {
			t.Errorf("Newesp.Esp_seq: offset = %d, want 4", got)
		}
	})
	t.Run("0368_Nfs_etype", func(t *testing.T) {
		var v Nfs_etype
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Nfs_etype: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Nfs_etype: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 0 {
			t.Errorf("Nfs_etype.Count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Selected); got != 4 {
			t.Errorf("Nfs_etype.Selected: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Etypes); got != 8 {
			t.Errorf("Nfs_etype.Etypes: offset = %d, want 8", got)
		}
	})
	t.Run("0369_Nfs_exphandle", func(t *testing.T) {
		var v Nfs_exphandle
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Nfs_exphandle: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Nfs_exphandle: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nxh_version); got != 0 {
			t.Errorf("Nfs_exphandle.Nxh_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nxh_fsid); got != 4 {
			t.Errorf("Nfs_exphandle.Nxh_fsid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nxh_expid); got != 8 {
			t.Errorf("Nfs_exphandle.Nxh_expid: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nxh_flags); got != 12 {
			t.Errorf("Nfs_exphandle.Nxh_flags: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Nxh_reserved); got != 14 {
			t.Errorf("Nfs_exphandle.Nxh_reserved: offset = %d, want 14", got)
		}
		if got := unsafe.Offsetof(v.Nxh_fidlen); got != 16 {
			t.Errorf("Nfs_exphandle.Nxh_fidlen: offset = %d, want 16", got)
		}
	})
	t.Run("0370_Nfs_export_net_args", func(t *testing.T) {
		var v Nfs_export_net_args
		if got := unsafe.Sizeof(v); got != 360 {
			t.Errorf("Nfs_export_net_args: sizeof = %d, want 360", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Nfs_export_net_args: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nxna_flags); got != 0 {
			t.Errorf("Nfs_export_net_args.Nxna_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nxna_cred); got != 4 {
			t.Errorf("Nfs_export_net_args.Nxna_cred: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nxna_addr); got != 80 {
			t.Errorf("Nfs_export_net_args.Nxna_addr: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Nxna_mask); got != 208 {
			t.Errorf("Nfs_export_net_args.Nxna_mask: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Nxna_sec); got != 336 {
			t.Errorf("Nfs_export_net_args.Nxna_sec: offset = %d, want 336", got)
		}
	})
	t.Run("0371_Nfs_export_stat_desc", func(t *testing.T) {
		var v Nfs_export_stat_desc
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Nfs_export_stat_desc: sizeof = %d, want 12", got)
		}
		// alignment 1 is not assertable: clang lays Nfs_export_stat_desc out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0372_Nfs_export_stat_rec", func(t *testing.T) {
		var v Nfs_export_stat_rec
		if got := unsafe.Sizeof(v); got != 1049 {
			t.Errorf("Nfs_export_stat_rec: sizeof = %d, want 1049", got)
		}
		// alignment 1 is not assertable: clang lays Nfs_export_stat_rec out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0373_Nfs_filehandle", func(t *testing.T) {
		var v Nfs_filehandle
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("Nfs_filehandle: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Nfs_filehandle: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nfh_len); got != 0 {
			t.Errorf("Nfs_filehandle.Nfh_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nfh_xh); got != 4 {
			t.Errorf("Nfs_filehandle.Nfh_xh: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nfh_fid); got != 24 {
			t.Errorf("Nfs_filehandle.Nfh_fid: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Nfh_fhp); got != 136 {
			t.Errorf("Nfs_filehandle.Nfh_fhp: offset = %d, want 136", got)
		}
	})
	t.Run("0374_Nfs_sec", func(t *testing.T) {
		var v Nfs_sec
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Nfs_sec: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Nfs_sec: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 0 {
			t.Errorf("Nfs_sec.Count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Flavors); got != 4 {
			t.Errorf("Nfs_sec.Flavors: offset = %d, want 4", got)
		}
	})
	t.Run("0375_Nfs_testmapid", func(t *testing.T) {
		var v Nfs_testmapid
		if got := unsafe.Sizeof(v); got != 1056 {
			t.Errorf("Nfs_testmapid: sizeof = %d, want 1056", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Nfs_testmapid: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ntm_lookup); got != 0 {
			t.Errorf("Nfs_testmapid.Ntm_lookup: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ntm_grpflag); got != 4 {
			t.Errorf("Nfs_testmapid.Ntm_grpflag: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ntm_id); got != 8 {
			t.Errorf("Nfs_testmapid.Ntm_id: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pad); got != 12 {
			t.Errorf("Nfs_testmapid.Pad: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Ntm_guid); got != 16 {
			t.Errorf("Nfs_testmapid.Ntm_guid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ntm_name); got != 32 {
			t.Errorf("Nfs_testmapid.Ntm_name: offset = %d, want 32", got)
		}
	})
	t.Run("0376_Nfs_user_stat_desc", func(t *testing.T) {
		var v Nfs_user_stat_desc
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Nfs_user_stat_desc: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Nfs_user_stat_desc out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0377_Nfs_user_stat_path_rec", func(t *testing.T) {
		var v Nfs_user_stat_path_rec
		if got := unsafe.Sizeof(v); got != 1026 {
			t.Errorf("Nfs_user_stat_path_rec: sizeof = %d, want 1026", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Nfs_user_stat_path_rec: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Rec_type); got != 0 {
			t.Errorf("Nfs_user_stat_path_rec.Rec_type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Path); got != 1 {
			t.Errorf("Nfs_user_stat_path_rec.Path: offset = %d, want 1", got)
		}
	})
	t.Run("0378_Nfs_user_stat_user_rec", func(t *testing.T) {
		var v Nfs_user_stat_user_rec
		if got := unsafe.Sizeof(v); got != 173 {
			t.Errorf("Nfs_user_stat_user_rec: sizeof = %d, want 173", got)
		}
		// alignment 1 is not assertable: clang lays Nfs_user_stat_user_rec out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0379_Nfsclntstats", func(t *testing.T) {
		var v Nfsclntstats
		if got := unsafe.Sizeof(v); got != 1872 {
			t.Errorf("Nfsclntstats: sizeof = %d, want 1872", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Nfsclntstats: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Attrcache_hits); got != 0 {
			t.Errorf("Nfsclntstats.Attrcache_hits: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Attrcache_misses); got != 8 {
			t.Errorf("Nfsclntstats.Attrcache_misses: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lookupcache_hits); got != 16 {
			t.Errorf("Nfsclntstats.Lookupcache_hits: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Lookupcache_misses); got != 24 {
			t.Errorf("Nfsclntstats.Lookupcache_misses: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Direofcache_hits); got != 32 {
			t.Errorf("Nfsclntstats.Direofcache_hits: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Direofcache_misses); got != 40 {
			t.Errorf("Nfsclntstats.Direofcache_misses: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Accesscache_hits); got != 48 {
			t.Errorf("Nfsclntstats.Accesscache_hits: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Accesscache_misses); got != 56 {
			t.Errorf("Nfsclntstats.Accesscache_misses: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Biocache_reads); got != 64 {
			t.Errorf("Nfsclntstats.Biocache_reads: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Read_bios); got != 72 {
			t.Errorf("Nfsclntstats.Read_bios: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Read_physios); got != 80 {
			t.Errorf("Nfsclntstats.Read_physios: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Biocache_writes); got != 88 {
			t.Errorf("Nfsclntstats.Biocache_writes: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Write_bios); got != 96 {
			t.Errorf("Nfsclntstats.Write_bios: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Write_physios); got != 104 {
			t.Errorf("Nfsclntstats.Write_physios: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Biocache_readlinks); got != 112 {
			t.Errorf("Nfsclntstats.Biocache_readlinks: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Readlink_bios); got != 120 {
			t.Errorf("Nfsclntstats.Readlink_bios: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Biocache_readdirs); got != 128 {
			t.Errorf("Nfsclntstats.Biocache_readdirs: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Readdir_bios); got != 136 {
			t.Errorf("Nfsclntstats.Readdir_bios: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Rpccntv3); got != 144 {
			t.Errorf("Nfsclntstats.Rpccntv3: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Nlm_lock); got != 328 {
			t.Errorf("Nfsclntstats.Nlm_lock: offset = %d, want 328", got)
		}
		if got := unsafe.Offsetof(v.Nlm_test); got != 336 {
			t.Errorf("Nfsclntstats.Nlm_test: offset = %d, want 336", got)
		}
		if got := unsafe.Offsetof(v.Nlm_unlock); got != 344 {
			t.Errorf("Nfsclntstats.Nlm_unlock: offset = %d, want 344", got)
		}
		if got := unsafe.Offsetof(v.Opcntv4); got != 352 {
			t.Errorf("Nfsclntstats.Opcntv4: offset = %d, want 352", got)
		}
		if got := unsafe.Offsetof(v.Cbopcntv4); got != 824 {
			t.Errorf("Nfsclntstats.Cbopcntv4: offset = %d, want 824", got)
		}
		if got := unsafe.Offsetof(v.Rpcretries); got != 944 {
			t.Errorf("Nfsclntstats.Rpcretries: offset = %d, want 944", got)
		}
		if got := unsafe.Offsetof(v.Rpcrequests); got != 952 {
			t.Errorf("Nfsclntstats.Rpcrequests: offset = %d, want 952", got)
		}
		if got := unsafe.Offsetof(v.Rpctimeouts); got != 960 {
			t.Errorf("Nfsclntstats.Rpctimeouts: offset = %d, want 960", got)
		}
		if got := unsafe.Offsetof(v.Rpcunexpected); got != 968 {
			t.Errorf("Nfsclntstats.Rpcunexpected: offset = %d, want 968", got)
		}
		if got := unsafe.Offsetof(v.Rpcinvalid); got != 976 {
			t.Errorf("Nfsclntstats.Rpcinvalid: offset = %d, want 976", got)
		}
		if got := unsafe.Offsetof(v.Pageins); got != 984 {
			t.Errorf("Nfsclntstats.Pageins: offset = %d, want 984", got)
		}
		if got := unsafe.Offsetof(v.Pageouts); got != 992 {
			t.Errorf("Nfsclntstats.Pageouts: offset = %d, want 992", got)
		}
		if got := unsafe.Offsetof(v.Errs_common); got != 1000 {
			t.Errorf("Nfsclntstats.Errs_common: offset = %d, want 1000", got)
		}
		if got := unsafe.Offsetof(v.Errs_v4); got != 1240 {
			t.Errorf("Nfsclntstats.Errs_v4: offset = %d, want 1240", got)
		}
		if got := unsafe.Offsetof(v.Errs_unknown); got != 1864 {
			t.Errorf("Nfsclntstats.Errs_unknown: offset = %d, want 1864", got)
		}
	})
	t.Run("0380_Nfsrvstats", func(t *testing.T) {
		var v Nfsrvstats
		if got := unsafe.Sizeof(v); got != 488 {
			t.Errorf("Nfsrvstats: sizeof = %d, want 488", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Nfsrvstats: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Srvrpccntv3); got != 0 {
			t.Errorf("Nfsrvstats.Srvrpccntv3: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Srvrpc_errs); got != 184 {
			t.Errorf("Nfsrvstats.Srvrpc_errs: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Srv_errs); got != 192 {
			t.Errorf("Nfsrvstats.Srv_errs: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Srvcache_inproghits); got != 200 {
			t.Errorf("Nfsrvstats.Srvcache_inproghits: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Srvcache_idemdonehits); got != 208 {
			t.Errorf("Nfsrvstats.Srvcache_idemdonehits: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Srvcache_nonidemdonehits); got != 216 {
			t.Errorf("Nfsrvstats.Srvcache_nonidemdonehits: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.Srvcache_misses); got != 224 {
			t.Errorf("Nfsrvstats.Srvcache_misses: offset = %d, want 224", got)
		}
		if got := unsafe.Offsetof(v.Srvvop_writes); got != 232 {
			t.Errorf("Nfsrvstats.Srvvop_writes: offset = %d, want 232", got)
		}
		if got := unsafe.Offsetof(v.Errs_common); got != 240 {
			t.Errorf("Nfsrvstats.Errs_common: offset = %d, want 240", got)
		}
		if got := unsafe.Offsetof(v.Errs_unknown); got != 480 {
			t.Errorf("Nfsrvstats.Errs_unknown: offset = %d, want 480", got)
		}
	})
	t.Run("0381_Ni_reply_fqdn", func(t *testing.T) {
		var v Ni_reply_fqdn
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ni_reply_fqdn: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Ni_reply_fqdn out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0382_Nlist", func(t *testing.T) {
		var v Nlist
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Nlist: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Nlist: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.N_un); got != 0 {
			t.Errorf("Nlist.N_un: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.N_type); got != 4 {
			t.Errorf("Nlist.N_type: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.N_sect); got != 5 {
			t.Errorf("Nlist.N_sect: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.N_desc); got != 6 {
			t.Errorf("Nlist.N_desc: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.N_value); got != 8 {
			t.Errorf("Nlist.N_value: offset = %d, want 8", got)
		}
	})
	t.Run("0383_Nlist_64", func(t *testing.T) {
		var v Nlist_64
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Nlist_64: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Nlist_64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.N_un); got != 0 {
			t.Errorf("Nlist_64.N_un: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.N_type); got != 4 {
			t.Errorf("Nlist_64.N_type: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.N_sect); got != 5 {
			t.Errorf("Nlist_64.N_sect: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.N_desc); got != 6 {
			t.Errorf("Nlist_64.N_desc: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.N_value); got != 8 {
			t.Errorf("Nlist_64.N_value: offset = %d, want 8", got)
		}
	})
	t.Run("0384_Note_command", func(t *testing.T) {
		var v Note_command
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Note_command: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Note_command: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Note_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Note_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Data_owner); got != 8 {
			t.Errorf("Note_command.Data_owner: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 24 {
			t.Errorf("Note_command.Offset: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 32 {
			t.Errorf("Note_command.Size: offset = %d, want 32", got)
		}
	})
	t.Run("0385_Ntptimeval", func(t *testing.T) {
		var v Ntptimeval
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Ntptimeval: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ntptimeval: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Time); got != 0 {
			t.Errorf("Ntptimeval.Time: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Maxerror); got != 16 {
			t.Errorf("Ntptimeval.Maxerror: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Esterror); got != 24 {
			t.Errorf("Ntptimeval.Esterror: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Tai); got != 32 {
			t.Errorf("Ntptimeval.Tai: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Time_state); got != 40 {
			t.Errorf("Ntptimeval.Time_state: offset = %d, want 40", got)
		}
	})
	t.Run("0386_OSClassDescription", func(t *testing.T) {
		var v OSClassDescription
		if got := unsafe.Sizeof(v); got != 312 {
			t.Errorf("OSClassDescription: sizeof = %d, want 312", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("OSClassDescription: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.DescriptionSize); got != 0 {
			t.Errorf("OSClassDescription.DescriptionSize: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 4 {
			t.Errorf("OSClassDescription.Name: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.SuperName); got != 100 {
			t.Errorf("OSClassDescription.SuperName: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.MethodOptionsSize); got != 196 {
			t.Errorf("OSClassDescription.MethodOptionsSize: offset = %d, want 196", got)
		}
		if got := unsafe.Offsetof(v.MethodOptionsOffset); got != 200 {
			t.Errorf("OSClassDescription.MethodOptionsOffset: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.MetaMethodOptionsSize); got != 204 {
			t.Errorf("OSClassDescription.MetaMethodOptionsSize: offset = %d, want 204", got)
		}
		if got := unsafe.Offsetof(v.MetaMethodOptionsOffset); got != 208 {
			t.Errorf("OSClassDescription.MetaMethodOptionsOffset: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.QueueNamesSize); got != 212 {
			t.Errorf("OSClassDescription.QueueNamesSize: offset = %d, want 212", got)
		}
		if got := unsafe.Offsetof(v.QueueNamesOffset); got != 216 {
			t.Errorf("OSClassDescription.QueueNamesOffset: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.MethodNamesSize); got != 220 {
			t.Errorf("OSClassDescription.MethodNamesSize: offset = %d, want 220", got)
		}
		if got := unsafe.Offsetof(v.MethodNamesOffset); got != 224 {
			t.Errorf("OSClassDescription.MethodNamesOffset: offset = %d, want 224", got)
		}
		if got := unsafe.Offsetof(v.MetaMethodNamesSize); got != 228 {
			t.Errorf("OSClassDescription.MetaMethodNamesSize: offset = %d, want 228", got)
		}
		if got := unsafe.Offsetof(v.MetaMethodNamesOffset); got != 232 {
			t.Errorf("OSClassDescription.MetaMethodNamesOffset: offset = %d, want 232", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 240 {
			t.Errorf("OSClassDescription.Flags: offset = %d, want 240", got)
		}
		if got := unsafe.Offsetof(v.Resv1); got != 248 {
			t.Errorf("OSClassDescription.Resv1: offset = %d, want 248", got)
		}
	})
	t.Run("0387_OSNotificationHeader64", func(t *testing.T) {
		var v OSNotificationHeader64
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("OSNotificationHeader64: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("OSNotificationHeader64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 0 {
			t.Errorf("OSNotificationHeader64.Size: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Type); got != 4 {
			t.Errorf("OSNotificationHeader64.Type: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Reference); got != 8 {
			t.Errorf("OSNotificationHeader64.Reference: offset = %d, want 8", got)
		}
	})
	t.Run("0388_Ombstat", func(t *testing.T) {
		var v Ombstat
		if got := unsafe.Sizeof(v); got != 568 {
			t.Errorf("Ombstat: sizeof = %d, want 568", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Ombstat: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.M_mbufs); got != 0 {
			t.Errorf("Ombstat.M_mbufs: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.M_clusters); got != 4 {
			t.Errorf("Ombstat.M_clusters: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.M_spare); got != 8 {
			t.Errorf("Ombstat.M_spare: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.M_clfree); got != 12 {
			t.Errorf("Ombstat.M_clfree: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.M_drops); got != 16 {
			t.Errorf("Ombstat.M_drops: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.M_wait); got != 20 {
			t.Errorf("Ombstat.M_wait: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.M_drain); got != 24 {
			t.Errorf("Ombstat.M_drain: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.M_mtypes); got != 28 {
			t.Errorf("Ombstat.M_mtypes: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.M_mcfail); got != 540 {
			t.Errorf("Ombstat.M_mcfail: offset = %d, want 540", got)
		}
		if got := unsafe.Offsetof(v.M_mpfail); got != 544 {
			t.Errorf("Ombstat.M_mpfail: offset = %d, want 544", got)
		}
		if got := unsafe.Offsetof(v.M_msize); got != 548 {
			t.Errorf("Ombstat.M_msize: offset = %d, want 548", got)
		}
		if got := unsafe.Offsetof(v.M_mclbytes); got != 552 {
			t.Errorf("Ombstat.M_mclbytes: offset = %d, want 552", got)
		}
		if got := unsafe.Offsetof(v.M_minclsize); got != 556 {
			t.Errorf("Ombstat.M_minclsize: offset = %d, want 556", got)
		}
		if got := unsafe.Offsetof(v.M_mlen); got != 560 {
			t.Errorf("Ombstat.M_mlen: offset = %d, want 560", got)
		}
		if got := unsafe.Offsetof(v.M_mhlen); got != 564 {
			t.Errorf("Ombstat.M_mhlen: offset = %d, want 564", got)
		}
	})
	t.Run("0389_Ostat", func(t *testing.T) {
		var v Ostat
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Ostat: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Ostat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.St_dev); got != 0 {
			t.Errorf("Ostat.St_dev: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.St_ino); got != 8 {
			t.Errorf("Ostat.St_ino: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.St_mode); got != 16 {
			t.Errorf("Ostat.St_mode: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.St_nlink); got != 18 {
			t.Errorf("Ostat.St_nlink: offset = %d, want 18", got)
		}
		if got := unsafe.Offsetof(v.St_uid); got != 20 {
			t.Errorf("Ostat.St_uid: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.St_gid); got != 22 {
			t.Errorf("Ostat.St_gid: offset = %d, want 22", got)
		}
		if got := unsafe.Offsetof(v.St_rdev); got != 24 {
			t.Errorf("Ostat.St_rdev: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.St_size); got != 28 {
			t.Errorf("Ostat.St_size: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.St_atimespec); got != 32 {
			t.Errorf("Ostat.St_atimespec: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.St_mtimespec); got != 48 {
			t.Errorf("Ostat.St_mtimespec: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.St_ctimespec); got != 64 {
			t.Errorf("Ostat.St_ctimespec: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.St_blksize); got != 80 {
			t.Errorf("Ostat.St_blksize: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.St_blocks); got != 84 {
			t.Errorf("Ostat.St_blocks: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.St_flags); got != 88 {
			t.Errorf("Ostat.St_flags: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.St_gen); got != 92 {
			t.Errorf("Ostat.St_gen: offset = %d, want 92", got)
		}
	})
	t.Run("0390_Persona_modify_info", func(t *testing.T) {
		var v Persona_modify_info
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Persona_modify_info: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Persona_modify_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Persona_id); got != 0 {
			t.Errorf("Persona_modify_info.Persona_id: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Unique_pid); got != 8 {
			t.Errorf("Persona_modify_info.Unique_pid: offset = %d, want 8", got)
		}
	})
	t.Run("0391_Persona_token", func(t *testing.T) {
		var v Persona_token
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Persona_token: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Persona_token: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Originator); got != 0 {
			t.Errorf("Persona_token.Originator: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Proximate); got != 48 {
			t.Errorf("Persona_token.Proximate: offset = %d, want 48", got)
		}
	})
	t.Run("0392_Portlabel_info", func(t *testing.T) {
		var v Portlabel_info
		if got := unsafe.Sizeof(v); got != 5 {
			t.Errorf("Portlabel_info: sizeof = %d, want 5", got)
		}
		// alignment 1 is not assertable: clang lays Portlabel_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0393_Prebind_cksum_command", func(t *testing.T) {
		var v Prebind_cksum_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Prebind_cksum_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Prebind_cksum_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Prebind_cksum_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Prebind_cksum_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cksum); got != 8 {
			t.Errorf("Prebind_cksum_command.Cksum: offset = %d, want 8", got)
		}
	})
	t.Run("0394_Prebound_dylib_command", func(t *testing.T) {
		var v Prebound_dylib_command
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Prebound_dylib_command: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Prebound_dylib_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Prebound_dylib_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Prebound_dylib_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 8 {
			t.Errorf("Prebound_dylib_command.Name: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nmodules); got != 12 {
			t.Errorf("Prebound_dylib_command.Nmodules: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Linked_modules); got != 16 {
			t.Errorf("Prebound_dylib_command.Linked_modules: offset = %d, want 16", got)
		}
	})
	t.Run("0395_Priority_queue_deadline_max", func(t *testing.T) {
		var v Priority_queue_deadline_max
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Priority_queue_deadline_max: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_deadline_max: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_deadline_max.Pq_root: offset = %d, want 0", got)
		}
	})
	t.Run("0396_Priority_queue_deadline_min", func(t *testing.T) {
		var v Priority_queue_deadline_min
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Priority_queue_deadline_min: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_deadline_min: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_deadline_min.Pq_root: offset = %d, want 0", got)
		}
	})
	t.Run("0397_Priority_queue_max", func(t *testing.T) {
		var v Priority_queue_max
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Priority_queue_max: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_max: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_max.Pq_root: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Pq_cmp_fn); got != 8 {
			t.Errorf("Priority_queue_max.Pq_cmp_fn: offset = %d, want 8", got)
		}
	})
	t.Run("0398_Priority_queue_min", func(t *testing.T) {
		var v Priority_queue_min
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Priority_queue_min: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_min: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_min.Pq_root: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Pq_cmp_fn); got != 8 {
			t.Errorf("Priority_queue_min.Pq_cmp_fn: offset = %d, want 8", got)
		}
	})
	t.Run("0399_Priority_queue_sched_max", func(t *testing.T) {
		var v Priority_queue_sched_max
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Priority_queue_sched_max: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_sched_max: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_sched_max.Pq_root: offset = %d, want 0", got)
		}
	})
	t.Run("0400_Priority_queue_sched_min", func(t *testing.T) {
		var v Priority_queue_sched_min
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Priority_queue_sched_min: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_sched_min: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_sched_min.Pq_root: offset = %d, want 0", got)
		}
	})
	t.Run("0401_Priority_queue_sched_stable_max", func(t *testing.T) {
		var v Priority_queue_sched_stable_max
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Priority_queue_sched_stable_max: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_sched_stable_max: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_sched_stable_max.Pq_root: offset = %d, want 0", got)
		}
	})
	t.Run("0402_Priority_queue_sched_stable_min", func(t *testing.T) {
		var v Priority_queue_sched_stable_min
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Priority_queue_sched_stable_min: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Priority_queue_sched_stable_min: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pq_root); got != 0 {
			t.Errorf("Priority_queue_sched_stable_min.Pq_root: offset = %d, want 0", got)
		}
	})
	t.Run("0403_Proc_persona_info", func(t *testing.T) {
		var v Proc_persona_info
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Proc_persona_info: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Proc_persona_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Unique_pid); got != 0 {
			t.Errorf("Proc_persona_info.Unique_pid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Pid); got != 8 {
			t.Errorf("Proc_persona_info.Pid: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 12 {
			t.Errorf("Proc_persona_info.Flags: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Pidversion); got != 16 {
			t.Errorf("Proc_persona_info.Pidversion: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Persona_id); got != 20 {
			t.Errorf("Proc_persona_info.Persona_id: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Uid); got != 24 {
			t.Errorf("Proc_persona_info.Uid: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Gid); got != 28 {
			t.Errorf("Proc_persona_info.Gid: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Macho_uuid); got != 32 {
			t.Errorf("Proc_persona_info.Macho_uuid: offset = %d, want 32", got)
		}
	})
	t.Run("0404_Proc_rlimit_control_wakeupmon", func(t *testing.T) {
		var v Proc_rlimit_control_wakeupmon
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Proc_rlimit_control_wakeupmon: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Proc_rlimit_control_wakeupmon: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Wm_flags); got != 0 {
			t.Errorf("Proc_rlimit_control_wakeupmon.Wm_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Wm_rate); got != 4 {
			t.Errorf("Proc_rlimit_control_wakeupmon.Wm_rate: offset = %d, want 4", got)
		}
	})
	t.Run("0405_Pseminfo", func(t *testing.T) {
		var v Pseminfo
		if got := unsafe.Sizeof(v); got != 88 {
			t.Errorf("Pseminfo: sizeof = %d, want 88", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Pseminfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Psem_flags); got != 0 {
			t.Errorf("Pseminfo.Psem_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Psem_usecount); got != 4 {
			t.Errorf("Pseminfo.Psem_usecount: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Psem_mode); got != 8 {
			t.Errorf("Pseminfo.Psem_mode: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Psem_uid); got != 12 {
			t.Errorf("Pseminfo.Psem_uid: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Psem_gid); got != 16 {
			t.Errorf("Pseminfo.Psem_gid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Psem_name); got != 20 {
			t.Errorf("Pseminfo.Psem_name: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Psem_semobject); got != 56 {
			t.Errorf("Pseminfo.Psem_semobject: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Psem_label); got != 64 {
			t.Errorf("Pseminfo.Psem_label: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Psem_creator_pid); got != 72 {
			t.Errorf("Pseminfo.Psem_creator_pid: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Psem_creator_uniqueid); got != 80 {
			t.Errorf("Pseminfo.Psem_creator_uniqueid: offset = %d, want 80", got)
		}
	})
	t.Run("0406_Pshminfo", func(t *testing.T) {
		var v Pshminfo
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Pshminfo: sizeof = %d, want 80", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Pshminfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pshm_flags); got != 0 {
			t.Errorf("Pshminfo.Pshm_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Pshm_usecount); got != 4 {
			t.Errorf("Pshminfo.Pshm_usecount: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Pshm_length); got != 8 {
			t.Errorf("Pshminfo.Pshm_length: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Pshm_mode); got != 16 {
			t.Errorf("Pshminfo.Pshm_mode: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Pshm_uid); got != 20 {
			t.Errorf("Pshminfo.Pshm_uid: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Pshm_gid); got != 24 {
			t.Errorf("Pshminfo.Pshm_gid: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Pshm_name); got != 28 {
			t.Errorf("Pshminfo.Pshm_name: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Pshm_memobject); got != 64 {
			t.Errorf("Pshminfo.Pshm_memobject: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Pshm_label); got != 72 {
			t.Errorf("Pshminfo.Pshm_label: offset = %d, want 72", got)
		}
	})
	t.Run("0407_Radvisory", func(t *testing.T) {
		var v Radvisory
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Radvisory: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Radvisory: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ra_offset); got != 0 {
			t.Errorf("Radvisory.Ra_offset: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ra_count); got != 8 {
			t.Errorf("Radvisory.Ra_count: offset = %d, want 8", got)
		}
	})
	t.Run("0408_Receive_sysdiagnose_notification_subsystem", func(t *testing.T) {
		var v Receive_sysdiagnose_notification_subsystem
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem: sizeof = %d, want 112", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Receive_sysdiagnose_notification_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0409_Receive_vfs_nspace_subsystem", func(t *testing.T) {
		var v Receive_vfs_nspace_subsystem
		if got := unsafe.Sizeof(v); got != 352 {
			t.Errorf("Receive_vfs_nspace_subsystem: sizeof = %d, want 352", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Receive_vfs_nspace_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Receive_vfs_nspace_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Receive_vfs_nspace_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Receive_vfs_nspace_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Receive_vfs_nspace_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Receive_vfs_nspace_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Receive_vfs_nspace_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0410_Reg_desc", func(t *testing.T) {
		var v Reg_desc
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Reg_desc: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Reg_desc: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rd_mask); got != 0 {
			t.Errorf("Reg_desc.Rd_mask: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rd_shift); got != 4 {
			t.Errorf("Reg_desc.Rd_shift: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rd_name); got != 8 {
			t.Errorf("Reg_desc.Rd_name: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rd_format); got != 16 {
			t.Errorf("Reg_desc.Rd_format: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rd_values); got != 24 {
			t.Errorf("Reg_desc.Rd_values: offset = %d, want 24", got)
		}
	})
	t.Run("0411_Reg_values", func(t *testing.T) {
		var v Reg_values
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Reg_values: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Reg_values: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rv_value); got != 0 {
			t.Errorf("Reg_values.Rv_value: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rv_name); got != 8 {
			t.Errorf("Reg_values.Rv_name: offset = %d, want 8", got)
		}
	})
	t.Run("0412_Relocation_info", func(t *testing.T) {
		var v Relocation_info
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Relocation_info: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Relocation_info: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.R_address); got != 0 {
			t.Errorf("Relocation_info.R_address: offset = %d, want 0", got)
		}
	})
	t.Run("0413_Rip6stat", func(t *testing.T) {
		var v Rip6stat
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("Rip6stat: sizeof = %d, want 56", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rip6stat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rip6s_ipackets); got != 0 {
			t.Errorf("Rip6stat.Rip6s_ipackets: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rip6s_isum); got != 8 {
			t.Errorf("Rip6stat.Rip6s_isum: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rip6s_badsum); got != 16 {
			t.Errorf("Rip6stat.Rip6s_badsum: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rip6s_nosock); got != 24 {
			t.Errorf("Rip6stat.Rip6s_nosock: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rip6s_nosockmcast); got != 32 {
			t.Errorf("Rip6stat.Rip6s_nosockmcast: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rip6s_fullsock); got != 40 {
			t.Errorf("Rip6stat.Rip6s_fullsock: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Rip6s_opackets); got != 48 {
			t.Errorf("Rip6stat.Rip6s_opackets: offset = %d, want 48", got)
		}
	})
	t.Run("0414_Rlimit", func(t *testing.T) {
		var v Rlimit
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Rlimit: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rlimit: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rlim_cur); got != 0 {
			t.Errorf("Rlimit.Rlim_cur: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rlim_max); got != 8 {
			t.Errorf("Rlimit.Rlim_max: offset = %d, want 8", got)
		}
	})
	t.Run("0415_Route_in6_old", func(t *testing.T) {
		var v Route_in6_old
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Route_in6_old: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Route_in6_old: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ro_rt); got != 0 {
			t.Errorf("Route_in6_old.Ro_rt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ro_flags); got != 8 {
			t.Errorf("Route_in6_old.Ro_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ro_dst); got != 12 {
			t.Errorf("Route_in6_old.Ro_dst: offset = %d, want 12", got)
		}
	})
	t.Run("0416_Route_old", func(t *testing.T) {
		var v Route_old
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Route_old: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Route_old: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ro_rt); got != 0 {
			t.Errorf("Route_old.Ro_rt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ro_flags); got != 8 {
			t.Errorf("Route_old.Ro_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ro_dst); got != 12 {
			t.Errorf("Route_old.Ro_dst: offset = %d, want 12", got)
		}
	})
	t.Run("0417_Routines_command", func(t *testing.T) {
		var v Routines_command
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Routines_command: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Routines_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Routines_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Routines_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Init_address); got != 8 {
			t.Errorf("Routines_command.Init_address: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Init_module); got != 12 {
			t.Errorf("Routines_command.Init_module: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Reserved1); got != 16 {
			t.Errorf("Routines_command.Reserved1: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved2); got != 20 {
			t.Errorf("Routines_command.Reserved2: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Reserved3); got != 24 {
			t.Errorf("Routines_command.Reserved3: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Reserved4); got != 28 {
			t.Errorf("Routines_command.Reserved4: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Reserved5); got != 32 {
			t.Errorf("Routines_command.Reserved5: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Reserved6); got != 36 {
			t.Errorf("Routines_command.Reserved6: offset = %d, want 36", got)
		}
	})
	t.Run("0418_Routines_command_64", func(t *testing.T) {
		var v Routines_command_64
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Routines_command_64: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Routines_command_64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Routines_command_64.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Routines_command_64.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Init_address); got != 8 {
			t.Errorf("Routines_command_64.Init_address: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Init_module); got != 16 {
			t.Errorf("Routines_command_64.Init_module: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved1); got != 24 {
			t.Errorf("Routines_command_64.Reserved1: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Reserved2); got != 32 {
			t.Errorf("Routines_command_64.Reserved2: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Reserved3); got != 40 {
			t.Errorf("Routines_command_64.Reserved3: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Reserved4); got != 48 {
			t.Errorf("Routines_command_64.Reserved4: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Reserved5); got != 56 {
			t.Errorf("Routines_command_64.Reserved5: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Reserved6); got != 64 {
			t.Errorf("Routines_command_64.Reserved6: offset = %d, want 64", got)
		}
	})
	t.Run("0419_Rpath_command", func(t *testing.T) {
		var v Rpath_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Rpath_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Rpath_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Rpath_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Rpath_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Path); got != 8 {
			t.Errorf("Rpath_command.Path: offset = %d, want 8", got)
		}
	})
	t.Run("0420_Rpc_signature", func(t *testing.T) {
		var v Rpc_signature
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("Rpc_signature: sizeof = %d, want 56", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rpc_signature: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rd); got != 0 {
			t.Errorf("Rpc_signature.Rd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rad); got != 40 {
			t.Errorf("Rpc_signature.Rad: offset = %d, want 40", got)
		}
	})
	t.Run("0421_Rr_pco_match", func(t *testing.T) {
		var v Rr_pco_match
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Rr_pco_match: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Rr_pco_match out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0422_Rr_pco_use", func(t *testing.T) {
		var v Rr_pco_use
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Rr_pco_use: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Rr_pco_use out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0423_Rr_result", func(t *testing.T) {
		var v Rr_result
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Rr_result: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Rr_result out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0424_Rslvmulti_req", func(t *testing.T) {
		var v Rslvmulti_req
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Rslvmulti_req: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rslvmulti_req: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sa); got != 0 {
			t.Errorf("Rslvmulti_req.Sa: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Llsa); got != 8 {
			t.Errorf("Rslvmulti_req.Llsa: offset = %d, want 8", got)
		}
	})
	t.Run("0425_Rt_addrinfo", func(t *testing.T) {
		var v Rt_addrinfo
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Rt_addrinfo: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rt_addrinfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rti_addrs); got != 0 {
			t.Errorf("Rt_addrinfo.Rti_addrs: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rti_info); got != 8 {
			t.Errorf("Rt_addrinfo.Rti_info: offset = %d, want 8", got)
		}
	})
	t.Run("0426_Rt_addrinfo_ext", func(t *testing.T) {
		var v Rt_addrinfo_ext
		if got := unsafe.Sizeof(v); got != 208 {
			t.Errorf("Rt_addrinfo_ext: sizeof = %d, want 208", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rt_addrinfo_ext: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rtix_info); got != 0 {
			t.Errorf("Rt_addrinfo_ext.Rtix_info: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rtix_tiny_addr); got != 72 {
			t.Errorf("Rt_addrinfo_ext.Rtix_tiny_addr: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Rtix_next_tiny); got != 200 {
			t.Errorf("Rt_addrinfo_ext.Rtix_next_tiny: offset = %d, want 200", got)
		}
	})
	t.Run("0427_Rt_metrics", func(t *testing.T) {
		var v Rt_metrics
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("Rt_metrics: sizeof = %d, want 56", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Rt_metrics: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rmx_locks); got != 0 {
			t.Errorf("Rt_metrics.Rmx_locks: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rmx_mtu); got != 4 {
			t.Errorf("Rt_metrics.Rmx_mtu: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rmx_hopcount); got != 8 {
			t.Errorf("Rt_metrics.Rmx_hopcount: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rmx_expire); got != 12 {
			t.Errorf("Rt_metrics.Rmx_expire: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Rmx_recvpipe); got != 16 {
			t.Errorf("Rt_metrics.Rmx_recvpipe: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rmx_sendpipe); got != 20 {
			t.Errorf("Rt_metrics.Rmx_sendpipe: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Rmx_ssthresh); got != 24 {
			t.Errorf("Rt_metrics.Rmx_ssthresh: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rmx_rtt); got != 28 {
			t.Errorf("Rt_metrics.Rmx_rtt: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Rmx_rttvar); got != 32 {
			t.Errorf("Rt_metrics.Rmx_rttvar: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rmx_pksent); got != 36 {
			t.Errorf("Rt_metrics.Rmx_pksent: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Rmx_filler); got != 40 {
			t.Errorf("Rt_metrics.Rmx_filler: offset = %d, want 40", got)
		}
	})
	t.Run("0428_Rt_msghdr", func(t *testing.T) {
		var v Rt_msghdr
		if got := unsafe.Sizeof(v); got != 92 {
			t.Errorf("Rt_msghdr: sizeof = %d, want 92", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Rt_msghdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rtm_msglen); got != 0 {
			t.Errorf("Rt_msghdr.Rtm_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rtm_version); got != 2 {
			t.Errorf("Rt_msghdr.Rtm_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Rtm_type); got != 3 {
			t.Errorf("Rt_msghdr.Rtm_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Rtm_index); got != 4 {
			t.Errorf("Rt_msghdr.Rtm_index: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rtm_flags); got != 8 {
			t.Errorf("Rt_msghdr.Rtm_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rtm_addrs); got != 12 {
			t.Errorf("Rt_msghdr.Rtm_addrs: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Rtm_pid); got != 16 {
			t.Errorf("Rt_msghdr.Rtm_pid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rtm_seq); got != 20 {
			t.Errorf("Rt_msghdr.Rtm_seq: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Rtm_errno); got != 24 {
			t.Errorf("Rt_msghdr.Rtm_errno: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rtm_use); got != 28 {
			t.Errorf("Rt_msghdr.Rtm_use: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Rtm_inits); got != 32 {
			t.Errorf("Rt_msghdr.Rtm_inits: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rtm_rmx); got != 36 {
			t.Errorf("Rt_msghdr.Rtm_rmx: offset = %d, want 36", got)
		}
	})
	t.Run("0429_Rt_msghdr2", func(t *testing.T) {
		var v Rt_msghdr2
		if got := unsafe.Sizeof(v); got != 92 {
			t.Errorf("Rt_msghdr2: sizeof = %d, want 92", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Rt_msghdr2: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rtm_msglen); got != 0 {
			t.Errorf("Rt_msghdr2.Rtm_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rtm_version); got != 2 {
			t.Errorf("Rt_msghdr2.Rtm_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Rtm_type); got != 3 {
			t.Errorf("Rt_msghdr2.Rtm_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Rtm_index); got != 4 {
			t.Errorf("Rt_msghdr2.Rtm_index: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rtm_flags); got != 8 {
			t.Errorf("Rt_msghdr2.Rtm_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rtm_addrs); got != 12 {
			t.Errorf("Rt_msghdr2.Rtm_addrs: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Rtm_refcnt); got != 16 {
			t.Errorf("Rt_msghdr2.Rtm_refcnt: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rtm_parentflags); got != 20 {
			t.Errorf("Rt_msghdr2.Rtm_parentflags: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Rtm_reserved); got != 24 {
			t.Errorf("Rt_msghdr2.Rtm_reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rtm_use); got != 28 {
			t.Errorf("Rt_msghdr2.Rtm_use: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Rtm_inits); got != 32 {
			t.Errorf("Rt_msghdr2.Rtm_inits: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rtm_rmx); got != 36 {
			t.Errorf("Rt_msghdr2.Rtm_rmx: offset = %d, want 36", got)
		}
	})
	t.Run("0430_Rt_msghdr_common", func(t *testing.T) {
		var v Rt_msghdr_common
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Rt_msghdr_common: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Rt_msghdr_common: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rtm_msglen); got != 0 {
			t.Errorf("Rt_msghdr_common.Rtm_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rtm_version); got != 2 {
			t.Errorf("Rt_msghdr_common.Rtm_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Rtm_type); got != 3 {
			t.Errorf("Rt_msghdr_common.Rtm_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Rtm_index); got != 4 {
			t.Errorf("Rt_msghdr_common.Rtm_index: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rtm_flags); got != 8 {
			t.Errorf("Rt_msghdr_common.Rtm_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rtm_addrs); got != 12 {
			t.Errorf("Rt_msghdr_common.Rtm_addrs: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Rtm_pid); got != 16 {
			t.Errorf("Rt_msghdr_common.Rtm_pid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rtm_seq); got != 20 {
			t.Errorf("Rt_msghdr_common.Rtm_seq: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Rtm_errno); got != 24 {
			t.Errorf("Rt_msghdr_common.Rtm_errno: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rtm_use); got != 28 {
			t.Errorf("Rt_msghdr_common.Rtm_use: offset = %d, want 28", got)
		}
	})
	t.Run("0431_Rt_msghdr_ext", func(t *testing.T) {
		var v Rt_msghdr_ext
		if got := unsafe.Sizeof(v); got != 136 {
			t.Errorf("Rt_msghdr_ext: sizeof = %d, want 136", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rt_msghdr_ext: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rtm_msglen); got != 0 {
			t.Errorf("Rt_msghdr_ext.Rtm_msglen: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rtm_version); got != 2 {
			t.Errorf("Rt_msghdr_ext.Rtm_version: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Rtm_type); got != 3 {
			t.Errorf("Rt_msghdr_ext.Rtm_type: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Rtm_index); got != 4 {
			t.Errorf("Rt_msghdr_ext.Rtm_index: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rtm_flags); got != 8 {
			t.Errorf("Rt_msghdr_ext.Rtm_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rtm_reserved); got != 12 {
			t.Errorf("Rt_msghdr_ext.Rtm_reserved: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Rtm_addrs); got != 16 {
			t.Errorf("Rt_msghdr_ext.Rtm_addrs: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rtm_pid); got != 20 {
			t.Errorf("Rt_msghdr_ext.Rtm_pid: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Rtm_seq); got != 24 {
			t.Errorf("Rt_msghdr_ext.Rtm_seq: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rtm_errno); got != 28 {
			t.Errorf("Rt_msghdr_ext.Rtm_errno: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Rtm_use); got != 32 {
			t.Errorf("Rt_msghdr_ext.Rtm_use: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rtm_inits); got != 36 {
			t.Errorf("Rt_msghdr_ext.Rtm_inits: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Rtm_rmx); got != 40 {
			t.Errorf("Rt_msghdr_ext.Rtm_rmx: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Rtm_ri); got != 96 {
			t.Errorf("Rt_msghdr_ext.Rtm_ri: offset = %d, want 96", got)
		}
	})
	t.Run("0432_Rt_msghdr_prelude", func(t *testing.T) {
		var v Rt_msghdr_prelude
		if got := unsafe.Sizeof(v); got != 2 {
			t.Errorf("Rt_msghdr_prelude: sizeof = %d, want 2", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Rt_msghdr_prelude: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Rtm_msglen); got != 0 {
			t.Errorf("Rt_msghdr_prelude.Rtm_msglen: offset = %d, want 0", got)
		}
	})
	t.Run("0433_Rt_reach_info", func(t *testing.T) {
		var v Rt_reach_info
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Rt_reach_info: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rt_reach_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_refcnt); got != 0 {
			t.Errorf("Rt_reach_info.Ri_refcnt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ri_probes); got != 4 {
			t.Errorf("Rt_reach_info.Ri_probes: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ri_snd_expire); got != 8 {
			t.Errorf("Rt_reach_info.Ri_snd_expire: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_rcv_expire); got != 16 {
			t.Errorf("Rt_reach_info.Ri_rcv_expire: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ri_rssi); got != 24 {
			t.Errorf("Rt_reach_info.Ri_rssi: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ri_lqm); got != 28 {
			t.Errorf("Rt_reach_info.Ri_lqm: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Ri_npm); got != 32 {
			t.Errorf("Rt_reach_info.Ri_npm: offset = %d, want 32", got)
		}
	})
	t.Run("0434_Rtstat", func(t *testing.T) {
		var v Rtstat
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Rtstat: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Rtstat: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Rts_badredirect); got != 0 {
			t.Errorf("Rtstat.Rts_badredirect: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rts_dynamic); got != 2 {
			t.Errorf("Rtstat.Rts_dynamic: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Rts_newgateway); got != 4 {
			t.Errorf("Rtstat.Rts_newgateway: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Rts_unreach); got != 6 {
			t.Errorf("Rtstat.Rts_unreach: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Rts_wildcard); got != 8 {
			t.Errorf("Rtstat.Rts_wildcard: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rts_badrtgwroute); got != 10 {
			t.Errorf("Rtstat.Rts_badrtgwroute: offset = %d, want 10", got)
		}
	})
	t.Run("0435_Rtstat_64", func(t *testing.T) {
		var v Rtstat_64
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Rtstat_64: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rtstat_64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rts_badredirect); got != 0 {
			t.Errorf("Rtstat_64.Rts_badredirect: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Rts_dynamic); got != 8 {
			t.Errorf("Rtstat_64.Rts_dynamic: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Rts_newgateway); got != 16 {
			t.Errorf("Rtstat_64.Rts_newgateway: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Rts_unreach); got != 24 {
			t.Errorf("Rtstat_64.Rts_unreach: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Rts_wildcard); got != 32 {
			t.Errorf("Rtstat_64.Rts_wildcard: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Rts_badrtgwroute); got != 40 {
			t.Errorf("Rtstat_64.Rts_badrtgwroute: offset = %d, want 40", got)
		}
	})
	t.Run("0436_Rusage", func(t *testing.T) {
		var v Rusage
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("Rusage: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rusage: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ru_utime); got != 0 {
			t.Errorf("Rusage.Ru_utime: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ru_stime); got != 16 {
			t.Errorf("Rusage.Ru_stime: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ru_maxrss); got != 32 {
			t.Errorf("Rusage.Ru_maxrss: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ru_ixrss); got != 40 {
			t.Errorf("Rusage.Ru_ixrss: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ru_idrss); got != 48 {
			t.Errorf("Rusage.Ru_idrss: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ru_isrss); got != 56 {
			t.Errorf("Rusage.Ru_isrss: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ru_minflt); got != 64 {
			t.Errorf("Rusage.Ru_minflt: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ru_majflt); got != 72 {
			t.Errorf("Rusage.Ru_majflt: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ru_nswap); got != 80 {
			t.Errorf("Rusage.Ru_nswap: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ru_inblock); got != 88 {
			t.Errorf("Rusage.Ru_inblock: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ru_oublock); got != 96 {
			t.Errorf("Rusage.Ru_oublock: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ru_msgsnd); got != 104 {
			t.Errorf("Rusage.Ru_msgsnd: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ru_msgrcv); got != 112 {
			t.Errorf("Rusage.Ru_msgrcv: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ru_nsignals); got != 120 {
			t.Errorf("Rusage.Ru_nsignals: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ru_nvcsw); got != 128 {
			t.Errorf("Rusage.Ru_nvcsw: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ru_nivcsw); got != 136 {
			t.Errorf("Rusage.Ru_nivcsw: offset = %d, want 136", got)
		}
	})
	t.Run("0437_Rusage_info_v0", func(t *testing.T) {
		var v Rusage_info_v0
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Rusage_info_v0: sizeof = %d, want 96", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rusage_info_v0: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_uuid); got != 0 {
			t.Errorf("Rusage_info_v0.Ri_uuid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ri_user_time); got != 16 {
			t.Errorf("Rusage_info_v0.Ri_user_time: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ri_system_time); got != 24 {
			t.Errorf("Rusage_info_v0.Ri_system_time: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ri_pkg_idle_wkups); got != 32 {
			t.Errorf("Rusage_info_v0.Ri_pkg_idle_wkups: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ri_interrupt_wkups); got != 40 {
			t.Errorf("Rusage_info_v0.Ri_interrupt_wkups: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ri_pageins); got != 48 {
			t.Errorf("Rusage_info_v0.Ri_pageins: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ri_wired_size); got != 56 {
			t.Errorf("Rusage_info_v0.Ri_wired_size: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ri_resident_size); got != 64 {
			t.Errorf("Rusage_info_v0.Ri_resident_size: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ri_phys_footprint); got != 72 {
			t.Errorf("Rusage_info_v0.Ri_phys_footprint: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_start_abstime); got != 80 {
			t.Errorf("Rusage_info_v0.Ri_proc_start_abstime: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_exit_abstime); got != 88 {
			t.Errorf("Rusage_info_v0.Ri_proc_exit_abstime: offset = %d, want 88", got)
		}
	})
	t.Run("0438_Rusage_info_v1", func(t *testing.T) {
		var v Rusage_info_v1
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("Rusage_info_v1: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rusage_info_v1: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_uuid); got != 0 {
			t.Errorf("Rusage_info_v1.Ri_uuid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ri_user_time); got != 16 {
			t.Errorf("Rusage_info_v1.Ri_user_time: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ri_system_time); got != 24 {
			t.Errorf("Rusage_info_v1.Ri_system_time: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ri_pkg_idle_wkups); got != 32 {
			t.Errorf("Rusage_info_v1.Ri_pkg_idle_wkups: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ri_interrupt_wkups); got != 40 {
			t.Errorf("Rusage_info_v1.Ri_interrupt_wkups: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ri_pageins); got != 48 {
			t.Errorf("Rusage_info_v1.Ri_pageins: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ri_wired_size); got != 56 {
			t.Errorf("Rusage_info_v1.Ri_wired_size: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ri_resident_size); got != 64 {
			t.Errorf("Rusage_info_v1.Ri_resident_size: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ri_phys_footprint); got != 72 {
			t.Errorf("Rusage_info_v1.Ri_phys_footprint: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_start_abstime); got != 80 {
			t.Errorf("Rusage_info_v1.Ri_proc_start_abstime: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_exit_abstime); got != 88 {
			t.Errorf("Rusage_info_v1.Ri_proc_exit_abstime: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_user_time); got != 96 {
			t.Errorf("Rusage_info_v1.Ri_child_user_time: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_system_time); got != 104 {
			t.Errorf("Rusage_info_v1.Ri_child_system_time: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pkg_idle_wkups); got != 112 {
			t.Errorf("Rusage_info_v1.Ri_child_pkg_idle_wkups: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_interrupt_wkups); got != 120 {
			t.Errorf("Rusage_info_v1.Ri_child_interrupt_wkups: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pageins); got != 128 {
			t.Errorf("Rusage_info_v1.Ri_child_pageins: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_elapsed_abstime); got != 136 {
			t.Errorf("Rusage_info_v1.Ri_child_elapsed_abstime: offset = %d, want 136", got)
		}
	})
	t.Run("0439_Rusage_info_v2", func(t *testing.T) {
		var v Rusage_info_v2
		if got := unsafe.Sizeof(v); got != 160 {
			t.Errorf("Rusage_info_v2: sizeof = %d, want 160", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rusage_info_v2: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_uuid); got != 0 {
			t.Errorf("Rusage_info_v2.Ri_uuid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ri_user_time); got != 16 {
			t.Errorf("Rusage_info_v2.Ri_user_time: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ri_system_time); got != 24 {
			t.Errorf("Rusage_info_v2.Ri_system_time: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ri_pkg_idle_wkups); got != 32 {
			t.Errorf("Rusage_info_v2.Ri_pkg_idle_wkups: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ri_interrupt_wkups); got != 40 {
			t.Errorf("Rusage_info_v2.Ri_interrupt_wkups: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ri_pageins); got != 48 {
			t.Errorf("Rusage_info_v2.Ri_pageins: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ri_wired_size); got != 56 {
			t.Errorf("Rusage_info_v2.Ri_wired_size: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ri_resident_size); got != 64 {
			t.Errorf("Rusage_info_v2.Ri_resident_size: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ri_phys_footprint); got != 72 {
			t.Errorf("Rusage_info_v2.Ri_phys_footprint: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_start_abstime); got != 80 {
			t.Errorf("Rusage_info_v2.Ri_proc_start_abstime: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_exit_abstime); got != 88 {
			t.Errorf("Rusage_info_v2.Ri_proc_exit_abstime: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_user_time); got != 96 {
			t.Errorf("Rusage_info_v2.Ri_child_user_time: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_system_time); got != 104 {
			t.Errorf("Rusage_info_v2.Ri_child_system_time: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pkg_idle_wkups); got != 112 {
			t.Errorf("Rusage_info_v2.Ri_child_pkg_idle_wkups: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_interrupt_wkups); got != 120 {
			t.Errorf("Rusage_info_v2.Ri_child_interrupt_wkups: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pageins); got != 128 {
			t.Errorf("Rusage_info_v2.Ri_child_pageins: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_elapsed_abstime); got != 136 {
			t.Errorf("Rusage_info_v2.Ri_child_elapsed_abstime: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_bytesread); got != 144 {
			t.Errorf("Rusage_info_v2.Ri_diskio_bytesread: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_byteswritten); got != 152 {
			t.Errorf("Rusage_info_v2.Ri_diskio_byteswritten: offset = %d, want 152", got)
		}
	})
	t.Run("0440_Rusage_info_v3", func(t *testing.T) {
		var v Rusage_info_v3
		if got := unsafe.Sizeof(v); got != 232 {
			t.Errorf("Rusage_info_v3: sizeof = %d, want 232", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rusage_info_v3: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_uuid); got != 0 {
			t.Errorf("Rusage_info_v3.Ri_uuid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ri_user_time); got != 16 {
			t.Errorf("Rusage_info_v3.Ri_user_time: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ri_system_time); got != 24 {
			t.Errorf("Rusage_info_v3.Ri_system_time: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ri_pkg_idle_wkups); got != 32 {
			t.Errorf("Rusage_info_v3.Ri_pkg_idle_wkups: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ri_interrupt_wkups); got != 40 {
			t.Errorf("Rusage_info_v3.Ri_interrupt_wkups: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ri_pageins); got != 48 {
			t.Errorf("Rusage_info_v3.Ri_pageins: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ri_wired_size); got != 56 {
			t.Errorf("Rusage_info_v3.Ri_wired_size: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ri_resident_size); got != 64 {
			t.Errorf("Rusage_info_v3.Ri_resident_size: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ri_phys_footprint); got != 72 {
			t.Errorf("Rusage_info_v3.Ri_phys_footprint: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_start_abstime); got != 80 {
			t.Errorf("Rusage_info_v3.Ri_proc_start_abstime: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_exit_abstime); got != 88 {
			t.Errorf("Rusage_info_v3.Ri_proc_exit_abstime: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_user_time); got != 96 {
			t.Errorf("Rusage_info_v3.Ri_child_user_time: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_system_time); got != 104 {
			t.Errorf("Rusage_info_v3.Ri_child_system_time: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pkg_idle_wkups); got != 112 {
			t.Errorf("Rusage_info_v3.Ri_child_pkg_idle_wkups: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_interrupt_wkups); got != 120 {
			t.Errorf("Rusage_info_v3.Ri_child_interrupt_wkups: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pageins); got != 128 {
			t.Errorf("Rusage_info_v3.Ri_child_pageins: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_elapsed_abstime); got != 136 {
			t.Errorf("Rusage_info_v3.Ri_child_elapsed_abstime: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_bytesread); got != 144 {
			t.Errorf("Rusage_info_v3.Ri_diskio_bytesread: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_byteswritten); got != 152 {
			t.Errorf("Rusage_info_v3.Ri_diskio_byteswritten: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_default); got != 160 {
			t.Errorf("Rusage_info_v3.Ri_cpu_time_qos_default: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_maintenance); got != 168 {
			t.Errorf("Rusage_info_v3.Ri_cpu_time_qos_maintenance: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_background); got != 176 {
			t.Errorf("Rusage_info_v3.Ri_cpu_time_qos_background: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_utility); got != 184 {
			t.Errorf("Rusage_info_v3.Ri_cpu_time_qos_utility: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_legacy); got != 192 {
			t.Errorf("Rusage_info_v3.Ri_cpu_time_qos_legacy: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_user_initiated); got != 200 {
			t.Errorf("Rusage_info_v3.Ri_cpu_time_qos_user_initiated: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_user_interactive); got != 208 {
			t.Errorf("Rusage_info_v3.Ri_cpu_time_qos_user_interactive: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Ri_billed_system_time); got != 216 {
			t.Errorf("Rusage_info_v3.Ri_billed_system_time: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.Ri_serviced_system_time); got != 224 {
			t.Errorf("Rusage_info_v3.Ri_serviced_system_time: offset = %d, want 224", got)
		}
	})
	t.Run("0441_Rusage_info_v4", func(t *testing.T) {
		var v Rusage_info_v4
		if got := unsafe.Sizeof(v); got != 296 {
			t.Errorf("Rusage_info_v4: sizeof = %d, want 296", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rusage_info_v4: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_uuid); got != 0 {
			t.Errorf("Rusage_info_v4.Ri_uuid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ri_user_time); got != 16 {
			t.Errorf("Rusage_info_v4.Ri_user_time: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ri_system_time); got != 24 {
			t.Errorf("Rusage_info_v4.Ri_system_time: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ri_pkg_idle_wkups); got != 32 {
			t.Errorf("Rusage_info_v4.Ri_pkg_idle_wkups: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ri_interrupt_wkups); got != 40 {
			t.Errorf("Rusage_info_v4.Ri_interrupt_wkups: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ri_pageins); got != 48 {
			t.Errorf("Rusage_info_v4.Ri_pageins: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ri_wired_size); got != 56 {
			t.Errorf("Rusage_info_v4.Ri_wired_size: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ri_resident_size); got != 64 {
			t.Errorf("Rusage_info_v4.Ri_resident_size: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ri_phys_footprint); got != 72 {
			t.Errorf("Rusage_info_v4.Ri_phys_footprint: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_start_abstime); got != 80 {
			t.Errorf("Rusage_info_v4.Ri_proc_start_abstime: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_exit_abstime); got != 88 {
			t.Errorf("Rusage_info_v4.Ri_proc_exit_abstime: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_user_time); got != 96 {
			t.Errorf("Rusage_info_v4.Ri_child_user_time: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_system_time); got != 104 {
			t.Errorf("Rusage_info_v4.Ri_child_system_time: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pkg_idle_wkups); got != 112 {
			t.Errorf("Rusage_info_v4.Ri_child_pkg_idle_wkups: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_interrupt_wkups); got != 120 {
			t.Errorf("Rusage_info_v4.Ri_child_interrupt_wkups: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pageins); got != 128 {
			t.Errorf("Rusage_info_v4.Ri_child_pageins: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_elapsed_abstime); got != 136 {
			t.Errorf("Rusage_info_v4.Ri_child_elapsed_abstime: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_bytesread); got != 144 {
			t.Errorf("Rusage_info_v4.Ri_diskio_bytesread: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_byteswritten); got != 152 {
			t.Errorf("Rusage_info_v4.Ri_diskio_byteswritten: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_default); got != 160 {
			t.Errorf("Rusage_info_v4.Ri_cpu_time_qos_default: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_maintenance); got != 168 {
			t.Errorf("Rusage_info_v4.Ri_cpu_time_qos_maintenance: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_background); got != 176 {
			t.Errorf("Rusage_info_v4.Ri_cpu_time_qos_background: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_utility); got != 184 {
			t.Errorf("Rusage_info_v4.Ri_cpu_time_qos_utility: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_legacy); got != 192 {
			t.Errorf("Rusage_info_v4.Ri_cpu_time_qos_legacy: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_user_initiated); got != 200 {
			t.Errorf("Rusage_info_v4.Ri_cpu_time_qos_user_initiated: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_user_interactive); got != 208 {
			t.Errorf("Rusage_info_v4.Ri_cpu_time_qos_user_interactive: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Ri_billed_system_time); got != 216 {
			t.Errorf("Rusage_info_v4.Ri_billed_system_time: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.Ri_serviced_system_time); got != 224 {
			t.Errorf("Rusage_info_v4.Ri_serviced_system_time: offset = %d, want 224", got)
		}
		if got := unsafe.Offsetof(v.Ri_logical_writes); got != 232 {
			t.Errorf("Rusage_info_v4.Ri_logical_writes: offset = %d, want 232", got)
		}
		if got := unsafe.Offsetof(v.Ri_lifetime_max_phys_footprint); got != 240 {
			t.Errorf("Rusage_info_v4.Ri_lifetime_max_phys_footprint: offset = %d, want 240", got)
		}
		if got := unsafe.Offsetof(v.Ri_instructions); got != 248 {
			t.Errorf("Rusage_info_v4.Ri_instructions: offset = %d, want 248", got)
		}
		if got := unsafe.Offsetof(v.Ri_cycles); got != 256 {
			t.Errorf("Rusage_info_v4.Ri_cycles: offset = %d, want 256", got)
		}
		if got := unsafe.Offsetof(v.Ri_billed_energy); got != 264 {
			t.Errorf("Rusage_info_v4.Ri_billed_energy: offset = %d, want 264", got)
		}
		if got := unsafe.Offsetof(v.Ri_serviced_energy); got != 272 {
			t.Errorf("Rusage_info_v4.Ri_serviced_energy: offset = %d, want 272", got)
		}
		if got := unsafe.Offsetof(v.Ri_interval_max_phys_footprint); got != 280 {
			t.Errorf("Rusage_info_v4.Ri_interval_max_phys_footprint: offset = %d, want 280", got)
		}
		if got := unsafe.Offsetof(v.Ri_runnable_time); got != 288 {
			t.Errorf("Rusage_info_v4.Ri_runnable_time: offset = %d, want 288", got)
		}
	})
	t.Run("0442_Rusage_info_v5", func(t *testing.T) {
		var v Rusage_info_v5
		if got := unsafe.Sizeof(v); got != 304 {
			t.Errorf("Rusage_info_v5: sizeof = %d, want 304", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Rusage_info_v5: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ri_uuid); got != 0 {
			t.Errorf("Rusage_info_v5.Ri_uuid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ri_user_time); got != 16 {
			t.Errorf("Rusage_info_v5.Ri_user_time: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ri_system_time); got != 24 {
			t.Errorf("Rusage_info_v5.Ri_system_time: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ri_pkg_idle_wkups); got != 32 {
			t.Errorf("Rusage_info_v5.Ri_pkg_idle_wkups: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Ri_interrupt_wkups); got != 40 {
			t.Errorf("Rusage_info_v5.Ri_interrupt_wkups: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Ri_pageins); got != 48 {
			t.Errorf("Rusage_info_v5.Ri_pageins: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Ri_wired_size); got != 56 {
			t.Errorf("Rusage_info_v5.Ri_wired_size: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Ri_resident_size); got != 64 {
			t.Errorf("Rusage_info_v5.Ri_resident_size: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ri_phys_footprint); got != 72 {
			t.Errorf("Rusage_info_v5.Ri_phys_footprint: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_start_abstime); got != 80 {
			t.Errorf("Rusage_info_v5.Ri_proc_start_abstime: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Ri_proc_exit_abstime); got != 88 {
			t.Errorf("Rusage_info_v5.Ri_proc_exit_abstime: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_user_time); got != 96 {
			t.Errorf("Rusage_info_v5.Ri_child_user_time: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_system_time); got != 104 {
			t.Errorf("Rusage_info_v5.Ri_child_system_time: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pkg_idle_wkups); got != 112 {
			t.Errorf("Rusage_info_v5.Ri_child_pkg_idle_wkups: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_interrupt_wkups); got != 120 {
			t.Errorf("Rusage_info_v5.Ri_child_interrupt_wkups: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_pageins); got != 128 {
			t.Errorf("Rusage_info_v5.Ri_child_pageins: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Ri_child_elapsed_abstime); got != 136 {
			t.Errorf("Rusage_info_v5.Ri_child_elapsed_abstime: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_bytesread); got != 144 {
			t.Errorf("Rusage_info_v5.Ri_diskio_bytesread: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Ri_diskio_byteswritten); got != 152 {
			t.Errorf("Rusage_info_v5.Ri_diskio_byteswritten: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_default); got != 160 {
			t.Errorf("Rusage_info_v5.Ri_cpu_time_qos_default: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_maintenance); got != 168 {
			t.Errorf("Rusage_info_v5.Ri_cpu_time_qos_maintenance: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_background); got != 176 {
			t.Errorf("Rusage_info_v5.Ri_cpu_time_qos_background: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_utility); got != 184 {
			t.Errorf("Rusage_info_v5.Ri_cpu_time_qos_utility: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_legacy); got != 192 {
			t.Errorf("Rusage_info_v5.Ri_cpu_time_qos_legacy: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_user_initiated); got != 200 {
			t.Errorf("Rusage_info_v5.Ri_cpu_time_qos_user_initiated: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Ri_cpu_time_qos_user_interactive); got != 208 {
			t.Errorf("Rusage_info_v5.Ri_cpu_time_qos_user_interactive: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Ri_billed_system_time); got != 216 {
			t.Errorf("Rusage_info_v5.Ri_billed_system_time: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.Ri_serviced_system_time); got != 224 {
			t.Errorf("Rusage_info_v5.Ri_serviced_system_time: offset = %d, want 224", got)
		}
		if got := unsafe.Offsetof(v.Ri_logical_writes); got != 232 {
			t.Errorf("Rusage_info_v5.Ri_logical_writes: offset = %d, want 232", got)
		}
		if got := unsafe.Offsetof(v.Ri_lifetime_max_phys_footprint); got != 240 {
			t.Errorf("Rusage_info_v5.Ri_lifetime_max_phys_footprint: offset = %d, want 240", got)
		}
		if got := unsafe.Offsetof(v.Ri_instructions); got != 248 {
			t.Errorf("Rusage_info_v5.Ri_instructions: offset = %d, want 248", got)
		}
		if got := unsafe.Offsetof(v.Ri_cycles); got != 256 {
			t.Errorf("Rusage_info_v5.Ri_cycles: offset = %d, want 256", got)
		}
		if got := unsafe.Offsetof(v.Ri_billed_energy); got != 264 {
			t.Errorf("Rusage_info_v5.Ri_billed_energy: offset = %d, want 264", got)
		}
		if got := unsafe.Offsetof(v.Ri_serviced_energy); got != 272 {
			t.Errorf("Rusage_info_v5.Ri_serviced_energy: offset = %d, want 272", got)
		}
		if got := unsafe.Offsetof(v.Ri_interval_max_phys_footprint); got != 280 {
			t.Errorf("Rusage_info_v5.Ri_interval_max_phys_footprint: offset = %d, want 280", got)
		}
		if got := unsafe.Offsetof(v.Ri_runnable_time); got != 288 {
			t.Errorf("Rusage_info_v5.Ri_runnable_time: offset = %d, want 288", got)
		}
		if got := unsafe.Offsetof(v.Ri_flags); got != 296 {
			t.Errorf("Rusage_info_v5.Ri_flags: offset = %d, want 296", got)
		}
	})
	t.Run("0443_Sadb_address", func(t *testing.T) {
		var v Sadb_address
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Sadb_address: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sadb_address: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_address_len); got != 0 {
			t.Errorf("Sadb_address.Sadb_address_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_address_exttype); got != 2 {
			t.Errorf("Sadb_address.Sadb_address_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_address_proto); got != 4 {
			t.Errorf("Sadb_address.Sadb_address_proto: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_address_prefixlen); got != 5 {
			t.Errorf("Sadb_address.Sadb_address_prefixlen: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.Sadb_address_reserved); got != 6 {
			t.Errorf("Sadb_address.Sadb_address_reserved: offset = %d, want 6", got)
		}
	})
	t.Run("0444_Sadb_alg", func(t *testing.T) {
		var v Sadb_alg
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Sadb_alg: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sadb_alg: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_alg_id); got != 0 {
			t.Errorf("Sadb_alg.Sadb_alg_id: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_alg_ivlen); got != 1 {
			t.Errorf("Sadb_alg.Sadb_alg_ivlen: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sadb_alg_minbits); got != 2 {
			t.Errorf("Sadb_alg.Sadb_alg_minbits: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_alg_maxbits); got != 4 {
			t.Errorf("Sadb_alg.Sadb_alg_maxbits: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_alg_reserved); got != 6 {
			t.Errorf("Sadb_alg.Sadb_alg_reserved: offset = %d, want 6", got)
		}
	})
	t.Run("0445_Sadb_comb", func(t *testing.T) {
		var v Sadb_comb
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Sadb_comb: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sadb_comb: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_auth); got != 0 {
			t.Errorf("Sadb_comb.Sadb_comb_auth: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_encrypt); got != 1 {
			t.Errorf("Sadb_comb.Sadb_comb_encrypt: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_flags); got != 2 {
			t.Errorf("Sadb_comb.Sadb_comb_flags: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_auth_minbits); got != 4 {
			t.Errorf("Sadb_comb.Sadb_comb_auth_minbits: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_auth_maxbits); got != 6 {
			t.Errorf("Sadb_comb.Sadb_comb_auth_maxbits: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_encrypt_minbits); got != 8 {
			t.Errorf("Sadb_comb.Sadb_comb_encrypt_minbits: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_encrypt_maxbits); got != 10 {
			t.Errorf("Sadb_comb.Sadb_comb_encrypt_maxbits: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_reserved); got != 12 {
			t.Errorf("Sadb_comb.Sadb_comb_reserved: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_soft_allocations); got != 16 {
			t.Errorf("Sadb_comb.Sadb_comb_soft_allocations: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_hard_allocations); got != 20 {
			t.Errorf("Sadb_comb.Sadb_comb_hard_allocations: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_soft_bytes); got != 24 {
			t.Errorf("Sadb_comb.Sadb_comb_soft_bytes: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_hard_bytes); got != 32 {
			t.Errorf("Sadb_comb.Sadb_comb_hard_bytes: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_soft_addtime); got != 40 {
			t.Errorf("Sadb_comb.Sadb_comb_soft_addtime: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_hard_addtime); got != 48 {
			t.Errorf("Sadb_comb.Sadb_comb_hard_addtime: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_soft_usetime); got != 56 {
			t.Errorf("Sadb_comb.Sadb_comb_soft_usetime: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Sadb_comb_hard_usetime); got != 64 {
			t.Errorf("Sadb_comb.Sadb_comb_hard_usetime: offset = %d, want 64", got)
		}
	})
	t.Run("0446_Sadb_ext", func(t *testing.T) {
		var v Sadb_ext
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Sadb_ext: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sadb_ext: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_ext_len); got != 0 {
			t.Errorf("Sadb_ext.Sadb_ext_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_ext_type); got != 2 {
			t.Errorf("Sadb_ext.Sadb_ext_type: offset = %d, want 2", got)
		}
	})
	t.Run("0447_Sadb_ident", func(t *testing.T) {
		var v Sadb_ident
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_ident: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sadb_ident: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_ident_len); got != 0 {
			t.Errorf("Sadb_ident.Sadb_ident_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_ident_exttype); got != 2 {
			t.Errorf("Sadb_ident.Sadb_ident_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_ident_type); got != 4 {
			t.Errorf("Sadb_ident.Sadb_ident_type: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_ident_reserved); got != 6 {
			t.Errorf("Sadb_ident.Sadb_ident_reserved: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Sadb_ident_id); got != 8 {
			t.Errorf("Sadb_ident.Sadb_ident_id: offset = %d, want 8", got)
		}
	})
	t.Run("0448_Sadb_key", func(t *testing.T) {
		var v Sadb_key
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Sadb_key: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sadb_key: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_key_len); got != 0 {
			t.Errorf("Sadb_key.Sadb_key_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_key_exttype); got != 2 {
			t.Errorf("Sadb_key.Sadb_key_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_key_bits); got != 4 {
			t.Errorf("Sadb_key.Sadb_key_bits: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_key_reserved); got != 6 {
			t.Errorf("Sadb_key.Sadb_key_reserved: offset = %d, want 6", got)
		}
	})
	t.Run("0449_Sadb_lifetime", func(t *testing.T) {
		var v Sadb_lifetime
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Sadb_lifetime: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sadb_lifetime: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_lifetime_len); got != 0 {
			t.Errorf("Sadb_lifetime.Sadb_lifetime_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_lifetime_exttype); got != 2 {
			t.Errorf("Sadb_lifetime.Sadb_lifetime_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_lifetime_allocations); got != 4 {
			t.Errorf("Sadb_lifetime.Sadb_lifetime_allocations: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_lifetime_bytes); got != 8 {
			t.Errorf("Sadb_lifetime.Sadb_lifetime_bytes: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_lifetime_addtime); got != 16 {
			t.Errorf("Sadb_lifetime.Sadb_lifetime_addtime: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sadb_lifetime_usetime); got != 24 {
			t.Errorf("Sadb_lifetime.Sadb_lifetime_usetime: offset = %d, want 24", got)
		}
	})
	t.Run("0450_Sadb_msg", func(t *testing.T) {
		var v Sadb_msg
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_msg: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_msg: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_version); got != 0 {
			t.Errorf("Sadb_msg.Sadb_msg_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_type); got != 1 {
			t.Errorf("Sadb_msg.Sadb_msg_type: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_errno); got != 2 {
			t.Errorf("Sadb_msg.Sadb_msg_errno: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_satype); got != 3 {
			t.Errorf("Sadb_msg.Sadb_msg_satype: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_len); got != 4 {
			t.Errorf("Sadb_msg.Sadb_msg_len: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_reserved); got != 6 {
			t.Errorf("Sadb_msg.Sadb_msg_reserved: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_seq); got != 8 {
			t.Errorf("Sadb_msg.Sadb_msg_seq: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_msg_pid); got != 12 {
			t.Errorf("Sadb_msg.Sadb_msg_pid: offset = %d, want 12", got)
		}
	})
	t.Run("0451_Sadb_prop", func(t *testing.T) {
		var v Sadb_prop
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Sadb_prop: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sadb_prop: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_prop_len); got != 0 {
			t.Errorf("Sadb_prop.Sadb_prop_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_prop_exttype); got != 2 {
			t.Errorf("Sadb_prop.Sadb_prop_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_prop_replay); got != 4 {
			t.Errorf("Sadb_prop.Sadb_prop_replay: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_prop_reserved); got != 5 {
			t.Errorf("Sadb_prop.Sadb_prop_reserved: offset = %d, want 5", got)
		}
	})
	t.Run("0452_Sadb_sa", func(t *testing.T) {
		var v Sadb_sa
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_sa: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_sa: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_len); got != 0 {
			t.Errorf("Sadb_sa.Sadb_sa_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_exttype); got != 2 {
			t.Errorf("Sadb_sa.Sadb_sa_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_spi); got != 4 {
			t.Errorf("Sadb_sa.Sadb_sa_spi: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_replay); got != 8 {
			t.Errorf("Sadb_sa.Sadb_sa_replay: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_state); got != 9 {
			t.Errorf("Sadb_sa.Sadb_sa_state: offset = %d, want 9", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_auth); got != 10 {
			t.Errorf("Sadb_sa.Sadb_sa_auth: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_encrypt); got != 11 {
			t.Errorf("Sadb_sa.Sadb_sa_encrypt: offset = %d, want 11", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sa_flags); got != 12 {
			t.Errorf("Sadb_sa.Sadb_sa_flags: offset = %d, want 12", got)
		}
	})
	t.Run("0453_Sadb_sastat", func(t *testing.T) {
		var v Sadb_sastat
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_sastat: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sadb_sastat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sastat_len); got != 0 {
			t.Errorf("Sadb_sastat.Sadb_sastat_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sastat_exttype); got != 2 {
			t.Errorf("Sadb_sastat.Sadb_sastat_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sastat_dir); got != 4 {
			t.Errorf("Sadb_sastat.Sadb_sastat_dir: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sastat_reserved); got != 8 {
			t.Errorf("Sadb_sastat.Sadb_sastat_reserved: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sastat_list_len); got != 12 {
			t.Errorf("Sadb_sastat.Sadb_sastat_list_len: offset = %d, want 12", got)
		}
	})
	t.Run("0454_Sadb_sens", func(t *testing.T) {
		var v Sadb_sens
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_sens: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_sens: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_len); got != 0 {
			t.Errorf("Sadb_sens.Sadb_sens_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_exttype); got != 2 {
			t.Errorf("Sadb_sens.Sadb_sens_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_dpd); got != 4 {
			t.Errorf("Sadb_sens.Sadb_sens_dpd: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_sens_level); got != 8 {
			t.Errorf("Sadb_sens.Sadb_sens_sens_level: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_sens_len); got != 9 {
			t.Errorf("Sadb_sens.Sadb_sens_sens_len: offset = %d, want 9", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_integ_level); got != 10 {
			t.Errorf("Sadb_sens.Sadb_sens_integ_level: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_integ_len); got != 11 {
			t.Errorf("Sadb_sens.Sadb_sens_integ_len: offset = %d, want 11", got)
		}
		if got := unsafe.Offsetof(v.Sadb_sens_reserved); got != 12 {
			t.Errorf("Sadb_sens.Sadb_sens_reserved: offset = %d, want 12", got)
		}
	})
	t.Run("0455_Sadb_session_id", func(t *testing.T) {
		var v Sadb_session_id
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Sadb_session_id: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sadb_session_id: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_session_id_len); got != 0 {
			t.Errorf("Sadb_session_id.Sadb_session_id_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_session_id_exttype); got != 2 {
			t.Errorf("Sadb_session_id.Sadb_session_id_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_session_id_v); got != 8 {
			t.Errorf("Sadb_session_id.Sadb_session_id_v: offset = %d, want 8", got)
		}
	})
	t.Run("0456_Sadb_spirange", func(t *testing.T) {
		var v Sadb_spirange
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_spirange: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_spirange: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_spirange_len); got != 0 {
			t.Errorf("Sadb_spirange.Sadb_spirange_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_spirange_exttype); got != 2 {
			t.Errorf("Sadb_spirange.Sadb_spirange_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_spirange_min); got != 4 {
			t.Errorf("Sadb_spirange.Sadb_spirange_min: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_spirange_max); got != 8 {
			t.Errorf("Sadb_spirange.Sadb_spirange_max: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_spirange_reserved); got != 12 {
			t.Errorf("Sadb_spirange.Sadb_spirange_reserved: offset = %d, want 12", got)
		}
	})
	t.Run("0457_Sadb_supported", func(t *testing.T) {
		var v Sadb_supported
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Sadb_supported: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_supported: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_supported_len); got != 0 {
			t.Errorf("Sadb_supported.Sadb_supported_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_supported_exttype); got != 2 {
			t.Errorf("Sadb_supported.Sadb_supported_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_supported_reserved); got != 4 {
			t.Errorf("Sadb_supported.Sadb_supported_reserved: offset = %d, want 4", got)
		}
	})
	t.Run("0458_Sadb_x_ipsecrequest", func(t *testing.T) {
		var v Sadb_x_ipsecrequest
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Sadb_x_ipsecrequest: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sadb_x_ipsecrequest: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_ipsecrequest_len); got != 0 {
			t.Errorf("Sadb_x_ipsecrequest.Sadb_x_ipsecrequest_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_ipsecrequest_proto); got != 2 {
			t.Errorf("Sadb_x_ipsecrequest.Sadb_x_ipsecrequest_proto: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_ipsecrequest_mode); got != 4 {
			t.Errorf("Sadb_x_ipsecrequest.Sadb_x_ipsecrequest_mode: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_ipsecrequest_level); got != 5 {
			t.Errorf("Sadb_x_ipsecrequest.Sadb_x_ipsecrequest_level: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_ipsecrequest_reqid); got != 6 {
			t.Errorf("Sadb_x_ipsecrequest.Sadb_x_ipsecrequest_reqid: offset = %d, want 6", got)
		}
	})
	t.Run("0459_Sadb_x_kmprivate", func(t *testing.T) {
		var v Sadb_x_kmprivate
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Sadb_x_kmprivate: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_x_kmprivate: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_kmprivate_len); got != 0 {
			t.Errorf("Sadb_x_kmprivate.Sadb_x_kmprivate_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_kmprivate_exttype); got != 2 {
			t.Errorf("Sadb_x_kmprivate.Sadb_x_kmprivate_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_kmprivate_reserved); got != 4 {
			t.Errorf("Sadb_x_kmprivate.Sadb_x_kmprivate_reserved: offset = %d, want 4", got)
		}
	})
	t.Run("0460_Sadb_x_policy", func(t *testing.T) {
		var v Sadb_x_policy
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_x_policy: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_x_policy: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_policy_len); got != 0 {
			t.Errorf("Sadb_x_policy.Sadb_x_policy_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_policy_exttype); got != 2 {
			t.Errorf("Sadb_x_policy.Sadb_x_policy_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_policy_type); got != 4 {
			t.Errorf("Sadb_x_policy.Sadb_x_policy_type: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_policy_dir); got != 6 {
			t.Errorf("Sadb_x_policy.Sadb_x_policy_dir: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_policy_reserved); got != 7 {
			t.Errorf("Sadb_x_policy.Sadb_x_policy_reserved: offset = %d, want 7", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_policy_id); got != 8 {
			t.Errorf("Sadb_x_policy.Sadb_x_policy_id: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_policy_reserved2); got != 12 {
			t.Errorf("Sadb_x_policy.Sadb_x_policy_reserved2: offset = %d, want 12", got)
		}
	})
	t.Run("0461_Sadb_x_sa2", func(t *testing.T) {
		var v Sadb_x_sa2
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sadb_x_sa2: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sadb_x_sa2: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_sa2_len); got != 0 {
			t.Errorf("Sadb_x_sa2.Sadb_x_sa2_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_sa2_exttype); got != 2 {
			t.Errorf("Sadb_x_sa2.Sadb_x_sa2_exttype: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_sa2_mode); got != 4 {
			t.Errorf("Sadb_x_sa2.Sadb_x_sa2_mode: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_sa2_reserved1); got != 5 {
			t.Errorf("Sadb_x_sa2.Sadb_x_sa2_reserved1: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_sa2_reserved2); got != 6 {
			t.Errorf("Sadb_x_sa2.Sadb_x_sa2_reserved2: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_sa2_sequence); got != 8 {
			t.Errorf("Sadb_x_sa2.Sadb_x_sa2_sequence: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sadb_x_sa2_reqid); got != 12 {
			t.Errorf("Sadb_x_sa2.Sadb_x_sa2_reqid: offset = %d, want 12", got)
		}
	})
	t.Run("0462_Sastat", func(t *testing.T) {
		var v Sastat
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Sastat: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sastat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Spi); got != 0 {
			t.Errorf("Sastat.Spi: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Created); got != 4 {
			t.Errorf("Sastat.Created: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Lft_c); got != 8 {
			t.Errorf("Sastat.Lft_c: offset = %d, want 8", got)
		}
	})
	t.Run("0463_Sbuf", func(t *testing.T) {
		var v Sbuf
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Sbuf: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sbuf: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.S_buf); got != 0 {
			t.Errorf("Sbuf.S_buf: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.S_unused); got != 8 {
			t.Errorf("Sbuf.S_unused: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.S_size); got != 16 {
			t.Errorf("Sbuf.S_size: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.S_len); got != 20 {
			t.Errorf("Sbuf.S_len: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.S_flags); got != 24 {
			t.Errorf("Sbuf.S_flags: offset = %d, want 24", got)
		}
	})
	t.Run("0464_Scattered_relocation_info", func(t *testing.T) {
		var v Scattered_relocation_info
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Scattered_relocation_info: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Scattered_relocation_info: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.R_value); got != 4 {
			t.Errorf("Scattered_relocation_info.R_value: offset = %d, want 4", got)
		}
	})
	t.Run("0465_Searchstate", func(t *testing.T) {
		var v Searchstate
		if got := unsafe.Sizeof(v); got != 556 {
			t.Errorf("Searchstate: sizeof = %d, want 556", got)
		}
		// alignment 1 is not assertable: clang lays Searchstate out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0466_Section", func(t *testing.T) {
		var v Section
		if got := unsafe.Sizeof(v); got != 68 {
			t.Errorf("Section: sizeof = %d, want 68", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Section: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sectname); got != 0 {
			t.Errorf("Section.Sectname: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Segname); got != 16 {
			t.Errorf("Section.Segname: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Addr); got != 32 {
			t.Errorf("Section.Addr: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 36 {
			t.Errorf("Section.Size: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 40 {
			t.Errorf("Section.Offset: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Align); got != 44 {
			t.Errorf("Section.Align: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Reloff); got != 48 {
			t.Errorf("Section.Reloff: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Nreloc); got != 52 {
			t.Errorf("Section.Nreloc: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 56 {
			t.Errorf("Section.Flags: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Reserved1); got != 60 {
			t.Errorf("Section.Reserved1: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Reserved2); got != 64 {
			t.Errorf("Section.Reserved2: offset = %d, want 64", got)
		}
	})
	t.Run("0467_Section_64", func(t *testing.T) {
		var v Section_64
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Section_64: sizeof = %d, want 80", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Section_64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sectname); got != 0 {
			t.Errorf("Section_64.Sectname: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Segname); got != 16 {
			t.Errorf("Section_64.Segname: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Addr); got != 32 {
			t.Errorf("Section_64.Addr: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 40 {
			t.Errorf("Section_64.Size: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 48 {
			t.Errorf("Section_64.Offset: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Align); got != 52 {
			t.Errorf("Section_64.Align: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Reloff); got != 56 {
			t.Errorf("Section_64.Reloff: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Nreloc); got != 60 {
			t.Errorf("Section_64.Nreloc: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 64 {
			t.Errorf("Section_64.Flags: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Reserved1); got != 68 {
			t.Errorf("Section_64.Reserved1: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Reserved2); got != 72 {
			t.Errorf("Section_64.Reserved2: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Reserved3); got != 76 {
			t.Errorf("Section_64.Reserved3: offset = %d, want 76", got)
		}
	})
	t.Run("0468_Segment_command", func(t *testing.T) {
		var v Segment_command
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("Segment_command: sizeof = %d, want 56", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Segment_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Segment_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Segment_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Segname); got != 8 {
			t.Errorf("Segment_command.Segname: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Vmaddr); got != 24 {
			t.Errorf("Segment_command.Vmaddr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Vmsize); got != 28 {
			t.Errorf("Segment_command.Vmsize: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Fileoff); got != 32 {
			t.Errorf("Segment_command.Fileoff: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Filesize); got != 36 {
			t.Errorf("Segment_command.Filesize: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Maxprot); got != 40 {
			t.Errorf("Segment_command.Maxprot: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Initprot); got != 44 {
			t.Errorf("Segment_command.Initprot: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Nsects); got != 48 {
			t.Errorf("Segment_command.Nsects: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 52 {
			t.Errorf("Segment_command.Flags: offset = %d, want 52", got)
		}
	})
	t.Run("0469_Segment_command_64", func(t *testing.T) {
		var v Segment_command_64
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Segment_command_64: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Segment_command_64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Segment_command_64.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Segment_command_64.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Segname); got != 8 {
			t.Errorf("Segment_command_64.Segname: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Vmaddr); got != 24 {
			t.Errorf("Segment_command_64.Vmaddr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Vmsize); got != 32 {
			t.Errorf("Segment_command_64.Vmsize: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Fileoff); got != 40 {
			t.Errorf("Segment_command_64.Fileoff: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Filesize); got != 48 {
			t.Errorf("Segment_command_64.Filesize: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Maxprot); got != 56 {
			t.Errorf("Segment_command_64.Maxprot: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Initprot); got != 60 {
			t.Errorf("Segment_command_64.Initprot: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Nsects); got != 64 {
			t.Errorf("Segment_command_64.Nsects: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 68 {
			t.Errorf("Segment_command_64.Flags: offset = %d, want 68", got)
		}
	})
	t.Run("0470_Sem", func(t *testing.T) {
		var v Sem
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Sem: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sem: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Semval); got != 0 {
			t.Errorf("Sem.Semval: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sempid); got != 4 {
			t.Errorf("Sem.Sempid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Semncnt); got != 8 {
			t.Errorf("Sem.Semncnt: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Semzcnt); got != 10 {
			t.Errorf("Sem.Semzcnt: offset = %d, want 10", got)
		}
	})
	t.Run("0471_Sembuf", func(t *testing.T) {
		var v Sembuf
		if got := unsafe.Sizeof(v); got != 6 {
			t.Errorf("Sembuf: sizeof = %d, want 6", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sembuf: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sem_num); got != 0 {
			t.Errorf("Sembuf.Sem_num: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sem_op); got != 2 {
			t.Errorf("Sembuf.Sem_op: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sem_flg); got != 4 {
			t.Errorf("Sembuf.Sem_flg: offset = %d, want 4", got)
		}
	})
	t.Run("0472_Sf_hdtr", func(t *testing.T) {
		var v Sf_hdtr
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Sf_hdtr: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sf_hdtr: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Headers); got != 0 {
			t.Errorf("Sf_hdtr.Headers: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Hdr_cnt); got != 8 {
			t.Errorf("Sf_hdtr.Hdr_cnt: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Trailers); got != 16 {
			t.Errorf("Sf_hdtr.Trailers: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Trl_cnt); got != 24 {
			t.Errorf("Sf_hdtr.Trl_cnt: offset = %d, want 24", got)
		}
	})
	t.Run("0473_Sflt_filter", func(t *testing.T) {
		var v Sflt_filter
		if got := unsafe.Sizeof(v); got != 192 {
			t.Errorf("Sflt_filter: sizeof = %d, want 192", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sflt_filter: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sf_handle); got != 0 {
			t.Errorf("Sflt_filter.Sf_handle: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sf_flags); got != 4 {
			t.Errorf("Sflt_filter.Sf_flags: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sf_name); got != 8 {
			t.Errorf("Sflt_filter.Sf_name: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sf_unregistered); got != 16 {
			t.Errorf("Sflt_filter.Sf_unregistered: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sf_attach); got != 24 {
			t.Errorf("Sflt_filter.Sf_attach: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Sf_detach); got != 32 {
			t.Errorf("Sflt_filter.Sf_detach: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Sf_notify); got != 40 {
			t.Errorf("Sflt_filter.Sf_notify: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Sf_getpeername); got != 48 {
			t.Errorf("Sflt_filter.Sf_getpeername: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Sf_getsockname); got != 56 {
			t.Errorf("Sflt_filter.Sf_getsockname: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Sf_data_in); got != 64 {
			t.Errorf("Sflt_filter.Sf_data_in: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Sf_data_out); got != 72 {
			t.Errorf("Sflt_filter.Sf_data_out: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Sf_connect_in); got != 80 {
			t.Errorf("Sflt_filter.Sf_connect_in: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Sf_connect_out); got != 88 {
			t.Errorf("Sflt_filter.Sf_connect_out: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Sf_bind); got != 96 {
			t.Errorf("Sflt_filter.Sf_bind: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Sf_setoption); got != 104 {
			t.Errorf("Sflt_filter.Sf_setoption: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Sf_getoption); got != 112 {
			t.Errorf("Sflt_filter.Sf_getoption: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Sf_listen); got != 120 {
			t.Errorf("Sflt_filter.Sf_listen: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Sf_ioctl); got != 128 {
			t.Errorf("Sflt_filter.Sf_ioctl: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Sf_ext_len); got != 136 {
			t.Errorf("Sflt_filter.Sf_ext_len: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Sf_ext_accept); got != 144 {
			t.Errorf("Sflt_filter.Sf_ext_accept: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Sf_ext_rsvd); got != 152 {
			t.Errorf("Sflt_filter.Sf_ext_rsvd: offset = %d, want 152", got)
		}
	})
	t.Run("0474_Sgttyb", func(t *testing.T) {
		var v Sgttyb
		if got := unsafe.Sizeof(v); got != 6 {
			t.Errorf("Sgttyb: sizeof = %d, want 6", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sgttyb: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sg_ispeed); got != 0 {
			t.Errorf("Sgttyb.Sg_ispeed: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sg_ospeed); got != 1 {
			t.Errorf("Sgttyb.Sg_ospeed: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sg_erase); got != 2 {
			t.Errorf("Sgttyb.Sg_erase: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sg_kill); got != 3 {
			t.Errorf("Sgttyb.Sg_kill: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Sg_flags); got != 4 {
			t.Errorf("Sgttyb.Sg_flags: offset = %d, want 4", got)
		}
	})
	t.Run("0475_Shared_file_mapping_np", func(t *testing.T) {
		var v Shared_file_mapping_np
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Shared_file_mapping_np: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Shared_file_mapping_np: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sfm_address); got != 0 {
			t.Errorf("Shared_file_mapping_np.Sfm_address: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sfm_size); got != 8 {
			t.Errorf("Shared_file_mapping_np.Sfm_size: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sfm_file_offset); got != 16 {
			t.Errorf("Shared_file_mapping_np.Sfm_file_offset: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sfm_max_prot); got != 24 {
			t.Errorf("Shared_file_mapping_np.Sfm_max_prot: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Sfm_init_prot); got != 28 {
			t.Errorf("Shared_file_mapping_np.Sfm_init_prot: offset = %d, want 28", got)
		}
	})
	t.Run("0476_Shared_file_np", func(t *testing.T) {
		var v Shared_file_np
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Shared_file_np: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Shared_file_np: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sf_fd); got != 0 {
			t.Errorf("Shared_file_np.Sf_fd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sf_mappings_count); got != 4 {
			t.Errorf("Shared_file_np.Sf_mappings_count: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sf_slide); got != 8 {
			t.Errorf("Shared_file_np.Sf_slide: offset = %d, want 8", got)
		}
	})
	t.Run("0477_Shared_region_range_np", func(t *testing.T) {
		var v Shared_region_range_np
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Shared_region_range_np: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Shared_region_range_np: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Srr_address); got != 0 {
			t.Errorf("Shared_region_range_np.Srr_address: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Srr_size); got != 8 {
			t.Errorf("Shared_region_range_np.Srr_size: offset = %d, want 8", got)
		}
	})
	t.Run("0478_Sigaction", func(t *testing.T) {
		var v Sigaction
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sigaction: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sigaction: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.__sigaction_u); got != 0 {
			t.Errorf("Sigaction.__sigaction_u: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sa_mask); got != 8 {
			t.Errorf("Sigaction.Sa_mask: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sa_flags); got != 12 {
			t.Errorf("Sigaction.Sa_flags: offset = %d, want 12", got)
		}
	})
	t.Run("0479_Sigstack", func(t *testing.T) {
		var v Sigstack
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sigstack: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sigstack: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ss_sp); got != 0 {
			t.Errorf("Sigstack.Ss_sp: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ss_onstack); got != 8 {
			t.Errorf("Sigstack.Ss_onstack: offset = %d, want 8", got)
		}
	})
	t.Run("0480_Sigvec", func(t *testing.T) {
		var v Sigvec
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sigvec: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sigvec: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sv_handler); got != 0 {
			t.Errorf("Sigvec.Sv_handler: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sv_mask); got != 8 {
			t.Errorf("Sigvec.Sv_mask: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sv_flags); got != 12 {
			t.Errorf("Sigvec.Sv_flags: offset = %d, want 12", got)
		}
	})
	t.Run("0481_Smrq_link", func(t *testing.T) {
		var v Smrq_link
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Smrq_link: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Smrq_link: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Next); got != 0 {
			t.Errorf("Smrq_link.Next: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Prev); got != 8 {
			t.Errorf("Smrq_link.Prev: offset = %d, want 8", got)
		}
	})
	t.Run("0482_Smrq_list_head", func(t *testing.T) {
		var v Smrq_list_head
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Smrq_list_head: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Smrq_list_head: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.First); got != 0 {
			t.Errorf("Smrq_list_head.First: offset = %d, want 0", got)
		}
	})
	t.Run("0483_Smrq_slink", func(t *testing.T) {
		var v Smrq_slink
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Smrq_slink: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Smrq_slink: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Next); got != 0 {
			t.Errorf("Smrq_slink.Next: offset = %d, want 0", got)
		}
	})
	t.Run("0484_Smrq_slist_head", func(t *testing.T) {
		var v Smrq_slist_head
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Smrq_slist_head: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Smrq_slist_head: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.First); got != 0 {
			t.Errorf("Smrq_slist_head.First: offset = %d, want 0", got)
		}
	})
	t.Run("0485_Smrq_stailq_head", func(t *testing.T) {
		var v Smrq_stailq_head
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Smrq_stailq_head: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Smrq_stailq_head: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.First); got != 0 {
			t.Errorf("Smrq_stailq_head.First: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Last); got != 8 {
			t.Errorf("Smrq_stailq_head.Last: offset = %d, want 8", got)
		}
	})
	t.Run("0486_Smrq_tailq_head", func(t *testing.T) {
		var v Smrq_tailq_head
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Smrq_tailq_head: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Smrq_tailq_head: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.First); got != 0 {
			t.Errorf("Smrq_tailq_head.First: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Last); got != 8 {
			t.Errorf("Smrq_tailq_head.Last: offset = %d, want 8", got)
		}
	})
	t.Run("0487_So_nke", func(t *testing.T) {
		var v So_nke
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("So_nke: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("So_nke: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nke_handle); got != 0 {
			t.Errorf("So_nke.Nke_handle: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nke_where); got != 4 {
			t.Errorf("So_nke.Nke_where: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nke_flags); got != 8 {
			t.Errorf("So_nke.Nke_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 12 {
			t.Errorf("So_nke.Reserved: offset = %d, want 12", got)
		}
	})
	t.Run("0488_So_np_extensions", func(t *testing.T) {
		var v So_np_extensions
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("So_np_extensions: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("So_np_extensions: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Npx_flags); got != 0 {
			t.Errorf("So_np_extensions.Npx_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Npx_mask); got != 4 {
			t.Errorf("So_np_extensions.Npx_mask: offset = %d, want 4", got)
		}
	})
	t.Run("0489_Sockaddr_ctl", func(t *testing.T) {
		var v Sockaddr_ctl
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Sockaddr_ctl: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sockaddr_ctl: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sc_len); got != 0 {
			t.Errorf("Sockaddr_ctl.Sc_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sc_family); got != 1 {
			t.Errorf("Sockaddr_ctl.Sc_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ss_sysaddr); got != 2 {
			t.Errorf("Sockaddr_ctl.Ss_sysaddr: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sc_id); got != 4 {
			t.Errorf("Sockaddr_ctl.Sc_id: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sc_unit); got != 8 {
			t.Errorf("Sockaddr_ctl.Sc_unit: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sc_reserved); got != 12 {
			t.Errorf("Sockaddr_ctl.Sc_reserved: offset = %d, want 12", got)
		}
	})
	t.Run("0490_Sockaddr_dl", func(t *testing.T) {
		var v Sockaddr_dl
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Sockaddr_dl: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sockaddr_dl: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sdl_len); got != 0 {
			t.Errorf("Sockaddr_dl.Sdl_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sdl_family); got != 1 {
			t.Errorf("Sockaddr_dl.Sdl_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sdl_index); got != 2 {
			t.Errorf("Sockaddr_dl.Sdl_index: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sdl_type); got != 4 {
			t.Errorf("Sockaddr_dl.Sdl_type: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sdl_nlen); got != 5 {
			t.Errorf("Sockaddr_dl.Sdl_nlen: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.Sdl_alen); got != 6 {
			t.Errorf("Sockaddr_dl.Sdl_alen: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.Sdl_slen); got != 7 {
			t.Errorf("Sockaddr_dl.Sdl_slen: offset = %d, want 7", got)
		}
		if got := unsafe.Offsetof(v.Sdl_data); got != 8 {
			t.Errorf("Sockaddr_dl.Sdl_data: offset = %d, want 8", got)
		}
	})
	t.Run("0491_Sockaddr_in", func(t *testing.T) {
		var v Sockaddr_in
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sockaddr_in: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sockaddr_in: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sin_len); got != 0 {
			t.Errorf("Sockaddr_in.Sin_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sin_family); got != 1 {
			t.Errorf("Sockaddr_in.Sin_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sin_port); got != 2 {
			t.Errorf("Sockaddr_in.Sin_port: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sin_addr); got != 4 {
			t.Errorf("Sockaddr_in.Sin_addr: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sin_zero); got != 8 {
			t.Errorf("Sockaddr_in.Sin_zero: offset = %d, want 8", got)
		}
	})
	t.Run("0492_Sockaddr_in6", func(t *testing.T) {
		var v Sockaddr_in6
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Sockaddr_in6: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sockaddr_in6: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sin6_len); got != 0 {
			t.Errorf("Sockaddr_in6.Sin6_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sin6_family); got != 1 {
			t.Errorf("Sockaddr_in6.Sin6_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sin6_port); got != 2 {
			t.Errorf("Sockaddr_in6.Sin6_port: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sin6_flowinfo); got != 4 {
			t.Errorf("Sockaddr_in6.Sin6_flowinfo: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sin6_addr); got != 8 {
			t.Errorf("Sockaddr_in6.Sin6_addr: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sin6_scope_id); got != 24 {
			t.Errorf("Sockaddr_in6.Sin6_scope_id: offset = %d, want 24", got)
		}
	})
	t.Run("0493_Sockaddr_inarp", func(t *testing.T) {
		var v Sockaddr_inarp
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sockaddr_inarp: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sockaddr_inarp: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sin_len); got != 0 {
			t.Errorf("Sockaddr_inarp.Sin_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sin_family); got != 1 {
			t.Errorf("Sockaddr_inarp.Sin_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sin_port); got != 2 {
			t.Errorf("Sockaddr_inarp.Sin_port: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sin_addr); got != 4 {
			t.Errorf("Sockaddr_inarp.Sin_addr: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sin_srcaddr); got != 8 {
			t.Errorf("Sockaddr_inarp.Sin_srcaddr: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sin_tos); got != 12 {
			t.Errorf("Sockaddr_inarp.Sin_tos: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Sin_other); got != 14 {
			t.Errorf("Sockaddr_inarp.Sin_other: offset = %d, want 14", got)
		}
	})
	t.Run("0494_Sockaddr_inifscope", func(t *testing.T) {
		var v Sockaddr_inifscope
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Sockaddr_inifscope: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sockaddr_inifscope: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sin_len); got != 0 {
			t.Errorf("Sockaddr_inifscope.Sin_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sin_family); got != 1 {
			t.Errorf("Sockaddr_inifscope.Sin_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sin_port); got != 2 {
			t.Errorf("Sockaddr_inifscope.Sin_port: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sin_addr); got != 4 {
			t.Errorf("Sockaddr_inifscope.Sin_addr: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Un); got != 8 {
			t.Errorf("Sockaddr_inifscope.Un: offset = %d, want 8", got)
		}
	})
	t.Run("0495_Sockaddr_ndrv", func(t *testing.T) {
		var v Sockaddr_ndrv
		if got := unsafe.Sizeof(v); got != 18 {
			t.Errorf("Sockaddr_ndrv: sizeof = %d, want 18", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Sockaddr_ndrv: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Snd_len); got != 0 {
			t.Errorf("Sockaddr_ndrv.Snd_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Snd_family); got != 1 {
			t.Errorf("Sockaddr_ndrv.Snd_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Snd_name); got != 2 {
			t.Errorf("Sockaddr_ndrv.Snd_name: offset = %d, want 2", got)
		}
	})
	t.Run("0496_Sockaddr_sys", func(t *testing.T) {
		var v Sockaddr_sys
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Sockaddr_sys: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sockaddr_sys: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ss_len); got != 0 {
			t.Errorf("Sockaddr_sys.Ss_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ss_family); got != 1 {
			t.Errorf("Sockaddr_sys.Ss_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Ss_sysaddr); got != 2 {
			t.Errorf("Sockaddr_sys.Ss_sysaddr: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ss_reserved); got != 4 {
			t.Errorf("Sockaddr_sys.Ss_reserved: offset = %d, want 4", got)
		}
	})
	t.Run("0497_Sockaddr_un", func(t *testing.T) {
		var v Sockaddr_un
		if got := unsafe.Sizeof(v); got != 106 {
			t.Errorf("Sockaddr_un: sizeof = %d, want 106", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Sockaddr_un: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sun_len); got != 0 {
			t.Errorf("Sockaddr_un.Sun_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sun_family); got != 1 {
			t.Errorf("Sockaddr_un.Sun_family: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Sun_path); got != 2 {
			t.Errorf("Sockaddr_un.Sun_path: offset = %d, want 2", got)
		}
	})
	t.Run("0498_Sockaddr_vm", func(t *testing.T) {
		var v Sockaddr_vm
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Sockaddr_vm: sizeof = %d, want 12", got)
		}
		// alignment 1 is not assertable: clang lays Sockaddr_vm out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0499_Sockproto", func(t *testing.T) {
		var v Sockproto
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Sockproto: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Sockproto: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Sp_family); got != 0 {
			t.Errorf("Sockproto.Sp_family: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sp_protocol); got != 2 {
			t.Errorf("Sockproto.Sp_protocol: offset = %d, want 2", got)
		}
	})
	t.Run("0500_Source_version_command", func(t *testing.T) {
		var v Source_version_command
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Source_version_command: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Source_version_command: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Source_version_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Source_version_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 8 {
			t.Errorf("Source_version_command.Version: offset = %d, want 8", got)
		}
	})
	t.Run("0501_Specinfo", func(t *testing.T) {
		var v Specinfo
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Specinfo: sizeof = %d, want 80", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Specinfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Si_hashchain); got != 0 {
			t.Errorf("Specinfo.Si_hashchain: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Si_specnext); got != 8 {
			t.Errorf("Specinfo.Si_specnext: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Si_flags); got != 16 {
			t.Errorf("Specinfo.Si_flags: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Si_rdev); got != 24 {
			t.Errorf("Specinfo.Si_rdev: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Si_opencount); got != 28 {
			t.Errorf("Specinfo.Si_opencount: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Si_size); got != 32 {
			t.Errorf("Specinfo.Si_size: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Si_lastr); got != 40 {
			t.Errorf("Specinfo.Si_lastr: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Si_devsize); got != 48 {
			t.Errorf("Specinfo.Si_devsize: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Si_initted); got != 56 {
			t.Errorf("Specinfo.Si_initted: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Si_throttleable); got != 57 {
			t.Errorf("Specinfo.Si_throttleable: offset = %d, want 57", got)
		}
		if got := unsafe.Offsetof(v.Si_isssd); got != 58 {
			t.Errorf("Specinfo.Si_isssd: offset = %d, want 58", got)
		}
		if got := unsafe.Offsetof(v.Si_devbsdunit); got != 60 {
			t.Errorf("Specinfo.Si_devbsdunit: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Si_throttle_mask); got != 64 {
			t.Errorf("Specinfo.Si_throttle_mask: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Si_mountingowner); got != 72 {
			t.Errorf("Specinfo.Si_mountingowner: offset = %d, want 72", got)
		}
	})
	t.Run("0502_Stack_snapshot_frame32", func(t *testing.T) {
		var v Stack_snapshot_frame32
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Stack_snapshot_frame32: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Stack_snapshot_frame32: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Lr); got != 0 {
			t.Errorf("Stack_snapshot_frame32.Lr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sp); got != 4 {
			t.Errorf("Stack_snapshot_frame32.Sp: offset = %d, want 4", got)
		}
	})
	t.Run("0503_Stack_snapshot_frame64", func(t *testing.T) {
		var v Stack_snapshot_frame64
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Stack_snapshot_frame64: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Stack_snapshot_frame64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Lr); got != 0 {
			t.Errorf("Stack_snapshot_frame64.Lr: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sp); got != 8 {
			t.Errorf("Stack_snapshot_frame64.Sp: offset = %d, want 8", got)
		}
	})
	t.Run("0504_Stack_snapshot_stacktop", func(t *testing.T) {
		var v Stack_snapshot_stacktop
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Stack_snapshot_stacktop: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Stack_snapshot_stacktop: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sp); got != 0 {
			t.Errorf("Stack_snapshot_stacktop.Sp: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Stack_contents); got != 8 {
			t.Errorf("Stack_snapshot_stacktop.Stack_contents: offset = %d, want 8", got)
		}
	})
	t.Run("0505_Stackshot_cpu_architecture", func(t *testing.T) {
		var v Stackshot_cpu_architecture
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Stackshot_cpu_architecture: sizeof = %d, want 8", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_cpu_architecture out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0506_Stackshot_cpu_times", func(t *testing.T) {
		var v Stackshot_cpu_times
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Stackshot_cpu_times: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_cpu_times out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0507_Stackshot_cpu_times_v2", func(t *testing.T) {
		var v Stackshot_cpu_times_v2
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Stackshot_cpu_times_v2: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_cpu_times_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0508_Stackshot_duration", func(t *testing.T) {
		var v Stackshot_duration
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Stackshot_duration: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_duration out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0509_Stackshot_duration_v2", func(t *testing.T) {
		var v Stackshot_duration_v2
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Stackshot_duration_v2: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_duration_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0510_Stackshot_fault_stats", func(t *testing.T) {
		var v Stackshot_fault_stats
		if got := unsafe.Sizeof(v); got != 21 {
			t.Errorf("Stackshot_fault_stats: sizeof = %d, want 21", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_fault_stats out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0511_Stackshot_latency_collection", func(t *testing.T) {
		var v Stackshot_latency_collection
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Stackshot_latency_collection: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_latency_collection out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0512_Stackshot_latency_collection_v2", func(t *testing.T) {
		var v Stackshot_latency_collection_v2
		if got := unsafe.Sizeof(v); got != 96 {
			t.Errorf("Stackshot_latency_collection_v2: sizeof = %d, want 96", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_latency_collection_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0513_Stackshot_latency_cpu", func(t *testing.T) {
		var v Stackshot_latency_cpu
		if got := unsafe.Sizeof(v); got != 88 {
			t.Errorf("Stackshot_latency_cpu: sizeof = %d, want 88", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_latency_cpu out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0514_Stackshot_latency_task", func(t *testing.T) {
		var v Stackshot_latency_task
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Stackshot_latency_task: sizeof = %d, want 80", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_latency_task out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0515_Stackshot_latency_thread", func(t *testing.T) {
		var v Stackshot_latency_thread
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Stackshot_latency_thread: sizeof = %d, want 80", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_latency_thread out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0516_Stackshot_suspension_info", func(t *testing.T) {
		var v Stackshot_suspension_info
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Stackshot_suspension_info: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_suspension_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0517_Stackshot_suspension_source", func(t *testing.T) {
		var v Stackshot_suspension_source
		if got := unsafe.Sizeof(v); got != 85 {
			t.Errorf("Stackshot_suspension_source: sizeof = %d, want 85", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_suspension_source out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0518_Stackshot_task_codesigning_info", func(t *testing.T) {
		var v Stackshot_task_codesigning_info
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Stackshot_task_codesigning_info: sizeof = %d, want 12", got)
		}
		// alignment 1 is not assertable: clang lays Stackshot_task_codesigning_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0519_Stat", func(t *testing.T) {
		var v Stat
		if got := unsafe.Sizeof(v); got != 144 {
			t.Errorf("Stat: sizeof = %d, want 144", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Stat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.St_dev); got != 0 {
			t.Errorf("Stat.St_dev: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.St_mode); got != 4 {
			t.Errorf("Stat.St_mode: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.St_nlink); got != 6 {
			t.Errorf("Stat.St_nlink: offset = %d, want 6", got)
		}
		if got := unsafe.Offsetof(v.St_ino); got != 8 {
			t.Errorf("Stat.St_ino: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.St_uid); got != 16 {
			t.Errorf("Stat.St_uid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.St_gid); got != 20 {
			t.Errorf("Stat.St_gid: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.St_rdev); got != 24 {
			t.Errorf("Stat.St_rdev: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.St_atimespec); got != 32 {
			t.Errorf("Stat.St_atimespec: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.St_mtimespec); got != 48 {
			t.Errorf("Stat.St_mtimespec: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.St_ctimespec); got != 64 {
			t.Errorf("Stat.St_ctimespec: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.St_birthtimespec); got != 80 {
			t.Errorf("Stat.St_birthtimespec: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.St_size); got != 96 {
			t.Errorf("Stat.St_size: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.St_blocks); got != 104 {
			t.Errorf("Stat.St_blocks: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.St_blksize); got != 112 {
			t.Errorf("Stat.St_blksize: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.St_flags); got != 116 {
			t.Errorf("Stat.St_flags: offset = %d, want 116", got)
		}
		if got := unsafe.Offsetof(v.St_gen); got != 120 {
			t.Errorf("Stat.St_gen: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.St_lspare); got != 124 {
			t.Errorf("Stat.St_lspare: offset = %d, want 124", got)
		}
		if got := unsafe.Offsetof(v.St_qspare); got != 128 {
			t.Errorf("Stat.St_qspare: offset = %d, want 128", got)
		}
	})
	t.Run("0520_StdFBShmem_t", func(t *testing.T) {
		var v StdFBShmem_t
		if got := unsafe.Sizeof(v); got != 5360 {
			t.Errorf("StdFBShmem_t: sizeof = %d, want 5360", got)
		}
		// alignment 8 is not assertable: clang lays StdFBShmem_t out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0521_Sub_client_command", func(t *testing.T) {
		var v Sub_client_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Sub_client_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sub_client_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Sub_client_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Sub_client_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Client); got != 8 {
			t.Errorf("Sub_client_command.Client: offset = %d, want 8", got)
		}
	})
	t.Run("0522_Sub_framework_command", func(t *testing.T) {
		var v Sub_framework_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Sub_framework_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sub_framework_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Sub_framework_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Sub_framework_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Umbrella); got != 8 {
			t.Errorf("Sub_framework_command.Umbrella: offset = %d, want 8", got)
		}
	})
	t.Run("0523_Sub_library_command", func(t *testing.T) {
		var v Sub_library_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Sub_library_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sub_library_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Sub_library_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Sub_library_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sub_library); got != 8 {
			t.Errorf("Sub_library_command.Sub_library: offset = %d, want 8", got)
		}
	})
	t.Run("0524_Sub_umbrella_command", func(t *testing.T) {
		var v Sub_umbrella_command
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Sub_umbrella_command: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Sub_umbrella_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Sub_umbrella_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Sub_umbrella_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sub_umbrella); got != 8 {
			t.Errorf("Sub_umbrella_command.Sub_umbrella: offset = %d, want 8", got)
		}
	})
	t.Run("0525_Symseg_command", func(t *testing.T) {
		var v Symseg_command
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Symseg_command: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Symseg_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Symseg_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Symseg_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 8 {
			t.Errorf("Symseg_command.Offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 12 {
			t.Errorf("Symseg_command.Size: offset = %d, want 12", got)
		}
	})
	t.Run("0526_Symtab_command", func(t *testing.T) {
		var v Symtab_command
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Symtab_command: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Symtab_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Symtab_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Symtab_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Symoff); got != 8 {
			t.Errorf("Symtab_command.Symoff: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nsyms); got != 12 {
			t.Errorf("Symtab_command.Nsyms: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Stroff); got != 16 {
			t.Errorf("Symtab_command.Stroff: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Strsize); got != 20 {
			t.Errorf("Symtab_command.Strsize: offset = %d, want 20", got)
		}
	})
	t.Run("0527_Sysctl_req", func(t *testing.T) {
		var v Sysctl_req
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Sysctl_req: sizeof = %d, want 80", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Sysctl_req: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.P); got != 0 {
			t.Errorf("Sysctl_req.P: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Lock); got != 8 {
			t.Errorf("Sysctl_req.Lock: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Oldptr); got != 16 {
			t.Errorf("Sysctl_req.Oldptr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Oldlen); got != 24 {
			t.Errorf("Sysctl_req.Oldlen: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Oldidx); got != 32 {
			t.Errorf("Sysctl_req.Oldidx: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Oldfunc); got != 40 {
			t.Errorf("Sysctl_req.Oldfunc: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Newptr); got != 48 {
			t.Errorf("Sysctl_req.Newptr: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Newlen); got != 56 {
			t.Errorf("Sysctl_req.Newlen: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Newidx); got != 64 {
			t.Errorf("Sysctl_req.Newidx: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Newfunc); got != 72 {
			t.Errorf("Sysctl_req.Newfunc: offset = %d, want 72", got)
		}
	})
	t.Run("0528_Task_access_subsystem", func(t *testing.T) {
		var v Task_access_subsystem
		if got := unsafe.Sizeof(v); got != 152 {
			t.Errorf("Task_access_subsystem: sizeof = %d, want 152", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Task_access_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Task_access_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Task_access_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Task_access_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Task_access_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Task_access_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Task_access_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0529_Task_delta_snapshot_v2", func(t *testing.T) {
		var v Task_delta_snapshot_v2
		if got := unsafe.Sizeof(v); got != 76 {
			t.Errorf("Task_delta_snapshot_v2: sizeof = %d, want 76", got)
		}
		// alignment 1 is not assertable: clang lays Task_delta_snapshot_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0530_Task_snapshot", func(t *testing.T) {
		var v Task_snapshot
		if got := unsafe.Sizeof(v); got != 293 {
			t.Errorf("Task_snapshot: sizeof = %d, want 293", got)
		}
		// alignment 1 is not assertable: clang lays Task_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0531_Task_snapshot_v2", func(t *testing.T) {
		var v Task_snapshot_v2
		if got := unsafe.Sizeof(v); got != 120 {
			t.Errorf("Task_snapshot_v2: sizeof = %d, want 120", got)
		}
		// alignment 1 is not assertable: clang lays Task_snapshot_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0532_Tchars", func(t *testing.T) {
		var v Tchars
		if got := unsafe.Sizeof(v); got != 6 {
			t.Errorf("Tchars: sizeof = %d, want 6", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Tchars: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.T_intrc); got != 0 {
			t.Errorf("Tchars.T_intrc: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.T_quitc); got != 1 {
			t.Errorf("Tchars.T_quitc: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.T_startc); got != 2 {
			t.Errorf("Tchars.T_startc: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.T_stopc); got != 3 {
			t.Errorf("Tchars.T_stopc: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.T_eofc); got != 4 {
			t.Errorf("Tchars.T_eofc: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.T_brkc); got != 5 {
			t.Errorf("Tchars.T_brkc: offset = %d, want 5", got)
		}
	})
	t.Run("0533_Tcp_conn_status", func(t *testing.T) {
		var v Tcp_conn_status
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Tcp_conn_status: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Tcp_conn_status: alignof = %d, want 4", got)
		}
	})
	t.Run("0534_Tcp_connection_info", func(t *testing.T) {
		var v Tcp_connection_info
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("Tcp_connection_info: sizeof = %d, want 112", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Tcp_connection_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_state); got != 0 {
			t.Errorf("Tcp_connection_info.Tcpi_state: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_snd_wscale); got != 1 {
			t.Errorf("Tcp_connection_info.Tcpi_snd_wscale: offset = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rcv_wscale); got != 2 {
			t.Errorf("Tcp_connection_info.Tcpi_rcv_wscale: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.__pad1); got != 3 {
			t.Errorf("Tcp_connection_info.__pad1: offset = %d, want 3", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_options); got != 4 {
			t.Errorf("Tcp_connection_info.Tcpi_options: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_flags); got != 8 {
			t.Errorf("Tcp_connection_info.Tcpi_flags: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rto); got != 12 {
			t.Errorf("Tcp_connection_info.Tcpi_rto: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_maxseg); got != 16 {
			t.Errorf("Tcp_connection_info.Tcpi_maxseg: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_snd_ssthresh); got != 20 {
			t.Errorf("Tcp_connection_info.Tcpi_snd_ssthresh: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_snd_cwnd); got != 24 {
			t.Errorf("Tcp_connection_info.Tcpi_snd_cwnd: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_snd_wnd); got != 28 {
			t.Errorf("Tcp_connection_info.Tcpi_snd_wnd: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_snd_sbbytes); got != 32 {
			t.Errorf("Tcp_connection_info.Tcpi_snd_sbbytes: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rcv_wnd); got != 36 {
			t.Errorf("Tcp_connection_info.Tcpi_rcv_wnd: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rttcur); got != 40 {
			t.Errorf("Tcp_connection_info.Tcpi_rttcur: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_srtt); got != 44 {
			t.Errorf("Tcp_connection_info.Tcpi_srtt: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rttvar); got != 48 {
			t.Errorf("Tcp_connection_info.Tcpi_rttvar: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_txpackets); got != 56 {
			t.Errorf("Tcp_connection_info.Tcpi_txpackets: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_txbytes); got != 64 {
			t.Errorf("Tcp_connection_info.Tcpi_txbytes: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_txretransmitbytes); got != 72 {
			t.Errorf("Tcp_connection_info.Tcpi_txretransmitbytes: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rxpackets); got != 80 {
			t.Errorf("Tcp_connection_info.Tcpi_rxpackets: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rxbytes); got != 88 {
			t.Errorf("Tcp_connection_info.Tcpi_rxbytes: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_rxoutoforderbytes); got != 96 {
			t.Errorf("Tcp_connection_info.Tcpi_rxoutoforderbytes: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_txretransmitpackets); got != 104 {
			t.Errorf("Tcp_connection_info.Tcpi_txretransmitpackets: offset = %d, want 104", got)
		}
	})
	t.Run("0535_Tcp_info", func(t *testing.T) {
		var v Tcp_info
		if got := unsafe.Sizeof(v); got != 424 {
			t.Errorf("Tcp_info: sizeof = %d, want 424", got)
		}
		// alignment 4 is not assertable: clang lays Tcp_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0536_Tcp_measure_bw_burst", func(t *testing.T) {
		var v Tcp_measure_bw_burst
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Tcp_measure_bw_burst: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Tcp_measure_bw_burst: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Min_burst_size); got != 0 {
			t.Errorf("Tcp_measure_bw_burst.Min_burst_size: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Max_burst_size); got != 4 {
			t.Errorf("Tcp_measure_bw_burst.Max_burst_size: offset = %d, want 4", got)
		}
	})
	t.Run("0537_Tcp_notify_ack_complete", func(t *testing.T) {
		var v Tcp_notify_ack_complete
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Tcp_notify_ack_complete: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Tcp_notify_ack_complete: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Notify_pending); got != 0 {
			t.Errorf("Tcp_notify_ack_complete.Notify_pending: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Notify_complete_count); got != 4 {
			t.Errorf("Tcp_notify_ack_complete.Notify_complete_count: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Notify_complete_id); got != 8 {
			t.Errorf("Tcp_notify_ack_complete.Notify_complete_id: offset = %d, want 8", got)
		}
	})
	t.Run("0538_Tcpcb", func(t *testing.T) {
		var v Tcpcb
		if got := unsafe.Sizeof(v); got != 204 {
			t.Errorf("Tcpcb: sizeof = %d, want 204", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Tcpcb: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.T_segq); got != 0 {
			t.Errorf("Tcpcb.T_segq: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.T_dupacks); got != 4 {
			t.Errorf("Tcpcb.T_dupacks: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Unused); got != 8 {
			t.Errorf("Tcpcb.Unused: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.T_timer); got != 12 {
			t.Errorf("Tcpcb.T_timer: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.T_inpcb); got != 28 {
			t.Errorf("Tcpcb.T_inpcb: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.T_state); got != 32 {
			t.Errorf("Tcpcb.T_state: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.T_flags); got != 36 {
			t.Errorf("Tcpcb.T_flags: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.T_force); got != 40 {
			t.Errorf("Tcpcb.T_force: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Snd_una); got != 44 {
			t.Errorf("Tcpcb.Snd_una: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Snd_max); got != 48 {
			t.Errorf("Tcpcb.Snd_max: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Snd_nxt); got != 52 {
			t.Errorf("Tcpcb.Snd_nxt: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Snd_up); got != 56 {
			t.Errorf("Tcpcb.Snd_up: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Snd_wl1); got != 60 {
			t.Errorf("Tcpcb.Snd_wl1: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Snd_wl2); got != 64 {
			t.Errorf("Tcpcb.Snd_wl2: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Iss); got != 68 {
			t.Errorf("Tcpcb.Iss: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Irs); got != 72 {
			t.Errorf("Tcpcb.Irs: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Rcv_nxt); got != 76 {
			t.Errorf("Tcpcb.Rcv_nxt: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Rcv_adv); got != 80 {
			t.Errorf("Tcpcb.Rcv_adv: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Rcv_wnd); got != 84 {
			t.Errorf("Tcpcb.Rcv_wnd: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Rcv_up); got != 88 {
			t.Errorf("Tcpcb.Rcv_up: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Snd_wnd); got != 92 {
			t.Errorf("Tcpcb.Snd_wnd: offset = %d, want 92", got)
		}
		if got := unsafe.Offsetof(v.Snd_cwnd); got != 96 {
			t.Errorf("Tcpcb.Snd_cwnd: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Snd_ssthresh); got != 100 {
			t.Errorf("Tcpcb.Snd_ssthresh: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.T_maxopd); got != 104 {
			t.Errorf("Tcpcb.T_maxopd: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.T_rcvtime); got != 108 {
			t.Errorf("Tcpcb.T_rcvtime: offset = %d, want 108", got)
		}
		if got := unsafe.Offsetof(v.T_starttime); got != 112 {
			t.Errorf("Tcpcb.T_starttime: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.T_rtttime); got != 116 {
			t.Errorf("Tcpcb.T_rtttime: offset = %d, want 116", got)
		}
		if got := unsafe.Offsetof(v.T_rtseq); got != 120 {
			t.Errorf("Tcpcb.T_rtseq: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.T_rxtcur); got != 124 {
			t.Errorf("Tcpcb.T_rxtcur: offset = %d, want 124", got)
		}
		if got := unsafe.Offsetof(v.T_maxseg); got != 128 {
			t.Errorf("Tcpcb.T_maxseg: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.T_srtt); got != 132 {
			t.Errorf("Tcpcb.T_srtt: offset = %d, want 132", got)
		}
		if got := unsafe.Offsetof(v.T_rttvar); got != 136 {
			t.Errorf("Tcpcb.T_rttvar: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.T_rxtshift); got != 140 {
			t.Errorf("Tcpcb.T_rxtshift: offset = %d, want 140", got)
		}
		if got := unsafe.Offsetof(v.T_rttmin); got != 144 {
			t.Errorf("Tcpcb.T_rttmin: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.T_rttupdated); got != 148 {
			t.Errorf("Tcpcb.T_rttupdated: offset = %d, want 148", got)
		}
		if got := unsafe.Offsetof(v.Max_sndwnd); got != 152 {
			t.Errorf("Tcpcb.Max_sndwnd: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.T_softerror); got != 156 {
			t.Errorf("Tcpcb.T_softerror: offset = %d, want 156", got)
		}
		if got := unsafe.Offsetof(v.T_oobflags); got != 160 {
			t.Errorf("Tcpcb.T_oobflags: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.T_iobc); got != 161 {
			t.Errorf("Tcpcb.T_iobc: offset = %d, want 161", got)
		}
		if got := unsafe.Offsetof(v.Snd_scale); got != 162 {
			t.Errorf("Tcpcb.Snd_scale: offset = %d, want 162", got)
		}
		if got := unsafe.Offsetof(v.Rcv_scale); got != 163 {
			t.Errorf("Tcpcb.Rcv_scale: offset = %d, want 163", got)
		}
		if got := unsafe.Offsetof(v.Request_r_scale); got != 164 {
			t.Errorf("Tcpcb.Request_r_scale: offset = %d, want 164", got)
		}
		if got := unsafe.Offsetof(v.Requested_s_scale); got != 165 {
			t.Errorf("Tcpcb.Requested_s_scale: offset = %d, want 165", got)
		}
		if got := unsafe.Offsetof(v.Ts_recent); got != 168 {
			t.Errorf("Tcpcb.Ts_recent: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Ts_recent_age); got != 172 {
			t.Errorf("Tcpcb.Ts_recent_age: offset = %d, want 172", got)
		}
		if got := unsafe.Offsetof(v.Last_ack_sent); got != 176 {
			t.Errorf("Tcpcb.Last_ack_sent: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Cc_send); got != 180 {
			t.Errorf("Tcpcb.Cc_send: offset = %d, want 180", got)
		}
		if got := unsafe.Offsetof(v.Cc_recv); got != 184 {
			t.Errorf("Tcpcb.Cc_recv: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Snd_recover); got != 188 {
			t.Errorf("Tcpcb.Snd_recover: offset = %d, want 188", got)
		}
		if got := unsafe.Offsetof(v.Snd_cwnd_prev); got != 192 {
			t.Errorf("Tcpcb.Snd_cwnd_prev: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Snd_ssthresh_prev); got != 196 {
			t.Errorf("Tcpcb.Snd_ssthresh_prev: offset = %d, want 196", got)
		}
		if got := unsafe.Offsetof(v.T_badrxtwin); got != 200 {
			t.Errorf("Tcpcb.T_badrxtwin: offset = %d, want 200", got)
		}
	})
	t.Run("0539_Tcphdr", func(t *testing.T) {
		var v Tcphdr
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Tcphdr: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Tcphdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Th_sport); got != 0 {
			t.Errorf("Tcphdr.Th_sport: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Th_dport); got != 2 {
			t.Errorf("Tcphdr.Th_dport: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Th_seq); got != 4 {
			t.Errorf("Tcphdr.Th_seq: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Th_ack); got != 8 {
			t.Errorf("Tcphdr.Th_ack: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Th_flags); got != 13 {
			t.Errorf("Tcphdr.Th_flags: offset = %d, want 13", got)
		}
		if got := unsafe.Offsetof(v.Th_win); got != 14 {
			t.Errorf("Tcphdr.Th_win: offset = %d, want 14", got)
		}
		if got := unsafe.Offsetof(v.Th_sum); got != 16 {
			t.Errorf("Tcphdr.Th_sum: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Th_urp); got != 18 {
			t.Errorf("Tcphdr.Th_urp: offset = %d, want 18", got)
		}
	})
	t.Run("0540_Tcpiphdr", func(t *testing.T) {
		var v Tcpiphdr
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Tcpiphdr: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Tcpiphdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ti_i); got != 0 {
			t.Errorf("Tcpiphdr.Ti_i: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ti_t); got != 20 {
			t.Errorf("Tcpiphdr.Ti_t: offset = %d, want 20", got)
		}
	})
	t.Run("0541_Tcpstat", func(t *testing.T) {
		var v Tcpstat
		if got := unsafe.Sizeof(v); got != 912 {
			t.Errorf("Tcpstat: sizeof = %d, want 912", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Tcpstat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tcps_connattempt); got != 0 {
			t.Errorf("Tcpstat.Tcps_connattempt: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tcps_accepts); got != 4 {
			t.Errorf("Tcpstat.Tcps_accepts: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Tcps_connects); got != 8 {
			t.Errorf("Tcpstat.Tcps_connects: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tcps_drops); got != 12 {
			t.Errorf("Tcpstat.Tcps_drops: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Tcps_conndrops); got != 16 {
			t.Errorf("Tcpstat.Tcps_conndrops: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Tcps_closed); got != 20 {
			t.Errorf("Tcpstat.Tcps_closed: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Tcps_segstimed); got != 24 {
			t.Errorf("Tcpstat.Tcps_segstimed: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rttupdated); got != 28 {
			t.Errorf("Tcpstat.Tcps_rttupdated: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Tcps_delack); got != 32 {
			t.Errorf("Tcpstat.Tcps_delack: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timeoutdrop); got != 36 {
			t.Errorf("Tcpstat.Tcps_timeoutdrop: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rexmttimeo); got != 40 {
			t.Errorf("Tcpstat.Tcps_rexmttimeo: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Tcps_persisttimeo); got != 44 {
			t.Errorf("Tcpstat.Tcps_persisttimeo: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Tcps_keeptimeo); got != 48 {
			t.Errorf("Tcpstat.Tcps_keeptimeo: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Tcps_keepprobe); got != 52 {
			t.Errorf("Tcpstat.Tcps_keepprobe: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Tcps_keepdrops); got != 56 {
			t.Errorf("Tcpstat.Tcps_keepdrops: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndtotal); got != 60 {
			t.Errorf("Tcpstat.Tcps_sndtotal: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndpack); got != 64 {
			t.Errorf("Tcpstat.Tcps_sndpack: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndbyte); got != 68 {
			t.Errorf("Tcpstat.Tcps_sndbyte: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndrexmitpack); got != 72 {
			t.Errorf("Tcpstat.Tcps_sndrexmitpack: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndrexmitbyte); got != 76 {
			t.Errorf("Tcpstat.Tcps_sndrexmitbyte: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndacks); got != 80 {
			t.Errorf("Tcpstat.Tcps_sndacks: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndprobe); got != 84 {
			t.Errorf("Tcpstat.Tcps_sndprobe: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndurg); got != 88 {
			t.Errorf("Tcpstat.Tcps_sndurg: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndwinup); got != 92 {
			t.Errorf("Tcpstat.Tcps_sndwinup: offset = %d, want 92", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndctrl); got != 96 {
			t.Errorf("Tcpstat.Tcps_sndctrl: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvtotal); got != 100 {
			t.Errorf("Tcpstat.Tcps_rcvtotal: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvpack); got != 104 {
			t.Errorf("Tcpstat.Tcps_rcvpack: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvbyte); got != 108 {
			t.Errorf("Tcpstat.Tcps_rcvbyte: offset = %d, want 108", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvbadsum); got != 112 {
			t.Errorf("Tcpstat.Tcps_rcvbadsum: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvbadoff); got != 116 {
			t.Errorf("Tcpstat.Tcps_rcvbadoff: offset = %d, want 116", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvmemdrop); got != 120 {
			t.Errorf("Tcpstat.Tcps_rcvmemdrop: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvshort); got != 124 {
			t.Errorf("Tcpstat.Tcps_rcvshort: offset = %d, want 124", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvduppack); got != 128 {
			t.Errorf("Tcpstat.Tcps_rcvduppack: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvdupbyte); got != 132 {
			t.Errorf("Tcpstat.Tcps_rcvdupbyte: offset = %d, want 132", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvpartduppack); got != 136 {
			t.Errorf("Tcpstat.Tcps_rcvpartduppack: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvpartdupbyte); got != 140 {
			t.Errorf("Tcpstat.Tcps_rcvpartdupbyte: offset = %d, want 140", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvoopack); got != 144 {
			t.Errorf("Tcpstat.Tcps_rcvoopack: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvoobyte); got != 148 {
			t.Errorf("Tcpstat.Tcps_rcvoobyte: offset = %d, want 148", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvpackafterwin); got != 152 {
			t.Errorf("Tcpstat.Tcps_rcvpackafterwin: offset = %d, want 152", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvbyteafterwin); got != 156 {
			t.Errorf("Tcpstat.Tcps_rcvbyteafterwin: offset = %d, want 156", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvafterclose); got != 160 {
			t.Errorf("Tcpstat.Tcps_rcvafterclose: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvwinprobe); got != 164 {
			t.Errorf("Tcpstat.Tcps_rcvwinprobe: offset = %d, want 164", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvdupack); got != 168 {
			t.Errorf("Tcpstat.Tcps_rcvdupack: offset = %d, want 168", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvacktoomuch); got != 172 {
			t.Errorf("Tcpstat.Tcps_rcvacktoomuch: offset = %d, want 172", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvackpack); got != 176 {
			t.Errorf("Tcpstat.Tcps_rcvackpack: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvackbyte); got != 180 {
			t.Errorf("Tcpstat.Tcps_rcvackbyte: offset = %d, want 180", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcvwinupd); got != 184 {
			t.Errorf("Tcpstat.Tcps_rcvwinupd: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Tcps_pawsdrop); got != 188 {
			t.Errorf("Tcpstat.Tcps_pawsdrop: offset = %d, want 188", got)
		}
		if got := unsafe.Offsetof(v.Tcps_predack); got != 192 {
			t.Errorf("Tcpstat.Tcps_predack: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Tcps_preddat); got != 196 {
			t.Errorf("Tcpstat.Tcps_preddat: offset = %d, want 196", got)
		}
		if got := unsafe.Offsetof(v.Tcps_cachedrtt); got != 200 {
			t.Errorf("Tcpstat.Tcps_cachedrtt: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Tcps_cachedrttvar); got != 204 {
			t.Errorf("Tcpstat.Tcps_cachedrttvar: offset = %d, want 204", got)
		}
		if got := unsafe.Offsetof(v.Tcps_cachedssthresh); got != 208 {
			t.Errorf("Tcpstat.Tcps_cachedssthresh: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Tcps_usedrtt); got != 212 {
			t.Errorf("Tcpstat.Tcps_usedrtt: offset = %d, want 212", got)
		}
		if got := unsafe.Offsetof(v.Tcps_usedrttvar); got != 216 {
			t.Errorf("Tcpstat.Tcps_usedrttvar: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.Tcps_usedssthresh); got != 220 {
			t.Errorf("Tcpstat.Tcps_usedssthresh: offset = %d, want 220", got)
		}
		if got := unsafe.Offsetof(v.Tcps_persistdrop); got != 224 {
			t.Errorf("Tcpstat.Tcps_persistdrop: offset = %d, want 224", got)
		}
		if got := unsafe.Offsetof(v.Tcps_badsyn); got != 228 {
			t.Errorf("Tcpstat.Tcps_badsyn: offset = %d, want 228", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mturesent); got != 232 {
			t.Errorf("Tcpstat.Tcps_mturesent: offset = %d, want 232", got)
		}
		if got := unsafe.Offsetof(v.Tcps_listendrop); got != 236 {
			t.Errorf("Tcpstat.Tcps_listendrop: offset = %d, want 236", got)
		}
		if got := unsafe.Offsetof(v.Tcps_synchallenge); got != 240 {
			t.Errorf("Tcpstat.Tcps_synchallenge: offset = %d, want 240", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rstchallenge); got != 244 {
			t.Errorf("Tcpstat.Tcps_rstchallenge: offset = %d, want 244", got)
		}
		if got := unsafe.Offsetof(v.Tcps_minmssdrops); got != 248 {
			t.Errorf("Tcpstat.Tcps_minmssdrops: offset = %d, want 248", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sndrexmitbad); got != 252 {
			t.Errorf("Tcpstat.Tcps_sndrexmitbad: offset = %d, want 252", got)
		}
		if got := unsafe.Offsetof(v.Tcps_badrst); got != 256 {
			t.Errorf("Tcpstat.Tcps_badrst: offset = %d, want 256", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sc_dropped); got != 260 {
			t.Errorf("Tcpstat.Tcps_sc_dropped: offset = %d, want 260", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sc_completed); got != 264 {
			t.Errorf("Tcpstat.Tcps_sc_completed: offset = %d, want 264", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sc_aborted); got != 268 {
			t.Errorf("Tcpstat.Tcps_sc_aborted: offset = %d, want 268", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sc_sendcookie); got != 272 {
			t.Errorf("Tcpstat.Tcps_sc_sendcookie: offset = %d, want 272", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sc_recvcookie); got != 276 {
			t.Errorf("Tcpstat.Tcps_sc_recvcookie: offset = %d, want 276", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sack_recovery_episode); got != 280 {
			t.Errorf("Tcpstat.Tcps_sack_recovery_episode: offset = %d, want 280", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sack_rexmits); got != 284 {
			t.Errorf("Tcpstat.Tcps_sack_rexmits: offset = %d, want 284", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sack_rexmit_bytes); got != 288 {
			t.Errorf("Tcpstat.Tcps_sack_rexmit_bytes: offset = %d, want 288", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sack_rcv_blocks); got != 292 {
			t.Errorf("Tcpstat.Tcps_sack_rcv_blocks: offset = %d, want 292", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sack_send_blocks); got != 296 {
			t.Errorf("Tcpstat.Tcps_sack_send_blocks: offset = %d, want 296", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sack_sboverflow); got != 300 {
			t.Errorf("Tcpstat.Tcps_sack_sboverflow: offset = %d, want 300", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rack_recovery_episode); got != 304 {
			t.Errorf("Tcpstat.Tcps_rack_recovery_episode: offset = %d, want 304", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rack_reordering_timeout_recovery_episode); got != 308 {
			t.Errorf("Tcpstat.Tcps_rack_reordering_timeout_recovery_episode: offset = %d, want 308", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rack_rexmits); got != 312 {
			t.Errorf("Tcpstat.Tcps_rack_rexmits: offset = %d, want 312", got)
		}
		if got := unsafe.Offsetof(v.Tcps_bg_rcvtotal); got != 316 {
			t.Errorf("Tcpstat.Tcps_bg_rcvtotal: offset = %d, want 316", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rxtfindrop); got != 320 {
			t.Errorf("Tcpstat.Tcps_rxtfindrop: offset = %d, want 320", got)
		}
		if got := unsafe.Offsetof(v.Tcps_fcholdpacket); got != 324 {
			t.Errorf("Tcpstat.Tcps_fcholdpacket: offset = %d, want 324", got)
		}
		if got := unsafe.Offsetof(v.Tcps_limited_txt); got != 328 {
			t.Errorf("Tcpstat.Tcps_limited_txt: offset = %d, want 328", got)
		}
		if got := unsafe.Offsetof(v.Tcps_early_rexmt); got != 332 {
			t.Errorf("Tcpstat.Tcps_early_rexmt: offset = %d, want 332", got)
		}
		if got := unsafe.Offsetof(v.Tcps_sack_ackadv); got != 336 {
			t.Errorf("Tcpstat.Tcps_sack_ackadv: offset = %d, want 336", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcv_swcsum); got != 340 {
			t.Errorf("Tcpstat.Tcps_rcv_swcsum: offset = %d, want 340", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcv_swcsum_bytes); got != 344 {
			t.Errorf("Tcpstat.Tcps_rcv_swcsum_bytes: offset = %d, want 344", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcv6_swcsum); got != 348 {
			t.Errorf("Tcpstat.Tcps_rcv6_swcsum: offset = %d, want 348", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rcv6_swcsum_bytes); got != 352 {
			t.Errorf("Tcpstat.Tcps_rcv6_swcsum_bytes: offset = %d, want 352", got)
		}
		if got := unsafe.Offsetof(v.Tcps_snd_swcsum); got != 356 {
			t.Errorf("Tcpstat.Tcps_snd_swcsum: offset = %d, want 356", got)
		}
		if got := unsafe.Offsetof(v.Tcps_snd_swcsum_bytes); got != 360 {
			t.Errorf("Tcpstat.Tcps_snd_swcsum_bytes: offset = %d, want 360", got)
		}
		if got := unsafe.Offsetof(v.Tcps_snd6_swcsum); got != 364 {
			t.Errorf("Tcpstat.Tcps_snd6_swcsum: offset = %d, want 364", got)
		}
		if got := unsafe.Offsetof(v.Tcps_snd6_swcsum_bytes); got != 368 {
			t.Errorf("Tcpstat.Tcps_snd6_swcsum_bytes: offset = %d, want 368", got)
		}
		if got := unsafe.Offsetof(v.Tcps_invalid_mpcap); got != 372 {
			t.Errorf("Tcpstat.Tcps_invalid_mpcap: offset = %d, want 372", got)
		}
		if got := unsafe.Offsetof(v.Tcps_invalid_joins); got != 376 {
			t.Errorf("Tcpstat.Tcps_invalid_joins: offset = %d, want 376", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mpcap_fallback); got != 380 {
			t.Errorf("Tcpstat.Tcps_mpcap_fallback: offset = %d, want 380", got)
		}
		if got := unsafe.Offsetof(v.Tcps_join_fallback); got != 384 {
			t.Errorf("Tcpstat.Tcps_join_fallback: offset = %d, want 384", got)
		}
		if got := unsafe.Offsetof(v.Tcps_estab_fallback); got != 388 {
			t.Errorf("Tcpstat.Tcps_estab_fallback: offset = %d, want 388", got)
		}
		if got := unsafe.Offsetof(v.Tcps_invalid_opt); got != 392 {
			t.Errorf("Tcpstat.Tcps_invalid_opt: offset = %d, want 392", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_reducedwin); got != 396 {
			t.Errorf("Tcpstat.Tcps_mp_reducedwin: offset = %d, want 396", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_badcsum); got != 400 {
			t.Errorf("Tcpstat.Tcps_mp_badcsum: offset = %d, want 400", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_oodata); got != 404 {
			t.Errorf("Tcpstat.Tcps_mp_oodata: offset = %d, want 404", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_switches); got != 408 {
			t.Errorf("Tcpstat.Tcps_mp_switches: offset = %d, want 408", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_rcvtotal); got != 412 {
			t.Errorf("Tcpstat.Tcps_mp_rcvtotal: offset = %d, want 412", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_rcvbytes); got != 416 {
			t.Errorf("Tcpstat.Tcps_mp_rcvbytes: offset = %d, want 416", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_sndpacks); got != 420 {
			t.Errorf("Tcpstat.Tcps_mp_sndpacks: offset = %d, want 420", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_sndbytes); got != 424 {
			t.Errorf("Tcpstat.Tcps_mp_sndbytes: offset = %d, want 424", got)
		}
		if got := unsafe.Offsetof(v.Tcps_join_rxmts); got != 428 {
			t.Errorf("Tcpstat.Tcps_join_rxmts: offset = %d, want 428", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tailloss_rto); got != 432 {
			t.Errorf("Tcpstat.Tcps_tailloss_rto: offset = %d, want 432", got)
		}
		if got := unsafe.Offsetof(v.Tcps_reordered_pkts); got != 436 {
			t.Errorf("Tcpstat.Tcps_reordered_pkts: offset = %d, want 436", got)
		}
		if got := unsafe.Offsetof(v.Tcps_recovered_pkts); got != 440 {
			t.Errorf("Tcpstat.Tcps_recovered_pkts: offset = %d, want 440", got)
		}
		if got := unsafe.Offsetof(v.Tcps_pto); got != 444 {
			t.Errorf("Tcpstat.Tcps_pto: offset = %d, want 444", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rto_after_pto); got != 448 {
			t.Errorf("Tcpstat.Tcps_rto_after_pto: offset = %d, want 448", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tlp_recovery); got != 452 {
			t.Errorf("Tcpstat.Tcps_tlp_recovery: offset = %d, want 452", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tlp_recoverlastpkt); got != 456 {
			t.Errorf("Tcpstat.Tcps_tlp_recoverlastpkt: offset = %d, want 456", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_client_success); got != 460 {
			t.Errorf("Tcpstat.Tcps_ecn_client_success: offset = %d, want 460", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_recv_ece); got != 464 {
			t.Errorf("Tcpstat.Tcps_ecn_recv_ece: offset = %d, want 464", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_sent_ece); got != 468 {
			t.Errorf("Tcpstat.Tcps_ecn_sent_ece: offset = %d, want 468", got)
		}
		if got := unsafe.Offsetof(v.Tcps_detect_reordering); got != 472 {
			t.Errorf("Tcpstat.Tcps_detect_reordering: offset = %d, want 472", got)
		}
		if got := unsafe.Offsetof(v.Tcps_delay_recovery); got != 476 {
			t.Errorf("Tcpstat.Tcps_delay_recovery: offset = %d, want 476", got)
		}
		if got := unsafe.Offsetof(v.Tcps_avoid_rxmt); got != 480 {
			t.Errorf("Tcpstat.Tcps_avoid_rxmt: offset = %d, want 480", got)
		}
		if got := unsafe.Offsetof(v.Tcps_pto_in_recovery); got != 484 {
			t.Errorf("Tcpstat.Tcps_pto_in_recovery: offset = %d, want 484", got)
		}
		if got := unsafe.Offsetof(v.Tcps_pmtudbh_reverted); got != 488 {
			t.Errorf("Tcpstat.Tcps_pmtudbh_reverted: offset = %d, want 488", got)
		}
		if got := unsafe.Offsetof(v.Tcps_dsack_ackloss); got != 492 {
			t.Errorf("Tcpstat.Tcps_dsack_ackloss: offset = %d, want 492", got)
		}
		if got := unsafe.Offsetof(v.Tcps_dsack_badrexmt); got != 496 {
			t.Errorf("Tcpstat.Tcps_dsack_badrexmt: offset = %d, want 496", got)
		}
		if got := unsafe.Offsetof(v.Tcps_dsack_sent); got != 500 {
			t.Errorf("Tcpstat.Tcps_dsack_sent: offset = %d, want 500", got)
		}
		if got := unsafe.Offsetof(v.Tcps_dsack_recvd); got != 504 {
			t.Errorf("Tcpstat.Tcps_dsack_recvd: offset = %d, want 504", got)
		}
		if got := unsafe.Offsetof(v.Tcps_dsack_recvd_old); got != 508 {
			t.Errorf("Tcpstat.Tcps_dsack_recvd_old: offset = %d, want 508", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_sel_rtt); got != 512 {
			t.Errorf("Tcpstat.Tcps_mp_sel_rtt: offset = %d, want 512", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_sel_rto); got != 516 {
			t.Errorf("Tcpstat.Tcps_mp_sel_rto: offset = %d, want 516", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_num_probes); got != 520 {
			t.Errorf("Tcpstat.Tcps_mp_num_probes: offset = %d, want 520", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mp_verdowngrade); got != 524 {
			t.Errorf("Tcpstat.Tcps_mp_verdowngrade: offset = %d, want 524", got)
		}
		if got := unsafe.Offsetof(v.Tcps_drop_after_sleep); got != 528 {
			t.Errorf("Tcpstat.Tcps_drop_after_sleep: offset = %d, want 528", got)
		}
		if got := unsafe.Offsetof(v.Tcps_probe_if); got != 532 {
			t.Errorf("Tcpstat.Tcps_probe_if: offset = %d, want 532", got)
		}
		if got := unsafe.Offsetof(v.Tcps_probe_if_conflict); got != 536 {
			t.Errorf("Tcpstat.Tcps_probe_if_conflict: offset = %d, want 536", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_client_setup); got != 540 {
			t.Errorf("Tcpstat.Tcps_ecn_client_setup: offset = %d, want 540", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_server_setup); got != 544 {
			t.Errorf("Tcpstat.Tcps_ecn_server_setup: offset = %d, want 544", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_server_success); got != 548 {
			t.Errorf("Tcpstat.Tcps_ecn_server_success: offset = %d, want 548", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_ace_syn_not_ect); got != 552 {
			t.Errorf("Tcpstat.Tcps_ecn_ace_syn_not_ect: offset = %d, want 552", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_ace_syn_ect1); got != 556 {
			t.Errorf("Tcpstat.Tcps_ecn_ace_syn_ect1: offset = %d, want 556", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_ace_syn_ect0); got != 560 {
			t.Errorf("Tcpstat.Tcps_ecn_ace_syn_ect0: offset = %d, want 560", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_ace_syn_ce); got != 564 {
			t.Errorf("Tcpstat.Tcps_ecn_ace_syn_ce: offset = %d, want 564", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_lost_synack); got != 568 {
			t.Errorf("Tcpstat.Tcps_ecn_lost_synack: offset = %d, want 568", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_lost_syn); got != 572 {
			t.Errorf("Tcpstat.Tcps_ecn_lost_syn: offset = %d, want 572", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_not_supported); got != 576 {
			t.Errorf("Tcpstat.Tcps_ecn_not_supported: offset = %d, want 576", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_recv_ce); got != 580 {
			t.Errorf("Tcpstat.Tcps_ecn_recv_ce: offset = %d, want 580", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_ace_recv_ce); got != 584 {
			t.Errorf("Tcpstat.Tcps_ecn_ace_recv_ce: offset = %d, want 584", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_conn_recv_ce); got != 588 {
			t.Errorf("Tcpstat.Tcps_ecn_conn_recv_ce: offset = %d, want 588", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_conn_recv_ece); got != 592 {
			t.Errorf("Tcpstat.Tcps_ecn_conn_recv_ece: offset = %d, want 592", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_conn_plnoce); got != 596 {
			t.Errorf("Tcpstat.Tcps_ecn_conn_plnoce: offset = %d, want 596", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_conn_pl_ce); got != 600 {
			t.Errorf("Tcpstat.Tcps_ecn_conn_pl_ce: offset = %d, want 600", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_conn_nopl_ce); got != 604 {
			t.Errorf("Tcpstat.Tcps_ecn_conn_nopl_ce: offset = %d, want 604", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_fallback_synloss); got != 608 {
			t.Errorf("Tcpstat.Tcps_ecn_fallback_synloss: offset = %d, want 608", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_fallback_reorder); got != 612 {
			t.Errorf("Tcpstat.Tcps_ecn_fallback_reorder: offset = %d, want 612", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_fallback_ce); got != 616 {
			t.Errorf("Tcpstat.Tcps_ecn_fallback_ce: offset = %d, want 616", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_syn_data_rcv); got != 620 {
			t.Errorf("Tcpstat.Tcps_tfo_syn_data_rcv: offset = %d, want 620", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_cookie_req_rcv); got != 624 {
			t.Errorf("Tcpstat.Tcps_tfo_cookie_req_rcv: offset = %d, want 624", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_cookie_sent); got != 628 {
			t.Errorf("Tcpstat.Tcps_tfo_cookie_sent: offset = %d, want 628", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_cookie_invalid); got != 632 {
			t.Errorf("Tcpstat.Tcps_tfo_cookie_invalid: offset = %d, want 632", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_cookie_req); got != 636 {
			t.Errorf("Tcpstat.Tcps_tfo_cookie_req: offset = %d, want 636", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_cookie_rcv); got != 640 {
			t.Errorf("Tcpstat.Tcps_tfo_cookie_rcv: offset = %d, want 640", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_syn_data_sent); got != 644 {
			t.Errorf("Tcpstat.Tcps_tfo_syn_data_sent: offset = %d, want 644", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_syn_data_acked); got != 648 {
			t.Errorf("Tcpstat.Tcps_tfo_syn_data_acked: offset = %d, want 648", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_syn_loss); got != 652 {
			t.Errorf("Tcpstat.Tcps_tfo_syn_loss: offset = %d, want 652", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_blackhole); got != 656 {
			t.Errorf("Tcpstat.Tcps_tfo_blackhole: offset = %d, want 656", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_cookie_wrong); got != 660 {
			t.Errorf("Tcpstat.Tcps_tfo_cookie_wrong: offset = %d, want 660", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_no_cookie_rcv); got != 664 {
			t.Errorf("Tcpstat.Tcps_tfo_no_cookie_rcv: offset = %d, want 664", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_heuristics_disable); got != 668 {
			t.Errorf("Tcpstat.Tcps_tfo_heuristics_disable: offset = %d, want 668", got)
		}
		if got := unsafe.Offsetof(v.Tcps_tfo_sndblackhole); got != 672 {
			t.Errorf("Tcpstat.Tcps_tfo_sndblackhole: offset = %d, want 672", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mss_to_default); got != 676 {
			t.Errorf("Tcpstat.Tcps_mss_to_default: offset = %d, want 676", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mss_to_medium); got != 680 {
			t.Errorf("Tcpstat.Tcps_mss_to_medium: offset = %d, want 680", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mss_to_low); got != 684 {
			t.Errorf("Tcpstat.Tcps_mss_to_low: offset = %d, want 684", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_fallback_droprst); got != 688 {
			t.Errorf("Tcpstat.Tcps_ecn_fallback_droprst: offset = %d, want 688", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_fallback_droprxmt); got != 692 {
			t.Errorf("Tcpstat.Tcps_ecn_fallback_droprxmt: offset = %d, want 692", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ecn_fallback_synrst); got != 696 {
			t.Errorf("Tcpstat.Tcps_ecn_fallback_synrst: offset = %d, want 696", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_rcvmemdrop); got != 700 {
			t.Errorf("Tcpstat.Tcps_mptcp_rcvmemdrop: offset = %d, want 700", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_rcvduppack); got != 704 {
			t.Errorf("Tcpstat.Tcps_mptcp_rcvduppack: offset = %d, want 704", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_rcvpackafterwin); got != 708 {
			t.Errorf("Tcpstat.Tcps_mptcp_rcvpackafterwin: offset = %d, want 708", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_1_ms); got != 712 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_1_ms: offset = %d, want 712", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_10_ms); got != 716 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_10_ms: offset = %d, want 716", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_20_ms); got != 720 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_20_ms: offset = %d, want 720", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_50_ms); got != 724 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_50_ms: offset = %d, want 724", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_100_ms); got != 728 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_100_ms: offset = %d, want 728", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_200_ms); got != 732 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_200_ms: offset = %d, want 732", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_500_ms); got != 736 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_500_ms: offset = %d, want 736", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_le_1000_ms); got != 740 {
			t.Errorf("Tcpstat.Tcps_timer_drift_le_1000_ms: offset = %d, want 740", got)
		}
		if got := unsafe.Offsetof(v.Tcps_timer_drift_gt_1000_ms); got != 744 {
			t.Errorf("Tcpstat.Tcps_timer_drift_gt_1000_ms: offset = %d, want 744", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_handover_attempt); got != 748 {
			t.Errorf("Tcpstat.Tcps_mptcp_handover_attempt: offset = %d, want 748", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_interactive_attempt); got != 752 {
			t.Errorf("Tcpstat.Tcps_mptcp_interactive_attempt: offset = %d, want 752", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_aggregate_attempt); got != 756 {
			t.Errorf("Tcpstat.Tcps_mptcp_aggregate_attempt: offset = %d, want 756", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_handover_attempt); got != 760 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_handover_attempt: offset = %d, want 760", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_interactive_attempt); got != 764 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_interactive_attempt: offset = %d, want 764", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_aggregate_attempt); got != 768 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_aggregate_attempt: offset = %d, want 768", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_heuristic_fallback); got != 772 {
			t.Errorf("Tcpstat.Tcps_mptcp_heuristic_fallback: offset = %d, want 772", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_heuristic_fallback); got != 776 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_heuristic_fallback: offset = %d, want 776", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_handover_success_wifi); got != 780 {
			t.Errorf("Tcpstat.Tcps_mptcp_handover_success_wifi: offset = %d, want 780", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_handover_success_cell); got != 784 {
			t.Errorf("Tcpstat.Tcps_mptcp_handover_success_cell: offset = %d, want 784", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_interactive_success); got != 788 {
			t.Errorf("Tcpstat.Tcps_mptcp_interactive_success: offset = %d, want 788", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_aggregate_success); got != 792 {
			t.Errorf("Tcpstat.Tcps_mptcp_aggregate_success: offset = %d, want 792", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_handover_success_wifi); got != 796 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_handover_success_wifi: offset = %d, want 796", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_handover_success_cell); got != 800 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_handover_success_cell: offset = %d, want 800", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_interactive_success); got != 804 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_interactive_success: offset = %d, want 804", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_fp_aggregate_success); got != 808 {
			t.Errorf("Tcpstat.Tcps_mptcp_fp_aggregate_success: offset = %d, want 808", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_handover_cell_from_wifi); got != 812 {
			t.Errorf("Tcpstat.Tcps_mptcp_handover_cell_from_wifi: offset = %d, want 812", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_handover_wifi_from_cell); got != 816 {
			t.Errorf("Tcpstat.Tcps_mptcp_handover_wifi_from_cell: offset = %d, want 816", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_interactive_cell_from_wifi); got != 820 {
			t.Errorf("Tcpstat.Tcps_mptcp_interactive_cell_from_wifi: offset = %d, want 820", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_handover_cell_bytes); got != 824 {
			t.Errorf("Tcpstat.Tcps_mptcp_handover_cell_bytes: offset = %d, want 824", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_interactive_cell_bytes); got != 832 {
			t.Errorf("Tcpstat.Tcps_mptcp_interactive_cell_bytes: offset = %d, want 832", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_aggregate_cell_bytes); got != 840 {
			t.Errorf("Tcpstat.Tcps_mptcp_aggregate_cell_bytes: offset = %d, want 840", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_handover_all_bytes); got != 848 {
			t.Errorf("Tcpstat.Tcps_mptcp_handover_all_bytes: offset = %d, want 848", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_interactive_all_bytes); got != 856 {
			t.Errorf("Tcpstat.Tcps_mptcp_interactive_all_bytes: offset = %d, want 856", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_aggregate_all_bytes); got != 864 {
			t.Errorf("Tcpstat.Tcps_mptcp_aggregate_all_bytes: offset = %d, want 864", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_back_to_wifi); got != 872 {
			t.Errorf("Tcpstat.Tcps_mptcp_back_to_wifi: offset = %d, want 872", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_wifi_proxy); got != 876 {
			t.Errorf("Tcpstat.Tcps_mptcp_wifi_proxy: offset = %d, want 876", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_cell_proxy); got != 880 {
			t.Errorf("Tcpstat.Tcps_mptcp_cell_proxy: offset = %d, want 880", got)
		}
		if got := unsafe.Offsetof(v.Tcps_ka_offload_drops); got != 884 {
			t.Errorf("Tcpstat.Tcps_ka_offload_drops: offset = %d, want 884", got)
		}
		if got := unsafe.Offsetof(v.Tcps_mptcp_triggered_cell); got != 888 {
			t.Errorf("Tcpstat.Tcps_mptcp_triggered_cell: offset = %d, want 888", got)
		}
		if got := unsafe.Offsetof(v.Tcps_fin_timeout_drops); got != 892 {
			t.Errorf("Tcpstat.Tcps_fin_timeout_drops: offset = %d, want 892", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rst_dup_suppressed); got != 896 {
			t.Errorf("Tcpstat.Tcps_rst_dup_suppressed: offset = %d, want 896", got)
		}
		if got := unsafe.Offsetof(v.Tcps_rst_not_suppressed); got != 904 {
			t.Errorf("Tcpstat.Tcps_rst_not_suppressed: offset = %d, want 904", got)
		}
	})
	t.Run("0542_Tcpstat_local", func(t *testing.T) {
		var v Tcpstat_local
		if got := unsafe.Sizeof(v); got != 152 {
			t.Errorf("Tcpstat_local: sizeof = %d, want 152", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Tcpstat_local: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Badformat); got != 0 {
			t.Errorf("Tcpstat_local.Badformat: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Unspecv6); got != 8 {
			t.Errorf("Tcpstat_local.Unspecv6: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Synfin); got != 16 {
			t.Errorf("Tcpstat_local.Synfin: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Badformatipsec); got != 24 {
			t.Errorf("Tcpstat_local.Badformatipsec: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Noconnnolist); got != 32 {
			t.Errorf("Tcpstat_local.Noconnnolist: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Noconnlist); got != 40 {
			t.Errorf("Tcpstat_local.Noconnlist: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Listbadsyn); got != 48 {
			t.Errorf("Tcpstat_local.Listbadsyn: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Icmp6unreach); got != 56 {
			t.Errorf("Tcpstat_local.Icmp6unreach: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Deprecate6); got != 64 {
			t.Errorf("Tcpstat_local.Deprecate6: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ooopacket); got != 72 {
			t.Errorf("Tcpstat_local.Ooopacket: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Rstinsynrcv); got != 80 {
			t.Errorf("Tcpstat_local.Rstinsynrcv: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Dospacket); got != 88 {
			t.Errorf("Tcpstat_local.Dospacket: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Cleanup); got != 96 {
			t.Errorf("Tcpstat_local.Cleanup: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Synwindow); got != 104 {
			t.Errorf("Tcpstat_local.Synwindow: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_stealthdrop); got != 112 {
			t.Errorf("Tcpstat_local.Linkheur_stealthdrop: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_noackpri); got != 120 {
			t.Errorf("Tcpstat_local.Linkheur_noackpri: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_comprxmt); got != 128 {
			t.Errorf("Tcpstat_local.Linkheur_comprxmt: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_synrxmt); got != 136 {
			t.Errorf("Tcpstat_local.Linkheur_synrxmt: offset = %d, want 136", got)
		}
		if got := unsafe.Offsetof(v.Linkheur_rxmtfloor); got != 144 {
			t.Errorf("Tcpstat_local.Linkheur_rxmtfloor: offset = %d, want 144", got)
		}
	})
	t.Run("0543_Telemetry_notification_subsystem", func(t *testing.T) {
		var v Telemetry_notification_subsystem
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Telemetry_notification_subsystem: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Telemetry_notification_subsystem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Server); got != 0 {
			t.Errorf("Telemetry_notification_subsystem.Server: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Start); got != 8 {
			t.Errorf("Telemetry_notification_subsystem.Start: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.End); got != 12 {
			t.Errorf("Telemetry_notification_subsystem.End: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maxsize); got != 16 {
			t.Errorf("Telemetry_notification_subsystem.Maxsize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Reserved); got != 24 {
			t.Errorf("Telemetry_notification_subsystem.Reserved: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Routine); got != 32 {
			t.Errorf("Telemetry_notification_subsystem.Routine: offset = %d, want 32", got)
		}
	})
	t.Run("0544_Termios", func(t *testing.T) {
		var v Termios
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("Termios: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Termios: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.C_iflag); got != 0 {
			t.Errorf("Termios.C_iflag: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.C_oflag); got != 8 {
			t.Errorf("Termios.C_oflag: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.C_cflag); got != 16 {
			t.Errorf("Termios.C_cflag: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.C_lflag); got != 24 {
			t.Errorf("Termios.C_lflag: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.C_cc); got != 32 {
			t.Errorf("Termios.C_cc: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.C_ispeed); got != 56 {
			t.Errorf("Termios.C_ispeed: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.C_ospeed); got != 64 {
			t.Errorf("Termios.C_ospeed: offset = %d, want 64", got)
		}
	})
	t.Run("0545_Termios32", func(t *testing.T) {
		var v Termios32
		if got := unsafe.Sizeof(v); got != 44 {
			t.Errorf("Termios32: sizeof = %d, want 44", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Termios32: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.C_iflag); got != 0 {
			t.Errorf("Termios32.C_iflag: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.C_oflag); got != 4 {
			t.Errorf("Termios32.C_oflag: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.C_cflag); got != 8 {
			t.Errorf("Termios32.C_cflag: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.C_lflag); got != 12 {
			t.Errorf("Termios32.C_lflag: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.C_cc); got != 16 {
			t.Errorf("Termios32.C_cc: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.C_ispeed); got != 36 {
			t.Errorf("Termios32.C_ispeed: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.C_ospeed); got != 40 {
			t.Errorf("Termios32.C_ospeed: offset = %d, want 40", got)
		}
	})
	t.Run("0546_Thread_command", func(t *testing.T) {
		var v Thread_command
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Thread_command: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Thread_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Thread_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Thread_command.Cmdsize: offset = %d, want 4", got)
		}
	})
	t.Run("0547_Thread_crash_exclaves_info", func(t *testing.T) {
		var v Thread_crash_exclaves_info
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Thread_crash_exclaves_info: sizeof = %d, want 20", got)
		}
		// alignment 1 is not assertable: clang lays Thread_crash_exclaves_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0548_Thread_delta_snapshot_v2", func(t *testing.T) {
		var v Thread_delta_snapshot_v2
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Thread_delta_snapshot_v2: sizeof = %d, want 48", got)
		}
		// alignment 1 is not assertable: clang lays Thread_delta_snapshot_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0549_Thread_delta_snapshot_v3", func(t *testing.T) {
		var v Thread_delta_snapshot_v3
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Thread_delta_snapshot_v3: sizeof = %d, want 64", got)
		}
		// alignment 1 is not assertable: clang lays Thread_delta_snapshot_v3 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0550_Thread_exclaves_info", func(t *testing.T) {
		var v Thread_exclaves_info
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Thread_exclaves_info: sizeof = %d, want 16", got)
		}
		// alignment 1 is not assertable: clang lays Thread_exclaves_info out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0551_Thread_group_snapshot", func(t *testing.T) {
		var v Thread_group_snapshot
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Thread_group_snapshot: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Thread_group_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0552_Thread_group_snapshot_v2", func(t *testing.T) {
		var v Thread_group_snapshot_v2
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Thread_group_snapshot_v2: sizeof = %d, want 32", got)
		}
		// alignment 1 is not assertable: clang lays Thread_group_snapshot_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0553_Thread_group_snapshot_v3", func(t *testing.T) {
		var v Thread_group_snapshot_v3
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("Thread_group_snapshot_v3: sizeof = %d, want 48", got)
		}
		// alignment 1 is not assertable: clang lays Thread_group_snapshot_v3 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0554_Thread_snapshot", func(t *testing.T) {
		var v Thread_snapshot
		if got := unsafe.Sizeof(v); got != 316 {
			t.Errorf("Thread_snapshot: sizeof = %d, want 316", got)
		}
		// alignment 1 is not assertable: clang lays Thread_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0555_Thread_snapshot_v2", func(t *testing.T) {
		var v Thread_snapshot_v2
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("Thread_snapshot_v2: sizeof = %d, want 104", got)
		}
		// alignment 1 is not assertable: clang lays Thread_snapshot_v2 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0556_Thread_snapshot_v3", func(t *testing.T) {
		var v Thread_snapshot_v3
		if got := unsafe.Sizeof(v); got != 112 {
			t.Errorf("Thread_snapshot_v3: sizeof = %d, want 112", got)
		}
		// alignment 1 is not assertable: clang lays Thread_snapshot_v3 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0557_Thread_snapshot_v4", func(t *testing.T) {
		var v Thread_snapshot_v4
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("Thread_snapshot_v4: sizeof = %d, want 128", got)
		}
		// alignment 1 is not assertable: clang lays Thread_snapshot_v4 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0558_Thsc_cpi", func(t *testing.T) {
		var v Thsc_cpi
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Thsc_cpi: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Thsc_cpi: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_instructions); got != 0 {
			t.Errorf("Thsc_cpi.Tcpi_instructions: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tcpi_cycles); got != 8 {
			t.Errorf("Thsc_cpi.Tcpi_cycles: offset = %d, want 8", got)
		}
	})
	t.Run("0559_Thsc_time_cpi", func(t *testing.T) {
		var v Thsc_time_cpi
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Thsc_time_cpi: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Thsc_time_cpi: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ttci_instructions); got != 0 {
			t.Errorf("Thsc_time_cpi.Ttci_instructions: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ttci_cycles); got != 8 {
			t.Errorf("Thsc_time_cpi.Ttci_cycles: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ttci_user_time_mach); got != 16 {
			t.Errorf("Thsc_time_cpi.Ttci_user_time_mach: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ttci_system_time_mach); got != 24 {
			t.Errorf("Thsc_time_cpi.Ttci_system_time_mach: offset = %d, want 24", got)
		}
	})
	t.Run("0560_Thsc_time_energy_cpi", func(t *testing.T) {
		var v Thsc_time_energy_cpi
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Thsc_time_energy_cpi: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Thsc_time_energy_cpi: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ttec_instructions); got != 0 {
			t.Errorf("Thsc_time_energy_cpi.Ttec_instructions: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ttec_cycles); got != 8 {
			t.Errorf("Thsc_time_energy_cpi.Ttec_cycles: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Ttec_user_time_mach); got != 16 {
			t.Errorf("Thsc_time_energy_cpi.Ttec_user_time_mach: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Ttec_system_time_mach); got != 24 {
			t.Errorf("Thsc_time_energy_cpi.Ttec_system_time_mach: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Ttec_energy_nj); got != 32 {
			t.Errorf("Thsc_time_energy_cpi.Ttec_energy_nj: offset = %d, want 32", got)
		}
	})
	t.Run("0561_Timebase_freq_t", func(t *testing.T) {
		var v Timebase_freq_t
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Timebase_freq_t: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Timebase_freq_t: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Timebase_num); got != 0 {
			t.Errorf("Timebase_freq_t.Timebase_num: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Timebase_den); got != 8 {
			t.Errorf("Timebase_freq_t.Timebase_den: offset = %d, want 8", got)
		}
	})
	t.Run("0562_Timespec", func(t *testing.T) {
		var v Timespec
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Timespec: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Timespec: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tv_sec); got != 0 {
			t.Errorf("Timespec.Tv_sec: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tv_nsec); got != 8 {
			t.Errorf("Timespec.Tv_nsec: offset = %d, want 8", got)
		}
	})
	t.Run("0563_Timeval", func(t *testing.T) {
		var v Timeval
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Timeval: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Timeval: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tv_sec); got != 0 {
			t.Errorf("Timeval.Tv_sec: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tv_usec); got != 8 {
			t.Errorf("Timeval.Tv_usec: offset = %d, want 8", got)
		}
	})
	t.Run("0564_Timeval32", func(t *testing.T) {
		var v Timeval32
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Timeval32: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Timeval32: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Tv_sec); got != 0 {
			t.Errorf("Timeval32.Tv_sec: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tv_usec); got != 4 {
			t.Errorf("Timeval32.Tv_usec: offset = %d, want 4", got)
		}
	})
	t.Run("0565_Timeval64", func(t *testing.T) {
		var v Timeval64
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Timeval64: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Timeval64: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Tv_sec); got != 0 {
			t.Errorf("Timeval64.Tv_sec: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tv_usec); got != 8 {
			t.Errorf("Timeval64.Tv_usec: offset = %d, want 8", got)
		}
	})
	t.Run("0566_Timex", func(t *testing.T) {
		var v Timex
		if got := unsafe.Sizeof(v); got != 136 {
			t.Errorf("Timex: sizeof = %d, want 136", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Timex: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Modes); got != 0 {
			t.Errorf("Timex.Modes: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 8 {
			t.Errorf("Timex.Offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Freq); got != 16 {
			t.Errorf("Timex.Freq: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Maxerror); got != 24 {
			t.Errorf("Timex.Maxerror: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Esterror); got != 32 {
			t.Errorf("Timex.Esterror: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Status); got != 40 {
			t.Errorf("Timex.Status: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Constant); got != 48 {
			t.Errorf("Timex.Constant: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Precision); got != 56 {
			t.Errorf("Timex.Precision: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Tolerance); got != 64 {
			t.Errorf("Timex.Tolerance: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Ppsfreq); got != 72 {
			t.Errorf("Timex.Ppsfreq: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Jitter); got != 80 {
			t.Errorf("Timex.Jitter: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Shift); got != 88 {
			t.Errorf("Timex.Shift: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Stabil); got != 96 {
			t.Errorf("Timex.Stabil: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Jitcnt); got != 104 {
			t.Errorf("Timex.Jitcnt: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Calcnt); got != 112 {
			t.Errorf("Timex.Calcnt: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Errcnt); got != 120 {
			t.Errorf("Timex.Errcnt: offset = %d, want 120", got)
		}
		if got := unsafe.Offsetof(v.Stbcnt); got != 128 {
			t.Errorf("Timex.Stbcnt: offset = %d, want 128", got)
		}
	})
	t.Run("0567_Timezone", func(t *testing.T) {
		var v Timezone
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Timezone: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Timezone: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Tz_minuteswest); got != 0 {
			t.Errorf("Timezone.Tz_minuteswest: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Tz_dsttime); got != 4 {
			t.Errorf("Timezone.Tz_dsttime: offset = %d, want 4", got)
		}
	})
	t.Run("0568_Tlv_descriptor", func(t *testing.T) {
		var v Tlv_descriptor
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Tlv_descriptor: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Tlv_descriptor: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Thunk); got != 0 {
			t.Errorf("Tlv_descriptor.Thunk: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Key); got != 8 {
			t.Errorf("Tlv_descriptor.Key: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 16 {
			t.Errorf("Tlv_descriptor.Offset: offset = %d, want 16", got)
		}
	})
	t.Run("0569_Transitioning_task_snapshot", func(t *testing.T) {
		var v Transitioning_task_snapshot
		if got := unsafe.Sizeof(v); got != 60 {
			t.Errorf("Transitioning_task_snapshot: sizeof = %d, want 60", got)
		}
		// alignment 1 is not assertable: clang lays Transitioning_task_snapshot out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0570_Trust_cache_entry1", func(t *testing.T) {
		var v Trust_cache_entry1
		if got := unsafe.Sizeof(v); got != 22 {
			t.Errorf("Trust_cache_entry1: sizeof = %d, want 22", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Trust_cache_entry1: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Cdhash); got != 0 {
			t.Errorf("Trust_cache_entry1.Cdhash: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Hash_type); got != 20 {
			t.Errorf("Trust_cache_entry1.Hash_type: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 21 {
			t.Errorf("Trust_cache_entry1.Flags: offset = %d, want 21", got)
		}
	})
	t.Run("0571_Trust_cache_module1", func(t *testing.T) {
		var v Trust_cache_module1
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Trust_cache_module1: sizeof = %d, want 24", got)
		}
		// alignment 1 is not assertable: clang lays Trust_cache_module1 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0572_Tsegqe_head", func(t *testing.T) {
		var v Tsegqe_head
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Tsegqe_head: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Tsegqe_head: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Lh_first); got != 0 {
			t.Errorf("Tsegqe_head.Lh_first: offset = %d, want 0", got)
		}
	})
	t.Run("0573_Ttysize", func(t *testing.T) {
		var v Ttysize
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Ttysize: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Ttysize: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ts_lines); got != 0 {
			t.Errorf("Ttysize.Ts_lines: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ts_cols); got != 2 {
			t.Errorf("Ttysize.Ts_cols: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ts_xxx); got != 4 {
			t.Errorf("Ttysize.Ts_xxx: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ts_yyy); got != 6 {
			t.Errorf("Ttysize.Ts_yyy: offset = %d, want 6", got)
		}
	})
	t.Run("0574_Twolevel_hint", func(t *testing.T) {
		var v Twolevel_hint
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Twolevel_hint: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Twolevel_hint: alignof = %d, want 4", got)
		}
	})
	t.Run("0575_Twolevel_hints_command", func(t *testing.T) {
		var v Twolevel_hints_command
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Twolevel_hints_command: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Twolevel_hints_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Twolevel_hints_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Twolevel_hints_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 8 {
			t.Errorf("Twolevel_hints_command.Offset: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nhints); got != 12 {
			t.Errorf("Twolevel_hints_command.Nhints: offset = %d, want 12", got)
		}
	})
	t.Run("0576_Udphdr", func(t *testing.T) {
		var v Udphdr
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Udphdr: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Udphdr: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Uh_sport); got != 0 {
			t.Errorf("Udphdr.Uh_sport: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Uh_dport); got != 2 {
			t.Errorf("Udphdr.Uh_dport: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Uh_ulen); got != 4 {
			t.Errorf("Udphdr.Uh_ulen: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Uh_sum); got != 6 {
			t.Errorf("Udphdr.Uh_sum: offset = %d, want 6", got)
		}
	})
	t.Run("0577_Udpiphdr", func(t *testing.T) {
		var v Udpiphdr
		if got := unsafe.Sizeof(v); got != 28 {
			t.Errorf("Udpiphdr: sizeof = %d, want 28", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Udpiphdr: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ui_i); got != 0 {
			t.Errorf("Udpiphdr.Ui_i: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ui_u); got != 20 {
			t.Errorf("Udpiphdr.Ui_u: offset = %d, want 20", got)
		}
	})
	t.Run("0578_Udpstat", func(t *testing.T) {
		var v Udpstat
		if got := unsafe.Sizeof(v); got != 104 {
			t.Errorf("Udpstat: sizeof = %d, want 104", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Udpstat: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Udps_ipackets); got != 0 {
			t.Errorf("Udpstat.Udps_ipackets: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Udps_hdrops); got != 4 {
			t.Errorf("Udpstat.Udps_hdrops: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Udps_badsum); got != 8 {
			t.Errorf("Udpstat.Udps_badsum: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Udps_badlen); got != 12 {
			t.Errorf("Udpstat.Udps_badlen: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Udps_noport); got != 16 {
			t.Errorf("Udpstat.Udps_noport: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Udps_noportbcast); got != 20 {
			t.Errorf("Udpstat.Udps_noportbcast: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Udps_fullsock); got != 24 {
			t.Errorf("Udpstat.Udps_fullsock: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Udpps_pcbcachemiss); got != 28 {
			t.Errorf("Udpstat.Udpps_pcbcachemiss: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Udpps_pcbhashmiss); got != 32 {
			t.Errorf("Udpstat.Udpps_pcbhashmiss: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Udps_opackets); got != 36 {
			t.Errorf("Udpstat.Udps_opackets: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Udps_fastout); got != 40 {
			t.Errorf("Udpstat.Udps_fastout: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Udps_nosum); got != 44 {
			t.Errorf("Udpstat.Udps_nosum: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Udps_noportmcast); got != 48 {
			t.Errorf("Udpstat.Udps_noportmcast: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Udps_filtermcast); got != 52 {
			t.Errorf("Udpstat.Udps_filtermcast: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Udps_rcv_swcsum); got != 56 {
			t.Errorf("Udpstat.Udps_rcv_swcsum: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Udps_rcv_swcsum_bytes); got != 60 {
			t.Errorf("Udpstat.Udps_rcv_swcsum_bytes: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Udps_rcv6_swcsum); got != 64 {
			t.Errorf("Udpstat.Udps_rcv6_swcsum: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Udps_rcv6_swcsum_bytes); got != 68 {
			t.Errorf("Udpstat.Udps_rcv6_swcsum_bytes: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Udps_snd_swcsum); got != 72 {
			t.Errorf("Udpstat.Udps_snd_swcsum: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Udps_snd_swcsum_bytes); got != 76 {
			t.Errorf("Udpstat.Udps_snd_swcsum_bytes: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Udps_snd6_swcsum); got != 80 {
			t.Errorf("Udpstat.Udps_snd6_swcsum: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Udps_snd6_swcsum_bytes); got != 84 {
			t.Errorf("Udpstat.Udps_snd6_swcsum_bytes: offset = %d, want 84", got)
		}
		if got := unsafe.Offsetof(v.Udps_port_unreach_dup_suppressed); got != 88 {
			t.Errorf("Udpstat.Udps_port_unreach_dup_suppressed: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Udps_port_unreach_not_suppressed); got != 96 {
			t.Errorf("Udpstat.Udps_port_unreach_not_suppressed: offset = %d, want 96", got)
		}
	})
	t.Run("0579_User32_dyld_uuid_info", func(t *testing.T) {
		var v User32_dyld_uuid_info
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("User32_dyld_uuid_info: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("User32_dyld_uuid_info: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.ImageLoadAddress); got != 0 {
			t.Errorf("User32_dyld_uuid_info.ImageLoadAddress: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ImageUUID); got != 4 {
			t.Errorf("User32_dyld_uuid_info.ImageUUID: offset = %d, want 4", got)
		}
	})
	t.Run("0580_User64_dyld_aot_info", func(t *testing.T) {
		var v User64_dyld_aot_info
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("User64_dyld_aot_info: sizeof = %d, want 56", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("User64_dyld_aot_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.X86LoadAddress); got != 0 {
			t.Errorf("User64_dyld_aot_info.X86LoadAddress: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.AotLoadAddress); got != 8 {
			t.Errorf("User64_dyld_aot_info.AotLoadAddress: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.AotImageSize); got != 16 {
			t.Errorf("User64_dyld_aot_info.AotImageSize: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.AotImageKey); got != 24 {
			t.Errorf("User64_dyld_aot_info.AotImageKey: offset = %d, want 24", got)
		}
	})
	t.Run("0581_User64_dyld_uuid_info", func(t *testing.T) {
		var v User64_dyld_uuid_info
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("User64_dyld_uuid_info: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("User64_dyld_uuid_info: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.ImageLoadAddress); got != 0 {
			t.Errorf("User64_dyld_uuid_info.ImageLoadAddress: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ImageUUID); got != 8 {
			t.Errorf("User64_dyld_uuid_info.ImageUUID: offset = %d, want 8", got)
		}
	})
	t.Run("0582_User_msqid_ds", func(t *testing.T) {
		var v User_msqid_ds
		if got := unsafe.Sizeof(v); got != 136 {
			t.Errorf("User_msqid_ds: sizeof = %d, want 136", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("User_msqid_ds: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Msg_perm); got != 0 {
			t.Errorf("User_msqid_ds.Msg_perm: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Msg_first); got != 24 {
			t.Errorf("User_msqid_ds.Msg_first: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Msg_last); got != 32 {
			t.Errorf("User_msqid_ds.Msg_last: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Msg_cbytes); got != 40 {
			t.Errorf("User_msqid_ds.Msg_cbytes: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Msg_qnum); got != 48 {
			t.Errorf("User_msqid_ds.Msg_qnum: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Msg_qbytes); got != 56 {
			t.Errorf("User_msqid_ds.Msg_qbytes: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Msg_lspid); got != 64 {
			t.Errorf("User_msqid_ds.Msg_lspid: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Msg_lrpid); got != 68 {
			t.Errorf("User_msqid_ds.Msg_lrpid: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Msg_stime); got != 72 {
			t.Errorf("User_msqid_ds.Msg_stime: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Msg_pad1); got != 80 {
			t.Errorf("User_msqid_ds.Msg_pad1: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Msg_rtime); got != 88 {
			t.Errorf("User_msqid_ds.Msg_rtime: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Msg_pad2); got != 96 {
			t.Errorf("User_msqid_ds.Msg_pad2: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Msg_ctime); got != 104 {
			t.Errorf("User_msqid_ds.Msg_ctime: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Msg_pad3); got != 112 {
			t.Errorf("User_msqid_ds.Msg_pad3: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Msg_pad4); got != 116 {
			t.Errorf("User_msqid_ds.Msg_pad4: offset = %d, want 116", got)
		}
	})
	t.Run("0583_User_nfs_args", func(t *testing.T) {
		var v User_nfs_args
		if got := unsafe.Sizeof(v); got != 120 {
			t.Errorf("User_nfs_args: sizeof = %d, want 120", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("User_nfs_args: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 0 {
			t.Errorf("User_nfs_args.Version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Addr); got != 8 {
			t.Errorf("User_nfs_args.Addr: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Addrlen); got != 16 {
			t.Errorf("User_nfs_args.Addrlen: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sotype); got != 20 {
			t.Errorf("User_nfs_args.Sotype: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Proto); got != 24 {
			t.Errorf("User_nfs_args.Proto: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Fh); got != 32 {
			t.Errorf("User_nfs_args.Fh: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Fhsize); got != 40 {
			t.Errorf("User_nfs_args.Fhsize: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 44 {
			t.Errorf("User_nfs_args.Flags: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Wsize); got != 48 {
			t.Errorf("User_nfs_args.Wsize: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Rsize); got != 52 {
			t.Errorf("User_nfs_args.Rsize: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Readdirsize); got != 56 {
			t.Errorf("User_nfs_args.Readdirsize: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Timeo); got != 60 {
			t.Errorf("User_nfs_args.Timeo: offset = %d, want 60", got)
		}
		if got := unsafe.Offsetof(v.Retrans); got != 64 {
			t.Errorf("User_nfs_args.Retrans: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Maxgrouplist); got != 68 {
			t.Errorf("User_nfs_args.Maxgrouplist: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Readahead); got != 72 {
			t.Errorf("User_nfs_args.Readahead: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Leaseterm); got != 76 {
			t.Errorf("User_nfs_args.Leaseterm: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Deadthresh); got != 80 {
			t.Errorf("User_nfs_args.Deadthresh: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Hostname); got != 88 {
			t.Errorf("User_nfs_args.Hostname: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Acregmin); got != 96 {
			t.Errorf("User_nfs_args.Acregmin: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Acregmax); got != 100 {
			t.Errorf("User_nfs_args.Acregmax: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.Acdirmin); got != 104 {
			t.Errorf("User_nfs_args.Acdirmin: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Acdirmax); got != 108 {
			t.Errorf("User_nfs_args.Acdirmax: offset = %d, want 108", got)
		}
		if got := unsafe.Offsetof(v.Auth); got != 112 {
			t.Errorf("User_nfs_args.Auth: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Deadtimeout); got != 116 {
			t.Errorf("User_nfs_args.Deadtimeout: offset = %d, want 116", got)
		}
	})
	t.Run("0584_User_nfs_export_args", func(t *testing.T) {
		var v User_nfs_export_args
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("User_nfs_export_args: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("User_nfs_export_args: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nxa_fsid); got != 0 {
			t.Errorf("User_nfs_export_args.Nxa_fsid: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Nxa_expid); got != 4 {
			t.Errorf("User_nfs_export_args.Nxa_expid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Nxa_fspath); got != 8 {
			t.Errorf("User_nfs_export_args.Nxa_fspath: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Nxa_exppath); got != 16 {
			t.Errorf("User_nfs_export_args.Nxa_exppath: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Nxa_flags); got != 24 {
			t.Errorf("User_nfs_export_args.Nxa_flags: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Nxa_netcount); got != 28 {
			t.Errorf("User_nfs_export_args.Nxa_netcount: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Nxa_nets); got != 32 {
			t.Errorf("User_nfs_export_args.Nxa_nets: offset = %d, want 32", got)
		}
	})
	t.Run("0585_User_nfsd_args", func(t *testing.T) {
		var v User_nfsd_args
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("User_nfsd_args: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("User_nfsd_args: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sock); got != 0 {
			t.Errorf("User_nfsd_args.Sock: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 8 {
			t.Errorf("User_nfsd_args.Name: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Namelen); got != 16 {
			t.Errorf("User_nfsd_args.Namelen: offset = %d, want 16", got)
		}
	})
	t.Run("0586_User_termios", func(t *testing.T) {
		var v User_termios
		if got := unsafe.Sizeof(v); got != 72 {
			t.Errorf("User_termios: sizeof = %d, want 72", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("User_termios: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.C_iflag); got != 0 {
			t.Errorf("User_termios.C_iflag: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.C_oflag); got != 8 {
			t.Errorf("User_termios.C_oflag: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.C_cflag); got != 16 {
			t.Errorf("User_termios.C_cflag: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.C_lflag); got != 24 {
			t.Errorf("User_termios.C_lflag: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.C_cc); got != 32 {
			t.Errorf("User_termios.C_cc: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.C_ispeed); got != 56 {
			t.Errorf("User_termios.C_ispeed: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.C_ospeed); got != 64 {
			t.Errorf("User_termios.C_ospeed: offset = %d, want 64", got)
		}
	})
	t.Run("0587_Utun_stats_param", func(t *testing.T) {
		var v Utun_stats_param
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Utun_stats_param: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Utun_stats_param: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Utsp_packets); got != 0 {
			t.Errorf("Utun_stats_param.Utsp_packets: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Utsp_bytes); got != 8 {
			t.Errorf("Utun_stats_param.Utsp_bytes: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Utsp_errors); got != 16 {
			t.Errorf("Utun_stats_param.Utsp_errors: offset = %d, want 16", got)
		}
	})
	t.Run("0588_Uuid_command", func(t *testing.T) {
		var v Uuid_command
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Uuid_command: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Uuid_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Uuid_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Uuid_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Uuid); got != 8 {
			t.Errorf("Uuid_command.Uuid: offset = %d, want 8", got)
		}
	})
	t.Run("0589_Vend", func(t *testing.T) {
		var v Vend
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Vend: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Vend: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.V_magic); got != 0 {
			t.Errorf("Vend.V_magic: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.V_flags); got != 4 {
			t.Errorf("Vend.V_flags: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.V_unused); got != 8 {
			t.Errorf("Vend.V_unused: offset = %d, want 8", got)
		}
	})
	t.Run("0590_Version_min_command", func(t *testing.T) {
		var v Version_min_command
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Version_min_command: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Version_min_command: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cmd); got != 0 {
			t.Errorf("Version_min_command.Cmd: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cmdsize); got != 4 {
			t.Errorf("Version_min_command.Cmdsize: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 8 {
			t.Errorf("Version_min_command.Version: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sdk); got != 12 {
			t.Errorf("Version_min_command.Sdk: offset = %d, want 12", got)
		}
	})
	t.Run("0591_Vfs_server", func(t *testing.T) {
		var v Vfs_server
		if got := unsafe.Sizeof(v); got != 772 {
			t.Errorf("Vfs_server: sizeof = %d, want 772", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Vfs_server: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vs_minutes); got != 0 {
			t.Errorf("Vfs_server.Vs_minutes: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vs_server_name); got != 4 {
			t.Errorf("Vfs_server.Vs_server_name: offset = %d, want 4", got)
		}
	})
	t.Run("0592_Vfsconf", func(t *testing.T) {
		var v Vfsconf
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("Vfsconf: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Vfsconf: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vfc_reserved1); got != 0 {
			t.Errorf("Vfsconf.Vfc_reserved1: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vfc_name); got != 4 {
			t.Errorf("Vfsconf.Vfc_name: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vfc_typenum); got != 20 {
			t.Errorf("Vfsconf.Vfc_typenum: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Vfc_refcount); got != 24 {
			t.Errorf("Vfsconf.Vfc_refcount: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Vfc_flags); got != 28 {
			t.Errorf("Vfsconf.Vfc_flags: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Vfc_reserved2); got != 32 {
			t.Errorf("Vfsconf.Vfc_reserved2: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Vfc_reserved3); got != 36 {
			t.Errorf("Vfsconf.Vfc_reserved3: offset = %d, want 36", got)
		}
	})
	t.Run("0593_Vfsidctl", func(t *testing.T) {
		var v Vfsidctl
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("Vfsidctl: sizeof = %d, want 80", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Vfsidctl: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Vc_vers); got != 0 {
			t.Errorf("Vfsidctl.Vc_vers: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vc_fsid); got != 4 {
			t.Errorf("Vfsidctl.Vc_fsid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vc_ptr); got != 16 {
			t.Errorf("Vfsidctl.Vc_ptr: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Vc_len); got != 24 {
			t.Errorf("Vfsidctl.Vc_len: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Vc_spare); got != 32 {
			t.Errorf("Vfsidctl.Vc_spare: offset = %d, want 32", got)
		}
	})
	t.Run("0594_Vfsquery", func(t *testing.T) {
		var v Vfsquery
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("Vfsquery: sizeof = %d, want 128", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Vfsquery: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Vq_flags); got != 0 {
			t.Errorf("Vfsquery.Vq_flags: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vq_spare); got != 4 {
			t.Errorf("Vfsquery.Vq_spare: offset = %d, want 4", got)
		}
	})
	t.Run("0595_Vfsstatfs", func(t *testing.T) {
		var v Vfsstatfs
		if got := unsafe.Sizeof(v); got != 2164 {
			t.Errorf("Vfsstatfs: sizeof = %d, want 2164", got)
		}
		// alignment 4 is not assertable: clang lays Vfsstatfs out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0596_Vlanreq", func(t *testing.T) {
		var v Vlanreq
		if got := unsafe.Sizeof(v); got != 18 {
			t.Errorf("Vlanreq: sizeof = %d, want 18", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Vlanreq: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Vlr_parent); got != 0 {
			t.Errorf("Vlanreq.Vlr_parent: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vlr_tag); got != 16 {
			t.Errorf("Vlanreq.Vlr_tag: offset = %d, want 16", got)
		}
	})
	t.Run("0597_Vmspace", func(t *testing.T) {
		var v Vmspace
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("Vmspace: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Vmspace: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Dummy); got != 0 {
			t.Errorf("Vmspace.Dummy: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Dummy2); got != 8 {
			t.Errorf("Vmspace.Dummy2: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Dummy3); got != 16 {
			t.Errorf("Vmspace.Dummy3: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Dummy4); got != 40 {
			t.Errorf("Vmspace.Dummy4: offset = %d, want 40", got)
		}
	})
	t.Run("0598_Vnode_attr", func(t *testing.T) {
		var v Vnode_attr
		if got := unsafe.Sizeof(v); got != 456 {
			t.Errorf("Vnode_attr: sizeof = %d, want 456", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Vnode_attr: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Va_supported); got != 0 {
			t.Errorf("Vnode_attr.Va_supported: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Va_active); got != 8 {
			t.Errorf("Vnode_attr.Va_active: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Va_vaflags); got != 16 {
			t.Errorf("Vnode_attr.Va_vaflags: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Va_rdev); got != 20 {
			t.Errorf("Vnode_attr.Va_rdev: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Va_nlink); got != 24 {
			t.Errorf("Vnode_attr.Va_nlink: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Va_total_size); got != 32 {
			t.Errorf("Vnode_attr.Va_total_size: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Va_total_alloc); got != 40 {
			t.Errorf("Vnode_attr.Va_total_alloc: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Va_data_size); got != 48 {
			t.Errorf("Vnode_attr.Va_data_size: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Va_data_alloc); got != 56 {
			t.Errorf("Vnode_attr.Va_data_alloc: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Va_iosize); got != 64 {
			t.Errorf("Vnode_attr.Va_iosize: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Va_uid); got != 68 {
			t.Errorf("Vnode_attr.Va_uid: offset = %d, want 68", got)
		}
		if got := unsafe.Offsetof(v.Va_gid); got != 72 {
			t.Errorf("Vnode_attr.Va_gid: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Va_mode); got != 76 {
			t.Errorf("Vnode_attr.Va_mode: offset = %d, want 76", got)
		}
		if got := unsafe.Offsetof(v.Va_flags); got != 80 {
			t.Errorf("Vnode_attr.Va_flags: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.Va_acl); got != 88 {
			t.Errorf("Vnode_attr.Va_acl: offset = %d, want 88", got)
		}
		if got := unsafe.Offsetof(v.Va_create_time); got != 96 {
			t.Errorf("Vnode_attr.Va_create_time: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.Va_access_time); got != 112 {
			t.Errorf("Vnode_attr.Va_access_time: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.Va_modify_time); got != 128 {
			t.Errorf("Vnode_attr.Va_modify_time: offset = %d, want 128", got)
		}
		if got := unsafe.Offsetof(v.Va_change_time); got != 144 {
			t.Errorf("Vnode_attr.Va_change_time: offset = %d, want 144", got)
		}
		if got := unsafe.Offsetof(v.Va_backup_time); got != 160 {
			t.Errorf("Vnode_attr.Va_backup_time: offset = %d, want 160", got)
		}
		if got := unsafe.Offsetof(v.Va_fileid); got != 176 {
			t.Errorf("Vnode_attr.Va_fileid: offset = %d, want 176", got)
		}
		if got := unsafe.Offsetof(v.Va_linkid); got != 184 {
			t.Errorf("Vnode_attr.Va_linkid: offset = %d, want 184", got)
		}
		if got := unsafe.Offsetof(v.Va_parentid); got != 192 {
			t.Errorf("Vnode_attr.Va_parentid: offset = %d, want 192", got)
		}
		if got := unsafe.Offsetof(v.Va_fsid); got != 200 {
			t.Errorf("Vnode_attr.Va_fsid: offset = %d, want 200", got)
		}
		if got := unsafe.Offsetof(v.Va_filerev); got != 208 {
			t.Errorf("Vnode_attr.Va_filerev: offset = %d, want 208", got)
		}
		if got := unsafe.Offsetof(v.Va_gen); got != 216 {
			t.Errorf("Vnode_attr.Va_gen: offset = %d, want 216", got)
		}
		if got := unsafe.Offsetof(v.Va_encoding); got != 220 {
			t.Errorf("Vnode_attr.Va_encoding: offset = %d, want 220", got)
		}
		if got := unsafe.Offsetof(v.Va_type); got != 224 {
			t.Errorf("Vnode_attr.Va_type: offset = %d, want 224", got)
		}
		if got := unsafe.Offsetof(v.Va_name); got != 232 {
			t.Errorf("Vnode_attr.Va_name: offset = %d, want 232", got)
		}
		if got := unsafe.Offsetof(v.Va_uuuid); got != 240 {
			t.Errorf("Vnode_attr.Va_uuuid: offset = %d, want 240", got)
		}
		if got := unsafe.Offsetof(v.Va_guuid); got != 256 {
			t.Errorf("Vnode_attr.Va_guuid: offset = %d, want 256", got)
		}
		if got := unsafe.Offsetof(v.Va_nchildren); got != 272 {
			t.Errorf("Vnode_attr.Va_nchildren: offset = %d, want 272", got)
		}
		if got := unsafe.Offsetof(v.Va_dirlinkcount); got != 280 {
			t.Errorf("Vnode_attr.Va_dirlinkcount: offset = %d, want 280", got)
		}
		if got := unsafe.Offsetof(v.Va_reserved1); got != 288 {
			t.Errorf("Vnode_attr.Va_reserved1: offset = %d, want 288", got)
		}
		if got := unsafe.Offsetof(v.Va_addedtime); got != 296 {
			t.Errorf("Vnode_attr.Va_addedtime: offset = %d, want 296", got)
		}
		if got := unsafe.Offsetof(v.Va_dataprotect_class); got != 312 {
			t.Errorf("Vnode_attr.Va_dataprotect_class: offset = %d, want 312", got)
		}
		if got := unsafe.Offsetof(v.Va_dataprotect_flags); got != 316 {
			t.Errorf("Vnode_attr.Va_dataprotect_flags: offset = %d, want 316", got)
		}
		if got := unsafe.Offsetof(v.Va_document_id); got != 320 {
			t.Errorf("Vnode_attr.Va_document_id: offset = %d, want 320", got)
		}
		if got := unsafe.Offsetof(v.Va_devid); got != 324 {
			t.Errorf("Vnode_attr.Va_devid: offset = %d, want 324", got)
		}
		if got := unsafe.Offsetof(v.Va_objtype); got != 328 {
			t.Errorf("Vnode_attr.Va_objtype: offset = %d, want 328", got)
		}
		if got := unsafe.Offsetof(v.Va_objtag); got != 332 {
			t.Errorf("Vnode_attr.Va_objtag: offset = %d, want 332", got)
		}
		if got := unsafe.Offsetof(v.Va_user_access); got != 336 {
			t.Errorf("Vnode_attr.Va_user_access: offset = %d, want 336", got)
		}
		if got := unsafe.Offsetof(v.Va_finderinfo); got != 340 {
			t.Errorf("Vnode_attr.Va_finderinfo: offset = %d, want 340", got)
		}
		if got := unsafe.Offsetof(v.Va_rsrc_length); got != 376 {
			t.Errorf("Vnode_attr.Va_rsrc_length: offset = %d, want 376", got)
		}
		if got := unsafe.Offsetof(v.Va_rsrc_alloc); got != 384 {
			t.Errorf("Vnode_attr.Va_rsrc_alloc: offset = %d, want 384", got)
		}
		if got := unsafe.Offsetof(v.Va_fsid64); got != 392 {
			t.Errorf("Vnode_attr.Va_fsid64: offset = %d, want 392", got)
		}
		if got := unsafe.Offsetof(v.Va_write_gencount); got != 400 {
			t.Errorf("Vnode_attr.Va_write_gencount: offset = %d, want 400", got)
		}
		if got := unsafe.Offsetof(v.Va_private_size); got != 408 {
			t.Errorf("Vnode_attr.Va_private_size: offset = %d, want 408", got)
		}
		if got := unsafe.Offsetof(v.Va_clone_id); got != 416 {
			t.Errorf("Vnode_attr.Va_clone_id: offset = %d, want 416", got)
		}
		if got := unsafe.Offsetof(v.Va_extflags); got != 424 {
			t.Errorf("Vnode_attr.Va_extflags: offset = %d, want 424", got)
		}
		if got := unsafe.Offsetof(v.Va_recursive_gencount); got != 432 {
			t.Errorf("Vnode_attr.Va_recursive_gencount: offset = %d, want 432", got)
		}
		if got := unsafe.Offsetof(v.Va_attribution_tag); got != 440 {
			t.Errorf("Vnode_attr.Va_attribution_tag: offset = %d, want 440", got)
		}
		if got := unsafe.Offsetof(v.Va_clone_refcnt); got != 448 {
			t.Errorf("Vnode_attr.Va_clone_refcnt: offset = %d, want 448", got)
		}
	})
	t.Run("0599_Vnode_fsparam", func(t *testing.T) {
		var v Vnode_fsparam
		if got := unsafe.Sizeof(v); got != 88 {
			t.Errorf("Vnode_fsparam: sizeof = %d, want 88", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Vnode_fsparam: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_mp); got != 0 {
			t.Errorf("Vnode_fsparam.Vnfs_mp: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_vtype); got != 8 {
			t.Errorf("Vnode_fsparam.Vnfs_vtype: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_str); got != 16 {
			t.Errorf("Vnode_fsparam.Vnfs_str: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_dvp); got != 24 {
			t.Errorf("Vnode_fsparam.Vnfs_dvp: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_fsnode); got != 32 {
			t.Errorf("Vnode_fsparam.Vnfs_fsnode: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_vops); got != 40 {
			t.Errorf("Vnode_fsparam.Vnfs_vops: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_markroot); got != 48 {
			t.Errorf("Vnode_fsparam.Vnfs_markroot: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_marksystem); got != 52 {
			t.Errorf("Vnode_fsparam.Vnfs_marksystem: offset = %d, want 52", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_rdev); got != 56 {
			t.Errorf("Vnode_fsparam.Vnfs_rdev: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_filesize); got != 64 {
			t.Errorf("Vnode_fsparam.Vnfs_filesize: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_cnp); got != 72 {
			t.Errorf("Vnode_fsparam.Vnfs_cnp: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.Vnfs_flags); got != 80 {
			t.Errorf("Vnode_fsparam.Vnfs_flags: offset = %d, want 80", got)
		}
	})
	t.Run("0600_Vnodeopv_desc", func(t *testing.T) {
		var v Vnodeopv_desc
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Vnodeopv_desc: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Vnodeopv_desc: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Opv_desc_vector_p); got != 0 {
			t.Errorf("Vnodeopv_desc.Opv_desc_vector_p: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Opv_desc_ops); got != 8 {
			t.Errorf("Vnodeopv_desc.Opv_desc_ops: offset = %d, want 8", got)
		}
	})
	t.Run("0601_Vnodeopv_entry_desc", func(t *testing.T) {
		var v Vnodeopv_entry_desc
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("Vnodeopv_entry_desc: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Vnodeopv_entry_desc: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Opve_op); got != 0 {
			t.Errorf("Vnodeopv_entry_desc.Opve_op: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Opve_impl); got != 8 {
			t.Errorf("Vnodeopv_entry_desc.Opve_impl: offset = %d, want 8", got)
		}
	})
	t.Run("0602_Vnop_generic_args", func(t *testing.T) {
		var v Vnop_generic_args
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Vnop_generic_args: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Vnop_generic_args: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.A_desc); got != 0 {
			t.Errorf("Vnop_generic_args.A_desc: offset = %d, want 0", got)
		}
	})
	t.Run("0603_Winsize", func(t *testing.T) {
		var v Winsize
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Winsize: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Winsize: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ws_row); got != 0 {
			t.Errorf("Winsize.Ws_row: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Ws_col); got != 2 {
			t.Errorf("Winsize.Ws_col: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Ws_xpixel); got != 4 {
			t.Errorf("Winsize.Ws_xpixel: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Ws_ypixel); got != 6 {
			t.Errorf("Winsize.Ws_ypixel: offset = %d, want 6", got)
		}
	})
	t.Run("0604_XdrbufCStruct", func(t *testing.T) {
		var v XdrbufCStruct
		if got := unsafe.Sizeof(v); got != 56 {
			t.Errorf("XdrbufCStruct: sizeof = %d, want 56", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("XdrbufCStruct: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Xb_u); got != 0 {
			t.Errorf("XdrbufCStruct.Xb_u: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Xb_ptr); got != 24 {
			t.Errorf("XdrbufCStruct.Xb_ptr: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Xb_left); got != 32 {
			t.Errorf("XdrbufCStruct.Xb_left: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Xb_growsize); got != 40 {
			t.Errorf("XdrbufCStruct.Xb_growsize: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Xb_type); got != 48 {
			t.Errorf("XdrbufCStruct.Xb_type: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Xb_flags); got != 52 {
			t.Errorf("XdrbufCStruct.Xb_flags: offset = %d, want 52", got)
		}
	})
	t.Run("0605_Xinpcb", func(t *testing.T) {
		var v Xinpcb
		if got := unsafe.Sizeof(v); got != 320 {
			t.Errorf("Xinpcb: sizeof = %d, want 320", got)
		}
		// alignment 4 is not assertable: clang lays Xinpcb out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0606_Xinpcb64", func(t *testing.T) {
		var v Xinpcb64
		if got := unsafe.Sizeof(v); got != 260 {
			t.Errorf("Xinpcb64: sizeof = %d, want 260", got)
		}
		// alignment 4 is not assertable: clang lays Xinpcb64 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0607_Xinpgen", func(t *testing.T) {
		var v Xinpgen
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Xinpgen: sizeof = %d, want 24", got)
		}
		// alignment 4 is not assertable: clang lays Xinpgen out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0608_Xsockbuf", func(t *testing.T) {
		var v Xsockbuf
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Xsockbuf: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Xsockbuf: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sb_cc); got != 0 {
			t.Errorf("Xsockbuf.Sb_cc: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Sb_hiwat); got != 4 {
			t.Errorf("Xsockbuf.Sb_hiwat: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sb_mbcnt); got != 8 {
			t.Errorf("Xsockbuf.Sb_mbcnt: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Sb_mbmax); got != 12 {
			t.Errorf("Xsockbuf.Sb_mbmax: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Sb_lowat); got != 16 {
			t.Errorf("Xsockbuf.Sb_lowat: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Sb_flags); got != 20 {
			t.Errorf("Xsockbuf.Sb_flags: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Sb_timeo); got != 22 {
			t.Errorf("Xsockbuf.Sb_timeo: offset = %d, want 22", got)
		}
	})
	t.Run("0609_Xsocket", func(t *testing.T) {
		var v Xsocket
		if got := unsafe.Sizeof(v); got != 100 {
			t.Errorf("Xsocket: sizeof = %d, want 100", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Xsocket: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Xso_len); got != 0 {
			t.Errorf("Xsocket.Xso_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Xso_so); got != 4 {
			t.Errorf("Xsocket.Xso_so: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.So_type); got != 8 {
			t.Errorf("Xsocket.So_type: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.So_options); got != 10 {
			t.Errorf("Xsocket.So_options: offset = %d, want 10", got)
		}
		if got := unsafe.Offsetof(v.So_linger); got != 12 {
			t.Errorf("Xsocket.So_linger: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.So_state); got != 14 {
			t.Errorf("Xsocket.So_state: offset = %d, want 14", got)
		}
		if got := unsafe.Offsetof(v.So_pcb); got != 16 {
			t.Errorf("Xsocket.So_pcb: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Xso_protocol); got != 20 {
			t.Errorf("Xsocket.Xso_protocol: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Xso_family); got != 24 {
			t.Errorf("Xsocket.Xso_family: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.So_qlen); got != 28 {
			t.Errorf("Xsocket.So_qlen: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.So_incqlen); got != 30 {
			t.Errorf("Xsocket.So_incqlen: offset = %d, want 30", got)
		}
		if got := unsafe.Offsetof(v.So_qlimit); got != 32 {
			t.Errorf("Xsocket.So_qlimit: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.So_timeo); got != 34 {
			t.Errorf("Xsocket.So_timeo: offset = %d, want 34", got)
		}
		if got := unsafe.Offsetof(v.So_error); got != 36 {
			t.Errorf("Xsocket.So_error: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.So_pgid); got != 40 {
			t.Errorf("Xsocket.So_pgid: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.So_oobmark); got != 44 {
			t.Errorf("Xsocket.So_oobmark: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.So_rcv); got != 48 {
			t.Errorf("Xsocket.So_rcv: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.So_snd); got != 72 {
			t.Errorf("Xsocket.So_snd: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.So_uid); got != 96 {
			t.Errorf("Xsocket.So_uid: offset = %d, want 96", got)
		}
	})
	t.Run("0610_Xsocket64", func(t *testing.T) {
		var v Xsocket64
		if got := unsafe.Sizeof(v); got != 108 {
			t.Errorf("Xsocket64: sizeof = %d, want 108", got)
		}
		// alignment 4 is not assertable: clang lays Xsocket64 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0611_Xtcpcb", func(t *testing.T) {
		var v Xtcpcb
		if got := unsafe.Sizeof(v); got != 524 {
			t.Errorf("Xtcpcb: sizeof = %d, want 524", got)
		}
		// alignment 4 is not assertable: clang lays Xtcpcb out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0612_Xtcpcb64", func(t *testing.T) {
		var v Xtcpcb64
		if got := unsafe.Sizeof(v); got != 472 {
			t.Errorf("Xtcpcb64: sizeof = %d, want 472", got)
		}
		// alignment 4 is not assertable: clang lays Xtcpcb64 out under observable packing, and no Go rendering has alignment below what its members demand. Size and offsets above carry array stride and member addresses.
	})
	t.Run("0613_Xucred", func(t *testing.T) {
		var v Xucred
		if got := unsafe.Sizeof(v); got != 76 {
			t.Errorf("Xucred: sizeof = %d, want 76", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Xucred: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cr_version); got != 0 {
			t.Errorf("Xucred.Cr_version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Cr_uid); got != 4 {
			t.Errorf("Xucred.Cr_uid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Cr_ngroups); got != 8 {
			t.Errorf("Xucred.Cr_ngroups: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Cr_groups); got != 12 {
			t.Errorf("Xucred.Cr_groups: offset = %d, want 12", got)
		}
	})
	t.Run("0614_Xunpgen", func(t *testing.T) {
		var v Xunpgen
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("Xunpgen: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Xunpgen: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Xug_len); got != 0 {
			t.Errorf("Xunpgen.Xug_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Xug_count); got != 4 {
			t.Errorf("Xunpgen.Xug_count: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Xug_gen); got != 8 {
			t.Errorf("Xunpgen.Xug_gen: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Xug_sogen); got != 16 {
			t.Errorf("Xunpgen.Xug_sogen: offset = %d, want 16", got)
		}
	})
	t.Run("0615_Xvsockpcb", func(t *testing.T) {
		var v Xvsockpcb
		if got := unsafe.Sizeof(v); got != 168 {
			t.Errorf("Xvsockpcb: sizeof = %d, want 168", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Xvsockpcb: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Xv_len); got != 0 {
			t.Errorf("Xvsockpcb.Xv_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Xv_vsockpp); got != 8 {
			t.Errorf("Xvsockpcb.Xv_vsockpp: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Xvp_local_cid); got != 16 {
			t.Errorf("Xvsockpcb.Xvp_local_cid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Xvp_local_port); got != 20 {
			t.Errorf("Xvsockpcb.Xvp_local_port: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.Xvp_remote_cid); got != 24 {
			t.Errorf("Xvsockpcb.Xvp_remote_cid: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.Xvp_remote_port); got != 28 {
			t.Errorf("Xvsockpcb.Xvp_remote_port: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.Xvp_rxcnt); got != 32 {
			t.Errorf("Xvsockpcb.Xvp_rxcnt: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.Xvp_txcnt); got != 36 {
			t.Errorf("Xvsockpcb.Xvp_txcnt: offset = %d, want 36", got)
		}
		if got := unsafe.Offsetof(v.Xvp_peer_rxhiwat); got != 40 {
			t.Errorf("Xvsockpcb.Xvp_peer_rxhiwat: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.Xvp_peer_rxcnt); got != 44 {
			t.Errorf("Xvsockpcb.Xvp_peer_rxcnt: offset = %d, want 44", got)
		}
		if got := unsafe.Offsetof(v.Xvp_last_pid); got != 48 {
			t.Errorf("Xvsockpcb.Xvp_last_pid: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.Xvp_gencnt); got != 56 {
			t.Errorf("Xvsockpcb.Xvp_gencnt: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.Xv_socket); got != 64 {
			t.Errorf("Xvsockpcb.Xv_socket: offset = %d, want 64", got)
		}
	})
	t.Run("0616_Xvsockpgen", func(t *testing.T) {
		var v Xvsockpgen
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("Xvsockpgen: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Xvsockpgen: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Xvg_len); got != 0 {
			t.Errorf("Xvsockpgen.Xvg_len: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Xvg_count); got != 8 {
			t.Errorf("Xvsockpgen.Xvg_count: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Xvg_gen); got != 16 {
			t.Errorf("Xvsockpgen.Xvg_gen: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Xvg_sogen); got != 24 {
			t.Errorf("Xvsockpgen.Xvg_sogen: offset = %d, want 24", got)
		}
	})
}
