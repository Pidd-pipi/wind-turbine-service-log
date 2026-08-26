package main

import "strings"

// OpsViolation describes a single rule-compliance failure for a record.
type OpsViolation struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	Reason string `json:"reason"`
}

// opsRuleApplies reports whether a rule should be checked against a record.
// Terminal rules apply to closed records; severity rules apply to records of
// the same priority.
func opsRuleApplies(rule OpsRule, record OpsRecord) bool {
	if record.Terminal() && rule.Terminal {
		return true
	}
	return rule.Severity == record.Priority
}

// opsEvaluateRules checks a record against every applicable rule.
func opsEvaluateRules(record OpsRecord, rules []OpsRule) []OpsViolation {
	var violations []OpsViolation
	for _, rule := range rules {
		if !opsRuleApplies(rule, record) {
			continue
		}
		for _, label := range rule.RequiredLabels {
			if strings.TrimSpace(record.LabelValue(label)) == "" {
				violations = append(violations, OpsViolation{
					Code:   rule.Code,
					Label:  label,
					Reason: "missing required label " + label,
				})
			}
		}
	}
	return violations
}

// opsComplianceScore maps a violation list to a 0-100 score. An empty list,
// including a nil one, means no violations and scores 100.
func opsComplianceScore(violations []OpsViolation) int {
	if len(violations) == 0 {
		return 100
	}
	score := 100 - len(violations)*10
	if score < 0 {
		score = 0
	}
	return score
}
