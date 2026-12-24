package main

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	askDialogScreen     = "  Ask · Couleur\n  Quelle couleur ?\n  ❯ 1. Rouge\n       chaud\n    2. Vert\n       nature\n  ↑/↓ to navigate · enter to select · esc to cancel\n"
	askTabsScreen       = "  Ask  Taille ✔   Jours   Animal   Submit\n  Quelle taille ?\n  Quels jours ?\n  Quel animal ?\n  ❯ 1. Petit\n    2. Grand\n  ↑/↓ to navigate · enter to select · esc to cancel\n"
	askPermissionScreen = "  Bash command\n  rm -rf build\n  Do you want to proceed?\n  ❯ 1. Yes\n    2. No\n  Esc to cancel\n"
	askIdleScreen       = "● Vert.\n❯ \n  ⏵⏵ auto mode on (shift+tab to cycle)\n"
	askRoutesQuery      = "?dir=-p"
)

type askHarness struct {
	handler        http.Handler
	transcriptPath string
	mutex          sync.Mutex
	sentSteps      []answerStep
	afterLastStep  func()
	expectedSteps  int
	screen         string
	afterEachStep  func(sentCount int)
}

func (harness *askHarness) setScreen(screen string) {
	harness.mutex.Lock()
	harness.screen = screen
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

func (harness *askHarness) appendLine(t *testing.T, line string) {
	t.Helper()
	file, err := os.OpenFile(harness.transcriptPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	file.WriteString(line + "\n")
}

// newAskHarness : une session dont le transcript finit sur l'appel AskUserQuestion de la fixture, avec un dialogue à l'écran.
func newAskHarness(t *testing.T, fixtureName string) *askHarness {
	t.Helper()
	handler, cfg, _ := web(t)
	harness := &askHarness{handler: handler, transcriptPath: filepath.Join(cfg, "projects", "-p", id1+".jsonl")}
	if err := os.WriteFile(harness.transcriptPath, []byte(askFixtureLines(t, fixtureName)[0]+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	previousScreen, previousKey, previousPaste := screenFn, askSendKey, askPasteText
	previousInterval, previousWait, previousGuardWait := askKeyInterval, askResultWait, askGuardWait
	t.Cleanup(func() {
		screenFn, askSendKey, askPasteText = previousScreen, previousKey, previousPaste
		askKeyInterval, askResultWait, askGuardWait = previousInterval, previousWait, previousGuardWait
	})
	harness.screen = askDialogScreen
	screenFn = func(string) (string, error) {
		harness.mutex.Lock()
		defer harness.mutex.Unlock()
		return harness.screen, nil
	}
	askSendKey = func(_, key string) error { harness.record(answerStep{Key: key}); return nil }
	askPasteText = func(_, text string) error { harness.record(answerStep{Text: text}); return nil }
	askKeyInterval, askResultWait, askGuardWait = 0, 150*time.Millisecond, 60*time.Millisecond
	return harness
}

func askAnswersPath() string { return "/v1/sessions/" + id1 + "/answers" + askRoutesQuery }

func TestQuestionRouteReturnsPendingQuestion(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	_, response, raw := call(t, harness.handler, "GET", "/v1/sessions/"+id1+"/question"+askRoutesQuery, "")
	question, isObject := response["question"].(map[string]any)
	if !isObject || question["toolUseId"] != "toolu_01SpsXcjV9njSUGWgrzffR7c" {
		t.Fatalf("question attendue, réponse : %s", raw)
	}
}

func TestQuestionRouteNullWithoutDialog(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	screenFn = func(string) (string, error) { return askIdleScreen, nil }
	statusCode, response, raw := call(t, harness.handler, "GET", "/v1/sessions/"+id1+"/question"+askRoutesQuery, "")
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
	screenFn = func(string) (string, error) { return askIdleScreen, nil }
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_01SpsXcjV9njSUGWgrzffR7c","answers":[{"selected":[1]}]}`, 409)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées sans dialogue : %v", harness.sentSteps)
	}
}

func TestAnswersRejectInvalidReply(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_01SpsXcjV9njSUGWgrzffR7c","answers":[{"selected":[7]}]}`, 400)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées pour une réponse invalide : %v", harness.sentSteps)
	}
}

func TestAnswersPlaySequenceInOrder(t *testing.T) {
	harness := newAskHarness(t, "tabs.jsonl")
	harness.setScreen(askTabsScreen)
	resultLine := askFixtureLines(t, "tabs.jsonl")[1]
	valeurAttendue := append(keySteps("2", "1", "3", "Down", "Down", "Down", "Down", "Enter", "Down", "Down"),
		answerStep{Text: "Un lama, pas un chat"}, answerStep{Key: "Enter"}, answerStep{Key: "1"})
	harness.expectedSteps = len(valeurAttendue)
	harness.afterLastStep = func() { harness.appendLine(t, resultLine) }
	body := `{"toolUseId":"toolu_01VrBab28iyL8sbWsSCoreKU","answers":[{"selected":[1]},{"selected":[0,2]},{"selected":[],"other":"Un lama, pas un chat"}]}`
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
	harness.afterLastStep = func() { harness.appendLine(t, askFixtureLines(t, "single.jsonl")[1]) } // le transcript enregistre « Vert »
	response := status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_01SpsXcjV9njSUGWgrzffR7c","answers":[{"selected":[0]}]}`, 201)
	recorded, _ := response["recorded"].([]any)
	if response["mismatch"] != true || len(recorded) != 1 {
		t.Fatalf("écart attendu avec la réponse enregistrée : %v", response)
	}
}

