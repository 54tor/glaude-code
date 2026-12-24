package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

const deadProcessID = 1 << 30

func putSessionFile(t *testing.T, fileName, sessionID, status string, processID int) {
	t.Helper()
	put(t, filepath.Join(cfgDir(), "sessions", fileName), fmt.Sprintf(`{"pid":%d,"sessionId":%q,"status":%q}`, processID, sessionID, status), old)
}

func TestShellWaitingSessionsKeepsOnlyWaitingSessionsBehindAShell(t *testing.T) {
	use(t.TempDir())
	putSessionFile(t, "1.json", id1, "shell", os.Getpid())
	putSessionFile(t, "2.json", id2, "idle", os.Getpid())
	valeurAttendue := []string{id1}
	if valeurObtenue := shellWaitingSessions([]string{id1, id2}); !reflect.DeepEqual(valeurObtenue, valeurAttendue) {
		t.Fatalf("obtenu %v, attendu %v", valeurObtenue, valeurAttendue)
	}
	if valeurObtenue := shellWaitingSessions([]string{id2}); len(valeurObtenue) != 0 {
		t.Fatalf("session avec un shell de fond listée alors qu'elle n'est pas en attente : %v", valeurObtenue)
	}
}

func TestShellWaitingSessionsIgnoresADeadProcess(t *testing.T) {
	if !pidProbe {
		t.Skip("sans /proc, le fichier de session fait foi")
	}
	use(t.TempDir())
	putSessionFile(t, "1.json", id1, "shell", deadProcessID)
	if valeurObtenue := shellWaitingSessions([]string{id1}); len(valeurObtenue) != 0 {
		t.Fatalf("session au processus mort listée : %v", valeurObtenue)
	}
}

func TestSessionLiveTellsAnIdleSessionBehindAShellFromAWaitingOne(t *testing.T) {
	web(t)
	putSessionFile(t, "1.json", id1, "shell", os.Getpid())
	behindShell := sessionLive("-p", id1)
	if !behindShell.Shell || behindShell.Status != "idle" || behindShell.Activity != L("srv.live.shell") || behindShell.Thinking {
		t.Fatalf("session derrière un shell de fond : %+v", behindShell)
	}
	putSessionFile(t, "1.json", id1, "idle", os.Getpid())
	waitingForMessage := sessionLive("-p", id1)
	if waitingForMessage.Shell || waitingForMessage.Activity != L("srv.live.waiting") {
		t.Fatalf("session qui attend un message : %+v", waitingForMessage)
	}
}

func TestStateListsWaitingSessionsBehindAShell(t *testing.T) {
	handler, _, _ := web(t)
	putSessionFile(t, "1.json", id1, "shell", os.Getpid())
	previousTTL := agentsTTL
	agentsTTL = time.Minute
	agentsMu.Lock()
	agentsOut, agentsErr, agentsAt = []byte(fmt.Sprintf(`[{"sessionId":%q,"status":"busy"}]`, id1)), nil, time.Now()
	agentsMu.Unlock()
	t.Cleanup(func() { agentsTTL = previousTTL; forgetAgents() })
	_, state, raw := call(t, handler, "GET", "/v1/state", "")
	if shellIDs := strs(state["shell"]); len(shellIDs) != 1 || shellIDs[0] != id1 {
		t.Fatalf("liste shell attendue [%s], réponse : %s", id1, raw)
	}
	if waitingIDs := strs(state["waiting"]); len(waitingIDs) != 1 || waitingIDs[0] != id1 {
		t.Fatalf("la session doit rester en attente : %v", waitingIDs)
	}
}

func TestShellWaitingSessionsReadsTheSessionFilesOnce(t *testing.T) {
	use(t.TempDir())
	putSessionFile(t, "1.json", id1, "shell", os.Getpid())
	putSessionFile(t, "2.json", id2, "shell", os.Getpid())
	putSessionFile(t, "3.json", id3, "idle", os.Getpid())
	valeurAttendue := map[string]string{id1: "shell", id2: "shell", id3: "idle"}
	if valeurObtenue := sessionFileStatuses(); !reflect.DeepEqual(valeurObtenue, valeurAttendue) {
		t.Fatalf("obtenu %v, attendu %v", valeurObtenue, valeurAttendue)
	}
	if valeurObtenue := shellWaitingSessions([]string{id1, id2, id3}); !reflect.DeepEqual(valeurObtenue, []string{id1, id2}) {
		t.Fatalf("sessions derrière un shell : %v", valeurObtenue)
	}
}
