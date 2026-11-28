//go:build darwin

package libproc

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestStructSizes(t *testing.T) {
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"cProcBSDInfo", unsafe.Sizeof(cProcBSDInfo{}), 136},
		{"cProcTaskInfo", unsafe.Sizeof(cProcTaskInfo{}), 96},
		{"cProcTaskAllInfo", unsafe.Sizeof(cProcTaskAllInfo{}), 232},
		{"cProcFDInfo", unsafe.Sizeof(cProcFDInfo{}), 8},
		{"cProcFileInfo", unsafe.Sizeof(cProcFileInfo{}), 24},
		{"cVinfoStat", unsafe.Sizeof(cVinfoStat{}), 136},
		{"cVnodeInfo", unsafe.Sizeof(cVnodeInfo{}), 152},
		{"cVnodeInfoPath", unsafe.Sizeof(cVnodeInfoPath{}), 1176},
		{"cVnodeFDInfoWithPath", unsafe.Sizeof(cVnodeFDInfoWithPath{}), 1200},
		{"cProcVnodePathInfo", unsafe.Sizeof(cProcVnodePathInfo{}), 2352},
		{"cPipeInfo", unsafe.Sizeof(cPipeInfo{}), 160},
		{"cPipeFDInfo", unsafe.Sizeof(cPipeFDInfo{}), 184},
		{"cSockbufInfo", unsafe.Sizeof(cSockbufInfo{}), 24},
		{"cInSockInfo", unsafe.Sizeof(cInSockInfo{}), 80},
		{"cTCPSockInfo", unsafe.Sizeof(cTCPSockInfo{}), 120},
		{"cUnSockInfo", unsafe.Sizeof(cUnSockInfo{}), 528},
		{"cVSockSockInfo", unsafe.Sizeof(cVSockSockInfo{}), 16},
		{"cSocketInfo", unsafe.Sizeof(cSocketInfo{}), 768},
		{"cSocketFDInfo", unsafe.Sizeof(cSocketFDInfo{}), 792},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("sizeof(%s) = %d, want %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestListPIDs(t *testing.T) {
	pid := os.Getpid()
	ppid := os.Getppid()

	all, err := ListAllPIDs()
	if err != nil {
		t.Fatalf("ListAllPIDs: %v", err)
	}
	if !slices.Contains(all, pid) {
		t.Errorf("ListAllPIDs did not include current pid %d (count=%d)", pid, len(all))
	}
	if ppid > 0 && !slices.Contains(all, ppid) {
		t.Errorf("ListAllPIDs did not include parent pid %d", ppid)
	}

	children, err := ListPIDs(PPIDOnly, uint32(ppid))
	if err != nil {
		t.Fatalf("ListPIDs(PPIDOnly, %d): %v", ppid, err)
	}
	if !slices.Contains(children, pid) {
		t.Errorf("ListPIDs(PPIDOnly, %d) did not include current pid %d", ppid, pid)
	}
}

func TestListPIDsByPath(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "holder.txt")
	f, err := os.Create(p)
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	defer f.Close()

	pids, err := ListPIDsByPath(AllPIDs, 0, p, ExcludeEvtOnly)
	if err != nil {
		t.Fatalf("ListPIDsByPath(%q): %v", p, err)
	}
	if !slices.Contains(pids, os.Getpid()) {
		t.Errorf("ListPIDsByPath(%q) = %v, want to contain %d", p, pids, os.Getpid())
	}

	if _, err := ListPIDsByPath(AllPIDs, 0, "", 0); err == nil {
		t.Error("ListPIDsByPath with empty path succeeded, want error")
	}
}

