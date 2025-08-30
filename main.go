package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"github.com/shimech/async-executer/client"
	"github.com/shimech/async-executer/lib/batch"
)

var (
	b     *batch.Batch[int]
	c     *client.Client
	count int
)

func init() {
	// Server
	b = batch.NewBatch(
		func(args []int) {
			fmt.Printf("server | Processed! [args: %v]\n", args)
		},
		3*time.Second,
	)

	// Client
	count = 0
	c = client.NewClient(
		func() {
			count++
			fmt.Printf("client | Requested! [count: %d]\n", count)
			b.Enqueue(count)
		},
		1,
		0.5,
		2,
	)
}

func main() {
	// Start server and client
	c.Start()
	b.Start()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT)
	defer stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Process killed.")
			return
		default:
			continue
		}
	}
}
