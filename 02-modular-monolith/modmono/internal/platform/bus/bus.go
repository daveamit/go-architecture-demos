// Package bus is a minimal in-process event bus.
//
// Deliberate choices, stated out loud:
//   - Publish dispatches SYNCHRONOUSLY on the caller's goroutine.
//     Deterministic, testable; a slow handler slows the publisher.
//   - A panicking handler is recovered and logged; other handlers
//     and the publisher survive.
//   - Typed via generics: one Bus[T] per event type. A payload
//     type mismatch is a compile error, not a runtime surprise.
package bus

import (
	"context"
	"log"
	"sync"
)

type Bus[T any] struct {
	mu   sync.RWMutex
	subs []func(context.Context, T)
}

func New[T any]() *Bus[T] { return &Bus[T]{} }

func (b *Bus[T]) Subscribe(h func(context.Context, T)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, h)
}

func (b *Bus[T]) Publish(ctx context.Context, ev T) {
	b.mu.RLock()
	subs := b.subs
	b.mu.RUnlock()
	for _, h := range subs {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("bus: handler panic recovered: %v", r)
				}
			}()
			h(ctx, ev)
		}()
	}
}
