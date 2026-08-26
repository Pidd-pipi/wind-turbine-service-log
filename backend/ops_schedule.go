package main

import (
	"context"
	"time"
)

// opsNextDue returns records whose last update is at least age old.
func opsNextDue(records []OpsRecord, age time.Duration, now time.Time) []OpsRecord {
	var out []OpsRecord
	for _, record := range records {
		updated, err := opsParseStamp(record.UpdatedAt)
		if err != nil {
			continue
		}
		if now.Sub(updated) >= age {
			out = append(out, record)
		}
	}
	return out
}

// opsScheduleReview invokes fn every interval until ctx is done. Both fn and
// the wait between iterations honour ctx cancellation, so the loop exits
// promptly when ctx is cancelled.
func opsScheduleReview(ctx context.Context, interval time.Duration, fn func(context.Context) error) error {
	for {
		if err := fn(ctx); err != nil {
			return err
		}
		if err := opsDelay(ctx, interval); err != nil {
			return err
		}
	}
}
