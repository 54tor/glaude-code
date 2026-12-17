package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSessionSlashHandlerRejectsUnknownCommand(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/sessions/{id}/slash/{name}", sessionSlashHandler)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest("GET", "/v1/sessions/11111111-2222-3333-4444-555555555555/slash/status", nil))
	if recorder.Code != 404 {
		t.Fatalf("valeurAttendue 404, valeurObtenue %d", recorder.Code)
	}
}

func TestSessionSlashHandlerReturnsReport(t *testing.T) {
	oldReport := slashReport
	slashReport = func(context.Context, string, string, string) (string, error) { return "limites", nil }
	t.Cleanup(func() { slashReport = oldReport })
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/sessions/{id}/slash/{name}", sessionSlashHandler)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest("GET", "/v1/sessions/11111111-2222-3333-4444-555555555555/slash/cost", nil))
	if !strings.Contains(recorder.Body.String(), `"report":"limites"`) || strings.Contains(recorder.Body.String(), `"cost"`) {
		t.Fatalf("valeurAttendue un rapport sans champ cost, valeurObtenue %s", recorder.Body)
	}
}
