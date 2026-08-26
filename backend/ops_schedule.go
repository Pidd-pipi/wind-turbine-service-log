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

// opsScheduleReview invokes fn every interval until ctx is done.
func opsScheduleReview(ctx context.Context, interval time.Duration, fn func(context.Context) error) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := fn(ctx); err != nil {
				return err
			}
		}
	}
}
