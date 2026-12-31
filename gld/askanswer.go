package main

// Réponse à un AskUserQuestion en attente : la suite de touches est jouée d'un coup dans le panneau de la session, puis les
// réponses que Claude Code a enregistrées (hook PostToolUse) sont comparées à ce qui était demandé.

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"slices"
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
	askSendKey     = sendKeyUnlocked
	askPasteText   = pasteToSession
	askKeyInterval = 120 * time.Millisecond
	askResultWait  = 5 * time.Second
	askGuardWait   = 1500 * time.Millisecond
	askSendsMu     sync.Mutex
	// askSendsInFlight : les sessions dont une réponse est en cours d'envoi ; l'entrée disparaît à la fin de l'envoi.
	askSendsInFlight = map[string]bool{}
)

type askOutcome struct {
	Recorded []askAnswer `json:"recorded"`
	Mismatch bool        `json:"mismatch"`
}

// pasteToSession colle un texte dans le panneau sans le valider : la touche qui suit appartient à la suite calculée.
// L'appelant tient lockSessionWrites.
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
	askNumberedLine = regexp.MustCompile(`^\s*([❯>›])?\s*([1-9])[.)]\s+(?:\[(.)\]\s+)?(\S.*?)\s*$`)
	askCursorLine   = regexp.MustCompile(`^\s*[❯>›]`)
	askQuoteBar     = regexp.MustCompile(`^\s*[│┃]\s?`)
)

type askListEntry struct {
	lineIndex int
	number    int
	text      string
	hasCursor bool
	isChecked bool
}

// askDialogState : où en est un onglet de question pendant l'envoi. cursorRow compte les lignes de la liste depuis 0 ;
// len(options)+1 désigne la ligne « Next »/« Submit » placée sous la liste d'une question à cases.
type askDialogState struct {
	cursorRow int
	checked   []bool
	typedText string
}

// askOpeningState : l'onglet tel que la CLI l'ouvre, seul état d'où la suite de touches calculée est juste.
func askOpeningState(question askQuestion) askDialogState {
	return askDialogState{checked: make([]bool, len(question.Options)+1)}
}

