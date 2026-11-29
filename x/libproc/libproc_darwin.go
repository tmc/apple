//go:build darwin

package libproc

import (
	"fmt"
	"net/netip"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// <sys/proc_info.h> flavors and constants.
const (
	procPIDListFDs        = 1
	procPIDTaskAllInfo    = 2
	procPIDTBSDInfo       = 3
	procPIDTaskInfo       = 4
	procPIDVnodePathInfo  = 9
	procPIDFDVnodePathInf = 2
	procPIDFDSocketInfo   = 3
	procPIDFDPipeInfo     = 6

	maxPathLen            = 1024
	procPIDPathInfoMaxLen = 4 * maxPathLen
	sockMaxAddrLen        = 255

	iniIPv4 = 0x1
	iniIPv6 = 0x2
)

// ABI structs matching <sys/proc_info.h> on 64-bit Darwin.

type cProcBSDInfo struct {
	Flags       uint32
	Status      uint32
	XStatus     uint32
	PID         uint32
	PPID        uint32
	UID         uint32
	GID         uint32
	RUID        uint32
	RGID        uint32
	SVUID       uint32
	SVGID       uint32
	RFU1        uint32
	Comm        [16]byte
	Name        [32]byte
	NFiles      uint32
	PGID        uint32
	PJobc       uint32
	ETDev       uint32
	ETPGID      uint32
	Nice        int32
	StartTVSec  uint64
	StartTVUSec uint64
}

type cProcTaskInfo struct {
	VirtualSize      uint64
	ResidentSize     uint64
	TotalUser        uint64
	TotalSystem      uint64
	ThreadsUser      uint64
	ThreadsSystem    uint64
	Policy           int32
	Faults           int32
	Pageins          int32
	COWFaults        int32
	MessagesSent     int32
	MessagesReceived int32
	SyscallsMach     int32
	SyscallsUnix     int32
	CSW              int32
	ThreadNum        int32
	NumRunning       int32
	Priority         int32
}

type cProcTaskAllInfo struct {
	BSD  cProcBSDInfo
	Task cProcTaskInfo
}

type cProcFDInfo struct {
	FD     int32
	FDType uint32
}

type cProcFileInfo struct {
	OpenFlags  uint32
	Status     uint32
	Offset     int64
	Type       int32
	GuardFlags uint32
}

type cVinfoStat struct {
	Dev           uint32
	Mode          uint16
	Nlink         uint16
	Ino           uint64
	UID           uint32
	GID           uint32
	Atime         int64
	AtimeNsec     int64
	Mtime         int64
	MtimeNsec     int64
	Ctime         int64
	CtimeNsec     int64
	Birthtime     int64
	BirthtimeNsec int64
	Size          int64
	Blocks        int64
	Blksize       int32
	Flags         uint32
	Gen           uint32
	Rdev          uint32
	QSpare        [2]int64
}

type cVnodeInfo struct {
	Stat cVinfoStat
	Type int32
	Pad  int32
	FSID [2]int32
}

type cVnodeInfoPath struct {
	VI   cVnodeInfo
	Path [maxPathLen]byte
}

type cVnodeFDInfoWithPath struct {
	PFI  cProcFileInfo
	PVIP cVnodeInfoPath
}

type cProcVnodePathInfo struct {
	Cdir cVnodeInfoPath
	Rdir cVnodeInfoPath
}

type cPipeInfo struct {
	Stat       cVinfoStat
	Handle     uint64
	PeerHandle uint64
	Status     int32
	RFU1       int32
}

type cPipeFDInfo struct {
	PFI      cProcFileInfo
	PipeInfo cPipeInfo
}

type cSockbufInfo struct {
	CC    uint32
	Hiwat uint32
	Mbcnt uint32
	Mbmax uint32
	Lowat uint32
	Flags int16
	Timeo int16
}

type cInSockInfo struct {
	FPort  int32
	LPort  int32
	GenCnt uint64
	Flags  uint32
	Flow   uint32
	VFlag  uint8
	IPTTL  uint8
	_      [2]byte
	RFU1   uint32
	FAddr  [16]byte
	LAddr  [16]byte
	V4TOS  uint8
	_      [3]byte
	V6HLim uint8
	_      [3]byte
	V6Csum int32
	V6IfIx uint16
	V6Hops int16
}

type cTCPSockInfo struct {
	Ini   cInSockInfo
	State int32
	Timer [4]int32
	MSS   int32
	Flags uint32
	RFU1  uint32
	TP    uint64
}

type cUnSockInfo struct {
	ConnSo  uint64
	ConnPCB uint64
	Addr    [sockMaxAddrLen]byte
	CAddr   [sockMaxAddrLen]byte
	_       [2]byte
}

type cVSockSockInfo struct {
	LocalCID   uint32
	LocalPort  uint32
	RemoteCID  uint32
	RemotePort uint32
}

type cSocketInfo struct {
	Stat     cVinfoStat
	SO       uint64
	PCB      uint64
	Type     int32
	Protocol int32
	Family   int32
	Options  int16
	Linger   int16
	State    int16
	QLen     int16
	IncQLen  int16
	QLimit   int16
	Timeo    int16
	Error    uint16
	OOBMark  uint32
	Rcv      cSockbufInfo
	Snd      cSockbufInfo
	Kind     int32
	RFU1     uint32
	Proto    [528]byte
}

type cSocketFDInfo struct {
	PFI cProcFileInfo
	PSI cSocketInfo
}

var (
	libOnce        sync.Once
	libErr         error
	fnListPIDs     func(kind uint32, typeinfo uint32, buffer unsafe.Pointer, buffersize int32) int32
	fnListPIDsPath func(kind uint32, typeinfo uint32, path *byte, pathflags uint32, buffer unsafe.Pointer, buffersize int32) int32
	fnPIDInfo      func(pid int32, flavor int32, arg uint64, buffer unsafe.Pointer, buffersize int32) int32
	fnPIDFDInfo    func(pid int32, fd int32, flavor int32, buffer unsafe.Pointer, buffersize int32) int32
	fnPIDPath      func(pid int32, buffer unsafe.Pointer, buffersize uint32) int32
	fnName         func(pid int32, buffer unsafe.Pointer, buffersize uint32) int32
	fnErrno        func() *int32
)

func loadSymbols() error {
	libOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libproc.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			libErr = fmt.Errorf("libproc: dlopen /usr/lib/libproc.dylib: %w", err)
			return
		}
		register := func(fptr any, handle uintptr, name string) error {
			sym, err := purego.Dlsym(handle, name)
			if err != nil {
				return fmt.Errorf("libproc: dlsym %s: %w", name, err)
			}
			purego.RegisterFunc(fptr, sym)
			return nil
		}
		if err := register(&fnListPIDs, lib, "proc_listpids"); err != nil {
			libErr = err
			return
		}
		if err := register(&fnListPIDsPath, lib, "proc_listpidspath"); err != nil {
			libErr = err
			return
		}
		if err := register(&fnPIDInfo, lib, "proc_pidinfo"); err != nil {
			libErr = err
			return
		}
		if err := register(&fnPIDFDInfo, lib, "proc_pidfdinfo"); err != nil {
			libErr = err
			return
		}
		if err := register(&fnPIDPath, lib, "proc_pidpath"); err != nil {
			libErr = err
			return
		}
		if err := register(&fnName, lib, "proc_name"); err != nil {
			libErr = err
			return
		}

		sysLib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			libErr = fmt.Errorf("libproc: dlopen libSystem.B.dylib: %w", err)
			return
		}
		if err := register(&fnErrno, sysLib, "__error"); err != nil {
			libErr = err
			return
		}
	})
	return libErr
}

