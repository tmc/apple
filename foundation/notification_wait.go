package foundation

import (
	"context"
	"errors"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objectivec"
)

// AddObserverForNameObjectQueueUsingBlockSync waits for one notification and
// removes the observer before returning. The caller must release the result.
// The queue must be able to run while the caller waits.
func (n NotificationCenter) AddObserverForNameObjectQueueUsingBlockSync(ctx context.Context, name NSNotificationName, obj objectivec.IObject, queue INSOperationQueue) (*NSNotification, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := objcresult.New((*NSNotification).Release)
	token := n.AddObserverForNameObjectQueueUsingBlock(name, obj, queue, result.Deliver)
	if token.ID == 0 {
		return result.Wait(ctx, errors.New("notification center failed to register observer"))
	}
	defer n.RemoveObserver(token)
	return result.Wait(ctx, nil)
}
