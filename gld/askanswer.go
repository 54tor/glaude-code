package main

// Réponse à un AskUserQuestion en attente : la suite de touches est jouée d'un coup dans le panneau de la session, puis le
// résultat écrit par Claude Code dans le transcript est comparé à ce qui était demandé.

import (
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	askResultPoll = 250 * time.Millisecond
	askGuardPoll  = 100 * time.Millisecond
	askBodyMax    = 64 << 10
)

var (
	askSendKey     = sendKey
	askPasteText   = pasteToSession
	askKeyInterval = 120 * time.Millisecond
	askResultWait  = 5 * time.Second
	askGuardWait   = 1500 * time.Millisecond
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

func collapseSpaces(text string) string { return strings.Join(strings.Fields(text), " ") }

const (
	askSubmitLabel = "Submit answers"
	askCancelLabel = "Cancel"
	askSubmitTab   = "Submit"
	askHeaderWord  = "Ask"
	askFreeLabel   = "Type something else"
)

var (
	askDialogRule   = regexp.MustCompile(`^\s*[─━]{8,}\s*$`)
	askNumberedLine = regexp.MustCompile(`^\s*([❯>›])?\s*([1-9])[.)]\s+(?:\[.\]\s+)?(\S.*?)\s*$`)
	askCursorLine   = regexp.MustCompile(`^\s*[❯>›]`)
)

type askListEntry struct {
	lineIndex int
	number    int
	text      string
	hasCursor bool
}

// askDialogBlock : les lignes sous le dernier filet horizontal, là où la CLI dessine le dialogue actif. La capture contient
// aussi l'historique : chercher plus haut ferait prendre une ancienne question pour le dialogue en cours.
func askDialogBlock(screen string) (blockLines []string, found bool) {
	lines := strings.Split(screen, "\n")
	for lineIndex := len(lines) - 1; lineIndex >= 0; lineIndex-- {
		if askDialogRule.MatchString(lines[lineIndex]) {
			return lines[lineIndex+1:], true
		}
	}
	return nil, false
}

// lastNumberedList : la dernière liste numérotée 1..K du bloc, celle qui reçoit les touches. Un dialogue peut afficher du
// contenu arbitraire (commande, fichier) au-dessus de ses choix : une liste imitée plus haut ne compte pas.
func lastNumberedList(blockLines []string) []askListEntry {
	var numberedEntries []askListEntry
	for lineIndex, line := range blockLines {
		numbered := askNumberedLine.FindStringSubmatch(line)
		if numbered == nil {
			continue
		}
		numberedEntries = append(numberedEntries, askListEntry{
			lineIndex: lineIndex, number: int(numbered[2][0] - '0'), text: collapseSpaces(numbered[3]), hasCursor: numbered[1] != "",
		})
	}
	if len(numberedEntries) == 0 {
		return nil
	}
	expectedNumber := numberedEntries[len(numberedEntries)-1].number
	firstEntryIndex := len(numberedEntries)
	for firstEntryIndex > 0 && expectedNumber > 0 && numberedEntries[firstEntryIndex-1].number == expectedNumber {
		firstEntryIndex--
		expectedNumber--
	}
	startsAtOne := expectedNumber == 0
	if !startsAtOne {
		return nil
	}
	return numberedEntries[firstEntryIndex:]
}

func hasCursorFrom(blockLines []string, firstLineIndex int) bool {
	for _, line := range blockLines[firstLineIndex:] {
		if askCursorLine.MatchString(line) {
			return true
		}
	}
	return false
}

func startsWithAskHeader(blockLines []string) bool {
	for _, line := range blockLines {
		if trimmedLine := strings.TrimSpace(line); trimmedLine != "" {
			return strings.HasPrefix(trimmedLine, askHeaderWord+" ")
		}
	}
	return false
}

// isOptionShown : la ligne numérotée porte le début du libellé, et sa suite éventuelle (libellé replié) est bien la sienne.
func isOptionShown(blockLines []string, entry askListEntry, nextEntryLine int, label string) bool {
	expectedLabel := collapseSpaces(label)
	shownWithFollowingLines := collapseSpaces(entry.text + " " + strings.Join(blockLines[entry.lineIndex+1:nextEntryLine], " "))
	return entry.text != "" && strings.HasPrefix(expectedLabel, entry.text) && strings.HasPrefix(shownWithFollowingLines, expectedLabel)
}

// isFreeAnswerRow : la dernière ligne est celle de la réponse libre, vide, ou porte le début du texte que gld vient d'y coller.
func isFreeAnswerRow(rowText, typedText string) bool {
	hasTypedText := typedText != "" && rowText != "" && strings.HasPrefix(collapseSpaces(typedText), rowText)
	return rowText == askFreeLabel || hasTypedText
}

// screenShowsQuestion : le dialogue actif est bien cette question. Les touches partent à l'aveugle : sans ce lien, un
// chiffre pourrait valider un autre dialogue (demande d'autorisation d'un sous-agent). Sont exigés : l'en-tête « Ask », le
// texte de la question juste au-dessus de la liste, les options dans l'ordre, la ligne de réponse libre et le curseur.
func screenShowsQuestion(screen string, question askQuestion, typedText string) bool {
	blockLines, found := askDialogBlock(screen)
	questionText := collapseSpaces(question.Question)
	choiceList := lastNumberedList(blockLines)
	optionCount := len(question.Options)
	hasOptionsPlusFreeAnswer := len(choiceList) == optionCount+1
	if !found || questionText == "" || !hasOptionsPlusFreeAnswer || !startsWithAskHeader(blockLines) {
		return false
	}
	for optionIndex, option := range question.Options {
		if !isOptionShown(blockLines, choiceList[optionIndex], choiceList[optionIndex+1].lineIndex, option.Label) {
			return false
		}
	}
	if !isFreeAnswerRow(choiceList[optionCount].text, typedText) {
		return false
	}
	firstListLine := choiceList[0].lineIndex
	textAboveList := collapseSpaces(strings.Join(blockLines[:firstListLine], " "))
	return strings.HasSuffix(textAboveList, questionText) && hasCursorFrom(blockLines, firstListLine)
}

func isTabLineOf(line string, questions []askQuestion) bool {
	searchFrom := 0
	for _, question := range questions {
		header := collapseSpaces(question.Header)
		headerOffset := strings.Index(line[searchFrom:], header)
		if header == "" || headerOffset < 0 {
			return false
		}
		searchFrom += headerOffset + len(header)
	}
	return strings.Contains(line[searchFrom:], askSubmitTab)
}

// screenShowsSubmitTab : l'onglet final, soit exactement « 1. Submit answers » sous le curseur et « 2. Cancel », sous une
// ligne d'onglets qui porte tous les en-têtes dans l'ordre.
func screenShowsSubmitTab(screen string, questions []askQuestion) bool {
	blockLines, found := askDialogBlock(screen)
	choiceList := lastNumberedList(blockLines)
	if !found || len(choiceList) != 2 {
		return false
	}
	submitEntry, cancelEntry := choiceList[0], choiceList[1]
	isSubmitUnderCursor := submitEntry.text == askSubmitLabel && submitEntry.hasCursor
	isCancelSecond := cancelEntry.text == askCancelLabel && !cancelEntry.hasCursor
	if !isSubmitUnderCursor || !isCancelSecond {
		return false
	}
	for _, line := range blockLines[:submitEntry.lineIndex] {
		if isTabLineOf(collapseSpaces(line), questions) {
			return true
		}
	}
	return false
}

// currentQuestion : la question du transcript, seulement si son dialogue est réellement ouvert dans le terminal.
func currentQuestion(dir, sessionID string) (question *pendingAsk, transcriptPath string) {
	transcriptPath, found := transcript(dir, sessionID)
	if !found {
		return nil, ""
	}
	question = pendingQuestion(transcriptPath)
	if question == nil {
		return nil, transcriptPath
	}
	screen, screenErr := screenFn(sessionID)
	if screenErr != nil || !screenAsks(screen) || !screenShowsQuestion(screen, question.Questions[0], "") {
		return nil, transcriptPath
	}
	return question, transcriptPath
}

// askAttempt : un envoi en cours ; isExpectedDialogShown est revérifié avant chaque étape.
type askAttempt struct {
	sessionID      string
	transcriptPath string
	question       *pendingAsk
}

func (attempt askAttempt) isExpectedDialogShown(groupIndex int, typedText string) bool {
	pending := pendingQuestion(attempt.transcriptPath)
	if pending == nil || pending.ToolUseID != attempt.question.ToolUseID {
		return false
	}
	screen, screenErr := screenFn(attempt.sessionID)
	if screenErr != nil {
		return false
	}
	isQuestionTab := groupIndex < len(attempt.question.Questions)
	if isQuestionTab {
		return screenShowsQuestion(screen, attempt.question.Questions[groupIndex], typedText)
	}
	return screenShowsSubmitTab(screen, attempt.question.Questions)
}

// awaitExpectedDialog laisse à la TUI le temps d'afficher l'onglet suivant avant de conclure que le dialogue a changé.
func (attempt askAttempt) awaitExpectedDialog(groupIndex int, typedText string) bool {
	deadline := time.Now().Add(askGuardWait)
	for {
		if attempt.isExpectedDialogShown(groupIndex, typedText) {
			return true
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false
		}
		time.Sleep(min(askGuardPoll, remaining))
	}
}

func (attempt askAttempt) play(stepGroups [][]answerStep) error {
	for groupIndex, steps := range stepGroups {
		typedText := "" // réponse libre déjà collée dans cet onglet : sa ligne ne porte plus le libellé d'origine
		for _, step := range steps {
			if !attempt.awaitExpectedDialog(groupIndex, typedText) {
				return terr("srv.askanswer.interrompu")
			}
			var stepErr error
			if step.Text != "" {
				stepErr = askPasteText(attempt.sessionID, step.Text)
				typedText = step.Text
			} else {
				stepErr = askSendKey(attempt.sessionID, step.Key)
			}
			if stepErr != nil {
				return stepErr
			}
			time.Sleep(askKeyInterval)
		}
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
	stepGroups, keysErr := answerStepGroups(question.Questions, replies)
	if keysErr != nil {
		return outcome, http.StatusBadRequest, terr("srv.askanswer.reponseInvalide")
	}
	attempt := askAttempt{sessionID: sessionID, transcriptPath: transcriptPath, question: question}
	if playErr := attempt.play(stepGroups); playErr != nil {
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
