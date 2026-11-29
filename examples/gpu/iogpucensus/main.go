// Command iogpucensus runs the Step 0 private/iogpu SPI census described in
// design/iogpu-spec.md.
//
// For each public Metal object (MTLDevice, MTLBuffer, MTLTexture, MTLTensor,
// MTLResidencySet, MTLSharedEvent), it records:
//   - the concrete Objective-C class and full superclass chain, verifying
//     whether the expected IOGPUMetal* class is present (preventing wrong-class
//     false positives);
//   - selector presence across capability Groups A through G (plus a
//     deliberately absent negative-control selector);
//   - read-only semantic probes with positive and negative controls:
//     * Group A: AneIOSurface() identity and live aliasing vs copy verification
//     * Group B: DoesAliasResource() with aliased views and independent buffers
//     * Group C: device memory accounting and IOGPUMemoryInfo class identity
//     * Group D: residency set refcount/generation and resource purgeability
//     * Group F: WaitUntilSignaledValueTimeoutMS() timeout and signaled controls
//     * Group G: tensor backing buffer/surface metadata
//
// Process-wide mutating SPIs (makeAliasable, shutdown, prune, purge,
// setSegmentListShmemSize:, annotateResource:) are checked for selector
// presence only and are never invoked.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/iogpu"
)

// classExpectation pairs an object obtained from the public Metal API with the
// private IOGPUMetal* class design/iogpu-spec.md assumes it to inherit from.
type classExpectation struct {
	what  string
	want  string
	group string
	id    objc.ID
	note  string
}

type selectorCheck struct {
	group    string
	object   string
	selector string
	id       objc.ID
	wantIn   string // expected superclass for wrong-class check (optional)
	control  bool   // true if deliberately absent negative control
}

type censusOutcome struct {
	group    string
	object   string
	selector string
	outcome  string // "present", "absent", "wrong-class", "unavailable"
	control  bool
}

