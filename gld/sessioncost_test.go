package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func seedSessionCost(t *testing.T, id string, cost float64) {
	t.Helper()
	content, err := json.Marshal(map[string]float64{id: cost})
	if err == nil {
		err = rWriteAtomic(cfgDir(), sessionCostPath(), content, 0o600)
	}
	if err != nil {
		t.Fatalf("écriture du coût : %v", err)
	}
}

func TestSessionCostHandlerSkipsReportOnDemand(t *testing.T) {
	old := root
	root = filepath.Join(t.TempDir(), "projects")
	oldReport := slashReport
	called := false
	slashReport = func(context.Context, string, string, string) (string, error) { called = true; return "limites", nil }
	t.Cleanup(func() { root = old; slashReport = oldReport })
	seedSessionCost(t, "11111111-2222-3333-4444-555555555555", 2)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/sessions/{id}/slash/{name}", sessionSlashHandler)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest("GET", "/v1/sessions/11111111-2222-3333-4444-555555555555/slash/cost?report=0", nil))
	if called || !strings.Contains(recorder.Body.String(), `"cost":2`) || strings.Contains(recorder.Body.String(), "limites") {
		t.Fatalf("sans rapport : %v %s", called, recorder.Body)
	}
	recorder = httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest("GET", "/v1/sessions/11111111-2222-3333-4444-555555555555/slash/cost", nil))
	if !called || !strings.Contains(recorder.Body.String(), "limites") {
		t.Fatalf("avec rapport : %v %s", called, recorder.Body)
	}
}

func TestSessionSlashHandlerRejectsUnknownCommand(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/sessions/{id}/slash/{name}", sessionSlashHandler)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest("GET", "/v1/sessions/11111111-2222-3333-4444-555555555555/slash/status", nil))
	if recorder.Code != 404 {
		t.Fatalf("valeurAttendue 404, valeurObtenue %d", recorder.Code)
	}
}
