package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

func newRouter(store *ServiceLogStore) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/healthz", healthHandler("wind-turbine-service-log"))
	m.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/logs" {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		writeJSON(w, 200, store.list())
	})
	m.HandleFunc("/api/logs/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/api/logs/")
		if !strings.HasSuffix(path, "/status") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "service log status path not found"})
			return
		}
		id := strings.TrimSuffix(path, "/status")
		if id == "" || strings.Contains(id, "/") {
			writeJSON(w, 404, map[string]string{"error": "service log not found"})
			return
		}
		var c StatusChange
		if json.NewDecoder(r.Body).Decode(&c) != nil || validateLogStatus(c.Status) != nil {
			writeJSON(w, 400, map[string]string{"error": "valid status is required"})
			return
		}
		v, e := store.changeStatus(id, c.Status)
		if errors.Is(e, errLogNotFound) {
			writeJSON(w, 404, map[string]string{"error": e.Error()})
			return
		}
		writeJSON(w, 200, v)
	})
	return m
}