func main() {
	verbose := flag.Bool("v", false, "print intermediate object chains, probe details, and machine-readable CENSUS lines")
	probeSurface := flag.Bool("probe-ane-surface", true, "invoke the read-only _aneIOSurface aliasing vs copy probe")
	flag.Parse()

	// Metal objects must be created and inspected from one thread; pinning
	// keeps class lookups and probes reproducible.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	host := hostVersion()
	fmt.Printf("iogpucensus: Step 0 private/iogpu SPI census (design/iogpu-spec.md)\n")
	fmt.Printf("host: %s\n", host)

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.ID == 0 {
		fmt.Fprintln(os.Stderr, "iogpucensus: no Metal device; nothing to census")
		os.Exit(1)
	}
	fmt.Printf("device: %s\n\n", dev.Name())

	// Create public Metal objects.
	const bufBytes = 16 << 10 // 16 KiB (page-aligned on arm64)
	bufA := dev.NewBufferWithLengthOptions(bufBytes, metal.MTLResourceStorageModeShared)
	bufB := dev.NewBufferWithLengthOptions(bufBytes, metal.MTLResourceStorageModeShared)

	texDesc := metal.NewMTLTextureDescriptor()
	texDesc.SetTextureType(metal.MTLTextureType2D)
	texDesc.SetPixelFormat(metal.MTLPixelFormatR32Float)
	texDesc.SetWidth(16)
	texDesc.SetHeight(16)
	texDesc.SetUsage(metal.MTLTextureUsageShaderRead)
	texDesc.SetStorageMode(metal.MTLStorageModeShared)
	tex := dev.NewTextureWithDescriptor(texDesc)

	// Buffer-backed texture view (aliased with bufA).
	// bytesPerRow = 16 pixels * 4 bytes = 64, aligned to 256 bytes for linear textures.
	texOnA := bufA.NewTextureWithDescriptorOffsetBytesPerRow(texDesc, 0, 256)

	// Standalone and buffer-backed tensors (Metal 4 / macOS 26+).
	tensorDims := [2]int{16, 16}
	extents := metal.NewTensorExtentsWithRankValues(2, &tensorDims[0])
	tensorDesc := metal.NewMTLTensorDescriptor()
	tensorDesc.SetDataType(metal.MTLTensorDataTypeFloat32)
	tensorDesc.SetDimensions(extents)
	tensorDesc.SetUsage(metal.MTLTensorUsageCompute)
	tensorDesc.SetStorageMode(metal.MTLStorageModeShared)
	tensor, tensorErr := dev.NewTensorWithDescriptorError(tensorDesc)
	var tensorID objc.ID
	if tensorErr == nil && tensor != nil {
		tensorID = tensor.GetID()
	}
	tensorOnADesc := metal.NewMTLTensorDescriptor()
	tensorOnADesc.SetDataType(metal.MTLTensorDataTypeFloat32)
	tensorOnADesc.SetDimensions(extents)
	tensorStrides := [2]int{1, 16}
	strideExtents := metal.NewTensorExtentsWithRankValues(2, &tensorStrides[0])
	tensorOnADesc.SetStrides(strideExtents)
	tensorOnADesc.SetUsage(metal.MTLTensorUsageCompute)
	tensorOnADesc.SetStorageMode(metal.MTLStorageModeShared)
	tensorOnA, tensorOnAErr := bufA.NewTensorWithDescriptorOffsetError(tensorOnADesc, 0)
	var tensorOnAID objc.ID
	if tensorOnAErr == nil && tensorOnA != nil {
		tensorOnAID = tensorOnA.GetID()
	}

	// Residency set.
	resDesc := metal.NewMTLResidencySetDescriptor()
	resDesc.SetLabel("iogpucensus")
	resDesc.SetInitialCapacity(4)
	resSet, resSetErr := dev.NewResidencySetWithDescriptorError(resDesc)
	var resSetID objc.ID
	if resSetErr == nil && resSet != nil {
		resSetID = resSet.GetID()
	}

	// Shared event and regular event.
	sharedEvent := dev.NewSharedEvent()
	var sharedEventID objc.ID
	if sharedEvent != nil {
		sharedEventID = sharedEvent.GetID()
	}
	event := dev.NewEvent()
	var eventID objc.ID
	if event != nil {
		eventID = event.GetID()
	}

	// MemoryInfo intermediate object (read-only property on IOGPUMetalDevice).
	ioDev := iogpu.IOGPUMetalDeviceFromID(dev.ID)
	var memInfoID objc.ID
	if objc.RespondsToSelector(dev.ID, objc.Sel("memoryInfo")) {
		if mi := ioDev.MemoryInfo(); mi != nil {
			memInfoID = mi.GetID()
		}
	}

	// 1. Class-identity census.
	fmt.Println("=== 1. Class Identity ===")
	classExps := []classExpectation{
		{what: "MTLCreateSystemDefaultDevice()", want: "IOGPUMetalDevice", group: "C, E", id: dev.ID},
		{what: "device.newBufferWithLength:options:", want: "IOGPUMetalBuffer", group: "A, B", id: bufA.GetID()},
		{what: "device.newTextureWithDescriptor:", want: "IOGPUMetalTexture", group: "B", id: tex.GetID()},
		{what: "device.newTensorWithDescriptor:error:", want: "IOGPUMetalTensor", group: "G", id: tensorID, note: errNote(tensorErr)},
		{what: "device.newResidencySetWithDescriptor:error:", want: "IOGPUMetalResidencySet", group: "D", id: resSetID, note: errNote(resSetErr)},
		{what: "device.newSharedEvent", want: "IOGPUMetalMTLLateEvalEvent", group: "F", id: sharedEventID},
	}

	var classMissing int
	classOK := make(map[string]bool)
	for _, e := range classExps {
		ok := reportClass(e)
		classOK[e.want] = ok
		if !ok {
			classMissing++
		}
	}

	if *verbose {
		fmt.Println("--- Intermediate Objects (-v) ---")
		intermediates := []classExpectation{
			{what: "bufA.newTextureWithDescriptor:offset:bytesPerRow:", want: "IOGPUMetalTexture", group: "B", id: texOnA.GetID()},
			{what: "bufA.newTensorWithDescriptor:offset:error:", want: "IOGPUMetalTensor", group: "B, G", id: tensorOnAID, note: errNote(tensorOnAErr)},
			{what: "device.newEvent", want: "IOGPUMetalMTLEvent", group: "F", id: eventID},
			{what: "device.memoryInfo", want: "IOGPUMemoryInfo", group: "C", id: memInfoID},
		}
		for _, e := range intermediates {
			reportClass(e)
		}
	}

	// 2. Selector presence census (Groups A–G + negative control).
	fmt.Println("=== 2. Selector Census (Groups A-G) ===")
	checks := []selectorCheck{
		// Group A: ANE eligibility and conversion
		{group: "A", object: "MTLBuffer", selector: "_aneIOSurface", id: bufA.GetID(), wantIn: "IOGPUMetalBuffer"},
		{group: "A", object: "MTLBuffer", selector: "iosurface", id: bufA.GetID(), wantIn: "IOGPUMetalBuffer"},
		{group: "A", object: "MTLBuffer", selector: "contents", id: bufA.GetID(), wantIn: "IOGPUMetalBuffer"},
		{group: "A", object: "MTLBuffer", selector: "initWithDevice:iosurface:gpuAddress:args:argsSize:", id: bufA.GetID(), wantIn: "IOGPUMetalBuffer"},

		// Group B: Aliasing oracle
		{group: "B", object: "MTLBuffer", selector: "doesAliasResource:", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "B", object: "MTLBuffer", selector: "doesAliasAnyResources:count:", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "B", object: "MTLBuffer", selector: "doesAliasAllResources:count:", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "B", object: "MTLBuffer", selector: "isAliasable", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "B", object: "MTLBuffer", selector: "makeAliasable", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "B", object: "MTLTexture", selector: "iosurface", id: tex.GetID(), wantIn: "IOGPUMetalTexture"},
		{group: "B", object: "MTLTensor", selector: "iosurface", id: tensorID, wantIn: "IOGPUMetalTensor"},

		// Group C: Memory accounting
		{group: "C", object: "MTLDevice", selector: "memoryInfo", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "C", object: "MTLDevice", selector: "currentAllocatedSize", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "C", object: "MTLDevice", selector: "recommendedMaxWorkingSetSize", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "C", object: "MTLDevice", selector: "sharedMemorySize", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "C", object: "MTLDevice", selector: "dedicatedMemorySize", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "C", object: "MTLDevice", selector: "hasUnifiedMemory", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "C", object: "IOGPUMemoryInfo", selector: "getAnnotationListAndEmitResourceInfo", id: memInfoID, wantIn: "IOGPUMemoryInfo"},
		{group: "C", object: "IOGPUMemoryInfo", selector: "lock", id: memInfoID, wantIn: "IOGPUMemoryInfo"},
		{group: "C", object: "IOGPUMemoryInfo", selector: "unlock", id: memInfoID, wantIn: "IOGPUMemoryInfo"},
		{group: "C", object: "MTLBuffer", selector: "annotateResource:", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "C", object: "MTLBuffer", selector: "copyAnnotations", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "C", object: "MTLBuffer", selector: "emitResourceInfoTraceEvent", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},

		// Group D: Residency
		{group: "D", object: "MTLResidencySet", selector: "addAllocation:", id: resSetID, wantIn: "IOGPUMetalResidencySet"},
		{group: "D", object: "MTLResidencySet", selector: "commit", id: resSetID, wantIn: "IOGPUMetalResidencySet"},
		{group: "D", object: "MTLResidencySet", selector: "endResidency", id: resSetID, wantIn: "IOGPUMetalResidencySet"},
		{group: "D", object: "MTLResidencySet", selector: "containsAllocation:", id: resSetID, wantIn: "IOGPUMetalResidencySet"},
		{group: "D", object: "MTLResidencySet", selector: "countForAllocation:", id: resSetID, wantIn: "IOGPUMetalResidencySet"},
		{group: "D", object: "MTLResidencySet", selector: "generationForAllocation:", id: resSetID, wantIn: "IOGPUMetalResidencySet"},
		{group: "D", object: "MTLResidencySet", selector: "_commitAddedResources:count:removedResources:count:", id: resSetID, wantIn: "IOGPUMetalResidencySet"},
		{group: "D", object: "MTLBuffer", selector: "isPurgeable", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "D", object: "MTLBuffer", selector: "isComplete", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},
		{group: "D", object: "MTLBuffer", selector: "isWriteComplete", id: bufA.GetID(), wantIn: "IOGPUMetalResource"},

		// Group E: Submit-path internals (read-only; mutating checked for presence only)
		{group: "E", object: "MTLDevice", selector: "initialSidebandShmemSize", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "E", object: "MTLDevice", selector: "initialKernelCommandShmemSize", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "E", object: "MTLDevice", selector: "initialSegmentListShmemSize", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "E", object: "MTLDevice", selector: "setSegmentListShmemSize:", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "E", object: "MTLDevice", selector: "hwResourcePoolCount", id: dev.ID, wantIn: "IOGPUMetalDevice"},
		{group: "E", object: "MTLDevice", selector: "numCommandBuffers", id: dev.ID, wantIn: "IOGPUMetalDevice"},

		// Group F: Events
		{group: "F", object: "MTLSharedEvent", selector: "waitUntilSignaledValue:timeoutMS:", id: sharedEventID},
		{group: "F", object: "MTLSharedEvent", selector: "notifyListener:atValue:block:", id: sharedEventID},
		{group: "F", object: "MTLSharedEvent", selector: "newSharedEventHandle", id: sharedEventID},

		// Group G: Tensors
		{group: "G", object: "MTLTensor", selector: "internalMTLBuffer", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "buffer", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "gpuResourceID", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "dimensions", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "dataType", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "offset", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "plane", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "parentTensor", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "newTensorViewWithReshapedDescriptor:error:", id: tensorID, wantIn: "IOGPUMetalTensor"},
		{group: "G", object: "MTLTensor", selector: "isTensorViewableWithReshapedDescriptor:", id: tensorID, wantIn: "IOGPUMetalTensor"},

		// Deliberately absent negative control
		{group: "CTRL", object: "MTLBuffer", selector: "iogpucensus_selector_absent:", id: bufA.GetID(), wantIn: "IOGPUMetalBuffer", control: true},
	}

	fmt.Printf("%-5s %-16s %-54s %s\n", "GROUP", "OBJECT", "SELECTOR", "OUTCOME")
	fmt.Printf("%-5s %-16s %-54s %s\n", "-----", "------", "--------", "-------")

	var outcomes []censusOutcome
	var controlFailed int
	counts := map[string]int{}
	for _, c := range checks {
		out := evalSelector(c)
		outcomes = append(outcomes, out)
		counts[out.outcome]++
		suffix := ""
		if c.control {
			if out.outcome == "absent" {
				suffix = " (negative control PASS)"
			} else {
				suffix = " (negative control FAIL)"
				controlFailed++
			}
		}
		fmt.Printf("%-5s %-16s %-54s %s%s\n", out.group, out.object, out.selector, out.outcome, suffix)
	}
	fmt.Printf("\nsummary: present=%d absent=%d wrong-class=%d unavailable=%d\n\n",
		counts["present"], counts["absent"], counts["wrong-class"], counts["unavailable"])

	// 3. Semantic / behavioral probes (read-only + local objects, with controls).
	fmt.Println("=== 3. Semantic Probes & Controls ===")
	var probeFailures int

	if *probeSurface {
		probeANESurface(bufA.GetID(), *verbose)
	} else {
		fmt.Println("[Group A] AneIOSurface probe skipped (-probe-ane-surface=false)")
	}

	if !probeAliasing(bufA.GetID(), bufB.GetID(), texOnA.GetID(), tensorOnAID, *verbose) {
		probeFailures++
	}

	probeMemoryAccounting(dev, ioDev, memInfoID, *verbose)

	if !probeResidency(resSetID, bufA.GetID(), bufB.GetID(), *verbose) {
		probeFailures++
	}

	if !probeSharedEventWait(sharedEvent, sharedEventID, *verbose) {
		probeFailures++
	}

	probeTensor(tensorID, tensorOnAID, bufA.GetID(), *verbose)

	// 4. Machine-readable CENSUS lines (always emitted in -v; summary always printed).
	if *verbose {
		fmt.Println("\n=== 4. Machine-Readable Census Records (-v) ===")
		fmt.Printf("CENSUS_HOST host=%q device=%q\n", host, dev.Name())
		for _, o := range outcomes {
			fmt.Printf("CENSUS group=%s object=%s selector=%s outcome=%s control=%t\n",
				o.group, o.object, o.selector, o.outcome, o.control)
		}
	}

	fmt.Println()
	if controlFailed > 0 || probeFailures > 0 {
		fmt.Printf("VERDICT: FAIL (class_mismatches=%d, control_failures=%d, probe_failures=%d)\n",
			classMissing, controlFailed, probeFailures)
		os.Exit(2)
	}
	fmt.Printf("VERDICT: PASS (controls ok; class_mismatches=%d; present=%d/%d non-control selectors)\n",
		classMissing, counts["present"], len(checks)-1)
}

