package main

import "strings"

// opsFilter returns a fresh slice holding the items for which keep is true.
func opsFilter(items []OpsRecord, keep func(OpsRecord) bool) []OpsRecord {
	out := make([]OpsRecord, 0, len(items))
	for _, item := range items {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}

// opsSearchByKeyword matches records whose subject or turbine label contains
// the keyword, ignoring case. An empty keyword returns a copy of all items.
func opsSearchByKeyword(items []OpsRecord, keyword string) []OpsRecord {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" {
		return append([]OpsRecord(nil), items...)
	}
	return opsFilter(items, func(item OpsRecord) bool {
		if strings.Contains(strings.ToLower(item.Subject), kw) {
			return true
		}
		if strings.Contains(strings.ToLower(item.LabelValue("turbine")), kw) {
			return true
		}
		return false
	})
}

// opsDistinctOwners returns the distinct non-empty owner values in first-seen
// order.
func opsDistinctOwners(items []OpsRecord) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if item.Owner == "" || seen[item.Owner] {
			continue
		}
		seen[item.Owner] = true
		out = append(out, item.Owner)
	}
	return out
}
