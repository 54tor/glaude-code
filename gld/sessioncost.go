package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	sessionCostFile   = "session-costs.json"
	costReportTimeout = 40 * time.Second
	costReportMaxLen  = 8000
)

var sessionCostMu sync.Mutex

func sessionCostPath() string { return filepath.Join(cfgDir(), sessionCostFile) }

func loadSessionCosts() (map[string]float64, error) {
	content, err := readTrusted(sessionCostPath())
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]float64{}, nil
	}
	if err != nil {
		return nil, err
	}
	costs := map[string]float64{}
	if json.Unmarshal(content, &costs) != nil {
		return nil, terr("srv.sessioncost.indexIllisible")
	}
	return costs, nil
}

// sessionCost : coût cumulé des tours joués depuis gld (le coût rapporté par `claude -p` ne vaut que pour un tour).
func sessionCost(id string) float64 {
	sessionCostMu.Lock()
	defer sessionCostMu.Unlock()
	costs, _ := loadSessionCosts()
	return costs[id]
}

// addSessionCost ajoute le coût d'un tour et renvoie le cumul. Un index illisible n'est jamais écrasé : le coût du tour est alors renvoyé seul.
func addSessionCost(id string, turnCost float64) float64 {
	sessionCostMu.Lock()
	defer sessionCostMu.Unlock()
	costs, err := loadSessionCosts()
	if err != nil {
		journal("session-cost %s : %v", id, err)
		return turnCost
	}
	costs[id] += turnCost
	content, err := json.Marshal(costs)
	if err == nil {
		err = rWriteAtomic(cfgDir(), sessionCostPath(), content, 0o600)
	}
	if err != nil {
		journal("session-cost %s : écriture impossible : %v", id, err)
	}
	return costs[id]
}

// costReport lance `claude -p /cost` (local, sans tour) ; avec un abonnement, il décrit les limites d'usage du compte.
var costReport = func(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, costReportTimeout)
	defer cancel()
	cmd := withPath(exec.CommandContext(ctx, "claude", "-p", "/cost", "--no-session-persistence", "--output-format", "json"))
	cmd.Dir = workDir()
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

func sessionCostHandler(responseWriter http.ResponseWriter, request *http.Request) {
	id, isValid := pathID(responseWriter, request, "id")
	if !isValid {
		return
	}
	payload := map[string]any{"cost": sessionCost(id)}
	if request.URL.Query().Get("report") != "0" {
		report, err := costReport(request.Context())
		payload["report"] = report
		if err != nil {
			payload["error"] = err.Error()
		}
	}
	writeJSON(responseWriter, http.StatusOK, payload)
}
