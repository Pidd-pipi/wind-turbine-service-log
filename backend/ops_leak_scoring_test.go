package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func notifySeed(n, owners int) []OpsRecord {
	records := make([]OpsRecord, n)
	for i := range records {
		records[i] = OpsRecord{ID: fmt.Sprintf("n%d", i), Owner: fmt.Sprintf("owner-%d", i%owners), Status: OpsStatusActive}
	}
	return records
}

// TestOpsNotifyAllDeliveriesComplete: opsNotifyOwners must not return before
// every delivery has finished.
func TestOpsNotifyAllDeliveriesComplete(t *testing.T) {
	oldMax := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(oldMax)
	start := make(chan struct{})
	var delivered atomic.Int32
	orig := opsSendNotification
	opsSendNotification = func(ctx context.Context, owner, message string) error {
		delivered.Add(1)
		<-start
		return nil
	}
	defer func() { opsSendNotification = orig }()
	done := make(chan error, 1)
	go func() { done <- opsNotifyOwners(context.Background(), notifySeed(24, 6), "reminder") }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("notify: %v", err)
		}
		if delivered.Load() != 6 {
			t.Fatalf("notify returned before all deliveries finished: %d/6", delivered.Load())
		}
	case <-time.After(500 * time.Millisecond):
		// deliveries are in flight; release them and expect completion
	}
	close(start)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("notify: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("notify hung after release")
	}
	if delivered.Load() != 6 {
		t.Fatalf("deliveries: %d/6", delivered.Load())
	}
}

// TestOpsNotifyNoBlockedGoroutinesOnErrors: multiple delivery failures must
// not leave goroutines blocked on the error channel.
func TestOpsNotifyNoBlockedGoroutinesOnErrors(t *testing.T) {
	orig := opsSendNotification
	opsSendNotification = func(ctx context.Context, owner, message string) error {
		return errors.New("delivery failed")
	}
	defer func() { opsSendNotification = orig }()
	done := make(chan error, 1)
	go func() { done <- opsNotifyOwners(context.Background(), notifySeed(20, 5), "reminder") }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatalf("expected a delivery error")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("opsNotifyOwners hung: goroutines blocked on the error channel")
	}
}

// TestOpsNotifyCancelRespected: a cancelled context must abort delivery.
func TestOpsNotifyCancelRespected(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := opsNotifyOwners(ctx, notifySeed(12, 3), "reminder")
	if err == nil {
		t.Fatalf("cancelled notify must report an error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
}

// TestOpsMaintenanceStopsCleanly: Stop must terminate the maintenance loop and
// leave no goroutines behind.
func TestOpsMaintenanceStopsCleanly(t *testing.T) {
	a := newOpsAudit()
	s := newOpsService(nil)
	m := newOpsMaintenance(a, s, 100)
	before := runtime.NumGoroutine()
	m.Start(5 * time.Millisecond)
	time.Sleep(60 * time.Millisecond)
	stopDone := make(chan struct{})
	go func() { m.Stop(); close(stopDone) }()
	select {
	case <-stopDone:
	case <-time.After(2 * time.Second):
		t.Fatalf("Stop hung: maintenance loop never exits")
	}
	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= before {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("maintenance goroutines leaked after Stop: before=%d now=%d", before, runtime.NumGoroutine())
}