func evalSelector(c selectorCheck) censusOutcome {
	out := censusOutcome{
		group:    c.group,
		object:   c.object,
		selector: c.selector,
		control:  c.control,
	}
	if c.id == 0 {
		out.outcome = "unavailable"
		return out
	}
	if c.wantIn != "" {
		chain := superclassChain(c.id)
		if !slices.Contains(chain, c.wantIn) {
			out.outcome = "wrong-class"
			return out
		}
	}
	if objc.RespondsToSelector(c.id, objc.Sel(c.selector)) {
		out.outcome = "present"
	} else {
		out.outcome = "absent"
	}
	return out
}

// probeANESurface checks whether IOGPUMetalBuffer.AneIOSurface() returns an
// aliased IOSurface or a copy, and whether repeated calls return the same ref.
func probeANESurface(bufID objc.ID, verbose bool) {
	b := iogpu.IOGPUMetalBufferFromID(bufID)
	plainSurf := b.Iosurface()
	canANE := b.CanAneIOSurface()
	fmt.Printf("[Group A] MTLBuffer.iosurface=%#x CanAneIOSurface=%t\n", plainSurf, canANE)
	if !canANE {
		fmt.Println("[Group A] AneIOSurface: absent")
		return
	}
	s1, err := b.AneIOSurface()
	if err != nil {
		fmt.Printf("[Group A] AneIOSurface: error: %v\n", err)
		return
	}
	if s1 == 0 {
		fmt.Println("[Group A] AneIOSurface: returned null (0)")
		return
	}
	s2, _ := b.AneIOSurface()
	id1 := iosurface.IOSurfaceGetID(s1)
	id2 := iosurface.IOSurfaceGetID(s2)
	allocSize := iosurface.IOSurfaceGetAllocSize(s1)

	// Verify aliasing vs copy by mutating buf.Contents() twice and reading
	// through IOSurfaceGetBaseAddress while locked.
	bufPtr := b.Contents()
	var surfPtr unsafe.Pointer
	var firstRead, secondRead uint32
	if bufPtr != nil {
		*(*uint32)(bufPtr) = 0xCAFEBABE
		if iosurface.IOSurfaceLock(s1, iosurface.KIOSurfaceLockReadOnly, nil) == 0 {
			surfPtr = iosurface.IOSurfaceGetBaseAddress(s1)
			if surfPtr != nil {
				firstRead = *(*uint32)(surfPtr)
			}
			iosurface.IOSurfaceUnlock(s1, iosurface.KIOSurfaceLockReadOnly, nil)
		}
		*(*uint32)(bufPtr) = 0xDEADBEEF
		if iosurface.IOSurfaceLock(s1, iosurface.KIOSurfaceLockReadOnly, nil) == 0 {
			surfPtr = iosurface.IOSurfaceGetBaseAddress(s1)
			if surfPtr != nil {
				secondRead = *(*uint32)(surfPtr)
			}
			iosurface.IOSurfaceUnlock(s1, iosurface.KIOSurfaceLockReadOnly, nil)
		}
	}

	sameRef := s1 == s2
	sameID := id1 == id2
	liveAlias := firstRead == 0xCAFEBABE && secondRead == 0xDEADBEEF
	sameBase := bufPtr != nil && bufPtr == surfPtr
	fmt.Printf("[Group A] AneIOSurface: id1=%d id2=%d sameRef=%t sameID=%t allocSize=%d\n",
		id1, id2, sameRef, sameID, allocSize)
	fmt.Printf("[Group A] AneIOSurface aliasing: liveAlias=%t sameBaseAddr=%t (read1=%#x read2=%#x)\n",
		liveAlias, sameBase, firstRead, secondRead)
	if verbose {
		fmt.Printf("  buf.Contents()=%p surface.BaseAddress()=%p s1=%#x s2=%#x\n", bufPtr, surfPtr, s1, s2)
	}
}

