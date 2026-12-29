package files

import (
	"context"
	"sync"
)

// requestsAtOnce is how many requests about single files are on their way together. One
// after the other takes a round trip each.
const requestsAtOnce = 32

// forEach runs do for all items, some at a time, and returns the first error. After an
// error, or the end of ctx, it starts no more. It waits for those that run.
func forEach[T any](ctx context.Context, items []T, do func(item T) error) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	places := make(chan struct{}, requestsAtOnce)
	var running sync.WaitGroup
	defer running.Wait()
	for _, item := range items {
		places <- struct{}{}
		if ctx.Err() != nil {
			break
		}
		running.Go(func() {
			defer func() { <-places }()
			if err := do(item); err != nil {
				stop(err)
			}
		})
	}
	running.Wait()
	return context.Cause(ctx)
}
