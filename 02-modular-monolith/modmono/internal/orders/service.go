// Package orders owns the order domain: types, rules, storage.
package orders

import (
	"context"
	"fmt"

	"example.com/modmono/internal/orders/internal/store"
)

type Order struct {
	ID    string
	Total int
}

type Created struct {
	OrderID string
	Amount  int
}

// Service is a concrete type.
type Service struct {
	store   *store.Store
	publish func(context.Context, Created)
}

func New(publish func(context.Context, Created)) *Service {
	return &Service{store: store.New(), publish: publish}
}

func (s *Service) Create(ctx context.Context, o Order) (Order, error) {
	if o.Total <= 0 {
		return Order{}, fmt.Errorf("create order %s: non-positive total %d", o.ID, o.Total)
	}
	s.store.Put(store.Order{ID: o.ID, Total: o.Total})
	s.publish(ctx, Created{OrderID: o.ID, Amount: o.Total})
	return o, nil
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	o, ok := s.store.Get(id)
	if !ok {
		return Order{}, fmt.Errorf("order %s: not found", id)
	}
	return Order{ID: o.ID, Total: o.Total}, nil
}
