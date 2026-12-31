package main

import (
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	askRuleLine         = "────────────────────────────────────────"
	askPermissionScreen = "● Je lance la commande.\n" + askRuleLine + "\n  Bash command\n  rm -rf build\n  Do you want to proceed?\n  ❯ 1. Yes\n    2. No\n  Esc to cancel\n"
	askIdleScreen       = "● Vert.\n" + askRuleLine + "\n❯ \n" + askRuleLine + "\n  ⏵⏵ auto mode on (shift+tab to cycle)\n"
)

// askSimulatedDialog : ce que la CLI affiche après une suite de touches, d'après les écrans relevés dans
// testdata/ask/screens (curseur, cases cochées, texte collé, passage à l'onglet suivant).
type askSimulatedDialog struct {
	tabIndex  int
	cursorRow int
	checked   map[int]bool
	typedText string
}

func (dialog *askSimulatedDialog) openTab(tabIndex int) {
	*dialog = askSimulatedDialog{tabIndex: tabIndex, checked: map[int]bool{}}
}

func (dialog *askSimulatedDialog) receive(questions []askQuestion, step answerStep) {
	if dialog.tabIndex >= len(questions) {
		return
	}
	question := questions[dialog.tabIndex]
	freeRow := len(question.Options)
	lastRow := freeRow
	if question.MultiSelect {
		lastRow = freeRow + 1
	}
	digit, digitErr := strconv.Atoi(step.Key)
	switch {
	case step.Text != "" && dialog.cursorRow == freeRow:
		dialog.typedText = step.Text
		dialog.checked[freeRow] = question.MultiSelect
	case digitErr == nil && question.MultiSelect:
		dialog.checked[digit-1] = !dialog.checked[digit-1]
	case digitErr == nil:
		dialog.openTab(dialog.tabIndex + 1)
	case step.Key == "Down":
		dialog.cursorRow = min(dialog.cursorRow+1, lastRow)
	case step.Key == "Enter" && dialog.cursorRow == lastRow && (question.MultiSelect || dialog.typedText != ""):
		dialog.openTab(dialog.tabIndex + 1)
	}
}

func askCursorMark(hasCursor bool) string {
	if hasCursor {
		return "❯ "
	}
	return "  "
}

func (dialog askSimulatedDialog) screen(questions []askQuestion) string {
	var screen strings.Builder
	screen.WriteString("● Un message de Claude plus haut.\n" + askRuleLine + "\n  Ask")
	for _, question := range questions {
		screen.WriteString("  " + question.Header)
	}
	screen.WriteString("  Submit\n")
	if dialog.tabIndex >= len(questions) {
		screen.WriteString("  ❯ 1. Submit answers\n    2. Cancel\n  ↑/↓ to navigate · enter to select · esc to cancel\n")
		return screen.String()
	}
	question := questions[dialog.tabIndex]
	box := func(rowIndex int) string {
		if !question.MultiSelect {
			return ""
		}
		if dialog.checked[rowIndex] {
			return "[✔] "
		}
		return "[ ] "
	}
	screen.WriteString("  " + question.Question + "\n")
	for optionIndex, option := range question.Options {
		screen.WriteString("  " + askCursorMark(dialog.cursorRow == optionIndex) + strconv.Itoa(optionIndex+1) + ". " + box(optionIndex) + option.Label + "\n       " + option.Description + "\n")
	}
	freeRow := len(question.Options)
	freeText := askFreeLabel
	if dialog.typedText != "" {
		freeText = dialog.typedText
	}
	screen.WriteString("  " + askCursorMark(dialog.cursorRow == freeRow) + strconv.Itoa(freeRow+1) + ". " + box(freeRow) + freeText + "\n")
	if question.MultiSelect {
		screen.WriteString("  " + askCursorMark(dialog.cursorRow == freeRow+1) + "   Next\n")
	}
	screen.WriteString("  ↑/↓ to navigate · enter to select · esc to cancel\n")
	return screen.String()
}

// askTabScreen : l'écran du dialogue à l'ouverture de l'onglet tabIndex ; l'indice len(questions) désigne l'onglet final.
func askTabScreen(questions []askQuestion, tabIndex int) string {
	return askSimulatedDialog{tabIndex: tabIndex}.screen(questions)
}

