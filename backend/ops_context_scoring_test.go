package main

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestOpsContextTimeoutApplied(t *testing.T) {
	ctx, cancel := opsContext(context.Background(), 3*time.Second)
	defer cancel()
	if ctx.Err() != nil {
		t.Fatalf("a fresh context must not be expired")
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatalf("opsContext must install a deadline")
	}
	remaining := time.Until(deadline)
	if remaining < 2*time.Second || remaining > 4*time.Second {
		t.Fatalf("timeout not applied as requested: remaining=%v", remaining)
	}
}

func TestOpsDelayHonorsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- opsDelay(ctx, 2*time.Second) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected canceled, got %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("opsDelay kept sleeping after cancellation")
	}
}

func TestOpsScheduleReviewStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	var calls atomic.Int32
	go func() {
		done <- opsScheduleReview(ctx, 10*time.Millisecond, func(context.Context) error {
			calls.Add(1)
			return nil
		})
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected canceled, got %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("schedule review kept running after cancellation")
	}
	if calls.Load() < 2 {
		t.Fatalf("schedule review did not run before cancel: %d", calls.Load())
	}
}

func TestEnterpriseServerTimeoutsConfigured(t *testing.T) {
	srv := newEnterpriseServer(":0", http.NewServeMux())
	if srv.ReadTimeout <= 0 {
		t.Fatalf("ReadTimeout not configured: %v", srv.ReadTimeout)
	}
	if srv.WriteTimeout <= 0 {
		t.Fatalf("WriteTimeout not configured: %v", srv.WriteTimeout)
	}
	if srv.ReadHeaderTimeout <= 0 {
		t.Fatalf("ReadHeaderTimeout not configured: %v", srv.ReadHeaderTimeout)
	}
}