// withErrno invokes a libproc call on a locked OS thread and captures errno
// when the return value is <= 0.
func withErrno(call func() int32) (int32, syscall.Errno) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if p := fnErrno(); p != nil {
		*p = 0
	}
	ret := call()
	if ret <= 0 {
		if p := fnErrno(); p != nil && *p != 0 {
			return ret, syscall.Errno(*p)
		}
	}
	return ret, 0
}

// ListAllPIDs returns the process IDs of all running processes.
func ListAllPIDs() ([]int, error) {
	return ListPIDs(AllPIDs, 0)
}

// ListPIDs returns the process IDs matching filter and typeInfo via
// proc_listpids.
func ListPIDs(filter PIDFilter, typeInfo uint32) ([]int, error) {
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	n, errno := withErrno(func() int32 {
		return fnListPIDs(uint32(filter), typeInfo, nil, 0)
	})
	if n < 0 {
		return nil, wrapErrno("proc_listpids", errno)
	}
	count := int(n)/4 + 128
	if count < 512 {
		count = 512
	}
	for range 4 {
		buf := make([]int32, count)
		got, errno := withErrno(func() int32 {
			return fnListPIDs(uint32(filter), typeInfo, unsafe.Pointer(&buf[0]), int32(len(buf)*4))
		})
		if got < 0 {
			return nil, wrapErrno("proc_listpids", errno)
		}
		used := int(got) / 4
		if used < len(buf) {
			out := make([]int, 0, used)
			for _, pid := range buf[:used] {
				if pid > 0 {
					out = append(out, int(pid))
				}
			}
			return out, nil
		}
		count *= 2
	}
	return nil, fmt.Errorf("libproc: proc_listpids: process table changed too quickly")
}