// probeAliasing runs positive (aliased) and negative (independent) controls for
// IOGPUMetalResource.DoesAliasResource.
func probeAliasing(bufAID, bufBID, texOnAID, tensorOnAID objc.ID, verbose bool) bool {
	if !objc.RespondsToSelector(bufAID, objc.Sel("doesAliasResource:")) {
		fmt.Println("[Group B] DoesAliasResource: absent")
		return true
	}
	resA := iogpu.IOGPUMetalResourceFromID(bufAID)
	resB := iogpu.IOGPUMetalResourceFromID(bufBID)
	resTexA := iogpu.IOGPUMetalResourceFromID(texOnAID)

	selfAlias := resA.DoesAliasResource(objectivec.Object{ID: bufAID})
	posBufTex := resA.DoesAliasResource(objectivec.Object{ID: texOnAID})
	posTexBuf := resTexA.DoesAliasResource(objectivec.Object{ID: bufAID})
	negBufBuf := resA.DoesAliasResource(objectivec.Object{ID: bufBID})
	negTexBuf := resTexA.DoesAliasResource(objectivec.Object{ID: bufBID})

	// Negative controls must be false (a false positive is a hard control failure).
	// Positive controls returning false on non-heap buffer/texture views is a
	// semantic finding (doesAliasResource: tracks MTLHeap aliasing, not linear
	// buffer-backed views).
	negOK := !negBufBuf && !negTexBuf
	posOK := selfAlias && posBufTex && posTexBuf
	status := "PASS"
	switch {
	case !negOK:
		status = "FAIL (negative control)"
	case !posOK:
		status = "FINDING (false on non-heap views; negative controls PASS)"
	}
	fmt.Printf("[Group B] DoesAliasResource (%s): self=%t bufA~texOnA=%t texOnA~bufA=%t bufA~bufB=%t texOnA~bufB=%t\n",
		status, selfAlias, posBufTex, posTexBuf, negBufBuf, negTexBuf)

	if tensorOnAID != 0 {
		resTenA := iogpu.IOGPUMetalResourceFromID(tensorOnAID)
		posBufTen := resA.DoesAliasResource(objectivec.Object{ID: tensorOnAID})
		posTenBuf := resTenA.DoesAliasResource(objectivec.Object{ID: bufAID})
		negTenBuf := resTenA.DoesAliasResource(objectivec.Object{ID: bufBID})
		if verbose || !posBufTen || !posTenBuf || negTenBuf {
			fmt.Printf("  tensorOnA: bufA~tensorOnA=%t tensorOnA~bufA=%t tensorOnA~bufB=%t\n",
				posBufTen, posTenBuf, negTenBuf)
		}
		if negTenBuf {
			negOK = false
		}
	}
	_ = resB
	return negOK
}

