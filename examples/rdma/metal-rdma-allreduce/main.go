//go:build darwin

// Command metal-rdma-allreduce demonstrates zero-copy Metal MTLBuffer <-> RDMA
// Memory Region registration and a 2-rank GPU-accelerated allreduce collective.
//
// It allocates page-aligned anonymous memory via mmap, wraps it zero-copy as an
// MTLBuffer (newBufferWithBytesNoCopy:length:options:deallocator:), runs Metal
// compute kernels in place, registers the exact same virtual address as an RDMA
// Memory Region (ibv_reg_mr), and executes either a live two-node RDMA
// allreduce (-mode=two-node) or a single-host self-check (-mode=loopback).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	log.SetFlags(0)
	mode := flag.String("mode", "loopback", "execution mode: loopback or two-node")
	role := flag.String("role", "server", "two-node role: server (rank 0) or client (rank 1)")
	addr := flag.String("addr", "127.0.0.1:18515", "two-node TCP OOB handshake address")
	device := flag.String("device", "", "optional RDMA device name (e.g. rdma_en1)")
	elems := flag.Int("elems", 262144, "number of float32 elements per rank (default 262144 = 1 MiB)")
	chunk := flag.Int("chunk", defaultRDMAFrameBytes, "RDMA frame size in bytes for two-node mode")
	allowRTR := flag.Bool("allow-rtr", false, "explicitly allow QP INIT->RTR transition in two-node mode")
	timeout := flag.Duration("timeout", 30*time.Second, "two-node OOB/transfer timeout")
	flag.Parse()

	gpu, err := NewGPUContext()
	if err != nil {
		log.Fatalf("metal-rdma-allreduce: %v", err)
	}

	switch *mode {
	case "loopback":
		if err := runLoopback(gpu, *elems, *device); err != nil {
			log.Fatalf("metal-rdma-allreduce: %v", err)
		}
	case "two-node":
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		res, err := RunTwoNodeRDMAAllReduce(ctx, gpu, TwoNodeConfig{
			Role:      *role,
			Addr:      *addr,
			Device:    *device,
			Elems:     *elems,
			FrameSize: *chunk,
			AllowRTR:  *allowRTR,
			Timeout:   *timeout,
		})
		if err != nil {
			log.Fatalf("metal-rdma-allreduce: %v", err)
		}
		bw := float64(res.PayloadBytes) / res.ExchangeTime.Seconds() / (1 << 20)
		fmt.Printf("mode=two-node rank=%d device=%s hardware_rdma_active=%v\n", res.Rank, res.DeviceName, res.HardwareRDMA)
		fmt.Printf("qp: local=%d remote=%d send_lkey=%#x recv_lkey=%#x\n", res.LocalQPN, res.RemoteQPN, res.SendLKey, res.RecvLKey)
		fmt.Printf("allreduce: bytes=%d exchange=%v (%.2f MiB/s) gpu_reduce=%v checksum=%.2f\n",
			res.PayloadBytes, res.ExchangeTime.Round(time.Microsecond), bw, res.ReduceTime.Round(time.Microsecond), res.TensorSum)
	default:
		fmt.Fprintf(os.Stderr, "unknown -mode %q (want loopback or two-node)\n", *mode)
		os.Exit(2)
	}
}