// after : l'état attendu une fois l'étape jouée (testdata/ask/README.md).
func (state askDialogState) after(question askQuestion, step answerStep) askDialogState {
	next := askDialogState{cursorRow: state.cursorRow, checked: slices.Clone(state.checked), typedText: state.typedText}
	freeRow := len(question.Options)
	switch {
	case step.Text != "":
		next.typedText = step.Text
		next.checked[freeRow] = question.MultiSelect
	case step.Key == "Down":
		next.cursorRow++
	case question.MultiSelect && len(step.Key) == 1 && step.Key[0] >= '1' && step.Key[0] <= '9':
		optionIndex := int(step.Key[0] - '1')
		next.checked[optionIndex] = !next.checked[optionIndex]
	}
	return next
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
			lineIndex: lineIndex, number: int(numbered[2][0] - '0'), text: collapseSpaces(numbered[4]), hasCursor: numbered[1] != "",
			isChecked: strings.TrimSpace(numbered[3]) != "",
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

// isCursorOnRow : le curseur est sur la ligne attendue de la liste et nulle part ailleurs ; au-delà de la liste, il est
// sur une ligne placée dessous (« Next », « Submit »).
func isCursorOnRow(blockLines []string, choiceList []askListEntry, cursorRow int) bool {
	for rowIndex, entry := range choiceList {
		if entry.hasCursor != (rowIndex == cursorRow) {
			return false
		}
	}
	if cursorRow < len(choiceList) {
		return true
	}
	for _, line := range blockLines[choiceList[len(choiceList)-1].lineIndex+1:] {
		if askCursorLine.MatchString(line) {
			return true
		}
	}
	return false
}

func hasCheckedRows(choiceList []askListEntry, checked []bool) bool {
	for rowIndex, entry := range choiceList {
		if entry.isChecked != (rowIndex < len(checked) && checked[rowIndex]) {
			return false
		}
	}
	return true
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

// isFreeAnswerRow : la dernière ligne porte son libellé d'origine tant que rien n'est collé, puis le début du texte collé.
func isFreeAnswerRow(rowText, typedText string) bool {
	if typedText == "" {
		return rowText == askFreeLabel
	}
	return rowText != "" && strings.HasPrefix(collapseSpaces(typedText), rowText)
}

// withoutQuoteBar : la CLI affiche une question repliée sur plusieurs lignes derrière une barre « │ ».
func withoutQuoteBar(lines []string) []string {
	unbarredLines := make([]string, len(lines))
	for lineIndex, line := range lines {
		unbarredLines[lineIndex] = askQuoteBar.ReplaceAllString(line, "")
	}
	return unbarredLines
}

// screenShowsQuestion : le dialogue actif est bien cette question, dans l'état attendu. Les touches partent à l'aveugle :
// sans ce lien, un chiffre pourrait valider un autre dialogue (demande d'autorisation d'un sous-agent), décocher une case
// déjà cochée ou valider la ligne sous un curseur déplacé. Sont exigés : l'en-tête « Ask », le texte de la question juste
// au-dessus de la liste, les options dans l'ordre, la ligne de réponse libre, les cases cochées et la place du curseur.
func screenShowsQuestion(screen string, question askQuestion, state askDialogState) bool {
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
	if !isFreeAnswerRow(choiceList[optionCount].text, state.typedText) {
		return false
	}
	textAboveList := collapseSpaces(strings.Join(withoutQuoteBar(blockLines[:choiceList[0].lineIndex]), " "))
	return strings.HasSuffix(textAboveList, questionText) && hasCheckedRows(choiceList, state.checked) &&
		isCursorOnRow(blockLines, choiceList, state.cursorRow)
}

func isTabLineOf(line string, questions []askQuestion) bool {
	if len(questions) == 1 {
		header := collapseSpaces(questions[0].Header)
		return header != "" && line == askHeaderWord+" · "+header
	}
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

// currentQuestion : la question donnée par le hook, seulement si son dialogue est réellement ouvert dans le terminal.
func currentQuestion(sessionID string) *pendingAsk {
	question := pendingQuestion(sessionID)
	if question == nil {
		return nil
	}
	screen, screenErr := screenFn(sessionID)
	if screenErr != nil || !screenAsks(screen) || !screenShowsQuestion(screen, question.Questions[0], askOpeningState(question.Questions[0])) {
		return nil
	}
	return question
}

// askAttempt : un envoi en cours ; isExpectedDialogShown est revérifié avant chaque étape.
type askAttempt struct {
	sessionID string
	question  *pendingAsk
}

func (attempt askAttempt) isExpectedDialogShown(groupIndex int, state askDialogState) bool {
	pending := pendingQuestion(attempt.sessionID)
	if pending == nil || pending.ToolUseID != attempt.question.ToolUseID {
		return false
	}
	screen, screenErr := screenFn(attempt.sessionID)
	if screenErr != nil {
		return false
	}
	isQuestionTab := groupIndex < len(attempt.question.Questions)
	if isQuestionTab {
		return screenShowsQuestion(screen, attempt.question.Questions[groupIndex], state)
	}
	return screenShowsSubmitTab(screen, attempt.question.Questions)
}

// awaitExpectedDialog laisse à la TUI le temps d'afficher l'onglet suivant avant de conclure que le dialogue a changé.
func (attempt askAttempt) awaitExpectedDialog(groupIndex int, state askDialogState) bool {
	deadline := time.Now().Add(askGuardWait)
	for {
		if attempt.isExpectedDialogShown(groupIndex, state) {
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
		var question askQuestion // l'onglet final n'a pas de question : son état n'est pas lu
		if groupIndex < len(attempt.question.Questions) {
			question = attempt.question.Questions[groupIndex]
		}
		state := askOpeningState(question)
		for _, step := range steps {
			if !attempt.awaitExpectedDialog(groupIndex, state) {
				return terr("srv.askanswer.interrompu")
			}
			var stepErr error
			if step.Text != "" {
				stepErr = askPasteText(attempt.sessionID, step.Text)
			} else {
				stepErr = askSendKey(attempt.sessionID, step.Key)
			}
			if stepErr != nil {
				return stepErr
			}
			state = state.after(question, step)
			time.Sleep(askKeyInterval)
		}
	}
	return nil
}

func awaitAskAnswers(sessionID, toolUseID string, wait time.Duration) (answers map[string]string, found bool) {
	deadline := time.Now().Add(wait)
	for {
		if answers, found = askAnswersFromEvents(readStateEvents(), sessionID, toolUseID); found {
			return answers, true
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, false
		}
		time.Sleep(min(askResultPoll, remaining))
	}
}

func expectedAskAnswer(question askQuestion, reply askReply) string {
	var parts []string
	for optionIndex, option := range question.Options {
		if slices.Contains(reply.Selected, optionIndex) {
			parts = append(parts, recordedAskValue(question, option.Label))
		}
	}
	if reply.Other != "" {
		parts = append(parts, recordedAskValue(question, reply.Other))
	}
	return strings.Join(parts, askAnswerSeparator)
}

// recordedAskValue : dans une question à cases, Claude Code écrit en chaîne JSON une valeur à virgule ou guillemet.
func recordedAskValue(question askQuestion, value string) string {
	if !question.MultiSelect || !strings.ContainsAny(value, `,"`) {
		return value
	}
	var encoded strings.Builder
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value) // une chaîne s'encode toujours
	return strings.TrimSuffix(encoded.String(), "\n")
}

// askOutcomeOf compare, question par question, ce que Claude Code a enregistré à ce qui était demandé.
func askOutcomeOf(questions []askQuestion, replies []askReply, answers map[string]string, found bool) askOutcome {
	outcome := askOutcome{Recorded: []askAnswer{}, Mismatch: !found}
	for questionIndex, question := range questions {
		recordedAnswer, isRecorded := answers[question.Question]
		if isRecorded {
			outcome.Recorded = append(outcome.Recorded, askAnswer{Question: question.Question, Answer: recordedAnswer})
		}
		if recordedAnswer != expectedAskAnswer(question, replies[questionIndex]) { // question laissée vide : rien d'enregistré
			outcome.Mismatch = true
		}
	}
	return outcome
}

func beginAskSend(sessionID string) bool {
	askSendsMu.Lock()
	defer askSendsMu.Unlock()
	if askSendsInFlight[sessionID] {
		return false
	}
	askSendsInFlight[sessionID] = true
	return true
}

func endAskSend(sessionID string) {
	askSendsMu.Lock()
	defer askSendsMu.Unlock()
	delete(askSendsInFlight, sessionID)
}

// answerQuestion : statusCode vaut 0 quand la suite a été jouée ; sinon le statut HTTP du refus.
func answerQuestion(sessionID, toolUseID string, replies []askReply) (outcome askOutcome, statusCode int, err error) {
	if !beginAskSend(sessionID) {
		return outcome, http.StatusConflict, terr("srv.askanswer.envoiEnCours")
	}
	defer endAskSend(sessionID)
	question := currentQuestion(sessionID)
	if question == nil || question.ToolUseID != toolUseID {
		return outcome, http.StatusConflict, terr("srv.askanswer.aucuneQuestion")
	}
	stepGroups, keysErr := answerStepGroups(question.Questions, replies)
	if keysErr != nil {
		return outcome, http.StatusBadRequest, terr("srv.askanswer.reponseInvalide")
	}
	attempt := askAttempt{sessionID: sessionID, question: question}
	unlockWrites := lockSessionWrites(sessionID)
	playErr := attempt.play(stepGroups)
	unlockWrites()
	if playErr != nil {
		return outcome, http.StatusConflict, playErr
	}
	answers, found := awaitAskAnswers(sessionID, toolUseID, askResultWait)
	return askOutcomeOf(question.Questions, replies, answers, found), 0, nil
}

func registerAskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/sessions/{id}/question", func(responseWriter http.ResponseWriter, request *http.Request) {
		sessionID, found := pathID(responseWriter, request, "id")
		if !found {
			return
		}
		writeJSON(responseWriter, 200, map[string]any{"question": currentQuestion(sessionID)})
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
		outcome, statusCode, err := answerQuestion(sessionID, body.ToolUseID, body.Answers)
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