func probeMemoryAccounting(dev metal.MTLDeviceObject, ioDev iogpu.IOGPUMetalDevice, memInfoID objc.ID, verbose bool) {
	curAlloc := dev.CurrentAllocatedSize()
	recMax := dev.RecommendedMaxWorkingSetSize()
	unified := dev.HasUnifiedMemory()
	shared := ioDev.SharedMemorySize()
	dedicated := ioDev.DedicatedMemorySize()
	fmt.Printf("[Group C] Memory: currentAlloc=%d recommendedMaxWS=%d shared=%d dedicated=%d unified=%t\n",
		curAlloc, recMax, shared, dedicated, unified)
	if verbose {
		fmt.Printf("  memoryInfo=%#x hwResourcePoolCount=%d numCommandBuffers=%d\n",
			memInfoID, ioDev.HwResourcePoolCount(), ioDev.NumCommandBuffers())
	}
}

func probeResidency(resSetID, bufAID, bufBID objc.ID, verbose bool) bool {
	resA := iogpu.IOGPUMetalResourceFromID(bufAID)
	fmt.Printf("[Group D] MTLResource flags: isPurgeable=%t isComplete=%t isWriteComplete=%t\n",
		resA.IsPurgeable(), resA.IsComplete(), resA.IsWriteComplete())
	if resSetID == 0 {
		fmt.Println("[Group D] MTLResidencySet: unavailable")
		return true
	}
	rs := iogpu.IOGPUMetalResidencySetFromID(resSetID)
	objA := objectivec.Object{ID: bufAID}
	objB := objectivec.Object{ID: bufBID}

	beforeA := rs.ContainsAllocation(objA)
	rs.AddAllocation(objA)
	rs.Commit()
	afterA := rs.ContainsAllocation(objA)
	afterB := rs.ContainsAllocation(objB)
	countA := rs.CountForAllocation(objA)
	genA := rs.GenerationForAllocation(objA)
	countB := rs.CountForAllocation(objB)
	rs.EndResidency()

	ok := !beforeA && afterA && !afterB && countA >= 1 && countB == 0
	status := "PASS"
	if !ok {
		status = "FAIL"
	}
	fmt.Printf("[Group D] MTLResidencySet (%s): beforeA=%t afterA=%t afterB=%t countA=%d genA=%d countB=%d\n",
		status, beforeA, afterA, afterB, countA, genA, countB)
	if verbose {
		fmt.Printf("  generationForAllocation(bufB)=%d\n", rs.GenerationForAllocation(objB))
	}
	return ok
}

