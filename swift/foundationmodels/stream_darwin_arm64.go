//go:build darwin && arm64

package foundationmodels

import (
	"context"
	"errors"
	"iter"

	"github.com/tmc/swiftgo/swiftasync"
	"github.com/tmc/swiftgo/swiftruntime"
)

// Stream yields successive snapshots from Swift's ResponseStream<String>.
// Each string is the full text so far. Replace the previous snapshot instead
// of appending. An error is terminal. Breaking the loop releases the iterator.
// Each iteration of the sequence starts a new request.
func (s *Session) Stream(ctx context.Context, prompt string, opts ...RespondOption) iter.Seq2[string, error] {
	options := append([]RespondOption(nil), opts...)
	return func(yield func(string, error) bool) {
		r, err := s.begin(ctx, prompt, options)
		if err != nil {
			yield("", err)
			return
		}
		defer r.end()
		stream, err := r.openStream(prompt)
		if err != nil {
			yield("", r.result(err))
			return
		}
		defer stream.Close()
		for {
			if err := r.ctx.Err(); err != nil {
				yield("", err)
				return
			}
			mv, ok, err := stream.Next(r.ctx)
			var text string
			if ok {
				text, err = r.native.lib.snapshotText(mv)
			}
			if err = r.result(err); err != nil {
				yield("", err)
				return
			}
			if !ok || !yield(text, nil) {
				return
			}
		}
	}
}

const snapshotContent = "$s16FoundationModels20LanguageModelSessionC14ResponseStreamV8SnapshotV7content18PartiallyGeneratedQzvg"

func (r *request) openStream(prompt string) (*swiftasync.Stream[*swiftruntime.ManagedValue], error) {
	l := r.native.lib
	rt, err := l.lib.Runtime()
	if err != nil {
		return nil, err
	}
	typ, err := rt.TypeByMangledName("16FoundationModels20LanguageModelSessionC14ResponseStreamV8SnapshotVy_SS_G")
	if err != nil {
		return nil, err
	}
	async, err := l.asyncRuntime()
	if err != nil {
		return nil, err
	}
	v := r.native.StreamResponseToOptionsStringGenerationOptions(prompt, r.options)
	if v == nil {
		return nil, errors.New("foundationmodels: could not start response stream")
	}
	defer v.Close()

	// OpenAsyncSequence borrows an initialized ManagedValue and returns an
	// owning iterator. The borrowed sequence can then be destroyed.
	seq, err := swiftruntime.NewManagedValue(v.val.Type())
	if err != nil {
		return nil, err
	}
	if err := v.val.Borrow(seq.InitializeCopy); err != nil {
		seq.Discard()
		return nil, err
	}
	defer seq.Destroy()
	stream, elem, err := async.OpenAsyncSequence(seq)
	if err != nil {
		return nil, err
	}
	if elem.Pointer() != typ.Pointer() {
		stream.Close()
		return nil, errors.New("foundationmodels: unexpected response stream element")
	}
	return stream, nil
}

func (l *Library) snapshotText(mv *swiftruntime.ManagedValue) (string, error) {
	value, err := l.lib.Adopt(mv)
	if err != nil {
		mv.Destroy()
		return "", err
	}
	defer value.Close()
	return responseText(l, value, snapshotContent)
}
