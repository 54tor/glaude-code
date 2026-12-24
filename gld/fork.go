package main

// Bifurcation d'une session : une copie du transcript, arrêtée à un message, sous un nouvel identifiant. L'originale n'est
// jamais modifiée. gld fabrique la copie lui-même : la CLI ne sait bifurquer que la conversation entière, et seulement en
// démarrant un tour.

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

var (
	errForkPendingTool = terr("srv.fork.outilEnCours")
	errForkUnreadable  = terr("srv.fork.illisible")
)

const sessionIDField = "sessionId"

// renumberSessionLine remplace la valeur du champ sessionId de premier niveau quand elle vaut originID. Les autres octets
// de la ligne ne changent pas : l'identifiant d'origine cité dans le texte d'un message y reste.
func renumberSessionLine(line []byte, originID, copyID string) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(line))
	if opening, err := decoder.Token(); err != nil || opening != json.Delim('{') {
		return nil, errForkUnreadable
	}
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, errForkUnreadable
		}
		valueStart := decoder.InputOffset()
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, errForkUnreadable
		}
		var sessionID string
		isOriginID := keyToken == sessionIDField && json.Unmarshal(value, &sessionID) == nil && sessionID == originID
		if !isOriginID {
			continue
		}
		renumbered := append([]byte{}, line[:valueStart]...)
		renumbered = append(renumbered, ':')
		renumbered = append(renumbered, strconv.Quote(copyID)...)
		return append(renumbered, line[decoder.InputOffset():]...), nil
	}
	if _, err := decoder.Token(); err != nil {
		return nil, errForkUnreadable
	}
	return line, nil
}

type forkToolPart struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	ToolUseID string `json:"tool_use_id"`
}

// hasPendingToolCall : un appel d'outil de ces lignes n'a pas encore son résultat ; la CLI refuserait de reprendre.
func hasPendingToolCall(messageLines [][]byte) bool {
	calledTools, answeredTools := map[string]bool{}, map[string]bool{}
	for _, line := range messageLines {
		var entry rewindLine
		var parts []forkToolPart
		if json.Unmarshal(line, &entry) != nil || json.Unmarshal(entry.Message.Content, &parts) != nil {
			continue
		}
		for _, part := range parts {
			switch part.Type {
			case "tool_use":
				calledTools[part.ID] = true
			case "tool_result":
				answeredTools[part.ToolUseID] = true
			}
		}
	}
	for toolID := range calledTools {
		if !answeredTools[toolID] {
			return true
		}
	}
	return false
}

// forkTranscript : le contenu de la copie, coupé après le message qui commence à l'octet offset (même règle que rewind),
// chaque ligne portant copyID.
func forkTranscript(transcriptContent []byte, offset int64, originID, copyID string) ([]byte, error) {
	end, err := conversationCutEnd(transcriptContent, offset)
	if err != nil {
		return nil, err
	}
	if hasPendingToolCall(bytes.Split(bytes.TrimRight(transcriptContent[offset:end], "\n"), []byte("\n"))) {
		return nil, errForkPendingTool
	}
	var copyContent []byte
	for _, line := range bytes.Split(bytes.TrimRight(transcriptContent[:end], "\n"), []byte("\n")) {
		renumbered, renumberErr := renumberSessionLine(line, originID, copyID)
		if renumberErr != nil {
			return nil, renumberErr
		}
		copyContent = append(append(copyContent, renumbered...), '\n')
	}
	return copyContent, nil
}

const forkBodyMax = 1 << 10

// ForkOrigin : d'où vient une copie (session, dossier de transcripts, octet de début du message choisi).
type ForkOrigin struct {
	Session string `json:"session"`
	Dir     string `json:"dir"`
	After   int64  `json:"after"`
}

type forkedSession struct {
	ID    string `json:"id"`
	Dir   string `json:"dir"`
	Title string `json:"title"`
}

// forkSession écrit la copie à côté de l'originale, la titre et mémorise son origine. L'originale peut être ouverte : elle
// n'est que lue.
func forkSession(originID, dir string, after int64) (forkedSession, error) {
	originPath, found := transcript(dir, originID)
	if !found {
		return forkedSession{}, terr("srv.http_util.requeteInvalide")
	}
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	originContent, err := readTrusted(originPath)
	if err != nil {
		return forkedSession{}, err
	}
	originInfo, err := os.Lstat(originPath)
	if err != nil {
		return forkedSession{}, err
	}
	copyID, err := newUUID4()
	if err != nil {
		return forkedSession{}, err
	}
	copyContent, err := forkTranscript(originContent, after, originID, copyID)
	if err != nil {
		return forkedSession{}, err
	}
	copyPath := filepath.Join(filepath.Dir(originPath), copyID+".jsonl")
	if err := rWriteAtomic(cfgDir(), copyPath, copyContent, originInfo.Mode().Perm()); err != nil {
		return forkedSession{}, err
	}
	copyTitle := L("srv.fork.titre", "A1", info(originPath, originInfo).Title)
	if err := setTitle(copyPath, copyID, copyTitle); err != nil {
		return forkedSession{}, err
	}
	groupsMu.Lock()
	defer groupsMu.Unlock()
	store := loadStore()
	if store.Forks == nil {
		store.Forks = map[string]ForkOrigin{}
	}
	store.Forks[copyID] = ForkOrigin{Session: originID, Dir: dir, After: after}
	return forkedSession{ID: copyID, Dir: dir, Title: copyTitle}, saveStore(store)
}

// forkOrigins : les origines encore valables. Une entrée dont la copie ou l'originale a disparu est oubliée.
func forkOrigins() map[string]ForkOrigin {
	groupsMu.Lock()
	defer groupsMu.Unlock()
	store := loadStore()
	origins := map[string]ForkOrigin{}
	for copyID, origin := range store.Forks {
		_, hasCopy := transcript(origin.Dir, copyID)
		_, hasOrigin := transcript(origin.Dir, origin.Session)
		if hasCopy && hasOrigin {
			origins[copyID] = origin
		}
	}
	if len(origins) != len(store.Forks) {
		store.Forks = origins
		if len(origins) == 0 {
			store.Forks = nil
		}
		_ = saveStore(store)
	}
	return origins
}

func registerForkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/sessions/{id}/forks", func(responseWriter http.ResponseWriter, request *http.Request) {
		sessionID, found := pathID(responseWriter, request, "id")
		if !found {
			return
		}
		var payload struct {
			Dir   string
			After int64
		}
		if !decodeBody(responseWriter, request, &payload, forkBodyMax) {
			return
		}
		forked, err := forkSession(sessionID, payload.Dir, payload.After)
		journal("conv-fork %s @%d -> %s : %v", sessionID, payload.After, forked.ID, errOr(err))
		isRefusedByState := errors.Is(err, errForkPendingTool) || errors.Is(err, errForkUnreadable)
		switch {
		case isRefusedByState:
			writeErr(responseWriter, http.StatusConflict, "conflict", err.Error())
		case err != nil:
			writeErr(responseWriter, http.StatusBadRequest, "bad_request", err.Error())
		default:
			writeJSON(responseWriter, http.StatusCreated, forked)
		}
	})
}
