// Nouvelle session depuis le navigateur : ouverte dans un terminal, avec un prompt éventuel.
package main

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	chatBodyMax       = 1 << 16
	newSessionTimeout = 30 * time.Second
)

// newSessionHandler ouvre une nouvelle session claude, dans le dossier de travail d'une session existante (dir/id) ou dans un dossier
// choisi (Cwd, absolu et existant),
// avec un prompt (ex. les références des sessions d'un groupe). Via matin (matin.go), qui passe le prompt par un fichier temporaire.
func newSessionHandler(responseWriter http.ResponseWriter, request *http.Request) {
	var payload struct{ Dir, ID, Prompt, Args, Cwd string }
	if !decodeBody(responseWriter, request, &payload, chatBodyMax) {
		return
	}
	transcriptPath, isValid := transcript(payload.Dir, payload.ID)
	if payload.Cwd != "" {
		isValid = filepath.IsAbs(payload.Cwd) && !strings.ContainsRune(payload.Cwd, 0)
	}
	args, err := claudeArgs(payload.Args)
	switch {
	case !isValid && payload.Cwd != "":
		err = terr("srv.chat.dossierInvalideCheminAbsolu")
	case !isValid:
		err = terr("srv.chat.sessionInvalide")
	case err != nil:
	case strings.TrimSpace(payload.Prompt) == "":
		err = terr("srv.chat.promptVide")
	default:
		resumeID := payload.ID
		if payload.Cwd != "" {
			resumeID = "-" // aucune session visée : seule la validité du texte compte
		}
		err = checkResumePrompt(resumeID, payload.Prompt)
		if errors.Is(err, errOpen) || errors.Is(err, errLive) {
			err = nil // une session ouverte n'empêche pas d'en démarrer une nouvelle à côté (même sans savoir lesquelles le sont)
		}
	}
	if err != nil {
		writeErr(responseWriter, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	cwd := filepath.Clean(payload.Cwd)
	if payload.Cwd == "" {
		transcriptInfo, transcriptStatErr := os.Stat(transcriptPath)
		if transcriptStatErr != nil {
			writeErr(responseWriter, http.StatusNotFound, "not_found", L("srv.chat.sessionInvalide"))
			return
		}
		cwd = info(transcriptPath, transcriptInfo).Cwd
	}
	cwdInfo, statErr := os.Stat(cwd)
	cwdMissing := cwd == "" || statErr != nil || !cwdInfo.IsDir()
	if cwdMissing {
		writeErr(responseWriter, http.StatusNotFound, "not_found", L("srv.routes_sessions.dossierDuProjetIntrouvable", "A1", cwd))
		return
	}
	launchContext, cancel := context.WithTimeout(request.Context(), newSessionTimeout)
	defer cancel()
	launchOutput, err := matin(launchContext, append(args, "--prompt", payload.Prompt, cwd)...)
	journal("new-session dans %s (%d caractères) : %v", cwd, len(payload.Prompt), errOr(err))
	if err != nil {
		writeErr(responseWriter, http.StatusInternalServerError, "launch_failed", cmp.Or(launchOutput, err.Error()))
		return
	}
	writeJSON(responseWriter, http.StatusCreated, map[string]any{"message": launchOutput})
}
