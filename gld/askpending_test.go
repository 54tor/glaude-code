package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const pendingBashLine = `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"toolu_bash","name":"Bash","input":{"command":"ls"}}]}}`

func askFixtureLines(t *testing.T, name string) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", "ask", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func writeTranscript(t *testing.T, lines ...string) string {
	t.Helper()
	transcriptPath := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(transcriptPath, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return transcriptPath
}

func TestPendingQuestionReturnsUnansweredAsk(t *testing.T) {
	askLine := askFixtureLines(t, "tabs.jsonl")[0]
	valeurAttendue := &pendingAsk{ToolUseID: "toolu_01VrBab28iyL8sbWsSCoreKU", Questions: []askQuestion{
		{Question: "Quelle taille ?", Header: "Taille", Options: []askOption{{Label: "Petit", Description: "compact"}, {Label: "Grand", Description: "ample"}}},
		{Question: "Quels jours ?", Header: "Jours", MultiSelect: true, Options: []askOption{{Label: "Lundi", Description: "début"}, {Label: "Mardi", Description: "suite"}, {Label: "Jeudi", Description: "milieu"}}},
		{Question: "Quel animal ?", Header: "Animal", Options: []askOption{{Label: "Chat", Description: "discret"}, {Label: "Chien", Description: "fidèle"}}},
	}}
	valeurObtenue := pendingQuestion(writeTranscript(t, askLine))
	if !reflect.DeepEqual(valeurObtenue, valeurAttendue) {
		t.Fatalf("obtenu %+v, attendu %+v", valeurObtenue, valeurAttendue)
	}
}

func TestPendingQuestionNilWhenAnswered(t *testing.T) {
	fixtureLines := askFixtureLines(t, "single.jsonl")
	if valeurObtenue := pendingQuestion(writeTranscript(t, fixtureLines...)); valeurObtenue != nil {
		t.Fatalf("question déjà répondue rendue : %+v", valeurObtenue)
	}
}

func TestPendingQuestionNilWhenLaterToolPending(t *testing.T) {
	fixtureLines := askFixtureLines(t, "single.jsonl")
	transcriptPath := writeTranscript(t, fixtureLines[0], fixtureLines[1], pendingBashLine)
	if valeurObtenue := pendingQuestion(transcriptPath); valeurObtenue != nil {
		t.Fatalf("question rendue alors qu'un autre outil attend : %+v", valeurObtenue)
	}
}

func TestPendingQuestionNilWhenAskIsNotTheLastToolUse(t *testing.T) {
	askLine := askFixtureLines(t, "single.jsonl")[0]
	if valeurObtenue := pendingQuestion(writeTranscript(t, askLine, pendingBashLine)); valeurObtenue != nil {
		t.Fatalf("question rendue alors qu'un outil plus récent a été appelé : %+v", valeurObtenue)
	}
}

func TestPendingQuestionNilOnMissingOrGarbage(t *testing.T) {
	askLine := askFixtureLines(t, "single.jsonl")[0]
	casInvalides := map[string]string{
		"fichier absent":       filepath.Join(t.TempDir(), "absent.jsonl"),
		"ligne tronquée":       writeTranscript(t, askLine[:len(askLine)/2]),
		"aucune question":      writeTranscript(t, `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_vide","name":"AskUserQuestion","input":{"questions":[]}}]}}`),
		"question sans option": writeTranscript(t, `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_nue","name":"AskUserQuestion","input":{"questions":[{"question":"Seule ?","options":[]}]}}]}}`),
	}
	for nomDuCas, transcriptPath := range casInvalides {
		if valeurObtenue := pendingQuestion(transcriptPath); valeurObtenue != nil {
			t.Errorf("%s : obtenu %+v, attendu nil", nomDuCas, valeurObtenue)
		}
	}
}

func TestPendingQuestionNilWhenBeyondTail(t *testing.T) {
	askLine := askFixtureLines(t, "single.jsonl")[0]
	fillerLine := `{"type":"system","content":"` + strings.Repeat("x", 4096) + `"}`
	lines := []string{askLine}
	for writtenBytes := 0; writtenBytes <= askTailBytes; writtenBytes += len(fillerLine) + 1 {
		lines = append(lines, fillerLine)
	}
	if valeurObtenue := pendingQuestion(writeTranscript(t, lines...)); valeurObtenue != nil {
		t.Fatalf("question hors de la fin lue rendue : %+v", valeurObtenue)
	}
}

func TestPendingQuestionNilWhenAnotherToolIsUnanswered(t *testing.T) {
	askLine := askFixtureLines(t, "single.jsonl")[0]
	if valeurObtenue := pendingQuestion(writeTranscript(t, pendingBashLine, askLine)); valeurObtenue != nil {
		t.Fatalf("question rendue alors qu'un autre outil attend encore son résultat : %+v", valeurObtenue)
	}
}

func TestPendingQuestionNilWhenMultiQuestionLacksHeader(t *testing.T) {
	askLine := strings.Replace(askFixtureLines(t, "tabs.jsonl")[0], `"header":"Jours"`, `"header":""`, 1)
	if valeurObtenue := pendingQuestion(writeTranscript(t, askLine)); valeurObtenue != nil {
		t.Fatalf("question à onglets sans en-tête rendue : %+v", valeurObtenue)
	}
}
