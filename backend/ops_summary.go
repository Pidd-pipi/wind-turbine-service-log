package main

// OpsSummary aggregates records and rule-compliance results.
type OpsSummary struct {
	Domain      string              `json:"domain"`
	GeneratedAt string              `json:"generatedAt"`
	Total       int                 `json:"total"`
	ByStatus    map[OpsStatus]int   `json:"byStatus"`
	ByPriority  map[OpsPriority]int `json:"byPriority"`
	ByTurbine   map[string]int      `json:"byTurbine"`
	Violations  int                 `json:"violations"`
	Compliance  int                 `json:"compliance"`
}

// opsBuildSummary aggregates records and evaluates rule compliance.
func opsBuildSummary(records []OpsRecord, rules []OpsRule, now string) OpsSummary {
	out := OpsSummary{
		Domain:      opsDomainName,
		GeneratedAt: now,
		ByStatus:    map[OpsStatus]int{},
		ByPriority:  map[OpsPriority]int{},
		ByTurbine:   map[string]int{},
	}
	var totalViolations []OpsViolation
	for _, record := range records {
		out.Total++
		out.ByStatus[record.Status]++
		out.ByPriority[record.Priority]++
		if turbine := record.LabelValue("turbine"); turbine != "" {
			out.ByTurbine[turbine]++
		}
		totalViolations = append(totalViolations, opsEvaluateRules(record, rules)...)
	}
	out.Violations = len(totalViolations)
	out.Compliance = opsComplianceScore(totalViolations)
	return out
}
