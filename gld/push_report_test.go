package main

import (
	"os"
	"strings"
	"testing"
)

func TestPushReportTextNamesFailedRemoteAndKeepsOutputTail(t *testing.T) {
	oldRoot := root
	t.Cleanup(func() { root = oldRoot })
	root = t.TempDir() + "/projects"
	runID := "reportrun01"
	exitCode := 1
	status := PushRunStatus{ID: runID, Dir: "/depot", Branch: "main", Done: true, Remotes: []PushRemoteState{
		{Name: "origin", State: pushStateSucceeded},
		{Name: "miroir", State: pushStateFailed, Exit: &exitCode},
	}}
	if err := mkdirTrusted(pushRunDir(runID), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writePushStatus(status); err != nil {
		t.Fatal(err)
	}
	if err := rWriteAtomic(cfgDir(), pushRunFile(runID, pushRunLogFile), []byte("\x1b[31mhook refuse\x1b[0m\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	texteObtenu, err := pushReportText(status)
	if err != nil {
		t.Fatal(err)
	}

	_, cheminFichier, trouve := strings.Cut(strings.SplitN(texteObtenu, "\n\n", 3)[1], "\n@")
	if !trouve {
		t.Fatalf("référence @fichier absente de %q", texteObtenu)
	}
	contenuFichier, err := os.ReadFile(cheminFichier)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(texteObtenu, "hook refuse") || !strings.HasSuffix(cheminFichier, ".txt") {
		t.Errorf("la sortie de git doit être dans un .txt joint, pas inline : %q", texteObtenu)
	}
	if !strings.Contains(texteObtenu, "miroir") || !strings.Contains(string(contenuFichier), "hook refuse") {
		t.Errorf("remote en échec ou sortie absents : message %q, fichier %q", texteObtenu, contenuFichier)
	}
	if strings.Contains(texteObtenu, "origin") || strings.Contains(string(contenuFichier), "\x1b") {
		t.Errorf("remote réussi ou séquence ANSI présents : %q / %q", texteObtenu, contenuFichier)
	}
}

func TestPushOutputTailKeepsJournalBeyondOneReadChunk(t *testing.T) {
	oldRoot := root
	t.Cleanup(func() { root = oldRoot })
	root = t.TempDir() + "/projects"
	runID := "reportrun02"
	if err := mkdirTrusted(pushRunDir(runID), 0o700); err != nil {
		t.Fatal(err)
	}
	journal := "debut-hook\n" + strings.Repeat("x", 3*pushRunOutputChunk/2) + "\nfin-erreur\n"
	if err := rWriteAtomic(cfgDir(), pushRunFile(runID, pushRunLogFile), []byte(journal), 0o600); err != nil {
		t.Fatal(err)
	}

	valeurObtenue := pushOutputTail(runID)

	if !strings.HasPrefix(valeurObtenue, "debut-hook") || !strings.HasSuffix(valeurObtenue, "fin-erreur") {
		t.Errorf("début ou fin du journal perdus (longueur %d sur %d)", len(valeurObtenue), len(journal))
	}
}

func TestPushReportIsQueuedForAnOpenSession(t *testing.T) {
	use(t.TempDir())
	previousQueue, previousWaiting := queueSt, waitingKnown
	t.Cleanup(func() { queueSt, waitingKnown = previousQueue, previousWaiting })
	openAndIdle(t, id1)
	waitingKnown = func() ([]string, bool) { return []string{id1}, true } // compte aussi une session arrêtée sur une demande d'autorisation
	queue, err := openQueue(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	queueSt = queue
	exitCode := 1
	status := PushRunStatus{ID: "reportrun03", Dir: "/depot", Branch: "main", Session: id1, Done: true, Remotes: []PushRemoteState{{Name: "origin", State: pushStateFailed, Exit: &exitCode}}}
	if deliveryErr := deliverPushReport(status); deliveryErr != nil {
		t.Fatal(deliveryErr)
	}
	if valeurObtenue := len(queue.List(id1)); valeurObtenue != 1 {
		t.Fatalf("valeurObtenue=%d message en file, valeurAttendue=1", valeurObtenue)
	}
}
