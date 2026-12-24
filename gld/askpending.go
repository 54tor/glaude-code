package main

// Question AskUserQuestion en attente d'une session, d'après les hooks de Claude Code (sessionevents.go) : PreToolUse la
// donne dès qu'elle s'affiche, PostToolUse donne ses réponses. Le transcript, lui, ne reçoit l'appel qu'après la réponse.

import "strings"

const (
	askMaxQuestions = 4
	askToolName     = "AskUserQuestion"
	// askAnswerSeparator : entre les cases cochées d'une même réponse, tel que Claude Code l'enregistre.
	askAnswerSeparator = ", "
)

type askOption struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type askQuestion struct {
	Question    string      `json:"question"`
	Header      string      `json:"header,omitempty"`
	MultiSelect bool        `json:"multiSelect"`
	Options     []askOption `json:"options"`
}

type pendingAsk struct {
	ToolUseID string        `json:"toolUseId"`
	Questions []askQuestion `json:"questions"`
}

// endsPendingAsk : après ces événements, plus aucun dialogue de question ne peut être ouvert (tour fini, session relancée).
var endsPendingAsk = map[string]bool{"Stop": true, "SessionStart": true, "SessionEnd": true}

// pendingAskFromEvents rejoue les événements d'une session : la dernière question posée, tant que ni sa réponse ni une
// fin de tour ne l'a suivie.
func pendingAskFromEvents(events []stateEvent, sessionID string) *pendingAsk {
	var pending *pendingAsk
	for _, event := range events {
		if event.Session != sessionID {
			continue
		}
		switch {
		case event.Event == "PreToolUse" && event.ToolUseID != "":
			pending = &pendingAsk{ToolUseID: event.ToolUseID, Questions: event.Questions}
		case event.Event == "PostToolUse" && pending != nil && event.ToolUseID == pending.ToolUseID:
			pending = nil
		case endsPendingAsk[event.Event]:
			pending = nil
		}
	}
	if pending == nil || !areAskQuestionsValid(pending.Questions) {
		return nil
	}
	return pending
}

func pendingQuestion(sessionID string) *pendingAsk {
	return pendingAskFromEvents(readStateEvents(), sessionID)
}

// askAnswersFromEvents : les réponses que Claude Code a enregistrées pour cet appel, par texte de question.
func askAnswersFromEvents(events []stateEvent, sessionID, toolUseID string) (answers map[string]string, found bool) {
	for _, event := range events {
		if event.Session == sessionID && event.Event == "PostToolUse" && event.ToolUseID == toolUseID {
			return event.Answers, true
		}
	}
	return nil, false
}

func areAskQuestionsValid(questions []askQuestion) bool {
	if len(questions) == 0 || len(questions) > askMaxQuestions {
		return false
	}
	hasSubmitTab := len(questions) > 1
	seenTexts := map[string]bool{}
	for _, question := range questions {
		// Claude Code range les réponses par texte de question : deux textes égaux ne se distingueraient pas à la comparaison.
		questionText := collapseSpaces(question.Question)
		if seenTexts[questionText] {
			return false
		}
		seenTexts[questionText] = true
		// L'onglet final ne se reconnaît qu'à ses en-têtes : sans eux, aucune touche ne peut y être envoyée sûrement.
		isHeaderMissing := hasSubmitTab && strings.TrimSpace(question.Header) == ""
		if len(question.Options) == 0 || len(question.Options) > askMaxDigitOptions || isHeaderMissing {
			return false
		}
	}
	return true
}
