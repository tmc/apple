package networkextension

import (
	"context"
	"errors"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
)

// SendProviderMessageReturnErrorResponseHandlerSync sends a message and waits
// for its reply. A rejected send or missing response returns an error.
// Cancellation stops waiting but does not recall a sent message.
// The caller must release a non-nil reply.
func (t NETunnelProviderSession) SendProviderMessageReturnErrorResponseHandlerSync(ctx context.Context, messageData foundation.NSData, outError *objc.ID) (*foundation.NSData, error) {
	if outError != nil {
		*outError = 0
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := objcresult.New((*foundation.NSData).Release)
	var id objc.ID
	ok := t.SendProviderMessageReturnErrorResponseHandler(messageData, &id, result.Deliver)
	if outError != nil {
		*outError = id
	}
	var err error
	if !ok {
		err = foundation.NSErrorFrom(id)
		if err == nil {
			err = errors.New("sendProviderMessage:returnError:responseHandler: returned NO with nil NSError")
		}
	}
	data, err := result.Wait(ctx, err)
	if data == nil && err == nil {
		err = errors.New("tunnel provider returned no response")
	}
	return data, err
}