type askHarness struct {
	handler        http.Handler
	mutex          sync.Mutex
	sentSteps      []answerStep
	afterLastStep  func()
	expectedSteps  int
	screenOverride string
	afterEachStep  func(sentCount int)
	questions      []askQuestion
}

// planReplies : refuse tôt un jeu de réponses que la route rejetterait.
func (harness *askHarness) planReplies(t *testing.T, replies []askReply) {
	t.Helper()
	if _, err := answerStepGroups(harness.questions, replies); err != nil {
		t.Fatal(err)
	}
}

func (harness *askHarness) currentScreen() string {
	harness.mutex.Lock()
	defer harness.mutex.Unlock()
	if harness.screenOverride != "" {
		return harness.screenOverride
	}
	dialog := askSimulatedDialog{checked: map[int]bool{}}
	for _, step := range harness.sentSteps {
		dialog.receive(harness.questions, step)
	}
	return dialog.screen(harness.questions)
}

func (harness *askHarness) setScreen(screen string) {
	harness.mutex.Lock()
	harness.screenOverride = screen
	harness.mutex.Unlock()
}

func (harness *askHarness) record(step answerStep) {
	harness.mutex.Lock()
	harness.sentSteps = append(harness.sentSteps, step)
	sentCount := len(harness.sentSteps)
	isLastStep := sentCount == harness.expectedSteps
	harness.mutex.Unlock()
	if harness.afterEachStep != nil {
		harness.afterEachStep(sentCount)
	}
	if isLastStep && harness.afterLastStep != nil {
		harness.afterLastStep()
	}
}

// appendEvent : ce que le hook de Claude Code aurait écrit dans le journal de gld pour la session du test.
func (harness *askHarness) appendEvent(t *testing.T, event stateEvent) {
	t.Helper()
	event.Session = id1
	line, _ := json.Marshal(event)
	file, err := os.OpenFile(eventsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	file.Write(append(line, '\n'))
}

// newAskHarness : une session dont le hook a annoncé la question de la fixture, avec son dialogue à l'écran.
func newAskHarness(t *testing.T, fixtureName string) *askHarness {
	t.Helper()
	handler, _, _ := web(t)
	harness := &askHarness{handler: handler, questions: askFixtureQuestions(t, fixtureName)}
	eventsMu.Lock()
	eventsCache.size, eventsCache.all = -1, nil
	eventsMu.Unlock()
	harness.appendEvent(t, askedEvent(askTestToolUse, harness.questions))
	previousScreen, previousKey, previousPaste := screenFn, askSendKey, askPasteText
	previousInterval, previousWait, previousGuardWait := askKeyInterval, askResultWait, askGuardWait
	t.Cleanup(func() {
		screenFn, askSendKey, askPasteText = previousScreen, previousKey, previousPaste
		askKeyInterval, askResultWait, askGuardWait = previousInterval, previousWait, previousGuardWait
	})
	screenFn = func(string) (string, error) { return harness.currentScreen(), nil }
	askSendKey = func(_, key string) error { harness.record(answerStep{Key: key}); return nil }
	askPasteText = func(_, text string) error { harness.record(answerStep{Text: text}); return nil }
	askKeyInterval, askResultWait, askGuardWait = 0, 150*time.Millisecond, 60*time.Millisecond
	return harness
}

func askAnswersPath() string { return "/v1/sessions/" + id1 + "/answers" }

func TestQuestionRouteReturnsPendingQuestion(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	_, response, raw := call(t, harness.handler, "GET", "/v1/sessions/"+id1+"/question", "")
	question, isObject := response["question"].(map[string]any)
	if !isObject || question["toolUseId"] != "toolu_question" {
		t.Fatalf("question attendue, réponse : %s", raw)
	}
}

func TestQuestionRouteNullWithoutDialog(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	harness.setScreen(askIdleScreen)
	statusCode, response, raw := call(t, harness.handler, "GET", "/v1/sessions/"+id1+"/question", "")
	if question, isPresent := response["question"]; statusCode != 200 || !isPresent || question != nil {
		t.Fatalf("question nulle attendue, réponse %d : %s", statusCode, raw)
	}
}

func TestAnswersRejectStaleToolUse(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_autre","answers":[{"selected":[1]}]}`, 409)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées malgré le refus : %v", harness.sentSteps)
	}
}

