//go:build darwin

package telemetry

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/x/ane"
)

// ProbeDiagnostics returns best-effort diagnostic information about the kernel.
// Fields marked "Known" are true only if the corresponding selector was available.
func ProbeDiagnostics(m *ane.Model) Diagnostics {
	var d Diagnostics

	switch m.CompileModelType() {
	case ane.ModelTypeMIL:
		d.ProgramClass = "ANEInMemoryModel"
		d.ProgramClassKnown = true
		modelID := objc.ID(m.InMemModelObjcID())
		probeModelDiags(modelID, &d)

	case ane.ModelTypePackage:
		d.ProgramClass = "ANEModel"
		d.ProgramClassKnown = true
		modelID := objc.ID(m.ModelObjcID())
		probeModelDiags(modelID, &d)
	}

	return d
}

func probeModelDiags(id objc.ID, d *Diagnostics) {
	if depth, ok := probeQueueDepth(id); ok {
		d.ModelQueueDepth = depth
		d.ModelQueueDepthKnown = true
	}
	if prog := probeProgramForEval(id); prog != 0 {
		probeProgramDiags(prog, d)
	}
	if handle, ok := probeProgramHandle(id); ok {
		d.ProgramHandle = handle
		d.ProgramHandleKnown = true
	}
	if state, ok := probeModelState(id); ok {
		d.ModelState = state
		d.ModelStateKnown = true
	}
}

func probeQueueDepth(id objc.ID) (depth int, ok bool) {
	sel := objc.Sel("queueDepth")
	if id == 0 || !objc.RespondsToSelector(id, sel) {
		return 0, false
	}
	rv := objc.Send[int8](id, sel)
	return int(rv), true
}

func probeProgramForEval(id objc.ID) objc.ID {
	sel := objc.Sel("program")
	if id == 0 || !objc.RespondsToSelector(id, sel) {
		return 0
	}
	return objc.Send[objc.ID](id, sel)
}

func probeProgramDiags(prog objc.ID, d *Diagnostics) {
	if prog == 0 {
		return
	}
	if sel := objc.Sel("currentAsyncRequestsInFlight"); objc.RespondsToSelector(prog, sel) {
		d.AsyncRequestsInFlight = objc.Send[int64](prog, sel)
		d.AsyncRequestsInFlightKnown = true
	}
	if sel := objc.Sel("queueDepth"); objc.RespondsToSelector(prog, sel) {
		d.ProgramQueueDepth = int(objc.Send[int8](prog, sel))
		d.ProgramQueueDepthKnown = true
	}
	if sel := objc.Sel("programHandle"); objc.RespondsToSelector(prog, sel) {
		rv := objc.Send[uint64](prog, sel)
		if !d.ProgramHandleKnown {
			d.ProgramHandle = rv
			d.ProgramHandleKnown = true
		}
	}
}

func probeProgramHandle(id objc.ID) (uint64, bool) {
	sel := objc.Sel("programHandle")
	if id == 0 || !objc.RespondsToSelector(id, sel) {
		return 0, false
	}
	return objc.Send[uint64](id, sel), true
}

func probeModelState(id objc.ID) (uint64, bool) {
	sel := objc.Sel("state")
	if id == 0 || !objc.RespondsToSelector(id, sel) {
		return 0, false
	}
	return objc.Send[uint64](id, sel), true
}
