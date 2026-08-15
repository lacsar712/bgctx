package main

import (
	"context"
	"fmt"
	"time"

	"example.com/bgctx/internal/wait"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	fmt.Println(wait.Idle(ctx, time.Second))
}