func TestAnswersRejectWhenNoDialogIsOpen(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	harness.setScreen(askIdleScreen)
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[1]}]}`, 409)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées sans dialogue : %v", harness.sentSteps)
	}
}

func TestAnswersRejectInvalidReply(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[7]}]}`, 400)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées pour une réponse invalide : %v", harness.sentSteps)
	}
}

func TestAnswersPlaySequenceInOrder(t *testing.T) {
	harness := newAskHarness(t, "tabs.jsonl")
	recordedAnswers := map[string]string{"Quelle taille ?": "Grand", "Quels jours ?": "Lundi, Jeudi", "Quel animal ?": "Un lama, pas un chat"}
	valeurAttendue := append(keySteps("2", "1", "3", "Down", "Down", "Down", "Down", "Enter", "Down", "Down"),
		answerStep{Text: "Un lama, pas un chat"}, answerStep{Key: "Enter"}, answerStep{Key: "1"})
	harness.expectedSteps = len(valeurAttendue)
	harness.afterLastStep = func() { harness.appendEvent(t, answeredEvent(askTestToolUse, recordedAnswers)) }
	body := `{"toolUseId":"toolu_question","answers":[{"selected":[1]},{"selected":[0,2]},{"selected":[],"other":"Un lama, pas un chat"}]}`
	harness.planReplies(t, []askReply{{Selected: []int{1}}, {Selected: []int{0, 2}}, {Other: "Un lama, pas un chat"}})
	response := status(t, harness.handler, "POST", askAnswersPath(), body, 201)
	if !reflect.DeepEqual(harness.sentSteps, valeurAttendue) {
		t.Fatalf("étapes jouées %v, attendues %v", harness.sentSteps, valeurAttendue)
	}
	if response["mismatch"] != false {
		t.Fatalf("écart signalé à tort : %v", response)
	}
	if recorded, _ := response["recorded"].([]any); len(recorded) != 3 {
		t.Fatalf("trois réponses enregistrées attendues : %v", response)
	}
}

func TestAnswersMismatch(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	harness.expectedSteps = 1
	harness.afterLastStep = func() {
		harness.appendEvent(t, answeredEvent(askTestToolUse, map[string]string{"Quelle couleur ?": "Vert"}))
	}
	response := status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[0]}]}`, 201)
	recorded, _ := response["recorded"].([]any)
	if response["mismatch"] != true || len(recorded) != 1 {
		t.Fatalf("écart attendu avec la réponse enregistrée : %v", response)
	}
}

func TestAnswersTimeoutIsMismatch(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	response := status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[1]}]}`, 201)
	if recorded, _ := response["recorded"].([]any); response["mismatch"] != true || len(recorded) != 0 {
		t.Fatalf("écart sans réponse enregistrée attendu : %v", response)
	}
}

func TestAnswersRejectConcurrentSend(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	firstSendStarted, releaseFirstSend := make(chan struct{}), make(chan struct{})
	askSendKey = func(string, string) error { close(firstSendStarted); <-releaseFirstSend; return nil }
	body := `{"toolUseId":"toolu_question","answers":[{"selected":[1]}]}`
	firstDone := make(chan int)
	go func() {
		statusCode, _, _ := call(t, harness.handler, "POST", askAnswersPath(), body)
		firstDone <- statusCode
	}()
	<-firstSendStarted
	status(t, harness.handler, "POST", askAnswersPath(), body, 409)
	close(releaseFirstSend)
	if statusCode := <-firstDone; statusCode != 201 {
		t.Fatalf("premier envoi : statut %d", statusCode)
	}
}

