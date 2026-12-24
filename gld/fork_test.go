package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

const forkCopyID = "44444444-4444-4444-4444-444444444444"

// forkSample : deux tours, le premier avec un appel d'outil et son résultat ; l'identifiant d'origine est aussi cité dans
// le texte d'un message.
func forkSample() (lines []string, content []byte, offsetOf func(lineIndex int) int64) {
	lines = []string{
		`{"type":"mode","mode":"default","sessionId":"` + id1 + `"}`,
		`{"type":"user","message":{"content":"session ` + id1 + ` : <b>un</b> & deux, été"},"sessionId":"` + id1 + `","uuid":"u1"}`,
		`{"type":"assistant","message":{"id":"a1","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{}}]},"sessionId":"` + id1 + `"}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]},"sessionId":"` + id1 + `"}`,
		`{"type":"note-sans-identifiant","valeur":1}`,
		`{"type":"assistant","message":{"id":"a2","content":[{"type":"text","text":"fini"}]},"sessionId":"` + id1 + `"}`,
		`{"type":"user","message":{"content":"deux"},"sessionId":"` + id1 + `"}`,
	}
	content = []byte(strings.Join(lines, "\n") + "\n")
	offsetOf = func(lineIndex int) int64 {
		return int64(len(strings.Join(lines[:lineIndex], "\n")) + min(lineIndex, 1))
	}
	return lines, content, offsetOf
}

func TestForkTranscriptStopsWhereRewindWouldAndRenumbersEveryLine(t *testing.T) {
	lines, content, offsetOf := forkSample()
	copyContent, err := forkTranscript(content, offsetOf(2), id1, forkCopyID)
	if err != nil {
		t.Fatal(err)
	}
	valeurAttendue := strings.ReplaceAll(strings.Join(lines[:4], "\n")+"\n", `"sessionId":"`+id1+`"`, `"sessionId":"`+forkCopyID+`"`)
	if valeurObtenue := string(copyContent); valeurObtenue != valeurAttendue {
		t.Fatalf("copie =\n%s\nattendu =\n%s", valeurObtenue, valeurAttendue)
	}
	if !strings.Contains(string(copyContent), "session "+id1+" : <b>un</b> & deux, été") {
		t.Fatal("le texte du message a été modifié")
	}
}

func TestForkTranscriptCopiesALineWithoutSessionIDUnchanged(t *testing.T) {
	lines, content, offsetOf := forkSample()
	copyContent, err := forkTranscript(content, offsetOf(5), id1, forkCopyID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(copyContent, []byte(lines[4]+"\n")) {
		t.Fatalf("ligne sans sessionId modifiée :\n%s", copyContent)
	}
}

func TestForkTranscriptRefusesAToolCallWithoutItsResult(t *testing.T) {
	lines, _, offsetOf := forkSample()
	stillRunning := []byte(strings.Join(lines[:3], "\n") + "\n")
	if _, err := forkTranscript(stillRunning, offsetOf(2), id1, forkCopyID); !errors.Is(err, errForkPendingTool) {
		t.Fatalf("erreur %v, attendu errForkPendingTool", err)
	}
}

func TestForkTranscriptRefusesAnUnreadableKeptLine(t *testing.T) {
	lines, _, offsetOf := forkSample()
	lines[0] = `pas du JSON`
	damaged := []byte(strings.Join(lines, "\n") + "\n")
	if _, err := forkTranscript(damaged, offsetOf(5), id1, forkCopyID); !errors.Is(err, errForkUnreadable) {
		t.Fatalf("erreur %v, attendu errForkUnreadable", err)
	}
}

func TestForkTranscriptIgnoresALineStillBeingWrittenAfterTheCut(t *testing.T) {
	lines, _, offsetOf := forkSample()
	beingWritten := []byte(strings.Join(lines[:6], "\n") + "\n" + `{"type":"user","message":{"con`)
	copyContent, err := forkTranscript(beingWritten, offsetOf(5), id1, forkCopyID)
	valeurAttendue := 6
	if valeurObtenue := bytes.Count(copyContent, []byte("\n")); err != nil || valeurObtenue != valeurAttendue || !bytes.HasSuffix(copyContent, []byte("\n")) {
		t.Fatalf("%d lignes complètes (%v), attendu %d :\n%s", valeurObtenue, err, valeurAttendue, copyContent)
	}
}

// Garde du format : gld suppose que la CLI écrit sessionId sur chaque ligne d'un transcript (fork réel, CLI 2.1.358).
func TestCliForkFixtureCarriesSessionIDOnEveryLine(t *testing.T) {
	fixture, err := os.ReadFile("testdata/fork/cli-fork.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	for lineNumber, line := range strings.Split(strings.TrimSpace(string(fixture)), "\n") {
		var entry struct{ SessionID string }
		if json.Unmarshal([]byte(line), &entry) != nil || entry.SessionID != forkCopyID {
			t.Fatalf("ligne %d sans sessionId attendu : %s", lineNumber+1, line)
		}
	}
}
