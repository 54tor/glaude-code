package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useTempEvents : un journal d'événements vide ; le cache de lecture ne distingue pas deux fichiers de même taille et date.
func useTempEvents(t *testing.T) {
	t.Helper()
	useTempConfigDir(t)
	if err := os.MkdirAll(cfgDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	eventsMu.Lock()
	eventsCache.size, eventsCache.all = -1, nil
	eventsMu.Unlock()
}

func feedHookFixture(t *testing.T, fixtureName string) {
	t.Helper()
	hookInput, err := os.Open(filepath.Join("testdata", "ask", fixtureName))
	if err != nil {
		t.Fatal(err)
	}
	defer hookInput.Close()
	runEvent(hookInput)
}

func TestSubagentsFromEventsTracksStartAndStop(t *testing.T) {
	events := []stateEvent{
		{Session: "s1", Event: "SessionStart", Subagents: unknownSubCount},
		{Session: "s1", Event: "SubagentStart", Agent: "a1", Subagents: unknownSubCount},
		{Session: "s2", Event: "SubagentStart", Agent: "b1", Subagents: unknownSubCount},
	}
	if running, known := subagentsFromEvents(events, "s1"); !running || !known {
		t.Fatalf("valeurAttendue running=true known=true, valeurObtenue running=%v known=%v", running, known)
	}
	events = append(events, stateEvent{Session: "s1", Event: "SubagentStop", Agent: "a1", Subagents: unknownSubCount})
	if running, _ := subagentsFromEvents(events, "s1"); running {
		t.Fatal("sous-agent arrêté encore compté")
	}
	if _, known := subagentsFromEvents(events, "inconnue"); known {
		t.Fatal("session sans événement prise pour connue")
	}
}

func TestSubagentsFromEventsClearedByStopListingNone(t *testing.T) {
	events := []stateEvent{
		{Session: "s1", Event: "SubagentStart", Agent: "a1", Subagents: unknownSubCount},
		{Session: "s1", Event: "Stop", Subagents: 0},
	}
	if running, _ := subagentsFromEvents(events, "s1"); running {
		t.Fatal("compteur bloqué non remis à zéro par un Stop sans sous-agent")
	}
}

func TestRunEventRecordsAskQuestionThenAnswers(t *testing.T) {
	useTempEvents(t)
	feedHookFixture(t, "hook-pre.json")
	feedHookFixture(t, "hook-post.json")
	events := readStateEvents()
	if len(events) != 2 {
		t.Fatalf("deux événements attendus, obtenu %+v", events)
	}
	asked, answered := events[0], events[1]
	const valeurAttendueToolUse = "toolu_01HbpnMenzpBSn8nwfNZBufA"
	if asked.Event != "PreToolUse" || asked.ToolUseID != valeurAttendueToolUse || len(asked.Questions) != 1 {
		t.Fatalf("question mal enregistrée : %+v", asked)
	}
	question := asked.Questions[0]
	if question.Question != "Quelle couleur ?" || question.Header != "Couleur" || question.MultiSelect || len(question.Options) != 2 || question.Options[1].Label != "Vert" {
		t.Fatalf("contenu de la question : %+v", question)
	}
	if answered.Event != "PostToolUse" || answered.ToolUseID != valeurAttendueToolUse || answered.Answers["Quelle couleur ?"] != "Vert" {
		t.Fatalf("réponse mal enregistrée : %+v", answered)
	}
}

func TestRunEventIgnoresOtherTools(t *testing.T) {
	useTempEvents(t)
	runEvent(strings.NewReader(`{"session_id":"s1","hook_event_name":"PreToolUse","tool_name":"Bash","tool_use_id":"toolu_bash","tool_input":{"command":"ls"}}`))
	if events := readStateEvents(); len(events) != 0 {
		t.Fatalf("appel d'un autre outil enregistré : %+v", events)
	}
}

func TestRunEventJoinsListAnswers(t *testing.T) {
	useTempEvents(t)
	runEvent(strings.NewReader(`{"session_id":"s1","hook_event_name":"PostToolUse","tool_name":"AskUserQuestion","tool_use_id":"toolu_1","tool_response":{"answers":{"Quels fruits ?":["Pomme","Kiwi"],"Seul ?":"Oui"}}}`))
	events := readStateEvents()
	if len(events) != 1 || events[0].Answers["Quels fruits ?"] != "Pomme, Kiwi" || events[0].Answers["Seul ?"] != "Oui" {
		t.Fatalf("réponses en liste mal jointes : %+v", events)
	}
}