// ListPIDsByPath returns the process IDs holding an open file reference
// matching path (or its volume when [PathIsVolume] is set) via
// proc_listpidspath.
func ListPIDsByPath(filter PIDFilter, typeInfo uint32, path string, flags PathFlag) ([]int, error) {
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	if path == "" {
		return nil, fmt.Errorf("libproc: proc_listpidspath: empty path")
	}
	cpath, err := syscall.BytePtrFromString(path)
	if err != nil {
		return nil, fmt.Errorf("libproc: proc_listpidspath: %w", err)
	}
	n, errno := withErrno(func() int32 {
		return fnListPIDsPath(uint32(filter), typeInfo, cpath, uint32(flags), nil, 0)
	})
	if n < 0 {
		return nil, wrapErrno("proc_listpidspath", errno)
	}
	count := int(n)/4 + 16
	if count < 32 {
		count = 32
	}
	for range 4 {
		buf := make([]int32, count)
		got, errno := withErrno(func() int32 {
			return fnListPIDsPath(uint32(filter), typeInfo, cpath, uint32(flags), unsafe.Pointer(&buf[0]), int32(len(buf)*4))
		})
		if got < 0 {
			return nil, wrapErrno("proc_listpidspath", errno)
		}
		used := int(got) / 4
		if used < len(buf) {
			out := make([]int, 0, used)
			for _, pid := range buf[:used] {
				if pid > 0 {
					out = append(out, int(pid))
				}
			}
			return out, nil
		}
		count *= 2
	}
	return nil, fmt.Errorf("libproc: proc_listpidspath: process table changed too quickly")
}

// PIDPath returns the executable path of pid via proc_pidpath.
func PIDPath(pid int) (string, error) {
	if err := loadSymbols(); err != nil {
		return "", err
	}
	if pid <= 0 {
		return "", fmt.Errorf("libproc: proc_pidpath(%d): %w", pid, syscall.EINVAL)
	}
	var buf [procPIDPathInfoMaxLen]byte
	n, errno := withErrno(func() int32 {
		return fnPIDPath(int32(pid), unsafe.Pointer(&buf[0]), uint32(len(buf)))
	})
	if n <= 0 {
		return "", wrapPIDErrno("proc_pidpath", pid, errno)
	}
	return cString(buf[:n]), nil
}

// Name returns the registered name of pid via proc_name.
func Name(pid int) (string, error) {
	if err := loadSymbols(); err != nil {
		return "", err
	}
	if pid <= 0 {
		return "", fmt.Errorf("libproc: proc_name(%d): %w", pid, syscall.EINVAL)
	}
	var buf [256]byte
	n, errno := withErrno(func() int32 {
		return fnName(int32(pid), unsafe.Pointer(&buf[0]), uint32(len(buf)))
	})
	if n <= 0 {
		return "", wrapPIDErrno("proc_name", pid, errno)
	}
	return cString(buf[:n]), nil
}

