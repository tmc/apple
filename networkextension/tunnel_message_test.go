package networkextension

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

var receiverNumber atomic.Uint64

func TestTunnelMessage(t *testing.T) {
	cls, err := objc.RegisterClass(fmt.Sprintf("GoTunnelReplyTest%d", receiverNumber.Add(1)), objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: objc.Sel("sendProviderMessage:returnError:responseHandler:"),
		Fn: func(_ objc.ID, _ objc.SEL, data objc.ID, out *objc.ID, reply objc.Block) bool {
			switch objc.Send[uint](data, objc.Sel("length")) {
			case 0:
				*out = objc.Send[objc.ID](objc.ID(objc.GetClass("NSError")), objc.Sel("errorWithDomain:code:userInfo:"), objc.String("test"), 42, objc.ID(0))
				return false
			case 1:
				reply.Invoke(objc.ID(0))
			case 2:
				reply.Invoke(data)
			default:
				return false
			}
			return true
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	session := NETunnelProviderSessionFromID(objc.Send[objc.ID](objc.ID(cls), objc.Sel("new")))
	defer session.Release()
	for i := 0; i < 4; i++ {
		data := foundation.NSDataFromID(objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableData")), objc.Sel("dataWithLength:"), uintptr(i)))
		var out objc.ID
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		got, err := session.SendProviderMessageReturnErrorResponseHandlerSync(ctx, data, &out)
		cancel()
		switch i {
		case 0:
			var native *foundation.NSError
			if !errors.As(err, &native) || native.ID != out || native.Code() != 42 {
				t.Fatalf("rejection: out=%v err=%v", out, err)
			}
			native.Release()
		case 2:
			if err != nil || got == nil || got.ID != data.ID {
				t.Fatalf("reply: got=%v err=%v", got, err)
			}
			got.Release()
		default:
			if err == nil || errors.Is(err, context.DeadlineExceeded) || got != nil {
				t.Fatalf("case %d: got=%v err=%v", i, got, err)
			}
		}
	}
}
