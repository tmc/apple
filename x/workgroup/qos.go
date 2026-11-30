//go:build darwin

package workgroup

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
)

// QoSClass represents a Darwin thread Quality of Service class (qos_class_t).
type QoSClass uint32

// Darwin QoS classes from <sys/qos.h>.
const (
	UserInteractive QoSClass = 0x21 // QOS_CLASS_USER_INTERACTIVE (P-cores, highest priority)
	UserInitiated   QoSClass = 0x19 // QOS_CLASS_USER_INITIATED (P-cores)
	Default         QoSClass = 0x15 // QOS_CLASS_DEFAULT
	Utility         QoSClass = 0x11 // QOS_CLASS_UTILITY (energy efficient)
	Background      QoSClass = 0x09 // QOS_CLASS_BACKGROUND (E-cores on Apple Silicon)
	Unspecified     QoSClass = 0x00 // QOS_CLASS_UNSPECIFIED
)

// MinRelativePriority is the lowest valid relative priority offset within a
// QoS class (QOS_MIN_RELATIVE_PRIORITY from <sys/qos.h>).
const MinRelativePriority = -15

// String returns the human-readable name of c.
func (c QoSClass) String() string {
	switch c {
	case UserInteractive:
		return "UserInteractive"
	case UserInitiated:
		return "UserInitiated"
	case Default:
		return "Default"
	case Utility:
		return "Utility"
	case Background:
		return "Background"
	case Unspecified:
		return "Unspecified"
	default:
		return fmt.Sprintf("QoSClass(0x%x)", uint32(c))
	}
}

// ErrBackgroundQoSUnavailable is returned when the OS has a known hang in
// pthread_set_qos_class_self_np for [Background].
var ErrBackgroundQoSUnavailable = errors.New("workgroup: background qos unavailable on macOS build 26B131")

var backgroundQoSUnavailable = sync.OnceValue(func() bool {
	build, _ := syscall.Sysctl("kern.osversion")
	return build == "26B131"
})

// SetThreadQoS sets the requested QoS class and relative priority of the
// calling OS thread via pthread_set_qos_class_self_np.
//
// relPriority must be in [MinRelativePriority, 0]. Callers should hold
// [runtime.LockOSThread] for the duration that the QoS class is needed.
// On macOS build 26B131, requesting [Background] returns
// [ErrBackgroundQoSUnavailable].
func SetThreadQoS(class QoSClass, relPriority int) error {
	if class == Background && backgroundQoSUnavailable() {
		return ErrBackgroundQoSUnavailable
	}
	if err := loadSymbols(); err != nil {
		return err
	}
	if rc := fnPthreadSetQoSClassSelf(uint32(class), int32(relPriority)); rc != 0 {
		return fmt.Errorf("workgroup: set thread qos %s (%d): %w", class, relPriority, syscall.Errno(rc))
	}
	return nil
}

// CurrentThreadQoS returns the requested QoS class and relative priority of
// the calling OS thread via pthread_get_qos_class_np.
func CurrentThreadQoS() (QoSClass, int, error) {
	if err := loadSymbols(); err != nil {
		return Unspecified, 0, err
	}
	var cls uint32
	var rel int32
	if rc := fnPthreadGetQoSClass(fnPthreadSelf(), &cls, &rel); rc != 0 {
		return Unspecified, 0, fmt.Errorf("workgroup: get thread qos: %w", syscall.Errno(rc))
	}
	return QoSClass(cls), int(rel), nil
}
