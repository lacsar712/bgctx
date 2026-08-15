package wait

import (
	"context"
	"time"
)

// Idle blocks until d elapses or ctx is done.
func Idle(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
