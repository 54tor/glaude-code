package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddSessionCostAccumulatesPerSession(t *testing.T) {
	old := root
	root = filepath.Join(t.TempDir(), "projects")
	t.Cleanup(func() { root = old })
	addSessionCost("a", 0.25)
	valeurObtenue := addSessionCost("a", 0.5)
	addSessionCost("b", 1)
	if valeurObtenue != 0.75 || sessionCost("a") != 0.75 || sessionCost("b") != 1 {
		t.Fatalf("valeurAttendue 0.75/1, valeurObtenue %v/%v/%v", valeurObtenue, sessionCost("a"), sessionCost("b"))
	}
}

func TestSessionCostHandlerSkipsReportOnDemand(t *testing.T) {
	old := root
	root = filepath.Join(t.TempDir(), "projects")
	oldReport := slashReport
	called := false
	slashReport = func(context.Context, string, string, string) (string, error) { called = true; return "limites", nil }
	t.Cleanup(func() { root = old; slashReport = oldReport })
	addSessionCost("11111111-2222-3333-4444-555555555555", 2)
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
