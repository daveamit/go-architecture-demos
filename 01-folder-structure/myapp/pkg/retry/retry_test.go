package retry_test

import (
	"errors"
	"testing"

	"example.com/myapp/pkg/retry"
)

func TestDo(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name      string
		attempts  int
		failFirst int // number of calls that fail before f succeeds; -1 = always fail
		wantCalls int
		wantErr   error // matched with errors.Is; nil means success
		wantMsg   string
	}{
		{name: "zero attempts rejected", attempts: 0, failFirst: 0, wantCalls: 0, wantErr: retry.ErrInvalidAttempts, wantMsg: "retry: attempts must be at least 1 (got 0)"},
		{name: "negative attempts rejected", attempts: -2, failFirst: 0, wantCalls: 0, wantErr: retry.ErrInvalidAttempts},
		{name: "one attempt succeeds", attempts: 1, failFirst: 0, wantCalls: 1},
		{name: "success on second try", attempts: 3, failFirst: 1, wantCalls: 2},
		{name: "all attempts fail", attempts: 3, failFirst: -1, wantCalls: 3, wantErr: boom, wantMsg: "after 3 attempts: boom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := retry.Do(tc.attempts, func() error {
				calls++
				if tc.failFirst < 0 || calls <= tc.failFirst {
					return boom
				}
				return nil
			})
			if calls != tc.wantCalls {
				t.Errorf("calls = %d, want %d", calls, tc.wantCalls)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantMsg != "" && err.Error() != tc.wantMsg {
				t.Errorf("message = %q, want %q", err.Error(), tc.wantMsg)
			}
		})
	}
}