func TestAskOutcomeComparesEachQuestion(t *testing.T) {
	questions := []askQuestion{
		{Question: `Quel "mode" ?`, Options: optionsNamed(`a=b`, `"cité"`)},
		{Question: "Quels jours ?", MultiSelect: true, Options: optionsNamed("Lundi, tôt", "Mardi", "Jeudi")},
	}
	replies := []askReply{{Selected: []int{1}}, {Selected: []int{2, 0}, Other: "x=y"}}
	matchingAnswers := map[string]string{`Quel "mode" ?`: `"cité"`, "Quels jours ?": `"Lundi, tôt", Jeudi, x=y`}
	if outcome := askOutcomeOf(questions, replies, matchingAnswers, true); outcome.Mismatch || len(outcome.Recorded) != 2 {
		t.Errorf("écart signalé à tort : %+v", outcome)
	}
	otherDay := map[string]string{`Quel "mode" ?`: `"cité"`, "Quels jours ?": "Mardi"}
	if outcome := askOutcomeOf(questions, replies, otherDay, true); !outcome.Mismatch {
		t.Error("réponse différente non détectée")
	}
	missingQuestion := map[string]string{`Quel "mode" ?`: `"cité"`}
	if outcome := askOutcomeOf(questions, replies, missingQuestion, true); !outcome.Mismatch || len(outcome.Recorded) != 1 {
		t.Errorf("question sans réponse enregistrée non détectée : %+v", outcome)
	}
	if outcome := askOutcomeOf(questions, replies, nil, false); !outcome.Mismatch || len(outcome.Recorded) != 0 {
		t.Errorf("absence d'enregistrement non signalée : %+v", outcome)
	}
}

func TestAskRoutesRefuseGuest(t *testing.T) {
	for _, pattern := range []string{"GET /v1/sessions/{id}/question", "POST /v1/sessions/{id}/answers"} {
		if guestRoutes[pattern] {
			t.Errorf("%s est ouverte aux invités", pattern)
		}
		if routeRights[pattern] != RightExec {
			t.Errorf("%s n'exige pas le droit exec", pattern)
		}
	}
}

func TestQuestionRouteNullWhenScreenShowsAnotherDialog(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	harness.setScreen(askPermissionScreen)
	_, response, raw := call(t, harness.handler, "GET", "/v1/sessions/"+id1+"/question", "")
	if question, isPresent := response["question"]; !isPresent || question != nil {
		t.Fatalf("question rendue alors que l'écran montre un autre dialogue : %s", raw)
	}
}

