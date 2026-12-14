//go:build darwin && arm64

package metal

import (
	"fmt"

	applemetal "github.com/tmc/apple/metal"
	"github.com/tmc/swiftgo"
)

// FillBuffer encodes a fill of buffer[start:end] without ending the encoder.
// Keep both objects alive through the call. On macOS, the nonempty range
// must fit the buffer and both byte offsets must be multiples of four.
func FillBuffer(encoder applemetal.MTLBlitCommandEncoder, buffer applemetal.MTLBuffer, start, end int, value byte) error {
	if encoder == nil || encoder.GetID() == 0 || buffer == nil || buffer.GetID() == 0 {
		return swiftgo.ErrClosed
	}
	n := buffer.Length()
	if start < 0 || start >= end || uint(end) > n || start%4 != 0 || end%4 != 0 {
		return fmt.Errorf("metal: invalid fill range [%d:%d] for %d bytes", start, end, n)
	}
	return Default().MTLBlitCommandEncoderFill(encoder, buffer, [2]int{start, end}, value)
}
