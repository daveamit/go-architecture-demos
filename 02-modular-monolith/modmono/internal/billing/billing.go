// Package billing owns invoicing. It imports no other domain package.
package billing

import (
	"context"
	"fmt"
	"io"
)

// OrderEvent is billing's own view of "an order happened".
type OrderEvent struct {
	OrderID string
	Amount  int
}

type Service struct {
	out io.Writer
}

func New(out io.Writer) *Service { return &Service{out: out} }

func (s *Service) HandleOrderCreated(ctx context.Context, e OrderEvent) {
	if e.Amount > 9000 {
		panic("billing exploded on suspiciously large amount")
	}
	fmt.Fprintf(s.out, "invoice created for order %s (%d)\n", e.OrderID, e.Amount)
}
