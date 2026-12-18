//go:build darwin

package ane

import (
	"fmt"
	"sync"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// MultiSurfaceEvalPlanConfig controls reusable mapped-request construction.
type MultiSurfaceEvalPlanConfig struct {
	ProcedureIndex      int
	QoS                 uint32
	DisableCacheMapping bool
	PreferDirect        bool
	EnableMetalWait     bool
	EnableMetalSignal   bool
	WaitValue           uint64
	SignalValue         uint64
	EnableFWToFWSignal  bool
	SignalOutputBinding int
}

// DefaultMultiSurfaceEvalPlanConfig returns conservative defaults.
func DefaultMultiSurfaceEvalPlanConfig() MultiSurfaceEvalPlanConfig {
	return MultiSurfaceEvalPlanConfig{
		ProcedureIndex:      0,
		PreferDirect:        true,
		WaitValue:           1,
		SignalValue:         1,
		SignalOutputBinding: 0,
	}
}

// MultiSurfaceEvalPlan keeps a mapped ANE request alive across evals.
type MultiSurfaceEvalPlan struct {
	model             *Model
	request           appleneuralengine.ANERequest
	completionBinding *appleneuralengine.CompletionHandlerBinding
	options           foundation.NSMutableDictionary
	qos               uint32
	preferDirect      bool
	waitEvent         *SharedEvent
	waitValue         uint64
	signalEvent       *SharedEvent
	signalValue       uint64
	retained          []objectivec.IObject
	inputs            []SurfaceBinding
	outputs           []SurfaceBinding
	unmap             func()
	hasSharedEvents   bool

	mu             sync.Mutex
	closed         bool
	pending        int
	completionCond *sync.Cond
	closeOnce      sync.Once
}

// NewMultiSurfaceEvalPlan creates a reusable mapped request for caller-owned surfaces.
func NewMultiSurfaceEvalPlan(model *Model, inputs, outputs []SurfaceBinding, cfg MultiSurfaceEvalPlanConfig) (*MultiSurfaceEvalPlan, error) {
	if model == nil {
		return nil, fmt.Errorf("ane: multi-surface eval plan model is nil")
	}
	if len(inputs) == 0 || len(outputs) == 0 {
		return nil, fmt.Errorf("ane: multi-surface eval plan requires at least one input and output")
	}
	def := DefaultMultiSurfaceEvalPlanConfig()
	if cfg == (MultiSurfaceEvalPlanConfig{}) {
		cfg = def
	}
	if cfg.QoS == 0 {
		cfg.QoS = model.qosValue()
	}
	if cfg.WaitValue == 0 {
		cfg.WaitValue = def.WaitValue
	}
	if cfg.SignalValue == 0 {
		cfg.SignalValue = def.SignalValue
	}
	if cfg.EnableMetalWait {
		cfg.EnableFWToFWSignal = true
	}
	if cfg.EnableMetalSignal {
		if cfg.SignalOutputBinding < 0 || cfg.SignalOutputBinding >= len(outputs) {
			return nil, fmt.Errorf("ane: signal output binding %d out of range [0,%d)", cfg.SignalOutputBinding, len(outputs))
		}
		if outputs[cfg.SignalOutputBinding].SymbolIndex < 0 {
			return nil, fmt.Errorf("ane: signal output binding %d has invalid symbol index %d", cfg.SignalOutputBinding, outputs[cfg.SignalOutputBinding].SymbolIndex)
		}
	}

	if err := model.beginEval(); err != nil {
		return nil, err
	}
	defer model.endEval()

	options := foundation.NewNSMutableDictionary()
	var waitEvent *SharedEvent
	var signalEvent *SharedEvent
	var retained []objectivec.IObject
	var sharedEvents objectivec.IObject
	var request appleneuralengine.ANERequest
	var completionBinding *appleneuralengine.CompletionHandlerBinding

	succeeded := false
	defer func() {
		if succeeded {
			return
		}
		if completionBinding != nil {
			completionBinding.Release()
		}
		if waitEvent != nil {
			waitEvent.Close()
		}
		if signalEvent != nil {
			signalEvent.Close()
		}
		if request.ID != 0 {
			objectivec.ObjectFromID(request.ID).Release()
		}
		if options.ID != 0 {
			options.Release()
		}
		for _, obj := range retained {
			if obj != nil && obj.GetID() != 0 {
				objectivec.ObjectFromID(obj.GetID()).Release()
			}
		}
	}()

	if cfg.EnableMetalWait || cfg.EnableMetalSignal {
		options.SetObjectForKey(
			foundation.GetNSNumberClass().NumberWithBool(true),
			nsStringKey("kANEFDisableIOFencesUseSharedEventsKey"),
		)
		if cfg.EnableFWToFWSignal {
			options.SetObjectForKey(
				foundation.GetNSNumberClass().NumberWithBool(true),
				nsStringKey("kANEFEnableFWToFWSignal"),
			)
		}

		signalArr := foundation.NewNSMutableArray()
		waitArr := foundation.NewNSMutableArray()
		retained = append(retained, signalArr, waitArr)

		if cfg.EnableMetalSignal {
			var err error
			signalEvent, err = NewSharedEvent()
			if err != nil {
				return nil, err
			}
			sig := appleneuralengine.GetANESharedSignalEventClass().SignalEventWithValueSymbolIndexEventTypeSharedEvent(
				cfg.SignalValue,
				uint32(outputs[cfg.SignalOutputBinding].SymbolIndex),
				eventTypeSignal,
				signalEvent.ev,
			)
			if sig == nil || sig.GetID() == 0 {
				return nil, fmt.Errorf("ane: failed to create ANESharedSignalEvent")
			}
			signalArr.AddObject(sig)
			objectivec.ObjectFromID(sig.GetID()).Retain()
			retained = append(retained, sig)
		}
		if cfg.EnableMetalWait {
			var err error
			waitEvent, err = NewSharedEvent()
			if err != nil {
				return nil, err
			}
			waitObj := appleneuralengine.GetANESharedWaitEventClass().WaitEventWithValueSharedEvent(cfg.WaitValue, waitEvent.ev)
			if waitObj == nil || waitObj.GetID() == 0 {
				return nil, fmt.Errorf("ane: failed to create ANESharedWaitEvent")
			}
			waitArr.AddObject(waitObj)
			objectivec.ObjectFromID(waitObj.GetID()).Retain()
			retained = append(retained, waitObj)
		}

		sharedEvents = appleneuralengine.GetANESharedEventsClass().SharedEventsWithSignalEventsWaitEvents(signalArr, waitArr)
		if sharedEvents == nil || sharedEvents.GetID() == 0 {
			return nil, fmt.Errorf("ane: failed to create ANESharedEvents")
		}
	}

	req, keepAlive, err := createRequestFromBindingsWithSharedEvents(inputs, outputs, cfg.ProcedureIndex, sharedEvents)
	if err != nil {
		return nil, err
	}
	retained = append(retained, keepAlive...)
	objectivec.ObjectFromID(req.ID).Retain()
	request = req
	if !request.Validate() {
		return nil, fmt.Errorf("ane: request validation failed")
	}
	plan := &MultiSurfaceEvalPlan{
		model:           model,
		request:         request,
		options:         options,
		qos:             cfg.QoS,
		preferDirect:    cfg.PreferDirect,
		waitEvent:       waitEvent,
		waitValue:       cfg.WaitValue,
		signalEvent:     signalEvent,
		signalValue:     cfg.SignalValue,
		retained:        retained,
		inputs:          append([]SurfaceBinding(nil), inputs...),
		outputs:         append([]SurfaceBinding(nil), outputs...),
		hasSharedEvents: sharedEvents != nil,
	}
	if sharedEvents != nil {
		// On macOS 26.6.2+, _ANEProgramForEvaluation invokes completionHandler
		// unconditionally when _ANESharedEvents is attached.
		completionBinding = request.SetCompletionHandlerRetained(func(bool) {
			plan.noteCompletion()
		})
		plan.completionBinding = completionBinding
	}

	unmap, err := model.mapRequest(request, !cfg.DisableCacheMapping)
	if err != nil {
		return nil, wrapErr("map", err)
	}
	plan.unmap = unmap
	if err := model.registerEvalPlan(plan); err != nil {
		unmap()
		return nil, err
	}

	succeeded = true
	return plan, nil
}

func (p *MultiSurfaceEvalPlan) noteCompletion() {
	p.mu.Lock()
	if p.pending > 0 {
		p.pending--
		if p.pending == 0 && p.completionCond != nil {
			p.completionCond.Broadcast()
		}
	}
	p.mu.Unlock()
}

func (p *MultiSurfaceEvalPlan) waitCompletions(timeout time.Duration) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pending <= 0 {
		return true
	}
	if p.completionCond == nil {
		p.completionCond = sync.NewCond(&p.mu)
	}
	timedOut := false
	timer := time.AfterFunc(timeout, func() {
		p.mu.Lock()
		timedOut = true
		p.completionCond.Broadcast()
		p.mu.Unlock()
	})
	defer timer.Stop()
	for p.pending > 0 && !timedOut {
		p.completionCond.Wait()
	}
	return p.pending <= 0
}

