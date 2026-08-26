package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServiceLogHTTP(t *testing.T) {
	h := newRouter(newServiceLogStore())
	tests := []struct {
		name, path, body string
		want             int
	}{{"list", "/api/logs", "", 200}, {"complete", "/api/logs/log-201/status", `{"status":"completed"}`, 200}, {"bad status", "/api/logs/log-201/status", `{"status":"lost"}`, 400}, {"missing", "/api/logs/nope/status", `{"status":"reported"}`, 404}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRecorder()
			h.ServeHTTP(r, httptest.NewRequest(map[bool]string{true: http.MethodPost, false: http.MethodGet}[tt.body != ""], tt.path, bytes.NewBufferString(tt.body)))
			if r.Code != tt.want {
				t.Fatalf("got %d", r.Code)
			}
		})
	}
}
