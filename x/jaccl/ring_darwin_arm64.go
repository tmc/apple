//go:build darwin && arm64

package jaccl

import (
	"context"
	"errors"
	"fmt"
)

// ringGather circulates one rank-sized block per step over persistent ring UC
// links using the in-band causal pipeline (no per-step TCP dials or credit
// handshakes).
func (b *nativeBackend) ringGather(ctx context.Context, dst, src []byte) error {
	if err := b.requireRing(); err != nil {
		return err
	}
	return ringGatherBlocks(b.cfg.Rank, b.cfg.Size, dst, src, len(b.ringLeft), func(step, wire int, forward, received []byte) error {
		return b.ringStage(ctx, b.ringRight[wire], b.ringLeft[wire], forward, received)
	})
}

func (b *nativeBackend) ringStage(ctx context.Context, sendLink, recvLink *nativeLink, src, dst []byte) error {
	return driveRingStage(ctx, sendLink, recvLink, src, dst)
}

func driveRingStage[T wireTransport](ctx context.Context, sendLink, recvLink T, src, dst []byte) error {
	stageCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sendErr := make(chan error, 1)
	go func() {
		err := wireSend(stageCtx, sendLink, src)
		if err != nil {
			cancel()
		}
		sendErr <- err
	}()
	recvErr := wireRecv(stageCtx, recvLink, dst)
	if recvErr != nil {
		cancel()
	}
	return joinRingErrors(recvErr, <-sendErr)
}

func (b *nativeBackend) requireRing() error {
	if b.cfg.Size < 2 {
		return nil
	}
	if !b.ring || len(b.ringLeft) == 0 || len(b.ringLeft) != len(b.ringRight) {
		return fmt.Errorf("ring has %d left and %d right wires: %w", len(b.ringLeft), len(b.ringRight), ErrUnsupported)
	}
	for wire := range b.ringLeft {
		if b.ringLeft[wire] == nil || b.ringRight[wire] == nil {
			return fmt.Errorf("ring wire %d is missing: %w", wire, ErrUnsupported)
		}
	}
	return nil
}

func joinRingErrors(errs ...error) error {
	return errors.Join(errs...)
}