func probeSharedEventWait(ev metal.MTLSharedEvent, evID objc.ID, verbose bool) bool {
	if evID == 0 {
		fmt.Println("[Group F] MTLSharedEvent: unavailable")
		return true
	}
	if !objc.RespondsToSelector(evID, objc.Sel("waitUntilSignaledValue:timeoutMS:")) {
		fmt.Println("[Group F] WaitUntilSignaledValueTimeoutMS: absent")
		return true
	}
	ioEv := iogpu.IOGPUMetalMTLLateEvalEventFromID(evID)

	// Negative (timeout) control: event is at 0, wait for 1 with 15ms timeout.
	t0 := time.Now()
	timedOutGot := ioEv.WaitUntilSignaledValueTimeoutMS(1, 15)
	timeoutElapsed := time.Since(t0)

	// Positive (signaled) control: signal 1, then wait for 1 with 50ms timeout.
	ev.SetSignaledValue(1)
	t1 := time.Now()
	signaledGot := ioEv.WaitUntilSignaledValueTimeoutMS(1, 50)
	signaledElapsed := time.Since(t1)

	ok := !timedOutGot && signaledGot && timeoutElapsed >= 5*time.Millisecond
	status := "PASS"
	if !ok {
		status = "FAIL"
	}
	fmt.Printf("[Group F] WaitUntilSignaledValueTimeoutMS (%s): timeoutArm=(got=%t elapsed=%v) signaledArm=(got=%t elapsed=%v)\n",
		status, timedOutGot, timeoutElapsed.Round(time.Microsecond), signaledGot, signaledElapsed.Round(time.Microsecond))
	if verbose {
		fmt.Printf("  sharedEvent.signaledValue=%d\n", ev.SignaledValue())
	}
	return ok
}

