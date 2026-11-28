//go:build darwin

// Command os-silicon-top streams live no-sudo Apple Silicon telemetry while
// pinning Go goroutines across P-cores, E-cores, and a Mach real-time thread.
package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/tmc/apple/x/mach"
	"github.com/tmc/apple/x/mempressure"
	"github.com/tmc/apple/x/powersample"
	"github.com/tmc/apple/x/thermal"
	"github.com/tmc/apple/x/workgroup"
)

type stats struct {
	pOps, eOps, rtTicks, rtMaxJitNs atomic.Int64
	pQoS, eQoS, rtStatus            atomic.Value
}

func main() {
	samples := flag.Int("samples", 5, "number of telemetry samples (ignored with -watch)")
	interval := flag.Duration("interval", 250*time.Millisecond, "telemetry sample interval")
	watch := flag.Bool("watch", false, "continuous live TUI mode")
	flag.Parse()

	*interval = max(*interval, 50*time.Millisecond)
	*samples = max(*samples, 1)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	grp, err := workgroup.New("os-silicon-top")
	if err != nil {
		fmt.Fprintf(os.Stderr, "os-silicon-top: workgroup: %v\n", err)
		os.Exit(1)
	}
	defer grp.Close()

	mpWatch := mempressure.NewWatcher(nil)
	defer mpWatch.Close()

	var st stats
	st.pQoS.Store("pending")
	st.eQoS.Store("pending")
	st.rtStatus.Store("pending")

	var wg sync.WaitGroup
	wg.Add(3)
	// P-core worker joins the parallel os_workgroup at UserInteractive QoS;
	// E-core worker pins to Background QoS (os_workgroup is P-core/RT only).
	go runQoSWorker(ctx, &wg, workgroup.UserInteractive, grp, &st.pOps, &st.pQoS)
	go runQoSWorker(ctx, &wg, workgroup.Background, nil, &st.eOps, &st.eQoS)
	go runRTWorker(ctx, &wg, &st)

	time.Sleep(40 * time.Millisecond)
	if !*watch {
		printHeader(grp, &st)
	}

	var prevP, prevE, prevRT int64
	var sumCPU, sumGPU, sumANE, sumTot float64
	var powerCount int

	for i := 1; *watch || i <= *samples; i++ {
		if ctx.Err() != nil {
			break
		}
		m, startErr := powersample.Start(min(*interval/2, 100*time.Millisecond))
		select {
		case <-ctx.Done():
			if startErr == nil {
				_, _ = m.Stop()
			}
			break
		case <-time.After(*interval):
		}
		if ctx.Err() != nil {
			break
		}

		var rep *powersample.Report
		if startErr == nil {
			rep, _ = m.Stop()
		}
		th := thermal.TakeSnapshot()
		mem, _ := mempressure.Snapshot()

		curP, curE, curRT := st.pOps.Load(), st.eOps.Load(), st.rtTicks.Load()
		dP, dE, dRT := curP-prevP, curE-prevE, curRT-prevRT
		prevP, prevE, prevRT = curP, curE, curRT
		jitUs := float64(st.rtMaxJitNs.Swap(0)) / 1000.0

		if *watch {
			fmt.Print("\033[H\033[2J")
			printHeader(grp, &st)
		}

		pwrStr := "n/a (IOReport unavailable)"
		if rep != nil && rep.Samples > 0 {
			pwrStr = fmt.Sprintf("CPU %5.2fW  GPU %5.2fW  ANE %4.2fW  Tot %5.2fW",
				rep.Average.CPU, rep.Average.GPU, rep.Average.ANE, rep.Average.Combined)
			sumCPU += rep.Average.CPU
			sumGPU += rep.Average.GPU
			sumANE += rep.Average.ANE
			sumTot += rep.Average.Combined
			powerCount++
		}

		fmt.Printf("[%02d] %s | th=%-7s pwr=%-10s | mem=%5.1fMiB(%s) | P=%4d E=%4d RT=%2d(jit %5.0fµs)\n",
			i, pwrStr, th.State, th.PowerSource,
			float64(mem.PhysFootprint)/(1<<20), mpWatch.Level(), dP, dE, dRT, jitUs)
	}

	stop()
	wg.Wait()

	if !*watch && powerCount > 0 {
		n := float64(powerCount)
		fmt.Printf("\nAverage over %d samples: CPU %.2fW, GPU %.2fW, ANE %.2fW, Combined %.2fW\n",
			powerCount, sumCPU/n, sumGPU/n, sumANE/n, sumTot/n)
	}
}

func printHeader(grp *workgroup.Group, st *stats) {
	fmt.Printf("os-silicon-top (zero-CGo, zero-sudo Apple Silicon cockpit)\n")
	fmt.Printf("  workgroup=%q max_parallel=%d | P=%s E=%s | Mach RT=%s\n",
		grp.Name(), grp.MaxParallelThreads(), st.pQoS.Load(), st.eQoS.Load(), st.rtStatus.Load())
	fmt.Println("--------------------------------------------------------------------------------------------------------------")
}

func runQoSWorker(ctx context.Context, wg *sync.WaitGroup, qos workgroup.QoSClass, grp *workgroup.Group, ops *atomic.Int64, label *atomic.Value) {
	defer wg.Done()
	err := workgroup.RunPinned(ctx, qos, grp, func(ctx context.Context) error {
		if q, prio, err := workgroup.CurrentThreadQoS(); err == nil {
			label.Store(fmt.Sprintf("%s(%d)", q, prio))
		}
		var acc float64
		for ctx.Err() == nil {
			for j := 0; j < 2000; j++ {
				acc += math.Sqrt(float64(j + 1))
			}
			ops.Add(1)
			time.Sleep(time.Millisecond)
		}
		_ = acc
		return nil
	})
	if err != nil && ctx.Err() == nil {
		label.Store("err:" + err.Error())
	}
}

func runRTWorker(ctx context.Context, wg *sync.WaitGroup, st *stats) {
	defer wg.Done()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const period = 10 * time.Millisecond
	t, err := mach.ThreadSelf()
	if err != nil {
		st.rtStatus.Store("err:" + err.Error())
		return
	}
	tc := mach.TimeConstraint{Period: period, Computation: time.Millisecond, Constraint: 4 * time.Millisecond, Preemptible: true}
	if err := t.SetTimeConstraint(tc); err != nil {
		st.rtStatus.Store("fallback:" + err.Error())
	} else {
		st.rtStatus.Store("TimeConstraint(10ms/1ms)")
		defer func() { _ = t.SetStandard() }()
	}

	last := time.Now()
	for ctx.Err() == nil {
		time.Sleep(period)
		now := time.Now()
		jit := (now.Sub(last) - period).Abs().Nanoseconds()
		last = now
		for cur := st.rtMaxJitNs.Load(); jit > cur && !st.rtMaxJitNs.CompareAndSwap(cur, jit); cur = st.rtMaxJitNs.Load() {
		}
		st.rtTicks.Add(1)
	}
}
