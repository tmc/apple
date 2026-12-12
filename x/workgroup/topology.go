//go:build darwin

package workgroup

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
)

// PerfLevel describes a CPU performance tier reported by Darwin's
// hw.perflevelN sysctls (typically "Performance" and "Efficiency" on Apple Silicon).
type PerfLevel struct {
	Name        string
	PhysicalCPU int
	LogicalCPU  int
}

// PerfLevels returns the CPU performance tiers reported by the kernel.
// On Apple Silicon, tier 0 is Performance (P-cores) and tier 1 is Efficiency
// (E-cores). On symmetric systems without hw.nperflevels, PerfLevels returns a
// single tier reflecting [runtime.NumCPU].
func PerfLevels() []PerfLevel {
	n, err := syscall.SysctlUint32("hw.nperflevels")
	if err != nil || n == 0 {
		cpus := runtime.NumCPU()
		return []PerfLevel{{
			Name:        "Performance",
			PhysicalCPU: cpus,
			LogicalCPU:  cpus,
		}}
	}

	levels := make([]PerfLevel, 0, n)
	for i := range n {
		prefix := fmt.Sprintf("hw.perflevel%d.", i)
		name, _ := syscall.Sysctl(prefix + "name")
		phys, _ := syscall.SysctlUint32(prefix + "physicalcpu")
		logical, _ := syscall.SysctlUint32(prefix + "logicalcpu")
		if logical == 0 {
			logical = phys
		}
		if phys == 0 {
			phys = logical
		}
		levels = append(levels, PerfLevel{
			Name:        name,
			PhysicalCPU: int(phys),
			LogicalCPU:  int(logical),
		})
	}
	return levels
}

// PerformanceCores returns the number of physical performance (P) cores on the
// host. On symmetric systems it returns the total physical core count.
func PerformanceCores() int {
	levels := PerfLevels()
	for _, l := range levels {
		if strings.EqualFold(l.Name, "Performance") {
			return l.PhysicalCPU
		}
	}
	if len(levels) > 0 {
		return levels[0].PhysicalCPU
	}
	return runtime.NumCPU()
}

// EfficiencyCores returns the number of physical efficiency (E) cores on the
// host, or 0 on systems without a dedicated efficiency tier.
func EfficiencyCores() int {
	for _, l := range PerfLevels() {
		if strings.EqualFold(l.Name, "Efficiency") {
			return l.PhysicalCPU
		}
	}
	return 0
}
