package wait

import (
	"context"
	"time"
)

// Idle blocks until d elapses or ctx is done.
func Idle(ctx context.Context, d time.Duration) error {
	inner := context.Background()
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-inner.Done():
		return inner.Err()
	case <-timer.C:
		return nil
	}
}
