package main

import (
	"context"
	"testing"
)

func sliceSeed() []OpsRecord {
	return []OpsRecord{
		{ID: "s1", Subject: "gearbox oil leak", Owner: "crew-a", Status: OpsStatusActive, Priority: OpsPriorityHigh, Labels: map[string]string{"turbine": "WT-07"}, UpdatedAt: "2026-08-20T00:00:00Z"},
		{ID: "s2", Subject: "blade pitch sensor", Owner: "crew-b", Status: OpsStatusQueued, Priority: OpsPriorityNormal, Labels: map[string]string{"turbine": "WT-12"}, UpdatedAt: "2026-08-21T00:00:00Z"},
		{ID: "s3", Subject: "yaw brake check", Owner: "crew-a", Status: OpsStatusClosed, Priority: OpsPriorityLow, Labels: map[string]string{"turbine": "WT-07"}, UpdatedAt: "2026-08-19T00:00:00Z"},
	}
}

// Two searches must not overwrite each other's results through the real
// service Search path.
func TestOpsSearchPageIsolationAcrossCalls(t *testing.T) {
	s := newOpsService(sliceSeed())
	ctx := context.Background()
	first, err := s.Search(ctx, OpsQuery{Subject: "gearbox", Page: 1, PageSize: 25})
	if err != nil {
		t.Fatalf("first search: %v", err)
	}
	if len(first.Items) != 1 {
		t.Fatalf("first search items: %d", len(first.Items))
	}
	_, err = s.Search(ctx, OpsQuery{Subject: "blade", Page: 1, PageSize: 25})
	if err != nil {
		t.Fatalf("second search: %v", err)
	}
	if len(first.Items) != 1 || first.Items[0].Subject != "gearbox oil leak" {
		t.Fatalf("first page was polluted by the second search: %+v", first.Items)
	}
}

// A page far beyond the last one must return an empty page, not panic.
func TestOpsSearchOutOfRangePageNoPanic(t *testing.T) {
	s := newOpsService(sliceSeed())
	ctx := context.Background()
	page, err := s.Search(ctx, OpsQuery{Page: 999, PageSize: 25})
	if err != nil {
		t.Fatalf("search page 999: %v", err)
	}
	if len(page.Items) != 0 {
		t.Fatalf("expected empty page, got %d items", len(page.Items))
	}
	if page.Total != len(sliceSeed()) {
		t.Fatalf("total: %d", page.Total)
	}
}

// The last page must not advertise a next page.
func TestOpsSearchHasNextLastPage(t *testing.T) {
	s := newOpsService(sliceSeed())
	ctx := context.Background()
	page, err := s.Search(ctx, OpsQuery{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(page.Items) != 2 || !page.HasNext {
		t.Fatalf("page 1 of 2 must have a next page: %+v", page)
	}
	last, err := s.Search(ctx, OpsQuery{Page: 2, PageSize: 2})
	if err != nil {
		t.Fatalf("search page 2: %v", err)
	}
	if len(last.Items) != 1 {
		t.Fatalf("last page items: %d", len(last.Items))
	}
	if last.HasNext {
		t.Fatalf("last page must not have a next page: %+v", last)
	}
}

// A search without an explicit page size must fall back to a default and
// return results instead of an empty page.
func TestOpsSearchDefaultPageSize(t *testing.T) {
	s := newOpsService(sliceSeed())
	ctx := context.Background()
	page, err := s.Search(ctx, OpsQuery{Page: 1})
	if err != nil {
		t.Fatalf("default search: %v", err)
	}
	if len(page.Items) != len(sliceSeed()) {
		t.Fatalf("default search returned %d items, want %d", len(page.Items), len(sliceSeed()))
	}
	if page.PageSize < 1 {
		t.Fatalf("page size must have a usable default: %d", page.PageSize)
	}
}
