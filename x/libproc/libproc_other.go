//go:build !darwin

package libproc

// ListAllPIDs returns the process IDs of all running processes.
func ListAllPIDs() ([]int, error) {
	return nil, ErrUnsupported
}

// ListPIDs returns the process IDs matching filter and typeInfo.
func ListPIDs(filter PIDFilter, typeInfo uint32) ([]int, error) {
	return nil, ErrUnsupported
}

// ListPIDsByPath returns the process IDs holding an open file reference
// matching path.
func ListPIDsByPath(filter PIDFilter, typeInfo uint32, path string, flags PathFlag) ([]int, error) {
	return nil, ErrUnsupported
}

// PIDPath returns the executable path of pid.
func PIDPath(pid int) (string, error) {
	return "", ErrUnsupported
}

// Name returns the registered name of pid.
func Name(pid int) (string, error) {
	return "", ErrUnsupported
}

// BSDInfo returns BSD process metadata for pid.
func BSDInfo(pid int) (ProcBSDInfo, error) {
	return ProcBSDInfo{}, ErrUnsupported
}

// TaskInfo returns Mach task memory, CPU, and thread counters for pid.
func TaskInfo(pid int) (ProcTaskInfo, error) {
	return ProcTaskInfo{}, ErrUnsupported
}

// TaskAllInfo returns both BSD and Mach task metadata for pid.
func TaskAllInfo(pid int) (ProcTaskAllInfo, error) {
	return ProcTaskAllInfo{}, ErrUnsupported
}

// VnodePathInfo returns the current working directory and root directory of pid.
func VnodePathInfo(pid int) (ProcVnodePathInfo, error) {
	return ProcVnodePathInfo{}, ErrUnsupported
}

// ListFDs returns all open file descriptors of pid.
func ListFDs(pid int) ([]FDInfo, error) {
	return nil, ErrUnsupported
}

// FDVnodePathInfo returns vnode metadata and resolved path for fd in pid.
func FDVnodePathInfo(pid, fd int) (VnodeFDInfo, error) {
	return VnodeFDInfo{}, ErrUnsupported
}

// FDSocketInfo returns socket metadata for fd in pid.
func FDSocketInfo(pid, fd int) (SocketFDInfo, error) {
	return SocketFDInfo{}, ErrUnsupported
}

// FDPipeInfo returns pipe metadata for fd in pid.
func FDPipeInfo(pid, fd int) (PipeFDInfo, error) {
	return PipeFDInfo{}, ErrUnsupported
}
