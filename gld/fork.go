package main

// Bifurcation d'une session : une copie du transcript, arrêtée à un message, sous un nouvel identifiant. L'originale n'est
// jamais modifiée. gld fabrique la copie lui-même : la CLI ne sait bifurquer que la conversation entière, et seulement en
// démarrant un tour.

import (
	"bytes"
	"encoding/json"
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