func runLoopback(gpu *GPUContext, elems int, preferredDevice string) error {
	fmt.Printf("metal-rdma-allreduce (mode=loopback)\n")
	fmt.Printf("metal_device: %s\n", gpu.DeviceName)

	// 1. Allocate 4 page-aligned zero-copy Metal slabs (send/recv for 2 simulated ranks).
	send0, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		return err
	}
	defer func() { _ = send0.Close() }()
	recv0, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		return err
	}
	defer func() { _ = recv0.Close() }()
	send1, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		return err
	}
	defer func() { _ = send1.Close() }()
	recv1, err := NewMetalSlab(gpu.Device, elems)
	if err != nil {
		return err
	}
	defer func() { _ = recv1.Close() }()

	fmt.Printf("metal_slab: elems=%d payload=%d B aligned=%d B page_size=%d B\n",
		elems, len(send0.PayloadBytes()), send0.AlignedBytes(), send0.PageSize())
	fmt.Printf("zero_copy_va: rank0_send=%#x (MTLBuffer.Contents == mmap base, page-aligned)\n", send0.Addr())

	// 2. Dispatch Metal compute kernels to populate both ranks' tensors in place.
	fillStart := time.Now()
	if err := gpu.FillTensor(send0, 0); err != nil {
		return err
	}
	if err := gpu.FillTensor(send1, 1); err != nil {
		return err
	}
	fillDur := time.Since(fillStart)

	sum0, err := VerifyTensor(send0.Float32s(), func(i int) float32 { return ExpectedRankValue(0, i) })
	if err != nil {
		return fmt.Errorf("rank 0 GPU fill verification: %w", err)
	}
	sum1, err := VerifyTensor(send1.Float32s(), func(i int) float32 { return ExpectedRankValue(1, i) })
	if err != nil {
		return fmt.Errorf("rank 1 GPU fill verification: %w", err)
	}
	fmt.Printf("gpu_fill: ok time=%v rank0_sum=%.2f rank1_sum=%.2f\n", fillDur.Round(time.Microsecond), sum0, sum1)

	// 3. Probe RDMA devices and attempt ibv_reg_mr on the exact MTLBuffer backing memory.
	probe := ProbeAndRegisterMetalMR(send0, preferredDevice)
	fmt.Printf("rdma_probe: librdma_available=%v devices=%d active_port=%v\n",
		probe.LibRDMAAvailable, len(probe.Devices), probe.ActivePortFound)
	for _, d := range probe.Devices {
		if d.Error != "" {
			fmt.Printf("  device %-10s error=%s\n", d.Name, d.Error)
			continue
		}
		fmt.Printf("  device %-10s state=%-10s link=%-11s active_mtu=%d safe_route_gid=%v\n",
			d.Name, d.PortStateName, d.LinkLayerName, d.ActiveMTU, d.HasSafeRoute)
	}
	if probe.MRRegistered {
		fmt.Printf("rdma_mr_on_metal_buffer: OK device=%s va=%#x len=%d mr=%#x lkey=%#x rkey=%#x\n",
			probe.SelectedDevice, probe.MRAddr, probe.MRLength, probe.MRHandle, probe.MRLKey, probe.MRRKey)
	} else {
		fmt.Printf("rdma_mr_on_metal_buffer: UNAVAILABLE (%s)\n", probe.MRError)
	}

	// 4. Execute the 2-rank exchange over local TCP loopback (honest single-host fallback)
	// directly reading/writing the page-aligned MTLBuffer slabs, then reduce on GPU.
	exchangeDur, err := LoopbackTCPExchange(send0, recv0, send1, recv1)
	if err != nil {
		return fmt.Errorf("loopback exchange: %w", err)
	}

	reduceStart := time.Now()
	if err := gpu.ReduceAdd(send0, recv0); err != nil {
		return err
	}
	if err := gpu.ReduceAdd(send1, recv1); err != nil {
		return err
	}
	reduceDur := time.Since(reduceStart)

	wantFn := func(i int) float32 { return ExpectedRankValue(0, i) + ExpectedRankValue(1, i) }
	gotSum0, err := VerifyTensor(send0.Float32s(), wantFn)
	if err != nil {
		return fmt.Errorf("rank 0 allreduce verification: %w", err)
	}
	gotSum1, err := VerifyTensor(send1.Float32s(), wantFn)
	if err != nil {
		return fmt.Errorf("rank 1 allreduce verification: %w", err)
	}

	// Bidirectional bytes transferred = 2 * payload.
	bwMiB := float64(2*len(send0.PayloadBytes())) / exchangeDur.Seconds() / (1 << 20)
	fmt.Printf("transport: loopback-tcp-fallback (hardware_rdma_active=false; single-host mode)\n")
	fmt.Printf("allreduce: verified=true exchange=%v (%.1f MiB/s bidir) gpu_reduce=%v rank0_sum=%.2f rank1_sum=%.2f\n",
		exchangeDur.Round(time.Microsecond), bwMiB, reduceDur.Round(time.Microsecond), gotSum0, gotSum1)
	return nil
}
