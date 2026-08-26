package main

import (
	"sort"
	"time"
)

// OpsTurbineStats summarizes service work for one turbine.
type OpsTurbineStats struct {
	Turbine    string  `json:"turbine"`
	Total      int     `json:"total"`
	Open       int     `json:"open"`
	Closed     int     `json:"closed"`
	AverageAge float64 `json:"averageAgeHours"`
}

// opsStatsByTurbine computes per-turbine statistics for the given records.
func opsStatsByTurbine(records []OpsRecord, now time.Time) []OpsTurbineStats {
	byTurbine := map[string][]OpsRecord{}
	for _, record := range records {
		turbine := record.LabelValue("turbine")
		if turbine == "" {
			turbine = "unknown"
		}
		byTurbine[turbine] = append(byTurbine[turbine], record)
	}
	out := make([]OpsTurbineStats, 0, len(byTurbine))
	for turbine, items := range byTurbine {
		stats := OpsTurbineStats{Turbine: turbine, Total: len(items)}
		var ageSum time.Duration
		for _, item := range items {
			if item.Status == OpsStatusClosed || item.Status == OpsStatusPaused {
				stats.Closed++
			} else {
				stats.Open++
			}
			ageSum += opsAge(now, item.UpdatedAt)
		}
		if len(items) > 0 {
			stats.AverageAge = ageSum.Hours() / float64(len(items))
		}
		out = append(out, stats)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Turbine < out[j].Turbine })
	return out
}

// opsStatsByOwner counts open records per owner.
func opsStatsByOwner(records []OpsRecord) map[string]int {
	out := map[string]int{}
	for _, record := range records {
		if record.Owner == "" {
			continue
		}
		if record.Status != OpsStatusClosed {
			out[record.Owner]++
		}
	}
	return out
}