// BSDInfo returns BSD process metadata for pid via
// proc_pidinfo(PROC_PIDTBSDINFO).
func BSDInfo(pid int) (ProcBSDInfo, error) {
	if err := loadSymbols(); err != nil {
		return ProcBSDInfo{}, err
	}
	if pid <= 0 {
		return ProcBSDInfo{}, fmt.Errorf("libproc: proc_pidinfo(%d, PROC_PIDTBSDINFO): %w", pid, syscall.EINVAL)
	}
	var raw cProcBSDInfo
	want := int32(unsafe.Sizeof(raw))
	got, errno := withErrno(func() int32 {
		return fnPIDInfo(int32(pid), procPIDTBSDInfo, 0, unsafe.Pointer(&raw), want)
	})
	if got != want {
		return ProcBSDInfo{}, wrapPIDErrno("proc_pidinfo(PROC_PIDTBSDINFO)", pid, errno)
	}
	return convertBSDInfo(&raw), nil
}

// TaskInfo returns Mach task memory, CPU, and thread counters for pid via
// proc_pidinfo(PROC_PIDTASKINFO).
func TaskInfo(pid int) (ProcTaskInfo, error) {
	if err := loadSymbols(); err != nil {
		return ProcTaskInfo{}, err
	}
	if pid <= 0 {
		return ProcTaskInfo{}, fmt.Errorf("libproc: proc_pidinfo(%d, PROC_PIDTASKINFO): %w", pid, syscall.EINVAL)
	}
	var raw cProcTaskInfo
	want := int32(unsafe.Sizeof(raw))
	got, errno := withErrno(func() int32 {
		return fnPIDInfo(int32(pid), procPIDTaskInfo, 0, unsafe.Pointer(&raw), want)
	})
	if got != want {
		return ProcTaskInfo{}, wrapPIDErrno("proc_pidinfo(PROC_PIDTASKINFO)", pid, errno)
	}
	return convertTaskInfo(&raw), nil
}

// TaskAllInfo returns both BSD and Mach task metadata for pid in a single
// proc_pidinfo(PROC_PIDTASKALLINFO) call.
func TaskAllInfo(pid int) (ProcTaskAllInfo, error) {
	if err := loadSymbols(); err != nil {
		return ProcTaskAllInfo{}, err
	}
	if pid <= 0 {
		return ProcTaskAllInfo{}, fmt.Errorf("libproc: proc_pidinfo(%d, PROC_PIDTASKALLINFO): %w", pid, syscall.EINVAL)
	}
	var raw cProcTaskAllInfo
	want := int32(unsafe.Sizeof(raw))
	got, errno := withErrno(func() int32 {
		return fnPIDInfo(int32(pid), procPIDTaskAllInfo, 0, unsafe.Pointer(&raw), want)
	})
	if got != want {
		return ProcTaskAllInfo{}, wrapPIDErrno("proc_pidinfo(PROC_PIDTASKALLINFO)", pid, errno)
	}
	return ProcTaskAllInfo{
		BSD:  convertBSDInfo(&raw.BSD),
		Task: convertTaskInfo(&raw.Task),
	}, nil
}

// VnodePathInfo returns the current working directory and root directory of pid
// via proc_pidinfo(PROC_PIDVNODEPATHINFO).
func VnodePathInfo(pid int) (ProcVnodePathInfo, error) {
	if err := loadSymbols(); err != nil {
		return ProcVnodePathInfo{}, err
	}
	if pid <= 0 {
		return ProcVnodePathInfo{}, fmt.Errorf("libproc: proc_pidinfo(%d, PROC_PIDVNODEPATHINFO): %w", pid, syscall.EINVAL)
	}
	var raw cProcVnodePathInfo
	want := int32(unsafe.Sizeof(raw))
	got, errno := withErrno(func() int32 {
		return fnPIDInfo(int32(pid), procPIDVnodePathInfo, 0, unsafe.Pointer(&raw), want)
	})
	if got != want {
		return ProcVnodePathInfo{}, wrapPIDErrno("proc_pidinfo(PROC_PIDVNODEPATHINFO)", pid, errno)
	}
	return ProcVnodePathInfo{
		Cwd:     cString(raw.Cdir.Path[:]),
		RootDir: cString(raw.Rdir.Path[:]),
	}, nil
}