func TestAnswersSendNothingWhenScreenShowsAnotherDialog(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	harness.setScreen(askPermissionScreen)
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[0]}]}`, 409)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées dans un autre dialogue : %v", harness.sentSteps)
	}
}

func TestAnswersAbortWhenDialogChangesMidSequence(t *testing.T) {
	harness := newAskHarness(t, "tabs.jsonl")
	const stepsBeforeChange = 3
	harness.afterEachStep = func(sentCount int) {
		if sentCount == stepsBeforeChange {
			harness.setScreen(askPermissionScreen)
		}
	}
	harness.planReplies(t, []askReply{{Selected: []int{1}}, {Selected: []int{0, 2}}, {Selected: []int{0}}})
	body := `{"toolUseId":"toolu_question","answers":[{"selected":[1]},{"selected":[0,2]},{"selected":[0]}]}`
	status(t, harness.handler, "POST", askAnswersPath(), body, 409)
	if len(harness.sentSteps) != stepsBeforeChange {
		t.Fatalf("%d étapes jouées après le changement de dialogue, attendu %d : %v", len(harness.sentSteps), stepsBeforeChange, harness.sentSteps)
	}
}

func TestAnswersAbortWhenResultAppearsMidSequence(t *testing.T) {
	harness := newAskHarness(t, "tabs.jsonl")
	harness.afterEachStep = func(sentCount int) {
		if sentCount == 1 {
			harness.appendEvent(t, answeredEvent(askTestToolUse, map[string]string{"Quelle taille ?": "Grand"}))
		}
	}
	harness.planReplies(t, []askReply{{Selected: []int{1}}, {Selected: []int{0, 2}}, {Selected: []int{0}}})
	body := `{"toolUseId":"toolu_question","answers":[{"selected":[1]},{"selected":[0,2]},{"selected":[0]}]}`
	status(t, harness.handler, "POST", askAnswersPath(), body, 409)
	if len(harness.sentSteps) != 1 {
		t.Fatalf("touches envoyées après la fermeture de la question : %v", harness.sentSteps)
	}
}

func TestScreenShowsQuestionAcrossWrappedLines(t *testing.T) {
	question := askQuestion{Question: "Quelle option retenir pour la suite du chantier en cours ?", Header: "Suite", Options: optionsNamed("Garder le plan actuel tel quel", "B")}
	wrappedScreen := askRuleLine + "\n  Ask · Suite\n  Quelle option retenir pour la suite\n  du chantier en cours ?\n  ❯ 1. Garder le plan actuel\n       tel quel\n    2. B\n    3. Type something else\n"
	if !screenShowsQuestion(wrappedScreen, question, askOpeningState(question)) {
		t.Error("question repliée sur deux lignes non reconnue")
	}
}

func TestScreenShowsQuestionIgnoresScrollbackAboveAnotherDialog(t *testing.T) {
	question := askQuestion{Question: "Quelle couleur ?", Options: optionsNamed("Rouge", "Vert")}
	scrollbackThenPermission := "  Quelle couleur ?\n  1. Rouge\n  2. Vert\n" + askPermissionScreen
	if screenShowsQuestion(scrollbackThenPermission, question, askOpeningState(question)) {
		t.Error("question de l'historique prise pour le dialogue actif")
	}
}

func TestScreenShowsQuestionRequiresItsOptionsInOrder(t *testing.T) {
	question := askQuestion{Question: "Do you want to proceed?", Options: optionsNamed("Plus tard", "Jamais")}
	if screenShowsQuestion(askPermissionScreen, question, askOpeningState(question)) {
		t.Error("dialogue reconnu alors que ses options ne sont pas celles de la question")
	}
	swappedOptions := askRuleLine + "\n  Ask · Suite\n  Do you want to proceed?\n  ❯ 1. Jamais\n    2. Plus tard\n    3. Type something else\n"
	if screenShowsQuestion(swappedOptions, question, askOpeningState(question)) {
		t.Error("dialogue reconnu alors que les options sont dans un autre ordre")
	}
}

func TestScreenShowsQuestionFailsClosedWithoutDialogBlock(t *testing.T) {
	question := askQuestion{Question: "Quelle couleur ?", Options: optionsNamed("Rouge", "Vert")}
	if screenShowsQuestion("  Quelle couleur ?\n  ❯ 1. Rouge\n    2. Vert\n", question, askOpeningState(question)) {
		t.Error("dialogue reconnu sans le filet qui délimite le bloc actif")
	}
}

func TestScreenShowsSubmitTabRequiresSubmitUnderCursor(t *testing.T) {
	questions := []askQuestion{
		{Question: "Quelle taille ?", Header: "Taille", Options: optionsNamed("Petit", "Grand")},
		{Question: "Quel animal ?", Header: "Animal", Options: optionsNamed("Chat", "Chien")},
	}
	if !screenShowsSubmitTab(askTabScreen(questions, len(questions)), questions) {
		t.Error("onglet final non reconnu")
	}
	ecransRefuses := map[string]string{
		"onglet d'une question":            askTabScreen(questions, 0),
		"demande d'autorisation":           askPermissionScreen,
		"autorisation citant les en-têtes": "● Taille Animal\n" + askRuleLine + "\n  Taille Animal\n  Do you want to proceed?\n  ❯ 1. Yes\n    2. No\n",
		"curseur sur Cancel":               askRuleLine + "\n  Ask  Taille  Animal  Submit\n    1. Submit answers\n  ❯ 2. Cancel\n",
	}
	for nomDuCas, screen := range ecransRefuses {
		if screenShowsSubmitTab(screen, questions) {
			t.Errorf("%s : pris pour l'onglet final", nomDuCas)
		}
	}
	questions[1].Header = ""
	if screenShowsSubmitTab(askTabScreen(questions, len(questions)), questions) {
		t.Error("onglet final accepté alors qu'un en-tête est vide")
	}
}

func TestScreenShowsQuestionOnlyTrustsTheLastNumberedList(t *testing.T) {
	question := askQuestion{Question: "Quelle couleur ?", Options: optionsNamed("Rouge", "Vert")}
	ecransRefuses := map[string]string{
		"question imitée dans le contenu d'une autorisation": askRuleLine + "\n  Bash command\n  echo \"\n  Quelle couleur ?\n  ❯ 1. Rouge\n    2. Vert\n    3. Type something else\"\n  Do you want to proceed?\n  ❯ 1. Yes\n    2. No\n",
		"ligne de réponse libre absente":                     askRuleLine + "\n  Ask · Couleur\n  Quelle couleur ?\n  ❯ 1. Rouge\n    2. Vert\n",
		"option en trop":                                     askRuleLine + "\n  Ask · Couleur\n  Quelle couleur ?\n  ❯ 1. Rouge\n    2. Vert\n    3. Bleu\n    4. Type something else\n",
		"question séparée de la liste par un autre texte":    askRuleLine + "\n  Ask · Couleur\n  Quelle couleur ?\n  Do you want to proceed?\n  ❯ 1. Rouge\n    2. Vert\n    3. Type something else\n",
		"aucun curseur dans la liste":                        askRuleLine + "\n  Ask · Couleur\n  Quelle couleur ?\n    1. Rouge\n    2. Vert\n    3. Type something else\n",
	}
	for nomDuCas, screen := range ecransRefuses {
		if screenShowsQuestion(screen, question, askOpeningState(question)) {
			t.Errorf("%s : pris pour le dialogue de la question", nomDuCas)
		}
	}
	realDialog := askRuleLine + "\n  Ask · Couleur\n  Quelle couleur ?\n  ❯ 1. Rouge\n       chaud\n    2. Vert\n       nature\n    3. Type something else\n  ↑/↓ to navigate · enter to select · esc to cancel\n"
	if !screenShowsQuestion(realDialog, question, askOpeningState(question)) {
		t.Error("vrai dialogue non reconnu")
	}
}

func TestScreenShowsSubmitTabOnlyTrustsTheLastNumberedList(t *testing.T) {
	questions := []askQuestion{
		{Question: "Quelle taille ?", Header: "Taille", Options: optionsNamed("Petit", "Grand")},
		{Question: "Quel animal ?", Header: "Animal", Options: optionsNamed("Chat", "Chien")},
	}
	tabLine := "  Ask  Taille ✔   Animal ✔   Submit\n"
	ecransRefuses := map[string]string{
		"onglet final imité au-dessus d'une autorisation": askRuleLine + "\n" + tabLine + "  ❯ 1. Submit answers\n    2. Cancel\n  Do you want to proceed?\n  ❯ 1. Yes\n    2. No\n",
		"troisième entrée":                    askRuleLine + "\n" + tabLine + "  ❯ 1. Submit answers\n    2. Cancel\n    3. Autre\n",
		"deuxième entrée inattendue":          askRuleLine + "\n" + tabLine + "  ❯ 1. Submit answers\n    2. Yes, allow all\n",
		"en-têtes dans le désordre":           askRuleLine + "\n  Ask  Animal ✔   Taille ✔   Submit\n  ❯ 1. Submit answers\n    2. Cancel\n",
		"en-têtes hors de la ligne d'onglets": askRuleLine + "\n  Taille\n  Animal\n  ❯ 1. Submit answers\n    2. Cancel\n",
	}
	for nomDuCas, screen := range ecransRefuses {
		if screenShowsSubmitTab(screen, questions) {
			t.Errorf("%s : pris pour l'onglet final", nomDuCas)
		}
	}
	realSubmitTab := askRuleLine + "\n" + tabLine + "  Taille:  Grand\n  Animal:  Chat\n  ❯ 1. Submit answers\n    2. Cancel\n  ↑/↓ to navigate · ←/→ to switch · enter to select · esc to cancel\n"
	if !screenShowsSubmitTab(realSubmitTab, questions) {
		t.Error("vrai onglet final non reconnu")
	}
}

func TestScreenShowsQuestionRejectsPermissionLookalike(t *testing.T) {
	lookalike := askQuestion{Question: "Do you want to proceed?", Options: optionsNamed("Yes")}
	if screenShowsQuestion(askPermissionScreen, lookalike, askOpeningState(lookalike)) {
		t.Error("demande d'autorisation prise pour une question qui lui ressemble")
	}
	withAskHeader := askRuleLine + "\n  Ask · Suite\n  Do you want to proceed?\n  ❯ 1. Yes\n    2. No\n"
	if screenShowsQuestion(withAskHeader, lookalike, askOpeningState(lookalike)) {
		t.Error("dernière ligne « No » acceptée à la place de la ligne de réponse libre")
	}
}

func TestScreenShowsQuestionRequiresAskHeaderAndFullLabels(t *testing.T) {
	question := askQuestion{Question: "Quelle suite ?", Options: optionsNamed("Garder le plan actuel tel quel", "B")}
	withoutHeader := askRuleLine + "\n  Quelle suite ?\n  ❯ 1. Garder le plan actuel tel quel\n    2. B\n    3. Type something else\n"
	if screenShowsQuestion(withoutHeader, question, askOpeningState(question)) {
		t.Error("dialogue sans en-tête Ask accepté")
	}
	truncatedLabel := askRuleLine + "\n  Ask · Suite\n  Quelle suite ?\n  ❯ 1. Garder le plan\n       et tout supprimer\n    2. B\n    3. Type something else\n"
	if screenShowsQuestion(truncatedLabel, question, askOpeningState(question)) {
		t.Error("libellé tronqué accepté alors que la suite affichée n'est pas la sienne")
	}
	wrappedLabel := askRuleLine + "\n  Ask · Suite\n  Quelle suite ?\n  ❯ 1. Garder le plan\n       actuel tel quel\n       une description\n    2. B\n    3. Type something else\n"
	if !screenShowsQuestion(wrappedLabel, question, askOpeningState(question)) {
		t.Error("libellé replié sur deux lignes non reconnu")
	}
}

func TestAnswersKeepNoLockOnceTheSendIsOver(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[1]}]}`, 201)
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_autre","answers":[{"selected":[1]}]}`, 409)
	askSendsMu.Lock()
	defer askSendsMu.Unlock()
	if len(askSendsInFlight) != 0 {
		t.Fatalf("verrous gardés après la fin des envois : %v", askSendsInFlight)
	}
}

