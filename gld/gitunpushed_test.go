package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Chaque remote ne liste que les commits qu'il n'a pas ; un remote sans la branche les voit tous.
func TestGitUnpushedListsMissingCommitsPerRemote(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git absent")
	}
	root := t.TempDir()
	firstBare, secondBare, work := root+"/a.git", root+"/b.git", root+"/work"
	git(t, root, "init", "-q", "--bare", firstBare)
	git(t, root, "init", "-q", "--bare", secondBare)
	git(t, root, "init", "-q", "-b", "main", work)
	git(t, work, "remote", "add", "origin", firstBare)
	git(t, work, "remote", "add", "miroir", secondBare)
	git(t, work, "commit", "-q", "--allow-empty", "-m", "un")
	if output, err := gitPush(work, "origin"); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	git(t, work, "fetch", "-q", "origin")
	git(t, work, "commit", "-q", "--allow-empty", "-m", "deux")

	unpushed := gitUnpushed(work)
	totalsObtenus := map[string]int{}
	for _, remote := range unpushed {
		totalsObtenus[remote.Name] = remote.Total
	}
	totalsAttendus := map[string]int{"origin": 1, "miroir": 2}
	for name, totalAttendu := range totalsAttendus {
		if totalsObtenus[name] != totalAttendu {
			t.Errorf("%s : total %d, attendu %d (%+v)", name, totalsObtenus[name], totalAttendu, unpushed)
		}
	}
	for _, remote := range unpushed {
		isTrackedAttendu := remote.Name == "origin"
		if remote.Tracked != isTrackedAttendu {
			t.Errorf("%s : tracked %v, attendu %v", remote.Name, remote.Tracked, isTrackedAttendu)
		}
		if remote.Name == "origin" && (len(remote.Commits) != 1 || remote.Commits[0].Subject != "deux") {
			t.Errorf("origin : %+v", remote.Commits)
		}
	}
}

// log.showSignature et gpg.program viennent du dépôt : lister ses commits ne doit pas lancer la commande qu'il désigne.
func TestGitUnpushedNeverRunsTheSignatureProgramOfTheRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git absent")
	}
	work, marker := t.TempDir(), filepath.Join(t.TempDir(), "execute")
	program := filepath.Join(t.TempDir(), "gpg.sh")
	if err := os.WriteFile(program, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, work, "init", "-q", "-b", "main")
	git(t, work, "commit", "-q", "--allow-empty", "-m", "un")
	tree := strings.TrimSpace(git(t, work, "rev-parse", "HEAD^{tree}"))
	signedCommit := filepath.Join(t.TempDir(), "commit")
	content := "tree " + tree + "\nauthor a <a@example.com> 1 +0000\ncommitter a <a@example.com> 1 +0000\n" +
		"gpgsig -----BEGIN PGP SIGNATURE-----\n \n x\n -----END PGP SIGNATURE-----\n\nsigné\n"
	if err := os.WriteFile(signedCommit, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	commitHash := strings.TrimSpace(git(t, work, "hash-object", "-t", "commit", "-w", signedCommit))
	git(t, work, "update-ref", "HEAD", commitHash)
	git(t, work, "remote", "add", "origin", "https://example.com/x.git")
	git(t, work, "config", "log.showSignature", "true")
	git(t, work, "config", "gpg.program", program)

	unpushed := gitUnpushed(work)
	if len(unpushed) != 1 || len(unpushed[0].Commits) != 1 || unpushed[0].Commits[0].Subject != "signé" {
		t.Fatalf("commits obtenus : %+v", unpushed)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("gpg.program du dépôt exécuté")
	}
}