// Eval evaluates the mapped request.
func (p *MultiSurfaceEvalPlan) Eval() error {
	if p == nil {
		return fmt.Errorf("ane: multi-surface eval plan is nil")
	}
	if err := p.model.beginEval(); err != nil {
		return err
	}
	defer p.model.endEval()

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return &ANEError{Op: "eval", Err: fmt.Errorf("multi-surface eval plan is closed")}
	}
	if p.hasSharedEvents {
		p.pending++
	}
	p.mu.Unlock()

	err := p.model.evaluateRequestWithQoS(p.request, p.options, p.qos, p.preferDirect)
	if err != nil && p.hasSharedEvents {
		p.noteCompletion()
	}
	return wrapErr("eval", err)
}

// WaitEventPort returns the shared-event Mach port used for Metal->ANE wait sync.
func (p *MultiSurfaceEvalPlan) WaitEventPort() uint32 {
	if p == nil || p.waitEvent == nil {
		return 0
	}
	return p.waitEvent.Port()
}

// SignalEventPort returns the shared-event Mach port used for ANE->Metal signal sync.
func (p *MultiSurfaceEvalPlan) SignalEventPort() uint32 {
	if p == nil || p.signalEvent == nil {
		return 0
	}
	return p.signalEvent.Port()
}

// WaitValue returns the configured wait-event value.
func (p *MultiSurfaceEvalPlan) WaitValue() uint64 {
	if p == nil {
		return 0
	}
	return p.waitValue
}

