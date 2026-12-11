package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthResponseFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, req)

	var resp struct {
		Status string `json:"status"`
		Time   string `json:"time"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Status != "ok" {
		t.Errorf("status = %s, want ok", resp.Status)
	}

	_, err := time.Parse(time.RFC3339, resp.Time)
	if err != nil {
		t.Errorf("time not in RFC3339: %v", err)
	}
}
