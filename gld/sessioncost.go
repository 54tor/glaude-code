package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	costReportTimeout = 40 * time.Second
	costReportMaxLen  = 8000
)

// slashReports : commandes de Claude Code lisibles hors terminal (`claude -p /nom`, local, sans tour). /context décrit la session reprise ;
// /cost et /usage décrivent le compte (avec un abonnement : les limites d'usage). /status n'existe pas en mode -p.
var slashReports = map[string]bool{"cost": true, "usage": true, "context": true}

var slashReport = func(ctx context.Context, name, id, cwd string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, costReportTimeout)
	defer cancel()
	args := []string{"-p", "/" + name, "--output-format", "json"}
	if name == "context" {
		args = append(args, "--resume", id)
	} else {
		args = append(args, "--no-session-persistence")
	}
	cmd := withPath(exec.CommandContext(ctx, "claude", args...))
	cmd.Dir = cwd
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	var events []struct {
		Type, Result string
	}
	if json.Unmarshal(output, &events) != nil {
		return "", terr("srv.sessioncost.sortieIllisible")
	}
	for _, event := range events {
		if event.Type == "result" {
			return cut(strings.TrimSpace(event.Result), costReportMaxLen), nil
		}
	}
	return "", terr("srv.sessioncost.sortieIllisible")
}

func sessionSlashHandler(responseWriter http.ResponseWriter, request *http.Request) {
	id, isValid := pathID(responseWriter, request, "id")
	if !isValid {
		return
	}
	name := request.PathValue("name")
	if !slashReports[name] {
		writeErr(responseWriter, http.StatusNotFound, "not_found", L("srv.sessioncost.commandeInconnue"))
		return
	}
	cwd := workDir()
	if transcriptPath, found := transcript(request.URL.Query().Get("dir"), id); found {
		if transcriptInfo, statErr := os.Stat(transcriptPath); statErr == nil {
			cwd = info(transcriptPath, transcriptInfo).Cwd
		}
	}
	report, err := slashReport(request.Context(), name, id, cwd)
	payload := map[string]any{"report": report}
	if err != nil {
		payload["error"] = err.Error()
	}
	writeJSON(responseWriter, http.StatusOK, payload)
}
