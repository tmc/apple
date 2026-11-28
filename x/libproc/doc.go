// Package libproc provides zero-cgo Darwin bindings for /usr/lib/libproc.dylib,
// wrapping process enumeration, process metadata, and file-descriptor inspection
// from <libproc.h> and <sys/proc_info.h>.
//
// [ListAllPIDs], [ListPIDs], and [ListPIDsByPath] enumerate running process IDs
// via proc_listpids and proc_listpidspath.
//
// [PIDPath] and [Name] query a process's executable path and registered name
// via proc_pidpath and proc_name.
//
// [BSDInfo], [TaskInfo], [TaskAllInfo], [VnodePathInfo], and [ListFDs] wrap
// proc_pidinfo to inspect BSD process identity (parent PID, UIDs/GIDs, start
// time), Mach task resource counters, working directories, and open file
// descriptors.
//
// [FDVnodePathInfo], [FDSocketInfo], and [FDPipeInfo] wrap proc_pidfdinfo to
// inspect individual vnode, socket, and pipe descriptors.
//
// On non-Darwin platforms, all functions return [ErrUnsupported].
//
// Basic usage:
//
//	pid := os.Getpid()
//	path, err := libproc.PIDPath(pid)
//	if err != nil {
//		log.Fatal(err)
//	}
//	info, err := libproc.BSDInfo(pid)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("pid=%d ppid=%d started=%s exe=%s\n", info.PID, info.PPID, info.StartTime, path)
package libproc
