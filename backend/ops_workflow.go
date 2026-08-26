package main

import (
	"context"
	"sync"
)

// OpsBatchResult reports the outcome of a batch operation.
type OpsBatchResult struct {
	Total   int      `json:"total"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Failed  []string `json:"failed,omitempty"`
}

// BatchCloseInactive closes queued or paused records whose last update is not
// after the given RFC3339 timestamp.
func (s *OpsService) BatchCloseInactive(ctx context.Context, before string) (OpsBatchResult, error) {
	items, err := s.store.List(ctx)
	if err != nil {
		return OpsBatchResult{}, err
	}
	cutoff, cerr := opsParseStamp(before)
	if cerr != nil {
		return OpsBatchResult{}, cerr
	}
	var candidates []OpsRecord
	for _, item := range items {
		if item.Status == OpsStatusQueued || item.Status == OpsStatusPaused {
			updated, perr := opsParseStamp(item.UpdatedAt)
			if perr == nil && !updated.After(cutoff) {
				candidates = append(candidates, item)
			}
		}
	}
	return runBatch(ctx, candidates, 4, func(ctx context.Context, item OpsRecord) error {
		_, err := s.Transition(ctx, item.ID, item.Revision, OpsStatusClosed, "batch")
		return err
	}), nil
}

// BatchReassign moves every record owned by from to the owner to.
func (s *OpsService) BatchReassign(ctx context.Context, from, to string) (OpsBatchResult, error) {
	items, err := s.store.List(ctx)
	if err != nil {
		return OpsBatchResult{}, err
	}
	var candidates []OpsRecord
	for _, item := range items {
		if item.Owner == from {
			candidates = append(candidates, item)
		}
	}
	return runBatch(ctx, candidates, 4, func(ctx context.Context, item OpsRecord) error {
		updated := item
		updated.Owner = to
		_, err := s.store.Update(ctx, updated, item.Revision)
		return err
	}), nil
}

// runBatch applies fn to items concurrently with a small worker pool. Workers
// stop picking new items after the first failure.
func runBatch(ctx context.Context, items []OpsRecord, workers int, fn func(context.Context, OpsRecord) error) OpsBatchResult {
	result := OpsBatchResult{Total: len(items)}
	if len(items) == 0 {
		return result
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(items) {
		workers = len(items)
	}
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		next   int
		failed bool
	)
	worker := func() {
		defer wg.Done()
		for {
			mu.Lock()
			if failed || next >= len(items) {
				mu.Unlock()
				return
			}
			item := items[next]
			next++
			mu.Unlock()
			if err := fn(ctx, item); err != nil {
				mu.Lock()
				failed = true
				result.Failed = append(result.Failed, item.ID)
				mu.Unlock()
				return
			}
			mu.Lock()
			result.Updated++
			mu.Unlock()
		}
	}
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go worker()
	}
	wg.Wait()
	result.Skipped = result.Total - result.Updated - len(result.Failed)
	return result
}