// ListFDs returns all open file descriptors of pid via
// proc_pidinfo(PROC_PIDLISTFDS).
func ListFDs(pid int) ([]FDInfo, error) {
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	if pid <= 0 {
		return nil, fmt.Errorf("libproc: proc_pidinfo(%d, PROC_PIDLISTFDS): %w", pid, syscall.EINVAL)
	}
	elemSize := int(unsafe.Sizeof(cProcFDInfo{}))
	n, errno := withErrno(func() int32 {
		return fnPIDInfo(int32(pid), procPIDListFDs, 0, nil, 0)
	})
	if n < 0 || (n == 0 && errno != 0) {
		return nil, wrapPIDErrno("proc_pidinfo(PROC_PIDLISTFDS)", pid, errno)
	}
	count := int(n)/elemSize + 16
	if count < 64 {
		count = 64
	}
	for range 4 {
		buf := make([]cProcFDInfo, count)
		got, errno := withErrno(func() int32 {
			return fnPIDInfo(int32(pid), procPIDListFDs, 0, unsafe.Pointer(&buf[0]), int32(len(buf)*elemSize))
		})
		if got < 0 || (got == 0 && errno != 0) {
			return nil, wrapPIDErrno("proc_pidinfo(PROC_PIDLISTFDS)", pid, errno)
		}
		used := int(got) / elemSize
		if used < len(buf) {
			out := make([]FDInfo, used)
			for i, fd := range buf[:used] {
				out[i] = FDInfo{
					FD:   fd.FD,
					Type: FDType(fd.FDType),
				}
			}
			return out, nil
		}
		count *= 2
	}
	return nil, fmt.Errorf("libproc: proc_pidinfo(%d, PROC_PIDLISTFDS): descriptor table changed too quickly", pid)
}

// FDVnodePathInfo returns vnode metadata and resolved path for file descriptor
// fd in pid via proc_pidfdinfo(PROC_PIDFDVNODEPATHINFO).
func FDVnodePathInfo(pid, fd int) (VnodeFDInfo, error) {
	if err := loadSymbols(); err != nil {
		return VnodeFDInfo{}, err
	}
	if pid <= 0 || fd < 0 {
		return VnodeFDInfo{}, fmt.Errorf("libproc: proc_pidfdinfo(%d, %d, PROC_PIDFDVNODEPATHINFO): %w", pid, fd, syscall.EINVAL)
	}
	var raw cVnodeFDInfoWithPath
	want := int32(unsafe.Sizeof(raw))
	got, errno := withErrno(func() int32 {
		return fnPIDFDInfo(int32(pid), int32(fd), procPIDFDVnodePathInf, unsafe.Pointer(&raw), want)
	})
	if got != want {
		return VnodeFDInfo{}, wrapPIDErrnoFD("proc_pidfdinfo(PROC_PIDFDVNODEPATHINFO)", pid, fd, errno)
	}
	return VnodeFDInfo{
		File:      convertFileInfo(&raw.PFI),
		Stat:      convertVnodeStat(&raw.PVIP.VI.Stat),
		VnodeType: raw.PVIP.VI.Type,
		Path:      cString(raw.PVIP.Path[:]),
	}, nil
}

