// # Thread affinity
//
// All vCPU operations ([HVVCPUCreate], [HVVCPUDestroy], [HVVCPURun],
// [HVVCPUGetReg], [HVVCPUSetReg], [HVVCPUGetSIMDFPReg], [HVVCPUSetSIMDFPReg],
// [HVVCPUGetSysReg], [HVVCPUSetSysReg], and related getters/setters) must be
// called on the OS thread that created the vCPU. Each OS thread can own at most
// one vCPU at a time. Callers must pin the goroutine with [runtime.LockOSThread]
// before calling [HVVCPUCreate] and keep it locked until after [HVVCPUDestroy].
//
// # Object lifetimes
//
// [HVVmConfigCreate], [HVVCPUConfigCreate], [HVGICConfigCreate], and
// [HVGICStateCreate] return retained os_object handles. Release them with
// [OSRelease] when no longer needed.
//
// # Entitlements and local testing
//
// Creating a VM requires the com.apple.security.hypervisor entitlement.
// To run entitlement-gated tests locally:
//
//	go test -c -o /tmp/hypervisor.test ./hypervisor
//	codesign --sign - --entitlements entitlements.plist --force /tmp/hypervisor.test
//	/tmp/hypervisor.test -test.v
package hypervisor
