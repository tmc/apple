//go:build darwin

package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/ossync"
	"github.com/tmc/apple/x/workgroup"
	"github.com/tmc/apple/x/xpctensor"
	"github.com/tmc/apple/x/zerocopy"
)

func runWorker(configPath string) error {
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("read worker config: %w", err)
	}
	var cfg workerConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return fmt.Errorf("unmarshal worker config: %w", err)
	}

	// Verify the broker's x/enclave-signed tenant attestation before attaching.
	if err := verifyAttestation(cfg.PubKey, cfg.Attestation, cfg.Signature); err != nil {
		return fmt.Errorf("verify tenant attestation: %w", err)
	}

	reqRing, reqCleanup, err := openSharedRing(cfg.ReqRingPath)
	if err != nil {
		return fmt.Errorf("open req ring: %w", err)
	}
	defer reqCleanup()

	respRing, respCleanup, err := openSharedRing(cfg.RespRingPath)
	if err != nil {
		return fmt.Errorf("open resp ring: %w", err)
	}
	defer respCleanup()

	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		return fmt.Errorf("create surface pool: %w", err)
	}
	defer pool.Close()

	attachStart := time.Now()
	surf := iosurface.IOSurfaceLookup(cfg.SurfaceID)
	if surf == 0 {
		return fmt.Errorf("IOSurfaceLookup(%d) returned 0", cfg.SurfaceID)
	}
	defer xpctensor.ReleaseSurface(surf)

	slab, err := pool.Wrap(surf)
	if err != nil {
		return fmt.Errorf("wrap surface: %w", err)
	}
	defer slab.Close()
	attachDur := time.Since(attachStart)

	weights := slab.Bytes()
	if int64(len(weights)) < cfg.WeightBytes {
		return fmt.Errorf("attached surface size %d < expected %d", len(weights), cfg.WeightBytes)
	}
	weights = weights[:cfg.WeightBytes]

	wg, err := workgroup.New(fmt.Sprintf("shared-weight-worker-%d", cfg.WorkerID))
	if err != nil {
		return fmt.Errorf("workgroup.New: %w", err)
	}
	defer wg.Close()

	maxThreads := uint32(wg.MaxParallelThreads())
	ctx := context.Background()

	// Pin the worker's ring-consumer loop onto a P-core OS thread at
	// UserInteractive QoS inside the os_workgroup.
	return workgroup.RunPinned(ctx, workgroup.UserInteractive, wg, func(ctx context.Context) error {
		qos, _, err := workgroup.CurrentThreadQoS()
		if err != nil {
			return fmt.Errorf("CurrentThreadQoS: %w", err)
		}
		flags := flagAttested | flagWorkgroup
		if qos == workgroup.UserInteractive {
			flags |= flagPCoreQoS
		}

		var reqBuf [ringSlotSize]byte
		var respBuf [ringSlotSize]byte

		for {
			err := reqRing.PopTimeout(reqBuf[:], 2*time.Second)
			if err != nil {
				if errors.Is(err, ossync.ErrTimeout) || errors.Is(err, ossync.ErrInterrupted) {
					continue
				}
				return fmt.Errorf("req ring pop: %w", err)
			}

			wakeNS := time.Now().UnixNano()
			req := decodeJobDesc(reqBuf[:])
			res := jobResult{
				JobID:      req.JobID,
				WorkerID:   uint32(cfg.WorkerID),
				Status:     statusOK,
				QoSClass:   uint32(qos),
				AttachNS:   attachDur.Nanoseconds(),
				Flags:      flags,
				MaxThreads: maxThreads,
			}
			if wakeNS >= req.SentNS {
				res.WakeNS = wakeNS - req.SentNS
			}

			switch req.Op {
			case opVerifyAlias:
				off := int(req.SentinelOff)
				if off < 0 || off+8 > len(weights) {
					res.Status = statusErr
				} else if req.WriteBack != 0 {
					binary.LittleEndian.PutUint64(weights[off:off+8], req.SentinelVal)
					res.SentinelVal = req.SentinelVal
				} else {
					res.SentinelVal = binary.LittleEndian.Uint64(weights[off : off+8])
				}

			case opInfer:
				start := time.Now()
				off := int(req.Offset)
				length := int(req.Length)
				if off < 0 || length <= 0 || off+length > len(weights) {
					res.Status = statusErr
				} else {
					res.Checksum = weightSliceChecksum(weights[off : off+length])
				}
				res.ComputeNS = time.Since(start).Nanoseconds()

			case opShutdown:
				res.encode(respBuf[:])
				_ = respRing.PushTimeout(respBuf[:], 2*time.Second)
				return nil

			default:
				res.Status = statusErr
			}

			res.encode(respBuf[:])
			if err := respRing.PushTimeout(respBuf[:], 5*time.Second); err != nil {
				return fmt.Errorf("resp ring push: %w", err)
			}
		}
	})
}

func openSharedRing(path string) (*ossync.Ring, func(), error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, nil, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	size := int(info.Size())
	data, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	ring, err := ossync.OpenRing(data)
	if err != nil {
		_ = syscall.Munmap(data)
		_ = f.Close()
		return nil, nil, err
	}
	cleanup := func() {
		_ = syscall.Munmap(data)
		_ = f.Close()
	}
	return ring, cleanup, nil
}
