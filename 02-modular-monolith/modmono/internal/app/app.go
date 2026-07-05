// Package app is the composition root. It wires the domain packages
// together and is the only place events are translated between their
// vocabularies. (cmd/service also imports orders, to call it.)
package app

import (
	"context"
	"io"

	"example.com/modmono/internal/billing"
	"example.com/modmono/internal/orders"
	"example.com/modmono/internal/platform/bus"
)

type App struct {
	Orders *orders.Service
}

func New(out io.Writer) *App {
	created := bus.New[orders.Created]()
	bill := billing.New(out)

	// app owns the translation: orders' event -> billing's vocabulary.
	created.Subscribe(func(ctx context.Context, e orders.Created) {
		bill.HandleOrderCreated(ctx, billing.OrderEvent{OrderID: e.OrderID, Amount: e.Amount})
	})

	return &App{Orders: orders.New(created.Publish)}
}
