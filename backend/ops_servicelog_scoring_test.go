package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServiceLogNoBackwardTransition(t *testing.T) {
	s := newServiceLogStore()
	// log-201 starts reported; complete it, then try to move it backwards.
	if _, err := s.changeStatus("log-201", "completed"); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if _, err := s.changeStatus("log-201", "reported"); err == nil {
		t.Fatalf("completed -> reported must be rejected")
	}
	if _, err := s.changeStatus("log-202", "reported"); err == nil {
		t.Fatalf("assigned -> reported must be rejected")
	}
}

func TestServiceLogListStableOrder(t *testing.T) {
	s := newServiceLogStore()
	for i := 0; i < 30; i++ {
		id := fmt.Sprintf("log-%03d", 30-i)
		s.items[id] = ServiceLog{ID: id, Turbine: "WT-" + fmt.Sprint(30-i), Finding: "inspection", Severity: "low", Status: "reported", ServicedAt: "2026-08-19"}
	}
	got := s.list()
	if len(got) != 32 {
		t.Fatalf("list count: %d", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].ID > got[i].ID {
			t.Fatalf("list order unstable (not sorted by id): %s before %s", got[i-1].ID, got[i].ID)
		}
	}
}

func TestServiceLogHTTPBackwardRejected(t *testing.T) {
	h := newRouter(newServiceLogStore())
	// complete log-201 first
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/api/logs/log-201/status", bytes.NewBufferString(`{"status":"completed"}`)))
	if r.Code != http.StatusOK {
		t.Fatalf("complete: %d", r.Code)
	}
	// now try to move it backwards
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/api/logs/log-201/status", bytes.NewBufferString(`{"status":"reported"}`)))
	if r.Code != http.StatusBadRequest {
		t.Fatalf("backward transition via HTTP: got %d want 400", r.Code)
	}
}
