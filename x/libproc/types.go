package libproc

import (
	"errors"
	"fmt"
	"net/netip"
	"time"
)

// ErrUnsupported reports that libproc operations are not supported on the
// current operating system.
var ErrUnsupported = errors.New("libproc: operation not supported")

// PIDFilter selects which processes [ListPIDs] and [ListPIDsByPath] enumerate,
// corresponding to the PROC_*_ONLY constants in <sys/proc_info.h>.
type PIDFilter uint32

const (
	AllPIDs  PIDFilter = 1 // PROC_ALL_PIDS
	PGRPOnly PIDFilter = 2 // PROC_PGRP_ONLY
	TTYOnly  PIDFilter = 3 // PROC_TTY_ONLY
	UIDOnly  PIDFilter = 4 // PROC_UID_ONLY
	RUIDOnly PIDFilter = 5 // PROC_RUID_ONLY
	PPIDOnly PIDFilter = 6 // PROC_PPID_ONLY
	KDBGOnly PIDFilter = 7 // PROC_KDBG_ONLY
)

// PathFlag controls how [ListPIDsByPath] matches open file references,
// corresponding to PROC_LISTPIDSPATH_* constants in <libproc.h>.
type PathFlag uint32

const (
	PathIsVolume   PathFlag = 1 // PROC_LISTPIDSPATH_PATH_IS_VOLUME
	ExcludeEvtOnly PathFlag = 2 // PROC_LISTPIDSPATH_EXCLUDE_EVTONLY
)

// FDType identifies the kind of an open file descriptor returned by [ListFDs],
// corresponding to PROX_FDTYPE_* constants in <sys/proc_info.h>.
type FDType uint32

const (
	FDTypeATalk     FDType = 0  // PROX_FDTYPE_ATALK
	FDTypeVnode     FDType = 1  // PROX_FDTYPE_VNODE
	FDTypeSocket    FDType = 2  // PROX_FDTYPE_SOCKET
	FDTypePSHM      FDType = 3  // PROX_FDTYPE_PSHM
	FDTypePSEM      FDType = 4  // PROX_FDTYPE_PSEM
	FDTypeKqueue    FDType = 5  // PROX_FDTYPE_KQUEUE
	FDTypePipe      FDType = 6  // PROX_FDTYPE_PIPE
	FDTypeFSEvents  FDType = 7  // PROX_FDTYPE_FSEVENTS
	FDTypeNetPolicy FDType = 9  // PROX_FDTYPE_NETPOLICY
	FDTypeChannel   FDType = 10 // PROX_FDTYPE_CHANNEL
	FDTypeNexus     FDType = 11 // PROX_FDTYPE_NEXUS
)

// String returns a human-readable name for the file descriptor type.
func (t FDType) String() string {
	switch t {
	case FDTypeATalk:
		return "atalk"
	case FDTypeVnode:
		return "vnode"
	case FDTypeSocket:
		return "socket"
	case FDTypePSHM:
		return "pshm"
	case FDTypePSEM:
		return "psem"
	case FDTypeKqueue:
		return "kqueue"
	case FDTypePipe:
		return "pipe"
	case FDTypeFSEvents:
		return "fsevents"
	case FDTypeNetPolicy:
		return "netpolicy"
	case FDTypeChannel:
		return "channel"
	case FDTypeNexus:
		return "nexus"
	default:
		return fmt.Sprintf("FDType(%d)", uint32(t))
	}
}

// SocketKind identifies the protocol-specific union member in [SocketFDInfo],
// corresponding to SOCKINFO_* constants in <sys/proc_info.h>.
type SocketKind int32

const (
	SocketGeneric   SocketKind = 0 // SOCKINFO_GENERIC
	SocketIn        SocketKind = 1 // SOCKINFO_IN
	SocketTCP       SocketKind = 2 // SOCKINFO_TCP
	SocketUnix      SocketKind = 3 // SOCKINFO_UN
	SocketNDRV      SocketKind = 4 // SOCKINFO_NDRV
	SocketKernEvent SocketKind = 5 // SOCKINFO_KERN_EVENT
	SocketKernCtl   SocketKind = 6 // SOCKINFO_KERN_CTL
	SocketVSock     SocketKind = 7 // SOCKINFO_VSOCK
)

// String returns a human-readable name for the socket kind.
func (k SocketKind) String() string {
	switch k {
	case SocketGeneric:
		return "generic"
	case SocketIn:
		return "in"
	case SocketTCP:
		return "tcp"
	case SocketUnix:
		return "unix"
	case SocketNDRV:
		return "ndrv"
	case SocketKernEvent:
		return "kern_event"
	case SocketKernCtl:
		return "kern_ctl"
	case SocketVSock:
		return "vsock"
	default:
		return fmt.Sprintf("SocketKind(%d)", int32(k))
	}
}

// TCPState represents the TCP connection state reported in [SocketFDInfo],
// corresponding to TSI_S_* constants in <sys/proc_info.h>.
type TCPState int32