// FDSocketInfo returns socket metadata for file descriptor fd in pid via
// proc_pidfdinfo(PROC_PIDFDSOCKETINFO).
func FDSocketInfo(pid, fd int) (SocketFDInfo, error) {
	if err := loadSymbols(); err != nil {
		return SocketFDInfo{}, err
	}
	if pid <= 0 || fd < 0 {
		return SocketFDInfo{}, fmt.Errorf("libproc: proc_pidfdinfo(%d, %d, PROC_PIDFDSOCKETINFO): %w", pid, fd, syscall.EINVAL)
	}
	var raw cSocketFDInfo
	want := int32(unsafe.Sizeof(raw))
	got, errno := withErrno(func() int32 {
		return fnPIDFDInfo(int32(pid), int32(fd), procPIDFDSocketInfo, unsafe.Pointer(&raw), want)
	})
	if got != want {
		return SocketFDInfo{}, wrapPIDErrnoFD("proc_pidfdinfo(PROC_PIDFDSOCKETINFO)", pid, fd, errno)
	}
	out := SocketFDInfo{
		File:     convertFileInfo(&raw.PFI),
		Family:   raw.PSI.Family,
		Type:     raw.PSI.Type,
		Protocol: raw.PSI.Protocol,
		State:    raw.PSI.State,
		Kind:     SocketKind(raw.PSI.Kind),
	}
	switch out.Kind {
	case SocketIn:
		in := (*cInSockInfo)(unsafe.Pointer(&raw.PSI.Proto[0]))
		populateInSockInfo(&out, in)
	case SocketTCP:
		tcp := (*cTCPSockInfo)(unsafe.Pointer(&raw.PSI.Proto[0]))
		populateInSockInfo(&out, &tcp.Ini)
		out.TCPState = TCPState(tcp.State)
	case SocketUnix:
		un := (*cUnSockInfo)(unsafe.Pointer(&raw.PSI.Proto[0]))
		out.UnixPath = parseSockaddrUnPath(un.Addr[:])
		out.UnixPeerPath = parseSockaddrUnPath(un.CAddr[:])
	case SocketVSock:
		vs := (*cVSockSockInfo)(unsafe.Pointer(&raw.PSI.Proto[0]))
		out.VSockLocalCID = vs.LocalCID
		out.VSockLocalPort = vs.LocalPort
		out.VSockRemoteCID = vs.RemoteCID
		out.VSockRemotePort = vs.RemotePort
	}
	return out, nil
}

// FDPipeInfo returns pipe metadata for file descriptor fd in pid via
// proc_pidfdinfo(PROC_PIDFDPIPEINFO).
func FDPipeInfo(pid, fd int) (PipeFDInfo, error) {
	if err := loadSymbols(); err != nil {
		return PipeFDInfo{}, err
	}
	if pid <= 0 || fd < 0 {
		return PipeFDInfo{}, fmt.Errorf("libproc: proc_pidfdinfo(%d, %d, PROC_PIDFDPIPEINFO): %w", pid, fd, syscall.EINVAL)
	}
	var raw cPipeFDInfo
	want := int32(unsafe.Sizeof(raw))
	got, errno := withErrno(func() int32 {
		return fnPIDFDInfo(int32(pid), int32(fd), procPIDFDPipeInfo, unsafe.Pointer(&raw), want)
	})
	if got != want {
		return PipeFDInfo{}, wrapPIDErrnoFD("proc_pidfdinfo(PROC_PIDFDPIPEINFO)", pid, fd, errno)
	}
	return PipeFDInfo{
		File:       convertFileInfo(&raw.PFI),
		Handle:     raw.PipeInfo.Handle,
		PeerHandle: raw.PipeInfo.PeerHandle,
		Status:     raw.PipeInfo.Status,
	}, nil
}

func convertBSDInfo(raw *cProcBSDInfo) ProcBSDInfo {
	var start time.Time
	if raw.StartTVSec != 0 || raw.StartTVUSec != 0 {
		start = time.Unix(int64(raw.StartTVSec), int64(raw.StartTVUSec)*1000)
	}
	return ProcBSDInfo{
		Flags:      raw.Flags,
		Status:     raw.Status,
		ExitStatus: raw.XStatus,
		PID:        raw.PID,
		PPID:       raw.PPID,
		UID:        raw.UID,
		GID:        raw.GID,
		RUID:       raw.RUID,
		RGID:       raw.RGID,
		SVUID:      raw.SVUID,
		SVGID:      raw.SVGID,
		Comm:       cString(raw.Comm[:]),
		Name:       cString(raw.Name[:]),
		NFiles:     raw.NFiles,
		PGID:       raw.PGID,
		PJobc:      raw.PJobc,
		ETDev:      raw.ETDev,
		ETPGID:     raw.ETPGID,
		Nice:       raw.Nice,
		StartTime:  start,
	}
}

