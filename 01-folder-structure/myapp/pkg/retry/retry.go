package retry

import (
	"errors"
	"fmt"
)

// ErrInvalidAttempts is returned when attempts is less than 1.
var ErrInvalidAttempts = errors.New("retry: attempts must be at least 1")

// Do calls f up to attempts times and returns nil on the first success.
// If every attempt fails it returns an error wrapping the last one.
func Do(attempts int, f func() error) error {
	if attempts < 1 {
		return fmt.Errorf("%w (got %d)", ErrInvalidAttempts, attempts)
	}
	var err error
	for i := 0; i < attempts; i++ {
		if err = f(); err == nil {
			return nil
		}
	}
	return fmt.Errorf("after %d attempts: %w", attempts, err)
}
