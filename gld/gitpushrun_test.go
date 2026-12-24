package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// La session pousse chaque remote à tour de rôle, journalise la sortie et laisse un état final lisible sans gld.
func TestRunPushSessionPushesRemotesInOrderAndRecordsStatus(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git absent")
	}
	oldRoot := root
	t.Cleanup(func() { root = oldRoot })
	root = filepath.Join(t.TempDir(), "projects")
	scratch := t.TempDir()
	firstBare, secondBare, work := scratch+"/a.git", scratch+"/b.git", scratch+"/work"
	git(t, scratch, "init", "-q", "--bare", firstBare)
	git(t, scratch, "init", "-q", "--bare", secondBare)
	git(t, scratch, "init", "-q", "-b", "main", work)
	git(t, work, "remote", "add", "origin", firstBare)
	git(t, work, "remote", "add", "miroir", secondBare)
	git(t, work, "commit", "-q", "--allow-empty", "-m", "un")

	runID := "testrun01"
	initial := PushRunStatus{ID: runID, Dir: work, Branch: "main", Remotes: []PushRemoteState{
		{Name: "origin", State: pushStatePending}, {Name: "miroir", State: pushStatePending}, {Name: "absent", State: pushStatePending}}}
	if err := mkdirTrusted(pushRunDir(runID), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writePushStatus(initial); err != nil {
		t.Fatal(err)
	}

	t.Chdir(scratch) // runPushSession change de dossier courant : le nettoyage de t.Chdir rétablit celui du test
	if exitCode := runPushSession(runID); exitCode != 0 {
		t.Fatalf("code de sortie %d", exitCode)
	}

	finalStatus, err := readPushStatus(runID)
	if err != nil {
		t.Fatal(err)
	}
	statesObtenus := []string{}
	for _, remote := range finalStatus.Remotes {
		statesObtenus = append(statesObtenus, remote.State)
	}
	statesAttendus := "succeeded,succeeded,failed"
	if !finalStatus.Done || strings.Join(statesObtenus, ",") != statesAttendus {
		t.Fatalf("done=%v états %v, attendu %s", finalStatus.Done, statesObtenus, statesAttendus)
	}
	headHash := git(t, work, "rev-parse", "HEAD")
	if git(t, secondBare, "rev-parse", "main") != headHash {
		t.Error("le second remote n'a pas reçu la branche")
	}
	loggedOutput, _ := readPushOutput(runID, 0)
	if len(loggedOutput) == 0 {
		t.Error("journal vide")
	}
}

// fakePushTmux : un tmux dont les sessions de poussée vivent jusqu'à kill-session.
func fakePushTmux(t *testing.T, aliveSessions ...string) (killed *[]string) {
	t.Helper()
	previousTmux := tmuxRun
	t.Cleanup(func() { tmuxRun = previousTmux })
	alive := map[string]bool{}
	for _, sessionName := range aliveSessions {
		alive["="+sessionName] = true
	}
	killed = &[]string{}
	tmuxRun = func(_ string, args ...string) (string, error) {
		target := args[len(args)-1]
		switch args[0] {
		case "has-session":
			if !alive[target] {
				return "", errors.New("no session")
			}
		case "kill-session":
			if !alive[target] {
				return "", errors.New("no session")
			}
			delete(alive, target)
			*killed = append(*killed, target)
		}
		return "", nil
	}
	return killed
}

func putPushRun(t *testing.T, status PushRunStatus) {
	t.Helper()
	if err := mkdirTrusted(pushRunDir(status.ID), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writePushStatus(status); err != nil {
		t.Fatal(err)
	}
}

func TestInterruptPushRunKillsItsTmuxSessionOnly(t *testing.T) {
	use(t.TempDir())
	killed := fakePushTmux(t, pushSessionName("testrun01"), pushSessionName("testrun02"))
	putPushRun(t, PushRunStatus{ID: "testrun01", Dir: "/home/u/depot", Branch: "main"})
	running, _ := loadPushRun("testrun01")
	if err := interruptPushRun(running); err != nil {
		t.Fatalf("interruption refusée : %v", err)
	}
	valeurAttendue := []string{"=" + pushSessionName("testrun01")}
	if !reflect.DeepEqual(*killed, valeurAttendue) {
		t.Fatalf("sessions tuées %v, attendu %v", *killed, valeurAttendue)
	}
	if interrupted, _ := loadPushRun("testrun01"); !interrupted.Interrupted || isPushRunActive(interrupted) {
		t.Fatalf("poussée encore active après interruption : %+v", interrupted)
	}
}

func TestInterruptPushRunRefusesAFinishedRun(t *testing.T) {
	use(t.TempDir())
	killed := fakePushTmux(t, pushSessionName("testrun01"))
	putPushRun(t, PushRunStatus{ID: "testrun01", Dir: "/home/u/depot", Branch: "main", Done: true})
	finished, _ := loadPushRun("testrun01")
	if err := interruptPushRun(finished); !errors.Is(err, errPushNotRunning) {
		t.Fatalf("erreur %v, attendu errPushNotRunning", err)
	}
	if len(*killed) != 0 {
		t.Fatalf("session tuée pour une poussée finie : %v", *killed)
	}
}

func TestInterruptPushRunRouteRejectsAnUnknownRun(t *testing.T) {
	handler, _, _ := web(t)
	fakePushTmux(t)
	status(t, handler, "DELETE", "/v1/git/push-runs/inconnue01/process", "", 404)
}

func TestSimultaneousPushRunsStartOnlyOnce(t *testing.T) {
	if !onPath("tmux") {
		t.Skip("tmux absent : startPushRun refuse avant le contrôle testé")
	}
	use(t.TempDir())
	previousTmux := tmuxRun
	t.Cleanup(func() { tmuxRun = previousTmux })
	var aliveSessions sync.Map
	tmuxRun = func(_ string, args ...string) (string, error) {
		switch args[0] {
		case "new-session":
			aliveSessions.Store("="+args[slices.Index(args, "-s")+1], true)
		case "has-session":
			if _, isAlive := aliveSessions.Load(args[len(args)-1]); !isAlive {
				return "", errors.New("no session")
			}
		}
		return "", nil
	}
	const demandes = 8
	resultats := make(chan error, demandes)
	for range demandes {
		go func() {
			_, err := startPushRun("/home/u/depot", []string{"origin"}, nil, false, PushRunStatus{})
			resultats <- err
		}()
	}
	valeurObtenue := 0
	for range demandes {
		err := <-resultats
		if err == nil {
			valeurObtenue++
		} else if !errors.Is(err, errPushRunning) {
			t.Errorf("erreur inattendue : %v", err)
		}
	}
	if valeurObtenue != 1 {
		t.Fatalf("poussées lancées : valeurObtenue=%d, valeurAttendue=1", valeurObtenue)
	}
}
