package main

import (
	"context"
	"sync"
)

// opsNotifyOwners sends message to every distinct owner of the records.
// Delivery happens concurrently and the function waits for all of them.
func opsNotifyOwners(ctx context.Context, records []OpsRecord, message string) error {
	owners := opsDistinctOwners(records)
	if len(owners) == 0 {
		return nil
	}
	var wg sync.WaitGroup
	errCh := make(chan error, len(owners))
	for _, owner := range owners {
		wg.Add(1)
		go func(owner string) {
			defer wg.Done()
			if err := opsSendNotification(ctx, owner, message); err != nil {
				errCh <- err
			}
		}(owner)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

// opsSendNotification simulates pushing a message to one operator.
func opsSendNotification(ctx context.Context, owner, message string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	return nil
}