func probeTensor(tensorID, tensorOnAID, bufAID objc.ID, verbose bool) {
	if tensorID == 0 {
		fmt.Println("[Group G] MTLTensor: unavailable")
		return
	}
	t := iogpu.IOGPUMetalTensorFromID(tensorID)
	internalBuf := t.InternalMTLBuffer()
	// Note: -[IOGPUMetalTensor iosurface] and -[IOGPUMetalTensor plane] pass
	// respondsToSelector: but throw NSInvalidArgumentException at runtime on
	// AGXG16XFamilyTensor, so we do not invoke them here.
	fmt.Printf("[Group G] MTLTensor (standalone): internalMTLBuffer=%#x dataType=%d offset=%d (iosurface/plane skipped: throw NSInvalidArgumentException on AGXG16XFamilyTensor)\n",
		objID(internalBuf), t.DataType(), t.Offset())
	if tensorOnAID != 0 {
		tb := iogpu.IOGPUMetalTensorFromID(tensorOnAID)
		tbBuf := tb.InternalMTLBuffer()
		fmt.Printf("[Group G] MTLTensor (from bufA): internalMTLBuffer=%#x (matchesBufA=%t) offset=%d\n",
			objID(tbBuf), objID(tbBuf) == bufAID, tb.Offset())
		if verbose {
			fmt.Printf("  standalone.gpuResourceID=%v bufBacked.gpuResourceID=%v\n", t.GpuResourceID(), tb.GpuResourceID())
		}
	}
}

