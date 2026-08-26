package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func raceSeed() []OpsRecord {
	return []OpsRecord{
		{ID: "r1", Subject: "gearbox noise", Owner: "crew-a", Status: OpsStatusActive, Priority: OpsPriorityHigh, Labels: map[string]string{"site": "s1", "turbine": "WT-07"}, UpdatedAt: "2026-08-20T00:00:00Z"},
		{ID: "r2", Subject: "brake wear", Owner: "crew-b", Status: OpsStatusQueued, Priority: OpsPriorityLow, Labels: map[string]string{"site": "s2", "turbine": "WT-12"}, UpdatedAt: "2026-08-21T00:00:00Z"},
	}
}

func TestOpsStoreGetReturnsDeepCopy(t *testing.T) {
	s := newOpsStore(raceSeed())
	got, err := s.Get(context.Background(), "r1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	got.Labels["polluted"] = "yes"
	got.Subject = "mutated"
	again, _ := s.Get(context.Background(), "r1")
	if _, ok := again.Labels["polluted"]; ok {
		t.Fatalf("Get returned an internal reference: store labels polluted")
	}
	if again.Subject == "mutated" {
		t.Fatalf("Get returned an internal reference: subject polluted")
	}
}

func TestOpsStoreListReturnsDeepCopy(t *testing.T) {
	s := newOpsStore(raceSeed())
	all, err := s.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	all[0].Labels["polluted"] = "yes"
	all[0].Subject = "mutated"
	again, _ := s.List(context.Background())
	for _, it := range again {
		if _, ok := it.Labels["polluted"]; ok {
			t.Fatalf("List returned internal references: labels polluted")
		}
		if it.Subject == "mutated" {
			t.Fatalf("List returned internal references: subject polluted")
		}
	}
}

func TestOpsStoreUpdateStoredValueIsolated(t *testing.T) {
	s := newOpsStore(raceSeed())
	item := raceSeed()[0]
	item.Revision = 1
	updated, err := s.Update(context.Background(), item, 1)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	updated.Labels["polluted"] = "yes"
	updated.Subject = "mutated"
	again, _ := s.Get(context.Background(), "r1")
	if _, ok := again.Labels["polluted"]; ok {
		t.Fatalf("Update stored a reference: labels polluted")
	}
	if again.Subject == "mutated" {
		t.Fatalf("Update stored a reference: subject polluted")
	}
}

func TestOpsSnapshotConcurrentNoRace(t *testing.T) {
	seed := make([]OpsRecord, 0, 5000)
	for i := 0; i < 5000; i++ {
		seed = append(seed, OpsRecord{ID: fmt.Sprintf("snap-%d", i), Subject: "noise check", Owner: "crew", Status: OpsStatusActive, Priority: OpsPriorityNormal, Labels: map[string]string{"site": "s1", "turbine": "WT-07"}, UpdatedAt: "2026-08-20T00:00:00Z"})
	}
	s := newOpsService(seed)
	ctx := context.Background()
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			s.Snapshot()
		}
	}()
	go func() {
		defer wg.Done()
		item := seed[0]
		for {
			select {
			case <-stop:
				return
			default:
			}
			item.Revision = 0
			_, _ = s.store.Update(ctx, item, 0)
		}
	}()
	time.Sleep(120 * time.Millisecond)
	close(stop)
	wg.Wait()
}

func TestOpsConcurrentFetchStampListRace(t *testing.T) {
	s := newOpsService(raceSeed())
	ctx := context.Background()
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	// One goroutine fetches a record and stamps a label before handing it to
	// the caller (a common handler pattern). If Get leaks the internal Labels
	// map this races with the reader goroutine below.
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 300; i++ {
			rec, err := s.Get(ctx, "r1")
			if err == nil {
				rec.Labels["stamp"] = "x"
				_ = rec
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 300; i++ {
			all, _ := s.store.List(ctx)
			for _, it := range all {
				_ = it.LabelValue("site")
			}
		}
	}()
	close(start)
	wg.Wait()
}

func TestOpsBatchNoLostUpdates(t *testing.T) {
	ctx := context.Background()
	const total = 256
	const workers = 16
	items := make([]OpsRecord, total)
	for i := range items {
		items[i] = OpsRecord{ID: fmt.Sprintf("batch-%d", i), Status: OpsStatusQueued}
	}
	// Arrival barrier: every worker blocks in fn until all workers have
	// entered, then they all proceed and update the shared accounting counter
	// at the same instant. If accounting is not synchronized, -race flags it
	// and the final count loses updates.
	var arrived atomic.Int32
	inFn := make(chan struct{})
	res := runBatch(ctx, items, workers, func(ctx context.Context, item OpsRecord) error {
		if arrived.Add(1) == workers {
			close(inFn)
		}
		<-inFn
		return nil
	})
	if res.Updated != total {
		t.Fatalf("lost updates in batch accounting: updated=%d total=%d", res.Updated, total)
	}
	if len(res.Failed) != 0 {
		t.Fatalf("unexpected failures: %+v", res.Failed)
	}
}
