package batch

import (
	"sync"
	"time"
)

type Batch[Arg any] struct {
	callback func(args []Arg)
	interval time.Duration
	queue    []Arg
	mu       sync.Mutex
}

func NewBatch[Arg any](callback func(args []Arg), interval time.Duration) *Batch[Arg] {
	return &Batch[Arg]{
		callback: callback,
		interval: interval,
		queue:    initializeQueue[Arg](),
	}
}

func (b *Batch[Arg]) Start() {
	go func() {
		for {
			b.mu.Lock()
			args := b.queue
			b.queue = initializeQueue[Arg]()
			b.mu.Unlock()

			b.callback(args)

			time.Sleep(b.interval)
		}
	}()
}

func (b *Batch[Arg]) Enqueue(arg Arg) {
	b.mu.Lock()
	b.queue = append(b.queue, arg)
	b.mu.Unlock()
}

func initializeQueue[Arg any]() []Arg {
	return make([]Arg, 0)
}
