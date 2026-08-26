package main

import (
	"errors"
	"sync"
)

var errLogNotFound = errors.New("service log not found")

type ServiceLogStore struct {
	mu    sync.RWMutex
	items map[string]ServiceLog
}

func newServiceLogStore() *ServiceLogStore {
	return &ServiceLogStore{items: map[string]ServiceLog{
		"log-201": {ID: "log-201", Turbine: "WT-07", Finding: "yaw motor vibration", Severity: "high", Status: "reported", ServicedAt: "2026-08-19"},
		"log-202": {ID: "log-202", Turbine: "WT-12", Finding: "brake pad wear", Severity: "medium", Status: "assigned", ServicedAt: "2026-08-20"},
	}}
}
func (s *ServiceLogStore) list() []ServiceLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]ServiceLog, 0, len(s.items))
	for _, v := range s.items {
		out = append(out, v)
	}
	return out
}
func (s *ServiceLogStore) changeStatus(id, status string) (ServiceLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.items[id]
	if !ok {
		return ServiceLog{}, errLogNotFound
	}
	v.Status = status
	s.items[id] = v
	return v, nil
}