func TestAnswersTimeoutIsMismatch(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	response := status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_01SpsXcjV9njSUGWgrzffR7c","answers":[{"selected":[1]}]}`, 201)
	if recorded, _ := response["recorded"].([]any); response["mismatch"] != true || len(recorded) != 0 {
		t.Fatalf("écart sans réponse enregistrée attendu : %v", response)
	}
}

func TestAnswersRejectConcurrentSend(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	firstSendStarted, releaseFirstSend := make(chan struct{}), make(chan struct{})
	askSendKey = func(string, string) error { close(firstSendStarted); <-releaseFirstSend; return nil }
	body := `{"toolUseId":"toolu_01SpsXcjV9njSUGWgrzffR7c","answers":[{"selected":[1]}]}`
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

func TestAskResultMatchesLabelPunctuation(t *testing.T) {
	questions := []askQuestion{
		{Question: `Quel "mode" ?`, Options: optionsNamed(`a=b`, `"cité"`)},
		{Question: "Quels jours ?", MultiSelect: true, Options: optionsNamed("Lundi, tôt", "Mardi", "Jeudi")},
	}
	replies := []askReply{{Selected: []int{1}}, {Selected: []int{2, 0}, Other: "x=y"}}
	resultats := map[string]string{
		"guillemets bruts":    `The user answered: "Quel "mode" ?"=""cité"", "Quels jours ?"="Lundi, tôt, Jeudi, x=y". Read the answers.`,
		"guillemets échappés": `The user answered: "Quel \"mode\" ?"="\"cité\"", "Quels jours ?"="Lundi, tôt, Jeudi, x=y". Read the answers.`,
	}
	for nomDuCas, resultText := range resultats {
		if !askResultMatches(resultText, questions, replies) {
			t.Errorf("%s : écart signalé à tort", nomDuCas)
		}
	}
	if askResultMatches(strings.Replace(resultats["guillemets bruts"], "Jeudi", "Mardi", 1), questions, replies) {
		t.Error("réponse différente non détectée")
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
	_, response, raw := call(t, harness.handler, "GET", "/v1/sessions/"+id1+"/question"+askRoutesQuery, "")
	if question, isPresent := response["question"]; !isPresent || question != nil {
		t.Fatalf("question rendue alors que l'écran montre un autre dialogue : %s", raw)
	}
}

func TestAnswersSendNothingWhenScreenShowsAnotherDialog(t *testing.T) {
	harness := newAskHarness(t, "single.jsonl")
	harness.setScreen(askPermissionScreen)
	status(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_01SpsXcjV9njSUGWgrzffR7c","answers":[{"selected":[0]}]}`, 409)
	if len(harness.sentSteps) != 0 {
		t.Fatalf("touches envoyées dans un autre dialogue : %v", harness.sentSteps)
	}
}

func TestAnswersAbortWhenDialogChangesMidSequence(t *testing.T) {
	harness := newAskHarness(t, "tabs.jsonl")
	harness.setScreen(askTabsScreen)
	const stepsBeforeChange = 3
	harness.afterEachStep = func(sentCount int) {
		if sentCount == stepsBeforeChange {
			harness.setScreen(askPermissionScreen)
		}
	}
	body := `{"toolUseId":"toolu_01VrBab28iyL8sbWsSCoreKU","answers":[{"selected":[1]},{"selected":[0,2]},{"selected":[0]}]}`
	status(t, harness.handler, "POST", askAnswersPath(), body, 409)
	if len(harness.sentSteps) != stepsBeforeChange {
		t.Fatalf("%d étapes jouées après le changement de dialogue, attendu %d : %v", len(harness.sentSteps), stepsBeforeChange, harness.sentSteps)
	}
}

func TestAnswersAbortWhenResultAppearsMidSequence(t *testing.T) {
	harness := newAskHarness(t, "tabs.jsonl")
	harness.setScreen(askTabsScreen)
	harness.afterEachStep = func(sentCount int) {
		if sentCount == 1 {
			harness.appendLine(t, askFixtureLines(t, "tabs.jsonl")[1])
		}
	}
	body := `{"toolUseId":"toolu_01VrBab28iyL8sbWsSCoreKU","answers":[{"selected":[1]},{"selected":[0,2]},{"selected":[0]}]}`
	status(t, harness.handler, "POST", askAnswersPath(), body, 409)
	if len(harness.sentSteps) != 1 {
		t.Fatalf("touches envoyées après la fermeture de la question : %v", harness.sentSteps)
	}
}

func TestScreenShowsQuestionAcrossWrappedLines(t *testing.T) {
	question := askQuestion{Question: "Quelle option retenir pour la suite du chantier en cours ?", Header: "Suite"}
	wrappedScreen := "  Ask · Suite\n  Quelle option retenir pour la suite\n  du chantier en cours ?\n  ❯ 1. A\n    2. B\n"
	if !screenShowsQuestion(wrappedScreen, question) {
		t.Error("question repliée sur deux lignes non reconnue")
	}
	if screenShowsQuestion(askPermissionScreen, question) {
		t.Error("question reconnue sur l'écran d'une demande d'autorisation")
	}
}
