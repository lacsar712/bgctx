package wait_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/bgctx/internal/wait"
)

func TestIdleSuccess(t *testing.T) {
	err := wait.Idle(context.Background(), time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIdleRespectsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := wait.Idle(ctx, 300*time.Millisecond)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
	if time.Since(start) > 120*time.Millisecond {
		t.Fatalf("Idle did not return promptly: %s", time.Since(start))
	}
}