func objID(o objectivec.IObject) objc.ID {
	if o == nil {
		return 0
	}
	return o.GetID()
}

func errNote(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// reportClass prints the superclass chain for e and returns whether e.want is in it.
func reportClass(e classExpectation) bool {
	fmt.Printf("%s\n", e.what)
	fmt.Printf("  expects: %s   (spec group %s)\n", e.want, e.group)
	if e.id == 0 {
		msg := "nil object"
		if e.note != "" {
			msg = e.note
		}
		fmt.Printf("  RESULT:  UNAVAILABLE — %s\n\n", msg)
		return false
	}

	chain := superclassChain(e.id)
	if len(chain) == 0 {
		fmt.Printf("  chain:   <could not read class>\n")
		fmt.Printf("  RESULT:  FAIL — no class for object\n\n")
		return false
	}

	fmt.Printf("  chain:   %s\n", strings.Join(chain, " -> "))
	if slices.Contains(chain, e.want) {
		fmt.Printf("  RESULT:  ok — %s is in the chain\n\n", e.want)
		return true
	}
	fmt.Printf("  RESULT:  WRONG-CLASS — %s is NOT in the chain (concrete: %s)\n\n", e.want, chain[0])
	return false
}

// superclassChain returns the class of id followed by each of its superclasses,
// most derived first. It returns nil if the object has no readable class.
func superclassChain(id objc.ID) []string {
	cls := objectivec.Object_getClass(objectivec.Object{ID: id})
	var names []string
	for i := 0; cls != 0 && i < 32; i++ {
		names = append(names, className(cls))
		cls = objectivec.Class_getSuperclass(cls)
	}
	return names
}

func className(cls objc.Class) string {
	p := objectivec.Class_getName(cls)
	if p == nil {
		return "<unnamed>"
	}
	return goString(p)
}

func goString(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func hostVersion() string {
	product, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		product = "?"
	}
	release, err := syscall.Sysctl("kern.osrelease")
	if err != nil {
		release = "?"
	}
	return fmt.Sprintf("macOS %s (Darwin %s) %s", product, release, runtime.GOARCH)
}