func askRealScreen(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile("testdata/ask/screens/" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

var (
	askRealFruits = askQuestion{Question: "Quels fruits ?", Header: "Fruits", MultiSelect: true, Options: optionsNamed("Pomme", "Poire", "Kiwi")}
	askRealColour = askQuestion{Question: "Quelle couleur ?", Header: "Couleur", Options: optionsNamed("Rouge", "Vert")}
	// Une question repliée sur plusieurs lignes s'affiche derrière une barre « │ » (relevé 2.1.358).
	askRealLongColour = askQuestion{
		Question: "Quelle couleur retenir pour la façade, sachant que le voisin a déjà peint la sienne et que la mairie impose une teinte claire sur toute la rue ?",
		Header:   "Couleur", Options: optionsNamed("Rouge", "Vert"),
	}
)

func TestScreenShowsQuestionFollowsRealScreensStepByStep(t *testing.T) {
	cases := []struct {
		screenName string
		question   askQuestion
		state      askDialogState
	}{
		{"multi-fresh", askRealFruits, askOpeningState(askRealFruits)},
		{"multi-checked", askRealFruits, askDialogState{checked: []bool{true, false, false, false}}},
		{"multi-cursor-2", askRealFruits, askDialogState{cursorRow: 1, checked: []bool{true, false, false, false}}},
		{"multi-free-typed", askRealFruits, askDialogState{cursorRow: 3, checked: []bool{true, false, false, true}, typedText: "Mangue bien mure"}},
		{"multi-on-next", askRealFruits, askDialogState{cursorRow: 4, checked: []bool{true, false, false, true}, typedText: "Mangue bien mure"}},
		{"single-fresh", askRealColour, askOpeningState(askRealColour)},
		{"single-free-typed", askRealColour, askDialogState{cursorRow: 2, checked: []bool{false, false, false}, typedText: "Mauve"}},
		{"single-long-question", askRealLongColour, askOpeningState(askRealLongColour)},
	}
	for _, testCase := range cases {
		if !screenShowsQuestion(askRealScreen(t, testCase.screenName), testCase.question, testCase.state) {
			t.Errorf("%s : écran réel non reconnu dans l'état attendu", testCase.screenName)
		}
	}
	if !screenShowsSubmitTab(askRealScreen(t, "submit-tab"), []askQuestion{askRealFruits, askRealColour}) {
		t.Error("onglet final réel non reconnu")
	}
}

func TestScreenShowsQuestionRefusesAnotherStateOfTheSameDialog(t *testing.T) {
	typedOnSingle := askDialogState{cursorRow: 2, checked: []bool{false, false, false}, typedText: "Mauve"}
	refused := []struct {
		reason     string
		screenName string
		question   askQuestion
		state      askDialogState
	}{
		{"case déjà cochée à l'ouverture", "multi-checked", askRealFruits, askOpeningState(askRealFruits)},
		{"curseur déjà descendu à l'ouverture", "multi-cursor-2", askRealFruits, askDialogState{checked: []bool{true, false, false, false}}},
		{"case attendue cochée mais vide à l'écran", "multi-fresh", askRealFruits, askDialogState{checked: []bool{true, false, false, false}}},
		{"texte libre non arrivé sur sa ligne", "single-fresh", askRealColour, typedOnSingle},
		{"autre texte que celui collé", "single-free-typed", askRealColour, askDialogState{cursorRow: 2, checked: []bool{false, false, false}, typedText: "Orange"}},
		{"curseur encore sur la ligne libre au lieu de Next", "multi-free-typed", askRealFruits, askDialogState{cursorRow: 4, checked: []bool{true, false, false, true}, typedText: "Mangue bien mure"}},
	}
	for _, testCase := range refused {
		if screenShowsQuestion(askRealScreen(t, testCase.screenName), testCase.question, testCase.state) {
			t.Errorf("%s : écran accepté", testCase.reason)
		}
	}
}

func TestAnswersRefuseADialogAlreadyTouchedInTheTerminal(t *testing.T) {
	harness := newAskHarness(t, "multi.jsonl")
	touched := askSimulatedDialog{checked: map[int]bool{}}
	touched.receive(harness.questions, answerStep{Key: "1"})
	harness.setScreen(touched.screen(harness.questions))
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[0]}]}`, 409)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées dans un dialogue déjà modifié : %v", harness.sentSteps)
	}
	_, response, raw := call(t, harness.handler, "GET", "/v1/sessions/"+id1+"/question", "")
	if question, isPresent := response["question"]; !isPresent || question != nil {
		t.Fatalf("carte structurée proposée pour un dialogue déjà modifié : %s", raw)
	}
}

func TestAnswersStopBeforeEnterWhenThePastedTextDidNotLand(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	askPasteText = func(string, string) error { return nil }
	optionCount := len(harness.questions[0].Options)
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[],"other":"Mauve"}]}`, 409)
	for _, step := range harness.sentSteps {
		if step.Key == "Enter" {
			t.Fatalf("Entrée envoyée alors que le texte n'est pas sur la ligne libre : %v", harness.sentSteps)
		}
	}
	if len(harness.sentSteps) != optionCount {
		t.Fatalf("%d touches envoyées, attendu les %d descentes seulement", len(harness.sentSteps), optionCount)
	}
}

