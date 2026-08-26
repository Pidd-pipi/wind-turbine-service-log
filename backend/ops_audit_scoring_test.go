package main

import (
	"testing"
	"time"
)

func TestOpsAuditClearReleasesArray(t *testing.T) {
	a := newOpsAudit()
	for i := 0; i < 1000; i++ {
		a.Add("r", "type", "x")
	}
	if a.Count() != 1000 {
		t.Fatalf("count: %d", a.Count())
	}
	a.Clear()
	if cap(a.events) != 0 {
		t.Fatalf("Clear retained the backing array: cap=%d (memory not released)", cap(a.events))
	}
}

func TestOpsAuditTrimKeepsNewest(t *testing.T) {
	a := newOpsAudit()
	for i := 0; i < 10; i++ {
		a.Add("r", "type", "x")
	}
	before := a.For("r")
	if len(before) != 10 {
		t.Fatalf("before: %d", len(before))
	}
	removed := a.Trim(4)
	if removed != 6 {
		t.Fatalf("removed: %d", removed)
	}
	kept := a.For("r")
	if len(kept) != 4 {
		t.Fatalf("trim kept the wrong side: %d events remain", len(kept))
	}
	for i := 0; i < 4; i++ {
		if kept[i].ID != before[6+i].ID {
			t.Fatalf("trim must keep the newest events, got %s want %s", kept[i].ID, before[6+i].ID)
		}
	}
}

func TestOpsAuditTrimZeroesTail(t *testing.T) {
	a := newOpsAudit()
	for i := 0; i < 10; i++ {
		a.Add("r", "type", "x")
	}
	a.Trim(4)
	all := a.events[:cap(a.events)]
	for _, e := range all[4:] {
		if e.ID != "" || e.RecordID != "" || e.Type != "" {
			t.Fatalf("trim did not zero the tail: %+v", e)
		}
	}
}

func TestOpsAuditForIsolation(t *testing.T) {
	a := newOpsAudit()
	a.Add("r1", "created", "x")
	a.Add("r2", "created", "y")
	a.Add("r1", "status_changed", "z")
	_ = a.For("r1")
	if a.Count() != 3 {
		t.Fatalf("For corrupted the audit store: count=%d", a.Count())
	}
	evs := a.For("r2")
	if len(evs) != 1 || evs[0].Type != "created" {
		t.Fatalf("For corrupted other records' events: %+v", evs)
	}
}

func TestOpsAuditSinceIsolation(t *testing.T) {
	a := newOpsAudit()
	a.Add("r1", "created", "x")
	a.Add("r2", "created", "y")
	// A future start time yields an empty result; appending to that result
	// must not write through into the audit's internal storage.
	res := a.Since(time.Now().Add(24 * time.Hour))
	res = append(res, OpsEvent{ID: "evt-evil-1", RecordID: "evil", Type: "hacked", At: "x"})
	res = append(res, OpsEvent{ID: "evt-evil-2", RecordID: "evil", Type: "hacked", At: "x"})
	if a.Count() != 2 {
		t.Fatalf("Since result aliased internal storage: count=%d", a.Count())
	}
	evs := a.For("r2")
	if len(evs) != 1 || evs[0].Type != "created" {
		t.Fatalf("Since corrupted other records' events: %+v", evs)
	}
}

func TestOpsAuditLatestEmptyNoPanic(t *testing.T) {
	a := newOpsAudit()
	event, ok := a.Latest()
	if ok {
		t.Fatalf("empty audit must report no latest event: %+v", event)
	}
}
