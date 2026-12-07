package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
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
	payload := map[string]any{"cost": sessionCost(id)}
	if request.URL.Query().Get("report") != "0" {
		cwd := workDir()
		if transcriptPath, found := transcript(request.URL.Query().Get("dir"), id); found {
			if transcriptInfo, statErr := os.Stat(transcriptPath); statErr == nil {
				cwd = info(transcriptPath, transcriptInfo).Cwd
			}
		}
		report, err := slashReport(request.Context(), name, id, cwd)
		payload["report"] = report
		if err != nil {
			payload["error"] = err.Error()
		}
	}
	writeJSON(responseWriter, http.StatusOK, payload)
}
