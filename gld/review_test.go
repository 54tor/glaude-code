package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// reviewRepo : un dépôt réel avec un commit de départ (garde.txt, ancien.txt, parti.txt, .gitignore).
func reviewRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git absent")
	}
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	writeReviewFile(t, repo, "garde.txt", "un\ndeux\ntrois\n")
	writeReviewFile(t, repo, "ancien.txt", strings.Repeat("ligne stable\n", 20))
	writeReviewFile(t, repo, "parti.txt", "adieu\n")
	writeReviewFile(t, repo, ".gitignore", "ignore.log\n")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "depart")
	return repo
}

func writeReviewFile(t *testing.T, repo, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func reviewStatuses(files []ReviewFile) map[string]string {
	statuses := map[string]string{}
	for _, file := range files {
		statuses[file.Path] = file.Status
	}
	return statuses
}

func TestReviewFilesListsEveryKindOfChange(t *testing.T) {
	repo := reviewRepo(t)
	writeReviewFile(t, repo, "garde.txt", "un\nDEUX\ntrois\n")
	writeReviewFile(t, repo, "ajout.txt", "neuf\n")
	git(t, repo, "add", "ajout.txt")
	git(t, repo, "rm", "-q", "parti.txt")
	git(t, repo, "mv", "ancien.txt", "nouveau.txt")
	writeReviewFile(t, repo, "a b.txt", "espace\n")
	writeReviewFile(t, repo, `é"x.txt`, "accent\n")
	writeReviewFile(t, repo, "-tiret.txt", "tiret\n")
	writeReviewFile(t, repo, "ignore.log", "bruit\n")

	files, more, err := reviewFiles(repo, ReviewBase{Kind: "head"})
	if err != nil || more != 0 {
		t.Fatalf("reviewFiles : %v, surplus %d", err, more)
	}
	valeurAttendue := map[string]string{
		"garde.txt": "M", "ajout.txt": "A", "parti.txt": "D", "nouveau.txt": "R",
		"a b.txt": "?", `é"x.txt`: "?", "-tiret.txt": "?",
	}
	valeurObtenue := reviewStatuses(files)
	if len(valeurObtenue) != len(valeurAttendue) {
		t.Fatalf("fichiers %v, attendu %v", valeurObtenue, valeurAttendue)
	}
	for path, status := range valeurAttendue {
		if valeurObtenue[path] != status {
			t.Errorf("%s : état %q, attendu %q", path, valeurObtenue[path], status)
		}
	}
	for index, file := range files {
		if file.Path == "nouveau.txt" && file.From != "ancien.txt" {
			t.Errorf("renommage sans ancien nom : %+v", file)
		}
		if index > 0 && files[index-1].Path > file.Path {
			t.Errorf("liste non triée : %q avant %q", files[index-1].Path, file.Path)
		}
	}
}

func TestReviewFilesFollowTheChosenBase(t *testing.T) {
	repo := reviewRepo(t)
	startHash := git(t, repo, "rev-parse", "--short", "HEAD")
	writeReviewFile(t, repo, "garde.txt", "un\nDEUX\ntrois\n")
	git(t, repo, "commit", "-q", "-am", "suite")

	sinceHead, _, err := reviewFiles(repo, ReviewBase{Kind: "head"})
	if err != nil || len(sinceHead) != 0 {
		t.Fatalf("base head : %v, %v", sinceHead, err)
	}
	sinceCommit, _, err := reviewFiles(repo, ReviewBase{Kind: "commit", Commit: startHash})
	if err != nil || reviewStatuses(sinceCommit)["garde.txt"] != "M" {
		t.Fatalf("base commit : %v, %v", sinceCommit, err)
	}
	if commits := reviewCommits(repo); len(commits) != 2 || commits[0].Subject != "suite" {
		t.Fatalf("commits proposés : %+v", commits)
	}
}

func TestReviewRefRefusesAnUnavailableBase(t *testing.T) {
	repo := reviewRepo(t)
	refusedBases := map[string]ReviewBase{
		"sans branche amont": {Kind: "upstream"},
		"hash hors liste":    {Kind: "commit", Commit: "0123abc"},
		"hash mal formé":     {Kind: "commit", Commit: "--output=x"},
		"genre inconnu":      {Kind: "autre"},
	}
	for caseName, base := range refusedBases {
		if _, err := reviewRef(repo, base); !errors.Is(err, errReviewBaseUnavailable) {
			t.Errorf("%s : erreur %v", caseName, err)
		}
	}
}

func TestReviewFilesComparesToTheUpstreamBranch(t *testing.T) {
	repo := reviewRepo(t)
	bare := filepath.Join(t.TempDir(), "origine.git")
	git(t, repo, "init", "-q", "--bare", bare)
	git(t, repo, "remote", "add", "origin", bare)
	git(t, repo, "push", "-q", "-u", "origin", "main")
	writeReviewFile(t, repo, "garde.txt", "un\nDEUX\ntrois\n")
	git(t, repo, "commit", "-q", "-am", "non poussé")

	files, _, err := reviewFiles(repo, ReviewBase{Kind: "upstream"})
	if err != nil || reviewStatuses(files)["garde.txt"] != "M" {
		t.Fatalf("base upstream : %v, %v", files, err)
	}
}

func TestReviewFilesOfARepositoryWithoutCommit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git absent")
	}
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	writeReviewFile(t, repo, "premier.txt", "un\n")
	files, _, err := reviewFiles(repo, ReviewBase{Kind: "head"})
	if err != nil || reviewStatuses(files)["premier.txt"] != "?" {
		t.Fatalf("dépôt sans commit : %v, %v", files, err)
	}
}

func TestParseNameStatusReadsRenamesAndPlainEntries(t *testing.T) {
	valeurObtenue := parseNameStatus("M\x00a b.txt\x00R087\x00vieux.go\x00neuf.go\x00D\x00parti.txt\x00")
	valeurAttendue := []ReviewFile{
		{Path: "a b.txt", Status: "M"}, {Path: "neuf.go", Status: "R", From: "vieux.go"}, {Path: "parti.txt", Status: "D"},
	}
	if len(valeurObtenue) != len(valeurAttendue) {
		t.Fatalf("entrées %+v", valeurObtenue)
	}
	for index := range valeurAttendue {
		if valeurObtenue[index] != valeurAttendue[index] {
			t.Errorf("entrée %d : %+v, attendu %+v", index, valeurObtenue[index], valeurAttendue[index])
		}
	}
}
