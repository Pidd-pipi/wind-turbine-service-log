package main

import (
	"time"
)

// OpsMaintenance periodically trims the audit trail and sweeps long-closed
// records.
type OpsMaintenance struct {
	audit  *OpsAudit
	svc    *OpsService
	trimTo int
	stop   chan struct{}
	done   chan struct{}
}

func newOpsMaintenance(audit *OpsAudit, svc *OpsService, trimTo int) *OpsMaintenance {
	if trimTo < 1 {
		trimTo = 1000
	}
	return &OpsMaintenance{
		audit:  audit,
		svc:    svc,
		trimTo: trimTo,
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
}

// Start launches the maintenance loop. Stop requests a graceful exit.
func (m *OpsMaintenance) Start(interval time.Duration) {
	go func() {
		defer close(m.done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-m.stop:
				return
			case <-ticker.C:
				m.runOnce()
			}
		}
	}()
}

// Stop stops the maintenance loop and waits for it to finish.
func (m *OpsMaintenance) Stop() {
	close(m.stop)
	<-m.done
}

// runOnce trims the audit trail and sweeps records closed for a long time.
func (m *OpsMaintenance) runOnce() (int, int) {
	trimmed := m.audit.Trim(m.trimTo)
	swept := m.svc.SweepClosed(90 * 24 * time.Hour)
	return trimmed, swept
}
