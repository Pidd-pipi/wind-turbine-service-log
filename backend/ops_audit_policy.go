package main

// opsRetentionPolicy describes how many audit events are kept.
type opsRetentionPolicy struct {
	MaxEvents int
}

// Trim removes the oldest events so that at most max remain; it returns the
// number of events removed.
func (a *OpsAudit) Trim(max int) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if max < 0 {
		max = 0
	}
	if len(a.events) <= max {
		return 0
	}
	removed := len(a.events) - max
	copy(a.events, a.events[removed:])
	a.events = a.events[:max]
	return removed
}
