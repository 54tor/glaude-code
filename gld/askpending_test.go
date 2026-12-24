package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	askTestSession = "00000000-0000-4000-8000-000000000001"
	askTestToolUse = "toolu_question"
)

func askFixtureLines(t *testing.T, name string) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", "ask", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

// askFixtureQuestions : les questions d'un appel AskUserQuestion réel (testdata/ask/README.md).
func askFixtureQuestions(t *testing.T, name string) []askQuestion {
	t.Helper()
	var transcriptLine struct {
		Message struct {
			Content []struct {
				Input struct {
					Questions []askQuestion `json:"questions"`
				} `json:"input"`
			} `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal([]byte(askFixtureLines(t, name)[0]), &transcriptLine); err != nil {
		t.Fatal(err)
	}
	return transcriptLine.Message.Content[0].Input.Questions
}

func askedEvent(toolUseID string, questions []askQuestion) stateEvent {
	return stateEvent{Session: askTestSession, Event: "PreToolUse", ToolUseID: toolUseID, Questions: questions, Subagents: unknownSubCount}
}

func answeredEvent(toolUseID string, answers map[string]string) stateEvent {
	return stateEvent{Session: askTestSession, Event: "PostToolUse", ToolUseID: toolUseID, Answers: answers, Subagents: unknownSubCount}
}

func sessionEvent(eventName string) stateEvent {
	return stateEvent{Session: askTestSession, Event: eventName, Subagents: unknownSubCount}
}

func TestPendingAskReturnsLastUnansweredQuestion(t *testing.T) {
	earlierQuestions := askFixtureQuestions(t, "single.jsonl")
	lastQuestions := askFixtureQuestions(t, "tabs.jsonl")
	events := []stateEvent{
		askedEvent("toolu_ancienne", earlierQuestions),
		answeredEvent("toolu_ancienne", map[string]string{"Quelle couleur ?": "Vert"}),
		askedEvent(askTestToolUse, lastQuestions),
	}
	valeurAttendue := &pendingAsk{ToolUseID: askTestToolUse, Questions: lastQuestions}
	valeurObtenue := pendingAskFromEvents(events, askTestSession)
	if !reflect.DeepEqual(valeurObtenue, valeurAttendue) {
		t.Fatalf("obtenu %+v, attendu %+v", valeurObtenue, valeurAttendue)
	}
	if len(lastQuestions) != 3 || !lastQuestions[1].MultiSelect || lastQuestions[1].Options[2].Label != "Jeudi" {
		t.Fatalf("fixture mal lue : %+v", lastQuestions)
	}
}

func TestPendingAskNilWhenAnswered(t *testing.T) {
	events := []stateEvent{
		askedEvent(askTestToolUse, askFixtureQuestions(t, "single.jsonl")),
		answeredEvent(askTestToolUse, map[string]string{"Quelle couleur ?": "Vert"}),
	}
	if valeurObtenue := pendingAskFromEvents(events, askTestSession); valeurObtenue != nil {
		t.Fatalf("question déjà répondue rendue : %+v", valeurObtenue)
	}
}

func TestPendingAskNilOnceTheTurnOrSessionEnds(t *testing.T) {
	for _, endingEvent := range []string{"Stop", "SessionStart", "SessionEnd"} {
		events := []stateEvent{askedEvent(askTestToolUse, askFixtureQuestions(t, "single.jsonl")), sessionEvent(endingEvent)}
		if valeurObtenue := pendingAskFromEvents(events, askTestSession); valeurObtenue != nil {
			t.Errorf("question rendue après %s : %+v", endingEvent, valeurObtenue)
		}
	}
}

func TestPendingAskSurvivesSubagentEvents(t *testing.T) {
	events := []stateEvent{
		askedEvent(askTestToolUse, askFixtureQuestions(t, "single.jsonl")),
		sessionEvent("SubagentStart"),
		sessionEvent("SubagentStop"),
	}
	if valeurObtenue := pendingAskFromEvents(events, askTestSession); valeurObtenue == nil {
		t.Fatal("question perdue quand un sous-agent démarre ou s'arrête")
	}
}

func TestPendingAskIgnoresOtherSessions(t *testing.T) {
	events := []stateEvent{askedEvent(askTestToolUse, askFixtureQuestions(t, "single.jsonl"))}
	if valeurObtenue := pendingAskFromEvents(events, "autre-session"); valeurObtenue != nil {
		t.Fatalf("question d'une autre session rendue : %+v", valeurObtenue)
	}
	otherSessionStop := stateEvent{Session: "autre-session", Event: "Stop"}
	if valeurObtenue := pendingAskFromEvents(append(events, otherSessionStop), askTestSession); valeurObtenue == nil {
		t.Fatal("question effacée par la fin de tour d'une autre session")
	}
}

func TestPendingAskNilWhenQuestionsAreUnusable(t *testing.T) {
	option := []askOption{{Label: "A"}}
	tooManyOptions := make([]askOption, askMaxDigitOptions+1)
	for optionIndex := range tooManyOptions {
		tooManyOptions[optionIndex] = askOption{Label: "option"}
	}
	casInvalides := map[string]stateEvent{
		"aucune question":                  askedEvent(askTestToolUse, nil),
		"question sans option":             askedEvent(askTestToolUse, []askQuestion{{Question: "Seule ?"}}),
		"plus de quatre questions":         askedEvent(askTestToolUse, []askQuestion{{Question: "1", Header: "a", Options: option}, {Question: "2", Header: "b", Options: option}, {Question: "3", Header: "c", Options: option}, {Question: "4", Header: "d", Options: option}, {Question: "5", Header: "e", Options: option}}),
		"plusieurs questions sans en-tête": askedEvent(askTestToolUse, []askQuestion{{Question: "1", Header: "a", Options: option}, {Question: "2", Options: option}}),
		"trop d'options pour les chiffres": askedEvent(askTestToolUse, []askQuestion{{Question: "1", Options: tooManyOptions}}),
		"appel sans identifiant":           askedEvent("", []askQuestion{{Question: "1", Options: option}}),
	}
	for nomDuCas, event := range casInvalides {
		if valeurObtenue := pendingAskFromEvents([]stateEvent{event}, askTestSession); valeurObtenue != nil {
			t.Errorf("%s : obtenu %+v, attendu nil", nomDuCas, valeurObtenue)
		}
	}
}

func TestAskAnswersFromEventsFindsTheAnswersOfOneCall(t *testing.T) {
	events := []stateEvent{
		answeredEvent("toolu_ancienne", map[string]string{"Q": "ancienne"}),
		askedEvent(askTestToolUse, askFixtureQuestions(t, "single.jsonl")),
	}
	if _, found := askAnswersFromEvents(events, askTestSession, askTestToolUse); found {
		t.Fatal("réponses trouvées avant qu'elles soient enregistrées")
	}
	events = append(events, answeredEvent(askTestToolUse, map[string]string{"Quelle couleur ?": "Vert"}))
	valeurObtenue, found := askAnswersFromEvents(events, askTestSession, askTestToolUse)
	if !found || valeurObtenue["Quelle couleur ?"] != "Vert" {
		t.Fatalf("réponses de l'appel non retrouvées : %v %v", valeurObtenue, found)
	}
}

func TestAskQuestionsWithTheSameTextAreNotValid(t *testing.T) {
	sameText := []askQuestion{
		{Question: "Laquelle ?", Header: "Une", Options: optionsNamed("A", "B")},
		{Question: "  Laquelle  ? ", Header: "Deux", Options: optionsNamed("C", "D")},
	}
	if areAskQuestionsValid(sameText) {
		t.Fatal("deux questions au même texte acceptées : leurs réponses enregistrées ne se distinguent pas")
	}
	sameText[1].Question = "Laquelle ensuite ?"
	if !areAskQuestionsValid(sameText) {
		t.Fatal("deux questions aux textes distincts refusées")
	}
}
