//go:build darwin

// Command vdsp-blas-reduce benchmarks and verifies Apple Accelerate vDSP and
// BLAS elementwise vector reductions (Sum, Min, Max) for float32 and float16
// against scalar Go loops matching x/jaccl/reduce.go semantics.
package main

import (
	"flag"
	"fmt"
	"math"
	"runtime"
	"time"
)

type payloadSize struct {
	label string
	bytes int
}

var payloadLadder = []payloadSize{
	{"4 KiB", 4 << 10},
	{"16 KiB", 16 << 10},
	{"64 KiB", 64 << 10},
	{"256 KiB", 256 << 10},
	{"1 MiB", 1 << 20},
	{"4 MiB", 4 << 20},
	{"16 MiB", 16 << 20},
	{"64 MiB", 64 << 20},
}

func main() {
	minTime := flag.Duration("min-time", 50*time.Millisecond, "minimum measurement window per benchmark cell")
	tileElems := flag.Int("fp16-tile", DefaultFloat16TileElems, "float16 conversion tile size in elements")
	flag.Parse()

	red := NewReducer(*tileElems)

	fmt.Printf("Accelerate vDSP / BLAS Reduction Benchmark (GOOS=%s GOARCH=%s Go=%s)\n",
		runtime.GOOS, runtime.GOARCH, runtime.Version())
	fmt.Printf("Effective GB/s counts 3*payload (read dst + read src + write dst) for binary reductions, 1*payload for vDSP_sve.\n\n")

	printNaNSemanticsProbe(red)
	printAllocCheck(red)

	maxBytes := payloadLadder[len(payloadLadder)-1].bytes
	srcF32 := makeFloat32Data(maxBytes / 4)
	dstF32 := make([]float32, maxBytes/4)
	baseF32 := makeFloat32Data(maxBytes / 4)

	fmt.Println("## float32 Sum (Scalar Go vs vDSP_vadd vs cblas_saxpy)")
	fmt.Printf("%-8s  %11s  %11s  %11s  %10s  %8s  %11s  %10s  %8s\n",
		"Payload", "Scalar (µs)", "Scalar GB/s", "vDSP (µs)", "vDSP GB/s", "vDSP x", "BLAS (µs)", "BLAS GB/s", "BLAS x")
	for _, p := range payloadLadder {
		n := p.bytes / 4
		s := srcF32[:n]
		d := dstF32[:n]
		b := baseF32[:n]

		copy(d, b)
		scalarDur := benchOp(*minTime, func() {
			ScalarReduceFloat32(d, s, OpSum)
		})
		copy(d, b)
		vdspDur := benchOp(*minTime, func() {
			red.ReduceFloat32(d, s, OpSum)
		})
		copy(d, b)
		blasDur := benchOp(*minTime, func() {
			BLASAddFloat32(d, s)
		})

		traffic := float64(p.bytes) * 3
		fmt.Printf("%-8s  %11.2f  %11.2f  %11.2f  %10.2f  %7.2fx  %11.2f  %10.2f  %7.2fx\n",
			p.label,
			us(scalarDur), gbps(traffic, scalarDur),
			us(vdspDur), gbps(traffic, vdspDur), float64(scalarDur)/float64(vdspDur),
			us(blasDur), gbps(traffic, blasDur), float64(scalarDur)/float64(blasDur),
		)
	}
	fmt.Println()

	for _, op := range []Op{OpMin, OpMax} {
		fmt.Printf("## float32 %s (Scalar Go vs vDSP_v%s)\n", op, opLower(op))
		fmt.Printf("%-8s  %11s  %11s  %11s  %10s  %8s\n",
			"Payload", "Scalar (µs)", "Scalar GB/s", "vDSP (µs)", "vDSP GB/s", "Speedup")
		for _, p := range payloadLadder {
			n := p.bytes / 4
			s := srcF32[:n]
			d := dstF32[:n]
			b := baseF32[:n]

			copy(d, b)
			scalarDur := benchOp(*minTime, func() {
				ScalarReduceFloat32(d, s, op)
			})
			copy(d, b)
			vdspDur := benchOp(*minTime, func() {
				red.ReduceFloat32(d, s, op)
			})

			traffic := float64(p.bytes) * 3
			fmt.Printf("%-8s  %11.2f  %11.2f  %11.2f  %10.2f  %7.2fx\n",
				p.label,
				us(scalarDur), gbps(traffic, scalarDur),
				us(vdspDur), gbps(traffic, vdspDur), float64(scalarDur)/float64(vdspDur),
			)
		}
		fmt.Println()
	}

	fmt.Println("## float32 Horizontal Sum (vDSP_sve, 1-vector scan)")
	fmt.Printf("%-8s  %13s  %10s\n", "Payload", "vDSP_sve (µs)", "Read GB/s")
	var sink float32
	for _, p := range payloadLadder {
		n := p.bytes / 4
		s := srcF32[:n]
		dur := benchOp(*minTime, func() {
			sink += red.HorizontalSumFloat32(s)
		})
		fmt.Printf("%-8s  %13.2f  %10.2f\n", p.label, us(dur), gbps(float64(p.bytes), dur))
	}
	if sink == math.MaxFloat32 {
		fmt.Println(sink)
	}
	fmt.Println()

	srcF16 := makeFloat16Data(maxBytes / 2)
	dstF16 := make([]uint16, maxBytes/2)
	baseF16 := makeFloat16Data(maxBytes / 2)

	for _, op := range []Op{OpSum, OpMin, OpMax} {
		fmt.Printf("## float16 %s (Scalar Go vs vImage+vDSP tiled=%d)\n", op, *tileElems)
		fmt.Printf("%-8s  %11s  %11s  %11s  %10s  %8s\n",
			"Payload", "Scalar (µs)", "Scalar GB/s", "vDSP (µs)", "vDSP GB/s", "Speedup")
		for _, p := range payloadLadder {
			n := p.bytes / 2
			s := srcF16[:n]
			d := dstF16[:n]
			b := baseF16[:n]

			copy(d, b)
			scalarDur := benchOp(*minTime, func() {
				ScalarReduceFloat16(d, s, op)
			})
			copy(d, b)
			vdspDur := benchOp(*minTime, func() {
				red.ReduceFloat16(d, s, op)
			})

			traffic := float64(p.bytes) * 3
			fmt.Printf("%-8s  %11.2f  %11.2f  %11.2f  %10.2f  %7.2fx\n",
				p.label,
				us(scalarDur), gbps(traffic, scalarDur),
				us(vdspDur), gbps(traffic, vdspDur), float64(scalarDur)/float64(vdspDur),
			)
		}
		fmt.Println()
	}
}

