package main

import (
	"encoding/json"
	"net/http"
	"time"
	"strconv"
	"strings"
)

// opsAPIServer exposes the operations service as HTTP endpoints.
type opsAPIServer struct {
	svc *OpsService
}

func newOpsAPIServer() *opsAPIServer {
	return &opsAPIServer{svc: newOpsService(nil)}
}

func (s *opsAPIServer) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/api/ops/records", s.handleRecords)
	m.HandleFunc("/api/ops/records/", s.handleRecord)
	m.HandleFunc("/api/ops/snapshot", s.handleSnapshot)
	m.HandleFunc("/api/ops/stats", s.handleStats)
	m.HandleFunc("/api/ops/rules", s.handleRules)
	return m
}

func (s *opsAPIServer) handleRecords(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		page, err := s.svc.Search(r.Context(), parseOpsQuery(r))
		if err != nil {
			opsWriteError(w, err)
			return
		}
		opsJSON(w, http.StatusOK, page)
	case http.MethodPost:
		var record OpsRecord
		if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
			opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}
		created, err := s.svc.Create(r.Context(), record)
		if err != nil {
			opsWriteError(w, err)
			return
		}
		opsJSON(w, http.StatusCreated, created)
	default:
		opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *opsAPIServer) handleRecord(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/ops/records/")
	if strings.HasSuffix(path, "/transition") {
		s.handleTransition(w, r, strings.TrimSuffix(path, "/transition"))
		return
	}
	if strings.HasSuffix(path, "/audit") {
		s.handleAudit(w, r, strings.TrimSuffix(path, "/audit"))
		return
	}
	if r.Method != http.MethodGet {
		opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	record, err := s.svc.Get(r.Context(), path)
	if err != nil {
		opsWriteError(w, err)
		return
	}
	opsJSON(w, http.StatusOK, record)
}

func (s *opsAPIServer) handleTransition(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost {
		opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var body struct {
		To       OpsStatus `json:"to"`
		Expected int       `json:"expected"`
		Actor    string    `json:"actor"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		opsJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	record, err := s.svc.Get(r.Context(), id)
	if err != nil {
		opsWriteError(w, err)
		return
	}
	if _, err := s.svc.Transition(r.Context(), id, body.Expected, body.To, body.Actor); err != nil {
		opsWriteError(w, err)
		return
	}
	opsJSON(w, http.StatusOK, record)
}

func (s *opsAPIServer) handleAudit(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet {
		opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	opsJSON(w, http.StatusOK, s.svc.Audit(id))
}

func (s *opsAPIServer) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	opsJSON(w, http.StatusOK, s.svc.Snapshot())
}

func (s *opsAPIServer) handleRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	opsJSON(w, http.StatusOK, opsRules())
}

func parseOpsQuery(r *http.Request) OpsQuery {
	q := OpsQuery{
		Subject:  r.URL.Query().Get("subject"),
		Status:   OpsStatus(r.URL.Query().Get("status")),
		Priority: OpsPriority(r.URL.Query().Get("priority")),
		Owner:    r.URL.Query().Get("owner"),
	}
	if page, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil {
		q.Page = page
	}
	if size, err := strconv.Atoi(r.URL.Query().Get("page_size")); err == nil {
		q.PageSize = size
	}
	return q
}

func opsWriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch opsCode(err) {
	case "not_found":
		status = http.StatusNotFound
	case "conflict", "transition":
		status = http.StatusConflict
	case "invalid":
		status = http.StatusBadRequest
	case "policy":
		status = http.StatusUnprocessableEntity
	}
	opsJSON(w, status, map[string]string{"error": err.Error()})
}

func (s *opsAPIServer) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		opsJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	items, err := s.svc.store.List(r.Context())
	if err != nil {
		opsWriteError(w, err)
		return
	}
	opsJSON(w, http.StatusOK, opsStatsByTurbine(items, time.Now()))
}
