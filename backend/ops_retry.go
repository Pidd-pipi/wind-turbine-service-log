package main

import (
	"context"
	"errors"
	"time"
)

// opsTransient reports whether an error is worth retrying. Deterministic
// operations errors (not found, conflict, invalid input, policy rejection,
// illegal transition) and cancelled/deadline contexts never recover by
// retrying, so they are treated as terminal.
func opsTransient(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrOpsNotFound) ||
		errors.Is(err, ErrOpsConflict) ||
		errors.Is(err, ErrOpsInvalid) ||
		errors.Is(err, ErrOpsPolicy) ||
		errors.Is(err, ErrOpsTransition) {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return true
}

// opsRunWithRetry runs fn up to maxAttempts times with backoff. It stops
// early when the context is cancelled or fn returns a non-transient error.
func opsRunWithRetry(ctx context.Context, maxAttempts int, fn func(context.Context) error) error {
	attempt := 1
	for {
		err := fn(ctx)
		if err == nil {
			return nil
		}
		if attempt >= maxAttempts || !opsTransient(err) {
			return err
		}
		timer := time.NewTimer(opsBackoff(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		attempt++
	}
}