func printNaNSemanticsProbe(red *Reducer) {
	qNaN := math.Float32frombits(0x7fc00001)
	one := float32(1.0)
	negZero := math.Float32frombits(0x80000000)
	posZero := float32(0.0)

	type probe struct {
		name string
		a, b float32
	}
	probes := []probe{
		{"(qNaN, 1.0)", qNaN, one},
		{"(1.0, qNaN)", one, qNaN},
		{"(-0.0, +0.0)", negZero, posZero},
		{"(+0.0, -0.0)", posZero, negZero},
	}

	fmt.Println("## NaN & Signed-Zero Semantics Probe (float32)")
	fmt.Printf("%-14s  %-5s  %-16s  %-16s  %-16s\n", "Input", "Op", "Scalar(jaccl)", "vDSP", "cblas_saxpy")
	for _, op := range []Op{OpSum, OpMin, OpMax} {
		for _, pr := range probes {
			dScalar := []float32{pr.a}
			ScalarReduceFloat32(dScalar, []float32{pr.b}, op)

			dVDSP := []float32{pr.a}
			red.ReduceFloat32(dVDSP, []float32{pr.b}, op)

			blasStr := "-"
			if op == OpSum {
				dBLAS := []float32{pr.a}
				BLASAddFloat32(dBLAS, []float32{pr.b})
				blasStr = fmtF32(dBLAS[0])
			}
			fmt.Printf("%-14s  %-5s  %-16s  %-16s  %-16s\n",
				pr.name, op, fmtF32(dScalar[0]), fmtF32(dVDSP[0]), blasStr)
		}
	}
	fmt.Println()
}

func printAllocCheck(red *Reducer) {
	dstF32 := make([]float32, 4096)
	srcF32 := make([]float32, 4096)
	dstF16 := make([]uint16, 4096)
	srcF16 := make([]uint16, 4096)

	checks := []struct {
		name string
		fn   func()
	}{
		{"vDSP_vadd (f32, SyscallN)", func() { red.ReduceFloat32(dstF32, srcF32, OpSum) }},
		{"vDSP_vmin (f32, SyscallN)", func() { red.ReduceFloat32(dstF32, srcF32, OpMin) }},
		{"vDSP_vmax (f32, SyscallN)", func() { red.ReduceFloat32(dstF32, srcF32, OpMax) }},
		{"vDSP_sve (f32, SyscallN)", func() { _ = red.HorizontalSumFloat32(srcF32) }},
		{"vImage+vDSP (f16, SyscallN)", func() { red.ReduceFloat16(dstF16, srcF16, OpSum) }},
		{"cblas_saxpy (RegisterFunc)", func() { BLASAddFloat32(dstF32, srcF32) }},
	}

	fmt.Println("## Zero-Allocation Verification (100 runs)")
	for _, c := range checks {
		c.fn() // warm up
		allocs := measureAllocs(100, c.fn)
		fmt.Printf("  %-28s  %.0f allocs/op\n", c.name, allocs)
	}
	fmt.Println()
}

func measureAllocs(runs int, fn func()) float64 {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range runs {
		fn()
	}
	runtime.ReadMemStats(&after)
	return float64(after.Mallocs-before.Mallocs) / float64(runs)
}

func benchOp(minTime time.Duration, fn func()) time.Duration {
	fn() // warm up
	iters := 1
	for {
		start := time.Now()
		for range iters {
			fn()
		}
		elapsed := time.Since(start)
		if elapsed >= minTime {
			return elapsed / time.Duration(iters)
		}
		if elapsed < minTime/8 {
			iters *= 4
		} else {
			iters *= 2
		}
	}
}

func makeFloat32Data(n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = float32((i%251)-125) * 0.001
	}
	return out
}

func makeFloat16Data(n int) []uint16 {
	out := make([]uint16, n)
	for i := range out {
		out[i] = float32ToHalf(float32((i%251)-125) * 0.001)
	}
	return out
}

func us(d time.Duration) float64 {
	return float64(d) / float64(time.Microsecond)
}

func gbps(bytes float64, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return bytes / d.Seconds() / 1e9
}

func opLower(op Op) string {
	switch op {
	case OpMin:
		return "min"
	case OpMax:
		return "max"
	default:
		return "add"
	}
}

func fmtF32(v float32) string {
	b := math.Float32bits(v)
	if math.IsNaN(float64(v)) {
		return fmt.Sprintf("NaN(0x%08x)", b)
	}
	if v == 0 {
		if b&0x80000000 != 0 {
			return "-0.0"
		}
		return "+0.0"
	}
	return fmt.Sprintf("%g", v)
}
