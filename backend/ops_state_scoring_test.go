package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func stateSeed() []OpsRecord {
	return []OpsRecord{
		{ID: "p1", Subject: "paused blade check", Owner: "crew-a", Status: OpsStatusPaused, Priority: OpsPriorityHigh, Labels: map[string]string{"site": "s1", "turbine": "WT-07"}, UpdatedAt: "2026-08-20T00:00:00Z"},
		{ID: "q1", Subject: "queued brake check", Owner: "crew-b", Status: OpsStatusQueued, Priority: OpsPriorityLow, Labels: map[string]string{"site": "s2", "turbine": "WT-12"}, UpdatedAt: "2026-08-21T00:00:00Z"},
	}
}

func TestOpsPausedCanClose(t *testing.T) {
	s := newOpsService(stateSeed())
	ctx := context.Background()
	updated, err := s.Transition(ctx, "p1", 1, OpsStatusClosed, "coordinator")
	if err != nil {
		t.Fatalf("paused -> closed should be allowed: %v", err)
	}
	if updated.Status != OpsStatusClosed {
		t.Fatalf("status: %+v", updated)
	}
}

func TestOpsInvalidMoveNoHistoryPollution(t *testing.T) {
	m := newOpsStateMachine()
	if err := m.Move(OpsStatusQueued, OpsStatusActive, "start"); err != nil {
		t.Fatalf("valid move: %v", err)
	}
	if err := m.Move(OpsStatusClosed, OpsStatusQueued, "illegal"); err == nil {
		t.Fatalf("invalid move must be rejected")
	}
	history := m.History()
	if len(history) != 1 {
		t.Fatalf("invalid move polluted the state machine history: %+v", history)
	}
	if history[0].To != OpsStatusActive {
		t.Fatalf("history content wrong: %+v", history)
	}
}

func TestOpsStatsPausedIsOpen(t *testing.T) {
	stats := opsStatsByTurbine(stateSeed(), time.Now())
	for _, st := range stats {
		if st.Turbine == "WT-07" {
			if st.Closed != 0 || st.Open != 1 {
				t.Fatalf("paused record must count as open: %+v", st)
			}
		}
	}
}

func TestOpsAPITransitionResponseFresh(t *testing.T) {
	api := newOpsAPIServer()
	for _, rec := range stateSeed() {
		if _, err := api.svc.Create(context.Background(), rec); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	body := `{"to":"active","expected":1,"actor":"coordinator"}`
	req := httptest.NewRequest(http.MethodPost, "/api/ops/records/q1/transition", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	api.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d body=%s", rec.Code, rec.Body.String())
	}
	var updated OpsRecord
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if updated.Status != OpsStatusActive {
		t.Fatalf("transition response returned a stale status: %+v", updated)
	}
}