func convertTaskInfo(raw *cProcTaskInfo) ProcTaskInfo {
	return ProcTaskInfo{
		VirtualSize:      raw.VirtualSize,
		ResidentSize:     raw.ResidentSize,
		TotalUser:        raw.TotalUser,
		TotalSystem:      raw.TotalSystem,
		ThreadsUser:      raw.ThreadsUser,
		ThreadsSystem:    raw.ThreadsSystem,
		Policy:           raw.Policy,
		Faults:           raw.Faults,
		Pageins:          raw.Pageins,
		COWFaults:        raw.COWFaults,
		MessagesSent:     raw.MessagesSent,
		MessagesReceived: raw.MessagesReceived,
		SyscallsMach:     raw.SyscallsMach,
		SyscallsUnix:     raw.SyscallsUnix,
		ContextSwitches:  raw.CSW,
		ThreadCount:      raw.ThreadNum,
		NumRunning:       raw.NumRunning,
		Priority:         raw.Priority,
	}
}

func convertFileInfo(raw *cProcFileInfo) FileInfo {
	return FileInfo{
		OpenFlags:  raw.OpenFlags,
		Status:     raw.Status,
		Offset:     raw.Offset,
		Type:       raw.Type,
		GuardFlags: raw.GuardFlags,
	}
}

func convertVnodeStat(raw *cVinfoStat) VnodeStat {
	return VnodeStat{
		Dev:     raw.Dev,
		Mode:    raw.Mode,
		Nlink:   raw.Nlink,
		Ino:     raw.Ino,
		UID:     raw.UID,
		GID:     raw.GID,
		Size:    raw.Size,
		Blocks:  raw.Blocks,
		Blksize: raw.Blksize,
		Flags:   raw.Flags,
		Gen:     raw.Gen,
		Rdev:    raw.Rdev,
	}
}

func populateInSockInfo(out *SocketFDInfo, in *cInSockInfo) {
	out.LocalPort = ntohs(uint16(in.LPort))
	out.RemotePort = ntohs(uint16(in.FPort))
	switch {
	case in.VFlag&iniIPv6 != 0:
		out.LocalAddr = netip.AddrFrom16(in.LAddr)
		out.RemoteAddr = netip.AddrFrom16(in.FAddr)
	case in.VFlag&iniIPv4 != 0:
		out.LocalAddr = netip.AddrFrom4([4]byte(in.LAddr[12:16]))
		out.RemoteAddr = netip.AddrFrom4([4]byte(in.FAddr[12:16]))
	}
}

func ntohs(v uint16) uint16 {
	return (v>>8)&0xff | (v<<8)&0xff00
}

func parseSockaddrUnPath(buf []byte) string {
	// Darwin struct sockaddr_un: uint8 sun_len, uint8 sun_family, char sun_path[104].
	if len(buf) < 3 || buf[0] <= 2 {
		return ""
	}
	end := int(buf[0])
	if end > len(buf) {
		end = len(buf)
	}
	return cString(buf[2:end])
}

func cString(buf []byte) string {
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}

func wrapErrno(op string, errno syscall.Errno) error {
	if errno != 0 {
		return fmt.Errorf("libproc: %s: %w", op, errno)
	}
	return fmt.Errorf("libproc: %s failed", op)
}

func wrapPIDErrno(op string, pid int, errno syscall.Errno) error {
	if errno != 0 {
		return fmt.Errorf("libproc: %s(%d): %w", op, pid, errno)
	}
	return fmt.Errorf("libproc: %s(%d) failed", op, pid)
}

func wrapPIDErrnoFD(op string, pid, fd int, errno syscall.Errno) error {
	if errno != 0 {
		return fmt.Errorf("libproc: %s(%d, fd=%d): %w", op, pid, fd, errno)
	}
	return fmt.Errorf("libproc: %s(%d, fd=%d) failed", op, pid, fd)
}
