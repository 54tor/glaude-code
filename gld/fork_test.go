package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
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

const forkTestDir = "-p"

// forkHarness : le serveur de test, dont la session id1 porte le transcript de forkSample.
func forkHarness(t *testing.T) (handler http.Handler, cfg string, original []byte, offsetOf func(int) int64) {
	t.Helper()
	handler, cfg, _ = web(t)
	_, original, offsetOf = forkSample()
	put(t, filepath.Join(cfg, "projects", forkTestDir, id1+".jsonl"), string(original), old)
	return handler, cfg, original, offsetOf
}

func forkBody(after int64) string {
	return fmt.Sprintf(`{"dir":%q,"after":%d}`, forkTestDir, after)
}

func forkPath() string { return "/v1/sessions/" + id1 + "/forks" }

func TestForkRouteCreatesAClosedCopyAndLeavesTheOriginalUntouched(t *testing.T) {
	handler, cfg, original, offsetOf := forkHarness(t)
	originalPath := filepath.Join(cfg, "projects", forkTestDir, id1+".jsonl")
	originalInfo, _ := os.Stat(originalPath)
	originalTitle := info(originalPath, originalInfo).Title

	statusCode, response, raw := call(t, handler, "POST", forkPath(), forkBody(offsetOf(2)))
	copyID, _ := response["id"].(string)
	if statusCode != 201 || !idRe.MatchString(copyID) || copyID == id1 || response["dir"] != forkTestDir {
		t.Fatalf("réponse %d : %s", statusCode, raw)
	}
	valeurAttendue := originalTitle + " (bifurcation)"
	if valeurObtenue := response["title"]; valeurObtenue != valeurAttendue {
		t.Fatalf("titre %q, attendu %q", valeurObtenue, valeurAttendue)
	}
	copyPath := filepath.Join(cfg, "projects", forkTestDir, copyID+".jsonl")
	copyContent, readErr := os.ReadFile(copyPath)
	expectedStart, _ := forkTranscript(original, offsetOf(2), id1, copyID)
	if readErr != nil || !bytes.HasPrefix(copyContent, expectedStart) {
		t.Fatalf("copie (%v) =\n%s", readErr, copyContent)
	}
	copyInfo, _ := os.Stat(copyPath)
	if info(copyPath, copyInfo).Title != valeurAttendue || copyInfo.Mode().Perm() != originalInfo.Mode().Perm() {
		t.Fatalf("titre lu %q, permissions %v", info(copyPath, copyInfo).Title, copyInfo.Mode().Perm())
	}
	if afterFork, _ := os.ReadFile(originalPath); !bytes.Equal(afterFork, original) {
		t.Fatal("l'originale a été modifiée")
	}
	origineAttendue := ForkOrigin{Session: id1, Dir: forkTestDir, After: offsetOf(2)}
	if origineObtenue := loadStore().Forks[copyID]; origineObtenue != origineAttendue {
		t.Fatalf("origine %+v, attendu %+v", origineObtenue, origineAttendue)
	}
}

func TestForkRouteAcceptsAnOpenSession(t *testing.T) {
	handler, _, _, offsetOf := forkHarness(t)
	liveSessions = func() map[string]bool { return map[string]bool{id1: true} }
	status(t, handler, "POST", forkPath(), forkBody(offsetOf(2)), 201)
}

func TestForkRouteRefusesWhatCannotBeForked(t *testing.T) {
	handler, cfg, original, offsetOf := forkHarness(t)
	status(t, handler, "POST", forkPath(), forkBody(offsetOf(2)+3), 400)
	status(t, handler, "POST", forkPath(), `{"dir":"-absent","after":0}`, 400)
	status(t, handler, "POST", "/v1/sessions/"+id2+"/forks", forkBody(0), 400)
	toolStillRunning := original[:offsetOf(3)]
	put(t, filepath.Join(cfg, "projects", forkTestDir, id1+".jsonl"), string(toolStillRunning), old)
	status(t, handler, "POST", forkPath(), forkBody(offsetOf(2)), 409)
	if transcripts, _ := filepath.Glob(filepath.Join(cfg, "projects", forkTestDir, "*.jsonl")); len(transcripts) != 1 {
		t.Fatalf("un refus a laissé une copie : %v", transcripts)
	}
}

func TestForkRouteMakesDistinctCopiesOfTheSameMessage(t *testing.T) {
	handler, _, _, offsetOf := forkHarness(t)
	_, first, _ := call(t, handler, "POST", forkPath(), forkBody(offsetOf(2)))
	_, second, _ := call(t, handler, "POST", forkPath(), forkBody(offsetOf(2)))
	if first["id"] == nil || first["id"] == second["id"] || len(loadStore().Forks) != 2 {
		t.Fatalf("copies %v et %v, origines %v", first["id"], second["id"], loadStore().Forks)
	}
}

func TestStateListsForksUntilTheCopyOrItsOriginIsGone(t *testing.T) {
	handler, cfg, _, offsetOf := forkHarness(t)
	_, created, _ := call(t, handler, "POST", forkPath(), forkBody(offsetOf(2)))
	copyID, _ := created["id"].(string)
	_, state, raw := call(t, handler, "GET", "/v1/state", "")
	listed, _ := state["forks"].(map[string]any)
	origin, _ := listed[copyID].(map[string]any)
	if origin["session"] != id1 || origin["dir"] != forkTestDir {
		t.Fatalf("origine absente de l'état : %s", raw)
	}
	status(t, handler, "PUT", "/v1/vgroups", `{"groups":[],"favs":[]}`, 204)
	if _, isKept := loadStore().Forks[copyID]; !isKept {
		t.Fatal("l'enregistrement des groupes a effacé les origines")
	}
	if err := os.Remove(filepath.Join(cfg, "projects", forkTestDir, id1+".jsonl")); err != nil {
		t.Fatal(err)
	}
	_, state, raw = call(t, handler, "GET", "/v1/state", "")
	if listed, _ := state["forks"].(map[string]any); len(listed) != 0 || len(loadStore().Forks) != 0 {
		t.Fatalf("origine supprimée encore listée : %s", raw)
	}
}

func TestForkRouteRefusesGuest(t *testing.T) {
	const pattern = "POST /v1/sessions/{id}/forks"
	if guestRoutes[pattern] || routeRights[pattern] != RightExec {
		t.Fatalf("%s : invité %v, droit %v", pattern, guestRoutes[pattern], routeRights[pattern])
	}
}
