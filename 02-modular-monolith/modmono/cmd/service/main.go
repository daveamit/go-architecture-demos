package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"example.com/modmono/internal/app"
	"example.com/modmono/internal/orders"
)

func run(ctx context.Context, out io.Writer) error {
	var seen strings.Builder
	a := app.New(io.MultiWriter(out, &seen))
	orderList := []orders.Order{
		{ID: "42", Total: 120},
		{ID: "43", Total: 9500}, // billing panics on this one
		{ID: "44", Total: 80},   // a later event: must still be invoiced
	}
	for _, o := range orderList {
		if _, err := a.Orders.Create(ctx, o); err != nil {
			return err
		}
	}
	// Only claim survival if billing really handled the event after the panic.
	if !strings.Contains(seen.String(), "invoice created for order 44") {
		return errors.New("order 44 was not invoiced after the handler panic")
	}
	fmt.Fprintln(out, "service still alive after handler panic: order 44 invoiced")
	return nil
}

func main() {
	log.SetFlags(0)
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
