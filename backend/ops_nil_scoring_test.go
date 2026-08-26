package main

import (
	"testing"
)

func TestOpsEvaluateRulesNilLabelsSafe(t *testing.T) {
	record := OpsRecord{ID: "z1", Subject: "blade check", Status: OpsStatusQueued, Priority: OpsPriorityHigh}
	rules := opsRules()
	violations := opsEvaluateRules(record, rules)
	if len(violations) == 0 {
		t.Fatalf("expected rule violations for a record without labels")
	}
	for _, v := range violations {
		if v.Code == "" {
			t.Fatalf("violation missing code")
		}
	}
}

func TestOpsSummaryNilLabelsNoPanic(t *testing.T) {
	records := []OpsRecord{
		{ID: "z1", Subject: "blade check", Status: OpsStatusQueued, Priority: OpsPriorityHigh},
		{ID: "z2", Subject: "gearbox check", Status: OpsStatusActive, Priority: OpsPriorityLow},
	}
	sum := opsBuildSummary(records, opsRules(), "2026-08-26T00:00:00Z")
	if sum.Total != 2 {
		t.Fatalf("total: %d", sum.Total)
	}
	if sum.Violations == 0 {
		t.Fatalf("records without labels must produce violations")
	}
}

func TestOpsSummaryNilMapsNoPanic(t *testing.T) {
	records := []OpsRecord{
		{ID: "z1", Subject: "blade check", Status: OpsStatusQueued, Priority: OpsPriorityHigh, Labels: map[string]string{"site": "s1", "turbine": "WT-07", "operator": "crew-a", "evidence": "e1"}},
		{ID: "z2", Subject: "gearbox check", Status: OpsStatusActive, Priority: OpsPriorityLow, Labels: map[string]string{"site": "s2", "turbine": "WT-12", "operator": "crew-b", "evidence": "e2"}},
	}
	sum := opsBuildSummary(records, opsRules(), "2026-08-26T00:00:00Z")
	if sum.ByTurbine["WT-07"] != 1 || sum.ByTurbine["WT-12"] != 1 {
		t.Fatalf("turbine counts: %+v", sum.ByTurbine)
	}
	if sum.ByStatus[OpsStatusQueued] != 1 || sum.ByStatus[OpsStatusActive] != 1 {
		t.Fatalf("status counts: %+v", sum.ByStatus)
	}
}

func TestOpsComplianceScoreNilList(t *testing.T) {
	var violations []OpsViolation // nil
	if got := opsComplianceScore(violations); got != 100 {
		t.Fatalf("nil violation list must score 100, got %d", got)
	}
	if got := opsComplianceScore([]OpsViolation{}); got != 100 {
		t.Fatalf("empty violation list must score 100, got %d", got)
	}
}

func TestOpsCloneDeepCopiesLabels(t *testing.T) {
	record := OpsRecord{ID: "c1", Subject: "clone check", Labels: map[string]string{"site": "s1"}}
	cloned := record.Clone()
	cloned.Labels["polluted"] = "yes"
	if _, ok := record.Labels["polluted"]; ok {
		t.Fatalf("Clone aliased the source labels map")
	}
	empty := OpsRecord{ID: "c2"}
	clonedEmpty := empty.Clone()
	clonedEmpty.Labels["site"] = "s1"
	if _, ok := empty.Labels["site"]; ok {
		t.Fatalf("Clone of nil labels leaked into source")
	}
}