// SignalValue returns the configured signal-event value.
func (p *MultiSurfaceEvalPlan) SignalValue() uint64 {
	if p == nil {
		return 0
	}
	return p.signalValue
}

// WaitEvent returns a wrapper for the wait-event Mach port, if present.
func (p *MultiSurfaceEvalPlan) WaitEvent() *SharedEvent {
	if p == nil || p.waitEvent == nil {
		return nil
	}
	ev, err := SharedEventFromPort(p.waitEvent.Port())
	if err != nil {
		return nil
	}
	return ev
}

// SignalEvent returns a wrapper for the signal-event Mach port, if present.
func (p *MultiSurfaceEvalPlan) SignalEvent() *SharedEvent {
	if p == nil || p.signalEvent == nil {
		return nil
	}
	ev, err := SharedEventFromPort(p.signalEvent.Port())
	if err != nil {
		return nil
	}
	return ev
}

// Close waits for any in-flight shared-event completions, unmaps the request,
// and releases owned shared events.
func (p *MultiSurfaceEvalPlan) Close() error {
	if p == nil {
		return nil
	}
	var err error
	p.closeOnce.Do(func() {
		p.mu.Lock()
		p.closed = true
		hasSharedEvents := p.hasSharedEvents
		p.mu.Unlock()

		completed := true
		if hasSharedEvents {
			completed = p.waitCompletions(sharedEventCompletionTimeout)
		}
		if p.model != nil {
			p.model.unregisterEvalPlan(p)
		}
		if !completed {
			if p.model != nil {
				p.model.markAbandonedEvent()
			}
			err = &ANEError{Op: "close", Err: fmt.Errorf("timed out waiting for shared-event eval plan completion")}
			return
		}

		defer drainPool(newPool())

		if p.unmap != nil {
			p.unmap()
			p.unmap = nil
		}
		if p.completionBinding != nil {
			p.completionBinding.Release()
			p.completionBinding = nil
		}
		if p.waitEvent != nil {
			err = p.waitEvent.Close()
			p.waitEvent = nil
		}
		if p.signalEvent != nil {
			if closeErr := p.signalEvent.Close(); err == nil {
				err = closeErr
			}
			p.signalEvent = nil
		}
		if p.request.ID != 0 {
			objectivec.ObjectFromID(p.request.ID).Release()
			p.request = appleneuralengine.ANERequest{}
		}
		if p.options.ID != 0 {
			p.options.Release()
			p.options = foundation.NSMutableDictionary{}
		}
		for _, obj := range p.retained {
			if obj != nil && obj.GetID() != 0 {
				objectivec.ObjectFromID(obj.GetID()).Release()
			}
		}
		p.retained = nil
	})
	return err
}
