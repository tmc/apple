//go:build darwin

package ondeviceasr

import (
	"errors"
	"sync"
	"testing"

	"github.com/tmc/apple/avfaudio"
)

type testRequest struct {
	started, resume chan struct{}
	calls           []string
}

func (r *testRequest) AppendAudioPCMBuffer(avfaudio.AVAudioPCMBuffer) {
	close(r.started)
	<-r.resume
	r.calls = append(r.calls, "append")
}

func (r *testRequest) EndAudio() { r.calls = append(r.calls, "end") }
func (r *testRequest) Release()  { r.calls = append(r.calls, "release") }

func TestSessionCloseDuringAppend(t *testing.T) {
	req := &testRequest{started: make(chan struct{}), resume: make(chan struct{})}
	s := &Session{req: req, events: make(chan TranscriptEvent, 1)}
	// Only the fake request sees this nonzero ID.
	buf := avfaudio.AVAudioPCMBufferFromID(1)
	var wg sync.WaitGroup
	wg.Go(func() {
		if err := s.WritePCMBuffer(buf); err != nil {
			t.Error(err)
		}
	})
	<-req.started
	if s.input.TryLock() {
		s.input.Unlock()
		t.Error("append did not hold the input lock")
	}
	// A callback must still be able to deliver results during append.
	s.emit(TranscriptEvent{}, false)
	wg.Go(func() { s.EndAudio() })
	wg.Go(func() { s.Close() })
	close(req.resume)
	wg.Wait()
	if got := req.calls; len(got) != 3 || got[0] != "append" || got[1] != "end" || got[2] != "release" {
		t.Errorf("request calls = %v", got)
	}
	if err := s.WritePCMBuffer(buf); !errors.Is(err, ErrClosed) {
		t.Errorf("write after close = %v", err)
	}
}

type testTask struct{ calls string }

func (t *testTask) Retain()  { t.calls += "retain " }
func (t *testTask) Cancel()  { t.calls += "cancel " }
func (t *testTask) Release() { t.calls += "release" }

func TestSessionOwnsTaskUntilClose(t *testing.T) {
	s := &Session{events: make(chan TranscriptEvent, 1)}
	task := new(testTask)
	s.setTask(task)
	s.emit(TranscriptEvent{Final: true}, true)
	if task.calls != "retain " {
		t.Fatalf("before close: %q", task.calls)
	}
	s.Close()
	s.Close()
	if task.calls != "retain cancel release" {
		t.Errorf("after close: %q", task.calls)
	}
}
