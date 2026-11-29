package rdma

import (
	"syscall"
	"testing"
)

func TestErrnoTextDarwinNotSupported(t *testing.T) {
	if got, want := ErrnoText(int(syscall.ENOTSUP)), "errno 45 (ENOTSUP)"; got != want {
		t.Fatalf("ErrnoText(ENOTSUP) = %q, want %q", got, want)
	}
	if got, want := ErrnoName(int(syscall.ENOTSUP)), "ENOTSUP"; got != want {
		t.Fatalf("ErrnoName(ENOTSUP) = %q, want %q", got, want)
	}
	if got, want := ErrnoText(102), "errno 102 (EOPNOTSUPP)"; got != want {
		t.Fatalf("ErrnoText(EOPNOTSUPP) = %q, want %q", got, want)
	}
	if got, want := ErrnoName(102), "EOPNOTSUPP"; got != want {
		t.Fatalf("ErrnoName(EOPNOTSUPP) = %q, want %q", got, want)
	}
	for _, errno := range []int{int(syscall.ENOTSUP), 102} {
		if !IsUnsupportedErrno(errno) {
			t.Fatalf("IsUnsupportedErrno(%d) = false, want true", errno)
		}
	}
	if IsUnsupportedErrno(22) {
		t.Fatal("IsUnsupportedErrno(EINVAL) = true, want false")
	}
}

func TestErrnoTextSignedAndUint32Wrapped(t *testing.T) {
	neg12Uint32 := int(uint32(0xfffffff4)) // 4294967284 == uint32(-12)
	tests := []struct {
		in       int
		wantText string
		wantName string
	}{
		{int(syscall.ENOMEM), "errno 12 (ENOMEM)", "ENOMEM"},
		{-int(syscall.ENOMEM), "errno 12 (ENOMEM)", "ENOMEM"},
		{neg12Uint32, "errno 12 (ENOMEM)", "ENOMEM"},
		{-int(syscall.EINVAL), "errno 22 (EINVAL)", "EINVAL"},
		{int(uint32(0xffffffea)), "errno 22 (EINVAL)", "EINVAL"},
		{-int(syscall.ENOTSUP), "errno 45 (ENOTSUP)", "ENOTSUP"},
		{int(uint32(0xffffffd3)), "errno 45 (ENOTSUP)", "ENOTSUP"},
	}
	for _, tt := range tests {
		if got := ErrnoText(tt.in); got != tt.wantText {
			t.Errorf("ErrnoText(%d) = %q, want %q", tt.in, got, tt.wantText)
		}
		if got := ErrnoName(tt.in); got != tt.wantName {
			t.Errorf("ErrnoName(%d) = %q, want %q", tt.in, got, tt.wantName)
		}
	}
	if !IsUnsupportedErrno(-int(syscall.ENOTSUP)) {
		t.Fatal("IsUnsupportedErrno(-ENOTSUP) = false, want true")
	}
	if !IsUnsupportedErrno(int(uint32(0xffffffd3))) {
		t.Fatal("IsUnsupportedErrno(uint32(-ENOTSUP)) = false, want true")
	}
}
