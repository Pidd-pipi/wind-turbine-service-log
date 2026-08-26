package main

import (
	"context"
	"errors"
	"time"
)

// opsTransient reports whether an error is worth retrying.
func opsTransient(err error) bool {
	return !errors.Is(err, ErrOpsNotFound) &&
		!errors.Is(err, ErrOpsConflict) &&
		!errors.Is(err, ErrOpsInvalid) &&
		!errors.Is(err, ErrOpsTransition) &&
		!errors.Is(err, ErrOpsPolicy)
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
