package main

// Réponse à un AskUserQuestion en attente : la suite de touches est jouée d'un coup dans le panneau de la session, puis le
// résultat écrit par Claude Code dans le transcript est comparé à ce qui était demandé.

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	askResultPoll = 250 * time.Millisecond
	askBodyMax    = 64 << 10
)

var (
	askSendKey     = sendKey
	askPasteText   = pasteToSession
	askKeyInterval = 120 * time.Millisecond
	askResultWait  = 5 * time.Second
	askSendLocks   sync.Map
)

type askOutcome struct {
	Recorded []askAnswer `json:"recorded"`
	Mismatch bool        `json:"mismatch"`
}

// pasteToSession colle un texte dans le panneau sans le valider : la touche qui suit appartient à la suite calculée.
func pasteToSession(sessionID, text string) error {
	if checkErr := checkSendText(text); checkErr != nil {
		return checkErr
	}
	pane, paneErr := paneFor(sessionID)
	if paneErr != nil {
		return paneErr
	}
	bufferName := "gld-ask-" + strconv.Itoa(os.Getpid()) + "-" + strconv.FormatUint(sendSeq.Add(1), 10)
	if _, loadErr := tmuxRun(text, "load-buffer", "-b", bufferName, "-"); loadErr != nil {
		return terr("srv.sendkeys.tmuxLoadBuffer", "W1", loadErr)
	}
	if _, pasteErr := tmuxRun("", "paste-buffer", "-p", "-d", "-b", bufferName, "-t", pane); pasteErr != nil {
		return terr("srv.sendkeys.tmuxPasteBuffer", "W1", pasteErr)
	}
	return nil
}

func isAskDialogOpen(sessionID string) bool {
	screen, screenErr := screenFn(sessionID)
	return screenErr == nil && screenAsks(screen)
}

// currentQuestion : la question du transcript, seulement si un dialogue est réellement ouvert dans le terminal.
func currentQuestion(dir, sessionID string) (question *pendingAsk, transcriptPath string) {
	transcriptPath, found := transcript(dir, sessionID)
	if !found {
		return nil, ""
	}
	question = pendingQuestion(transcriptPath)
	if question == nil || !isAskDialogOpen(sessionID) {
		return nil, transcriptPath
	}
	return question, transcriptPath
}

func playAnswer(sessionID string, steps []answerStep) error {
	for _, step := range steps {
		var stepErr error
		if step.Text != "" {
			stepErr = askPasteText(sessionID, step.Text)
		} else {
			stepErr = askSendKey(sessionID, step.Key)
		}
		if stepErr != nil {
			return stepErr
		}
		time.Sleep(askKeyInterval)
	}
	return nil
}

func askResultText(transcriptPath, toolUseID string) (resultText string, found bool) {
	for _, block := range askTranscriptBlocks(transcriptPath) {
		if block.Type == "tool_result" && block.ToolUseID == toolUseID {
			return flat(block.Content), true
		}
	}
	return "", false
}

func awaitAskResult(transcriptPath, toolUseID string, wait time.Duration) (resultText string, found bool) {
	deadline := time.Now().Add(wait)
	for {
		if resultText, found = askResultText(transcriptPath, toolUseID); found {
			return resultText, true
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return "", false
		}
		time.Sleep(min(askResultPoll, remaining))
	}
}

func expectedAskAnswer(question askQuestion, reply askReply) string {
	var parts []string
	for optionIndex, option := range question.Options {
		for _, selectedIndex := range reply.Selected {
			if selectedIndex == optionIndex {
				parts = append(parts, option.Label)
			}
		}
	}
	if reply.Other != "" {
		parts = append(parts, reply.Other)
	}
	return strings.Join(parts, ", ")
}

// askResultMatches cherche chaque paire attendue telle quelle dans le résultat : la découper sur les guillemets ou les
// virgules donnerait de faux écarts dès qu'un libellé en contient.
func askResultMatches(resultText string, questions []askQuestion, replies []askReply) bool {
	escapeQuotes := func(text string) string { return strings.ReplaceAll(text, `"`, `\"`) }
	for questionIndex, question := range questions {
		expectedAnswer := expectedAskAnswer(question, replies[questionIndex])
		rawPair := `"` + question.Question + `"="` + expectedAnswer + `"`
		escapedPair := `"` + escapeQuotes(question.Question) + `"="` + escapeQuotes(expectedAnswer) + `"`
		if !strings.Contains(resultText, rawPair) && !strings.Contains(resultText, escapedPair) {
			return false
		}
	}
	return true
}

func recordedAskAnswers(resultText string) []askAnswer {
	recorded := []askAnswer{}
	for _, pair := range askAnswerPair.FindAllStringSubmatch(resultText, -1) {
		recorded = append(recorded, askAnswer{Question: pair[1], Answer: pair[2]})
	}
	return recorded
}

// answerQuestion : statusCode vaut 0 quand la suite a été jouée ; sinon le statut HTTP du refus.
func answerQuestion(dir, sessionID, toolUseID string, replies []askReply) (outcome askOutcome, statusCode int, err error) {
	lockValue, _ := askSendLocks.LoadOrStore(sessionID, &sync.Mutex{})
	sessionLock := lockValue.(*sync.Mutex)
	if !sessionLock.TryLock() {
		return outcome, http.StatusConflict, terr("srv.askanswer.envoiEnCours")
	}
	defer sessionLock.Unlock()
	question, transcriptPath := currentQuestion(dir, sessionID)
	if question == nil || question.ToolUseID != toolUseID {
		return outcome, http.StatusConflict, terr("srv.askanswer.aucuneQuestion")
	}
	steps, keysErr := answerKeys(question.Questions, replies)
	if keysErr != nil {
		return outcome, http.StatusBadRequest, terr("srv.askanswer.reponseInvalide")
	}
	if playErr := playAnswer(sessionID, steps); playErr != nil {
		return outcome, http.StatusConflict, playErr
	}
	resultText, found := awaitAskResult(transcriptPath, toolUseID, askResultWait)
	outcome.Recorded = recordedAskAnswers(resultText)
	outcome.Mismatch = !found || !askResultMatches(resultText, question.Questions, replies)
	return outcome, 0, nil
}

func registerAskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/sessions/{id}/question", func(responseWriter http.ResponseWriter, request *http.Request) {
		sessionID, found := pathID(responseWriter, request, "id")
		if !found {
			return
		}
		question, _ := currentQuestion(request.URL.Query().Get("dir"), sessionID)
		writeJSON(responseWriter, 200, map[string]any{"question": question})
	})
	mux.HandleFunc("POST /v1/sessions/{id}/answers", func(responseWriter http.ResponseWriter, request *http.Request) {
		sessionID, found := pathID(responseWriter, request, "id")
		if !found {
			return
		}
		var body struct {
			ToolUseID string     `json:"toolUseId"`
			Answers   []askReply `json:"answers"`
		}
		if !decodeBody(responseWriter, request, &body, askBodyMax) {
			return
		}
		outcome, statusCode, err := answerQuestion(request.URL.Query().Get("dir"), sessionID, body.ToolUseID, body.Answers)
		journal("session-answer %s (%d réponses) : %v", sessionID, len(body.Answers), errOr(err)) // jamais le texte des réponses
		if err != nil {
			errorCode := "conflict"
			if statusCode == http.StatusBadRequest {
				errorCode = "bad_request"
			}
			writeErr(responseWriter, statusCode, errorCode, err.Error())
			return
		}
		markSent(sessionID)
		writeJSON(responseWriter, 201, outcome)
	})
}