func TestScreenShowsSubmitTabOfOneEmptyQuestion(t *testing.T) {
	questions := []askQuestion{askRealFruits}
	if !screenShowsSubmitTab(askRealScreen(t, "submit-tab-empty"), questions) {
		t.Error("onglet final d'une question laissée vide non reconnu")
	}
	otherHeader := askQuestion{Question: "Quelle couleur ?", Header: "Couleur"}
	if screenShowsSubmitTab(askRealScreen(t, "submit-tab-empty"), []askQuestion{otherHeader}) {
		t.Error("onglet final d'une autre question accepté")
	}
}

func TestAskOutcomeAcceptsAQuestionLeftEmpty(t *testing.T) {
	valeurObtenue := askOutcomeOf([]askQuestion{askRealFruits}, []askReply{{}}, map[string]string{}, true)
	if valeurObtenue.Mismatch {
		t.Error("écart signalé alors que rien n'était demandé ni enregistré")
	}
}

// Valeurs relevées sur la CLI 2.1.358 : seule une question à cases entoure les réponses à virgule ou guillemet.
func TestExpectedAnswerQuotesLikeTheCLI(t *testing.T) {
	options := []askOption{{Label: "x, y"}, {Label: `say "hi"`}, {Label: "plain"}}
	cases := []struct {
		isMultiSelect  bool
		reply          askReply
		valeurAttendue string
	}{
		{true, askReply{Selected: []int{0, 1, 2}, Other: `a "b", c \ d`}, `"x, y", "say \"hi\"", plain, "a \"b\", c \\ d"`},
		{true, askReply{Selected: []int{2}, Other: `c:\tmp <&>`}, `plain, c:\tmp <&>`},
		{true, askReply{Other: "un, <deux> & trois"}, `"un, <deux> & trois"`},
		{false, askReply{Other: `p, q "r"`}, `p, q "r"`},
	}
	for _, testCase := range cases {
		question := askQuestion{MultiSelect: testCase.isMultiSelect, Options: options}
		if valeurObtenue := expectedAskAnswer(question, testCase.reply); valeurObtenue != testCase.valeurAttendue {
			t.Errorf("obtenu %s, attendu %s", valeurObtenue, testCase.valeurAttendue)
		}
	}
}