const (
	TCPClosed      TCPState = 0  // TSI_S_CLOSED
	TCPListen      TCPState = 1  // TSI_S_LISTEN
	TCPSynSent     TCPState = 2  // TSI_S_SYN_SENT
	TCPSynReceived TCPState = 3  // TSI_S_SYN_RECEIVED
	TCPEstablished TCPState = 4  // TSI_S_ESTABLISHED
	TCPCloseWait   TCPState = 5  // TSI_S__CLOSE_WAIT
	TCPFinWait1    TCPState = 6  // TSI_S_FIN_WAIT_1
	TCPClosing     TCPState = 7  // TSI_S_CLOSING
	TCPLastAck     TCPState = 8  // TSI_S_LAST_ACK
	TCPFinWait2    TCPState = 9  // TSI_S_FIN_WAIT_2
	TCPTimeWait    TCPState = 10 // TSI_S_TIME_WAIT
	TCPReserved    TCPState = 11 // TSI_S_RESERVED
)

// String returns a human-readable name for the TCP state.
func (s TCPState) String() string {
	switch s {
	case TCPClosed:
		return "CLOSED"
	case TCPListen:
		return "LISTEN"
	case TCPSynSent:
		return "SYN_SENT"
	case TCPSynReceived:
		return "SYN_RECEIVED"
	case TCPEstablished:
		return "ESTABLISHED"
	case TCPCloseWait:
		return "CLOSE_WAIT"
	case TCPFinWait1:
		return "FIN_WAIT_1"
	case TCPClosing:
		return "CLOSING"
	case TCPLastAck:
		return "LAST_ACK"
	case TCPFinWait2:
		return "FIN_WAIT_2"
	case TCPTimeWait:
		return "TIME_WAIT"
	case TCPReserved:
		return "RESERVED"
	default:
		return fmt.Sprintf("TCPState(%d)", int32(s))
	}
}

// ProcBSDInfo holds BSD process metadata from proc_pidinfo(PROC_PIDTBSDINFO).
type ProcBSDInfo struct {
	Flags      uint32
	Status     uint32
	ExitStatus uint32
	PID        uint32
	PPID       uint32
	UID        uint32
	GID        uint32
	RUID       uint32
	RGID       uint32
	SVUID      uint32
	SVGID      uint32
	Comm       string
	Name       string
	NFiles     uint32
	PGID       uint32
	PJobc      uint32
	ETDev      uint32
	ETPGID     uint32
	Nice       int32
	StartTime  time.Time
}

// ProcTaskInfo holds Mach task memory, CPU, and thread counters from
// proc_pidinfo(PROC_PIDTASKINFO).
type ProcTaskInfo struct {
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
	ContextSwitches  int32
	ThreadCount      int32
	NumRunning       int32
	Priority         int32
}

// ProcTaskAllInfo combines [ProcBSDInfo] and [ProcTaskInfo] from a single
// proc_pidinfo(PROC_PIDTASKALLINFO) call.
type ProcTaskAllInfo struct {
	BSD  ProcBSDInfo
	Task ProcTaskInfo
}

// ProcVnodePathInfo holds a process's current working directory and root
// directory from proc_pidinfo(PROC_PIDVNODEPATHINFO). RootDir is empty when
// the process has not called chroot.
type ProcVnodePathInfo struct {
	Cwd     string
	RootDir string
}

// FDInfo describes a single open file descriptor entry from
// proc_pidinfo(PROC_PIDLISTFDS).
type FDInfo struct {
	FD   int32
	Type FDType
}

// FileInfo holds generic open-file metadata from struct proc_fileinfo.
type FileInfo struct {
	OpenFlags  uint32
	Status     uint32
	Offset     int64
	Type       int32
	GuardFlags uint32
}

// VnodeStat holds file metadata from struct vinfo_stat.
type VnodeStat struct {
	Dev     uint32
	Mode    uint16
	Nlink   uint16
	Ino     uint64
	UID     uint32
	GID     uint32
	Size    int64
	Blocks  int64
	Blksize int32
	Flags   uint32
	Gen     uint32
	Rdev    uint32
}

// VnodeFDInfo holds vnode file-descriptor details and resolved path from
// proc_pidfdinfo(PROC_PIDFDVNODEPATHINFO).
type VnodeFDInfo struct {
	File      FileInfo
	Stat      VnodeStat
	VnodeType int32
	Path      string
}

// SocketFDInfo holds socket file-descriptor details from
// proc_pidfdinfo(PROC_PIDFDSOCKETINFO).
type SocketFDInfo struct {
	File            FileInfo
	Family          int32
	Type            int32
	Protocol        int32
	State           int16
	Kind            SocketKind
	LocalAddr       netip.Addr
	LocalPort       uint16
	RemoteAddr      netip.Addr
	RemotePort      uint16
	TCPState        TCPState
	UnixPath        string
	UnixPeerPath    string
	VSockLocalCID   uint32
	VSockLocalPort  uint32
	VSockRemoteCID  uint32
	VSockRemotePort uint32
}

// PipeFDInfo holds pipe file-descriptor details from
// proc_pidfdinfo(PROC_PIDFDPIPEINFO).
type PipeFDInfo struct {
	File       FileInfo
	Handle     uint64
	PeerHandle uint64
	Status     int32
}
