package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAutoTitle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	os.WriteFile(path, []byte(`{"type":"user","message":{"content":"corrige le bug de login"}}`+"\n"), 0o600)
	old := titleRun
	defer func() { titleRun = old }()
	titleRun = func(string) (string, error) { return "  « Bug de login. »\n", nil }
	got, err := autoTitle(path)
	if err != nil || got != "Bug de login" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestLineMsgsSkipsMeta(t *testing.T) {
	meta := []byte(`{"type":"user","isMeta":true,"message":{"content":"Base directory for this skill: /x"}}`)
	if got := lineMsgs(meta, true); len(got) != 0 {
		t.Fatalf("message méta affiché : %v", got)
	}
	real := []byte(`{"type":"user","message":{"content":"bonjour"}}`)
	if got := lineMsgs(real, true); len(got) != 1 || got[0].T != "bonjour" {
		t.Fatalf("message normal perdu : %v", got)
	}
}

func TestLastSaid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	line := `{"type":"assistant","message":{"content":[{"type":"text","text":"Intro.\n\nSi vous préférez, dites-le."}]}}` + "\n"
	os.WriteFile(path, []byte(line), 0o600)
	if got := lastSaid(path); got != "Si vous préférez, dites-le." {
		t.Fatalf("got %q", got)
	}
}

func TestFlushTitlesWaitsForSessionEnd(t *testing.T) {
	old, oldLive, oldRoot := titleRun, liveSessions, root
	t.Cleanup(func() { titleRun, liveSessions, root = old, oldLive, oldRoot })
	cfg := t.TempDir()
	root = filepath.Join(cfg, "projects")
	dir := filepath.Join(root, "-p")
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, id1+".jsonl")
	os.WriteFile(path, []byte(`{"type":"user","message":{"content":"corrige le login"}}`+"\n"), 0o600)
	titleRun = func(string) (string, error) { return "Bug de login", nil }
	live := true
	liveSessions = func() map[string]bool { return map[string]bool{id1: live} }
	deferTitle(id1, path)
	flushTitles()
	if hasTitle(path) {
		t.Fatal("titre posé sur une session ouverte")
	}
	live = false
	flushTitles()
	if !hasTitle(path) {
		t.Fatal("titre non posé à la fin de la session")
	}
}

func TestLineMsgsShowsHumanQueuedCommandOnly(t *testing.T) {
	humanLine := []byte(`{"type":"attachment","timestamp":"2026-11-05T08:50:36.975Z","attachment":{"type":"queued_command","prompt":"un message tapé en cours de tour","origin":{"kind":"human"}}}`)
	messagesObtenus := lineMsgs(humanLine, false)
	if len(messagesObtenus) != 1 || messagesObtenus[0].R != "user" || messagesObtenus[0].T != "un message tapé en cours de tour" {
		t.Fatalf("message humain en file attendu, obtenu %+v", messagesObtenus)
	}
	notificationLine := []byte(`{"type":"attachment","attachment":{"type":"queued_command","prompt":"<task-notification>x</task-notification>","origin":{"kind":"task-notification"}}}`)
	if messagesObtenus := lineMsgs(notificationLine, false); len(messagesObtenus) != 0 {
		t.Fatalf("une notification de tâche ne doit pas s'afficher, obtenu %+v", messagesObtenus)
	}
}

func TestLastManualRenameWins(t *testing.T) {
	previousOpen, previousAsking, previousWaiting, previousSend := openFn, askingFn, waiting, sendFn
	t.Cleanup(func() {
		openFn, askingFn, waiting, sendFn = previousOpen, previousAsking, previousWaiting, previousSend
	})
	openFn = func() map[string]bool { return map[string]bool{idRenommages: true} }
	askingFn = func() []string { return nil }
	waiting = func() []string { return []string{idRenommages} }
	sentCommands := make(chan string, 2)
	sendFn = func(_, command string) error { sentCommands <- command; return nil }
	abandoned := make(chan struct{})
	sendWhenIdle(idRenommages, "/rename ancien", func() {}, func() { close(abandoned) })
	delivered := make(chan struct{}) // fermé après l'écriture au journal : rien ne tourne encore quand le test suivant change root
	sendWhenIdle(idRenommages, "/rename nouveau", func() { close(delivered) }, func() {})
	select {
	case <-abandoned:
	case <-time.After(3 * queueTick):
		t.Fatal("le renommage remplacé n'a pas été abandonné")
	}
	if valeurObtenue := <-sentCommands; valeurObtenue != "/rename nouveau" {
		t.Fatalf("valeurObtenue=%q, valeurAttendue=%q", valeurObtenue, "/rename nouveau")
	}
	<-delivered
}

const idRenommages = "55555555-5555-5555-5555-555555555555"
