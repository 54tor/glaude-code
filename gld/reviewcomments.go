package main

// Commentaires de revue en attente : posés ligne à ligne sur le diff d'une session, gardés ici tant que la revue n'est pas
// envoyée, pour qu'une revue commencée sur un appareil se termine sur un autre.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	reviewCommentsMax     = 200
	reviewCommentTextMax  = 4000
	reviewCommentFieldMax = 4096
	reviewCommentsBodyMax = 4 << 20
	reviewSideOld         = "old"
	reviewSideNew         = "new"
)

var reviewsMu sync.Mutex

type ReviewComment struct {
	Repo     string `json:"repo"`
	Path     string `json:"path"`
	Side     string `json:"side"`
	Line     int    `json:"line"`
	LineText string `json:"lineText"`
	Text     string `json:"text"`
}

func reviewsFile() string { return filepath.Join(cfgDir(), "gld-web-reviews.json") }

// reviewsLoad : un fichier absent est vide, un fichier illisible une erreur (on ne réécrit jamais par-dessus).
func reviewsLoad() (map[string][]ReviewComment, error) {
	bySession := map[string][]ReviewComment{}
	content, readErr := readTrusted(reviewsFile())
	if errors.Is(readErr, fs.ErrNotExist) {
		return bySession, nil
	}
	if readErr != nil {
		return nil, terr("srv.review.fichierIllisible", "A1", readErr.Error())
	}
	if decodeErr := json.Unmarshal(content, &bySession); decodeErr != nil {
		return nil, terr("srv.review.fichierIllisible", "A1", decodeErr.Error())
	}
	return bySession, nil
}

func reviewComments(sessionID string) []ReviewComment {
	reviewsMu.Lock()
	defer reviewsMu.Unlock()
	bySession, _ := reviewsLoad()
	if comments := bySession[sessionID]; comments != nil {
		return comments
	}
	return []ReviewComment{}
}

// saveReviewComments remplace les commentaires d'une session ; une liste vide retire sa clé.
func saveReviewComments(sessionID string, comments []ReviewComment) error {
	reviewsMu.Lock()
	defer reviewsMu.Unlock()
	bySession, err := reviewsLoad()
	if err != nil {
		return err
	}
	if _, hadComments := bySession[sessionID]; !hadComments && len(comments) == 0 {
		return nil
	}
	bySession[sessionID] = comments
	if len(comments) == 0 {
		delete(bySession, sessionID)
	}
	content, _ := json.MarshalIndent(bySession, "", "  ")
	return rWriteAtomic(cfgDir(), reviewsFile(), content, 0o600)
}

func isReviewCommentValid(comment ReviewComment) bool {
	hasKnownSide := comment.Side == reviewSideOld || comment.Side == reviewSideNew
	hasTarget := comment.Repo != "" && comment.Path != "" && comment.Line > 0
	hasText := strings.TrimSpace(comment.Text) != "" && utf8.RuneCountInString(comment.Text) <= reviewCommentTextMax
	fitsFields := len(comment.Repo) <= reviewCommentFieldMax && len(comment.Path) <= reviewCommentFieldMax && len(comment.LineText) <= reviewCommentFieldMax
	return hasKnownSide && hasTarget && hasText && fitsFields
}

func registerReviewCommentRoutes(mux *http.ServeMux) {
	// sessionOf : la session doit exister ; on ne garde rien pour un identifiant inventé.
	sessionOf := func(responseWriter http.ResponseWriter, request *http.Request) (string, bool) {
		sessionID, found := pathID(responseWriter, request, "id")
		if !found {
			return "", false
		}
		if _, found := transcript(request.URL.Query().Get("dir"), sessionID); !found {
			writeErr(responseWriter, http.StatusBadRequest, "bad_request", L("srv.http_util.requeteInvalide"))
			return "", false
		}
		return sessionID, true
	}
	save := func(responseWriter http.ResponseWriter, sessionID string, comments []ReviewComment) {
		if err := saveReviewComments(sessionID, comments); err != nil {
			writeErr(responseWriter, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		responseWriter.WriteHeader(http.StatusNoContent)
	}
	mux.HandleFunc("GET /v1/sessions/{id}/review/comments", func(responseWriter http.ResponseWriter, request *http.Request) {
		if sessionID, found := sessionOf(responseWriter, request); found {
			writeJSON(responseWriter, http.StatusOK, map[string]any{"comments": reviewComments(sessionID)})
		}
	})
	mux.HandleFunc("PUT /v1/sessions/{id}/review/comments", func(responseWriter http.ResponseWriter, request *http.Request) {
		sessionID, found := sessionOf(responseWriter, request)
		if !found {
			return
		}
		var payload struct{ Comments []ReviewComment }
		if !decodeBody(responseWriter, request, &payload, reviewCommentsBodyMax) {
			return
		}
		isListValid := payload.Comments != nil && len(payload.Comments) <= reviewCommentsMax
		for _, comment := range payload.Comments {
			isListValid = isListValid && isReviewCommentValid(comment)
		}
		if !isListValid {
			writeErr(responseWriter, http.StatusBadRequest, "bad_request", L("srv.http_util.requeteInvalide"))
			return
		}
		save(responseWriter, sessionID, payload.Comments)
	})
	mux.HandleFunc("DELETE /v1/sessions/{id}/review/comments", func(responseWriter http.ResponseWriter, request *http.Request) {
		if sessionID, found := sessionOf(responseWriter, request); found {
			save(responseWriter, sessionID, nil)
		}
	})
}