func TestPIDPathAndName(t *testing.T) {
	pid := os.Getpid()
	gotPath, err := PIDPath(pid)
	if err != nil {
		t.Fatalf("PIDPath(%d): %v", pid, err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	wantReal, _ := filepath.EvalSymlinks(exe)
	gotReal, _ := filepath.EvalSymlinks(gotPath)
	if gotReal != wantReal {
		t.Errorf("PIDPath(%d) = %q (real %q), want %q", pid, gotPath, gotReal, wantReal)
	}

	name, err := Name(pid)
	if err != nil {
		t.Fatalf("Name(%d): %v", pid, err)
	}
	if name == "" {
		t.Errorf("Name(%d) returned empty string", pid)
	}
}

func TestBSDAndTaskInfo(t *testing.T) {
	pid := os.Getpid()
	ppid := os.Getppid()

	bsd, err := BSDInfo(pid)
	if err != nil {
		t.Fatalf("BSDInfo(%d): %v", pid, err)
	}
	if int(bsd.PID) != pid {
		t.Errorf("BSDInfo.PID = %d, want %d", bsd.PID, pid)
	}
	if int(bsd.PPID) != ppid {
		t.Errorf("BSDInfo.PPID = %d, want %d", bsd.PPID, ppid)
	}
	if int(bsd.UID) != os.Geteuid() {
		t.Errorf("BSDInfo.UID = %d, want %d", bsd.UID, os.Geteuid())
	}
	if int(bsd.RUID) != os.Getuid() {
		t.Errorf("BSDInfo.RUID = %d, want %d", bsd.RUID, os.Getuid())
	}
	if bsd.Comm == "" && bsd.Name == "" {
		t.Error("BSDInfo.Comm and BSDInfo.Name are both empty")
	}
	if bsd.StartTime.IsZero() || bsd.StartTime.After(time.Now().Add(time.Minute)) {
		t.Errorf("BSDInfo.StartTime = %v, out of range", bsd.StartTime)
	}

	task, err := TaskInfo(pid)
	if err != nil {
		t.Fatalf("TaskInfo(%d): %v", pid, err)
	}
	if task.VirtualSize == 0 || task.ResidentSize == 0 {
		t.Errorf("TaskInfo memory sizes = (virt=%d, res=%d), want > 0", task.VirtualSize, task.ResidentSize)
	}
	if task.ThreadCount <= 0 {
		t.Errorf("TaskInfo.ThreadCount = %d, want > 0", task.ThreadCount)
	}

	all, err := TaskAllInfo(pid)
	if err != nil {
		t.Fatalf("TaskAllInfo(%d): %v", pid, err)
	}
	if all.BSD.PID != bsd.PID || all.BSD.PPID != bsd.PPID {
		t.Errorf("TaskAllInfo.BSD = (%d,%d), want (%d,%d)", all.BSD.PID, all.BSD.PPID, bsd.PID, bsd.PPID)
	}
	if all.Task.ThreadCount <= 0 {
		t.Errorf("TaskAllInfo.Task.ThreadCount = %d, want > 0", all.Task.ThreadCount)
	}
}

func TestVnodePathInfo(t *testing.T) {
	info, err := VnodePathInfo(os.Getpid())
	if err != nil {
		t.Fatalf("VnodePathInfo: %v", err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	wantCwd, _ := filepath.EvalSymlinks(wd)
	gotCwd, _ := filepath.EvalSymlinks(info.Cwd)
	if gotCwd != wantCwd {
		t.Errorf("VnodePathInfo.Cwd = %q (real %q), want %q", info.Cwd, gotCwd, wantCwd)
	}
	if info.RootDir != "" && info.RootDir != "/" {
		t.Errorf("VnodePathInfo.RootDir = %q, want empty or %q", info.RootDir, "/")
	}
}

func TestFDVnodePathInfo(t *testing.T) {
	pid := os.Getpid()
	p := filepath.Join(t.TempDir(), "probe.dat")
	f, err := os.Create(p)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString("hello-libproc"); err != nil {
		t.Fatalf("write: %v", err)
	}

	fd := int(f.Fd())
	fds, err := ListFDs(pid)
	if err != nil {
		t.Fatalf("ListFDs: %v", err)
	}
	found := false
	for _, entry := range fds {
		if int(entry.FD) == fd && entry.Type == FDTypeVnode {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("ListFDs did not include vnode fd %d", fd)
	}

	vinfo, err := FDVnodePathInfo(pid, fd)
	if err != nil {
		t.Fatalf("FDVnodePathInfo(%d, %d): %v", pid, fd, err)
	}
	wantReal, _ := filepath.EvalSymlinks(p)
	gotReal, _ := filepath.EvalSymlinks(vinfo.Path)
	if gotReal != wantReal {
		t.Errorf("FDVnodePathInfo.Path = %q (real %q), want %q", vinfo.Path, gotReal, wantReal)
	}
	if vinfo.Stat.Size != int64(len("hello-libproc")) {
		t.Errorf("FDVnodePathInfo.Stat.Size = %d, want %d", vinfo.Stat.Size, len("hello-libproc"))
	}
}

func TestFDSocketInfoTCPAndUnix(t *testing.T) {
	pid := os.Getpid()

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen tcp4: %v", err)
	}
	defer ln.Close()
	tcpLn := ln.(*net.TCPListener)
	rawConn, err := tcpLn.SyscallConn()
	if err != nil {
		t.Fatalf("SyscallConn: %v", err)
	}
	var lnFD int
	if err := rawConn.Control(func(fd uintptr) { lnFD = int(fd) }); err != nil {
		t.Fatalf("Control: %v", err)
	}

	sinfo, err := FDSocketInfo(pid, lnFD)
	if err != nil {
		t.Fatalf("FDSocketInfo(tcp listener): %v", err)
	}
	if sinfo.Kind != SocketTCP {
		t.Errorf("Kind = %v, want %v", sinfo.Kind, SocketTCP)
	}
	if sinfo.TCPState != TCPListen {
		t.Errorf("TCPState = %v, want %v", sinfo.TCPState, TCPListen)
	}
	wantAddr := netip.MustParseAddr("127.0.0.1")
	if sinfo.LocalAddr != wantAddr {
		t.Errorf("LocalAddr = %v, want %v", sinfo.LocalAddr, wantAddr)
	}
	wantPort := uint16(tcpLn.Addr().(*net.TCPAddr).Port)
	if sinfo.LocalPort != wantPort {
		t.Errorf("LocalPort = %d, want %d", sinfo.LocalPort, wantPort)
	}

	sockPath := filepath.Join(t.TempDir(), "test.sock")
	uln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("net.Listen unix: %v", err)
	}
	defer uln.Close()
	unixLn := uln.(*net.UnixListener)
	uRaw, err := unixLn.SyscallConn()
	if err != nil {
		t.Fatalf("unix SyscallConn: %v", err)
	}
	var unixFD int
	if err := uRaw.Control(func(fd uintptr) { unixFD = int(fd) }); err != nil {
		t.Fatalf("unix Control: %v", err)
	}
	uinfo, err := FDSocketInfo(pid, unixFD)
	if err != nil {
		t.Fatalf("FDSocketInfo(unix listener): %v", err)
	}
	if uinfo.Kind != SocketUnix {
		t.Errorf("unix Kind = %v, want %v", uinfo.Kind, SocketUnix)
	}
	if uinfo.UnixPath != sockPath {
		t.Errorf("UnixPath = %q, want %q", uinfo.UnixPath, sockPath)
	}
}

func TestFDPipeInfo(t *testing.T) {
	pid := os.Getpid()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	rInfo, err := FDPipeInfo(pid, int(r.Fd()))
	if err != nil {
		t.Fatalf("FDPipeInfo(read): %v", err)
	}
	wInfo, err := FDPipeInfo(pid, int(w.Fd()))
	if err != nil {
		t.Fatalf("FDPipeInfo(write): %v", err)
	}
	if rInfo.Handle == 0 || wInfo.Handle == 0 {
		t.Errorf("pipe handles = (%#x, %#x), want non-zero", rInfo.Handle, wInfo.Handle)
	}
	if rInfo.PeerHandle != wInfo.Handle && wInfo.PeerHandle != rInfo.Handle {
		t.Errorf("pipe peer handles do not cross-reference: r=(%#x->%#x) w=(%#x->%#x)",
			rInfo.Handle, rInfo.PeerHandle, wInfo.Handle, wInfo.PeerHandle)
	}
}

func TestErrorHandling(t *testing.T) {
	if _, err := PIDPath(-1); !errors.Is(err, syscall.EINVAL) {
		t.Errorf("PIDPath(-1) = %v, want EINVAL", err)
	}
	if _, err := Name(0); !errors.Is(err, syscall.EINVAL) {
		t.Errorf("Name(0) = %v, want EINVAL", err)
	}
	if _, err := BSDInfo(999999999); err == nil {
		t.Error("BSDInfo(999999999) succeeded, want error")
	}
	if _, err := TaskInfo(999999999); err == nil {
		t.Error("TaskInfo(999999999) succeeded, want error")
	}
	if _, err := FDVnodePathInfo(os.Getpid(), 999999); err == nil {
		t.Error("FDVnodePathInfo(bad fd) succeeded, want error")
	}
	if _, err := FDSocketInfo(os.Getpid(), -1); !errors.Is(err, syscall.EINVAL) {
		t.Errorf("FDSocketInfo(-1) = %v, want EINVAL", err)
	}
	if _, err := FDPipeInfo(os.Getpid(), -1); !errors.Is(err, syscall.EINVAL) {
		t.Errorf("FDPipeInfo(-1) = %v, want EINVAL", err)
	}
}
