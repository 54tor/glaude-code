package main

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

func TestReviewFileDiffOfAModifiedAndARenamedFile(t *testing.T) {
	repo := reviewRepo(t)
	writeReviewFile(t, repo, "garde.txt", "un\nDEUX\ntrois\n")
	git(t, repo, "mv", "ancien.txt", "nouveau.txt")
	writeReviewFile(t, repo, "nouveau.txt", strings.Repeat("ligne stable\n", 20)+"ajout\n")

	modified, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, "garde.txt")
	hasExpectedLines := strings.Contains(modified.Diff, "@@") && strings.Contains(modified.Diff, "\n-deux") && strings.Contains(modified.Diff, "\n+DEUX")
	if err != nil || !hasExpectedLines || modified.Binary || modified.Truncated {
		t.Fatalf("diff modifié (%v) : %+v", err, modified)
	}
	renamed, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, "nouveau.txt")
	if err != nil || !strings.Contains(renamed.Diff, "rename from ancien.txt") || !strings.Contains(renamed.Diff, "\n+ajout") {
		t.Fatalf("diff renommé (%v) : %+v", err, renamed)
	}
}

func TestReviewFileDiffOfUntrackedBinaryAndLongFiles(t *testing.T) {
	repo := reviewRepo(t)
	writeReviewFile(t, repo, "-tiret.txt", "alpha\nbeta\n")
	writeReviewFile(t, repo, "image.bin", "\x00\x01\x02binaire\x00")
	writeReviewFile(t, repo, "long.txt", strings.Repeat("ligne\n", 2500))

	untracked, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, "-tiret.txt")
	if err != nil || !strings.HasSuffix(untracked.Diff, "@@ -0,0 +1,2 @@\n+alpha\n+beta") {
		t.Fatalf("diff non suivi (%v) : %+v", err, untracked)
	}
	binary, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, "image.bin")
	if err != nil || !binary.Binary || binary.Diff != "" {
		t.Fatalf("diff binaire (%v) : %+v", err, binary)
	}
	long, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, "long.txt")
	valeurAttendue := reviewDiffLinesMax
	if valeurObtenue := strings.Count(long.Diff, "\n") + 1; err != nil || !long.Truncated || valeurObtenue != valeurAttendue {
		t.Fatalf("diff long (%v) : %d lignes, tronqué %v, attendu %d", err, valeurObtenue, long.Truncated, valeurAttendue)
	}
}

func TestReviewFileDiffRefusesAPathOutsideTheChangedFiles(t *testing.T) {
	repo := reviewRepo(t)
	writeReviewFile(t, repo, "garde.txt", "un\nDEUX\ntrois\n")
	for _, refusedPath := range []string{"../secret", "/etc/passwd", "ancien.txt", "", "--output=x"} {
		if _, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, refusedPath); err == nil {
			t.Errorf("%q : diff accepté", refusedPath)
		}
	}
}

// Un dépôt qui ne nous appartient pas peut mettre une commande dans core.fsmonitor ou dans un pilote de diff : la revue ne
// doit jamais l'exécuter.
func TestReviewNeverRunsCommandsFromTheRepositoryConfig(t *testing.T) {
	repo := reviewRepo(t)
	marker := filepath.Join(t.TempDir(), "execute")
	hook := filepath.Join(t.TempDir(), "piege.sh")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "config", "core.fsmonitor", hook)
	git(t, repo, "config", "diff.piege.textconv", hook)
	git(t, repo, "config", "diff.external", hook)
	git(t, repo, "config", "filter.piege.clean", hook)
	git(t, repo, "config", "filter.piege.process", hook)
	git(t, repo, "config", "filter.piege.required", "true")
	git(t, repo, "config", "log.showSignature", "true")
	git(t, repo, "config", "gpg.program", hook)
	signedCommit := "tree " + git(t, repo, "rev-parse", "HEAD^{tree}") + "\nparent " + git(t, repo, "rev-parse", "HEAD") +
		"\nauthor t <t@t> 1700000000 +0000\ncommitter t <t@t> 1700000000 +0000\n" +
		"gpgsig -----BEGIN PGP SIGNATURE-----\n \n abc\n -----END PGP SIGNATURE-----\n\nsigne\n"
	hashObject := exec.Command("git", "-C", repo, "hash-object", "-t", "commit", "-w", "--stdin")
	hashObject.Stdin = strings.NewReader(signedCommit)
	signedHash, err := hashObject.Output()
	if err != nil {
		t.Fatal(err)
	}
	git(t, repo, "update-ref", "HEAD", strings.TrimSpace(string(signedHash)))
	git(t, repo, "config", "filter.a=b.clean", hook)
	git(t, repo, "config", "filter.a=b.required", "true")
	gitConfigPath := filepath.Join(repo, ".git", "config")
	gitConfig, _ := os.ReadFile(gitConfigPath)
	if err := os.WriteFile(gitConfigPath, append(gitConfig, []byte("[filter \"\"]\n\tclean = "+hook+"\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	writeReviewFile(t, repo, ".gitattributes", "*.txt diff=piege filter=piege\nancien.txt filter=a=b\nparti.txt filter=\n")
	writeReviewFile(t, repo, "ancien.txt", "change\n")
	writeReviewFile(t, repo, "parti.txt", "change\n")
	writeReviewFile(t, repo, "garde.txt", "un\nDEUX\ntrois\n")
	writeReviewFile(t, repo, "neuf.txt", "neuf\n")

	if commits := reviewCommits(repo); len(commits) != 2 {
		t.Fatalf("commits proposés : %+v", commits)
	}
	if _, _, err := reviewFiles(repo, ReviewBase{Kind: "head"}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"garde.txt", "neuf.txt", "ancien.txt", "parti.txt"} {
		if _, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("une commande de la configuration du dépôt a été exécutée")
	}
}

// reviewHarness : le serveur de test, dont le dossier de la session id1 est un dépôt réel ; la session a édité garde.txt.
func reviewHarness(t *testing.T) (handler http.Handler, repo string) {
	t.Helper()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git absent")
	}
	handler, cfg, repo := web(t)
	// web vide le PATH : seul git y est remis.
	gitOnlyDir := t.TempDir()
	if err := os.Symlink(gitPath, filepath.Join(gitOnlyDir, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", gitOnlyDir)
	git(t, repo, "init", "-q", "-b", "main")
	writeReviewFile(t, repo, "garde.txt", "un\ndeux\ntrois\n")
	writeReviewFile(t, repo, "autre.txt", "x\n")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "depart")
	writeReviewFile(t, repo, "garde.txt", "un\nDEUX\ntrois\n")
	writeReviewFile(t, repo, "autre.txt", "y\n")
	put(t, filepath.Join(cfg, "projects", "-p", id1+".jsonl"),
		`{"type":"user","cwd":"`+repo+`","message":{"content":"corrige"}}`+"\n"+
			touchedToolLine("Edit", "file_path", filepath.Join(repo, "garde.txt"))+"\n", old)
	return handler, repo
}

func reviewURL(suffix string, query url.Values) string {
	query.Set("dir", "-p")
	return "/v1/sessions/" + id1 + "/review" + suffix + "?" + query.Encode()
}

func TestReviewRouteListsFilesAndMarksThoseTheSessionEdited(t *testing.T) {
	handler, repo := reviewHarness(t)
	statusCode, response, raw := call(t, handler, "GET", reviewURL("", url.Values{}), "")
	if statusCode != 200 || response["repo"] != repo || response["base"] != "head" {
		t.Fatalf("réponse %d : %s", statusCode, raw)
	}
	bases, _ := response["bases"].(map[string]any)
	commits, _ := response["commits"].([]any)
	if bases["upstream"] != false || len(commits) != 1 {
		t.Fatalf("bases %v, commits %v", bases, commits)
	}
	touchedByPath := map[string]any{}
	files, _ := response["files"].([]any)
	for _, rawFile := range files {
		file, _ := rawFile.(map[string]any)
		touchedByPath[file["path"].(string)] = file["touched"]
	}
	if len(touchedByPath) != 2 || touchedByPath["garde.txt"] != true || touchedByPath["autre.txt"] != false {
		t.Fatalf("fichiers %v", touchedByPath)
	}
}

func TestReviewDiffRouteReturnsOneFile(t *testing.T) {
	handler, _ := reviewHarness(t)
	statusCode, response, raw := call(t, handler, "GET", reviewURL("/diff", url.Values{"path": {"garde.txt"}}), "")
	diff, _ := response["diff"].(string)
	if statusCode != 200 || !strings.Contains(diff, "\n+DEUX") || response["binary"] != false {
		t.Fatalf("réponse %d : %s", statusCode, raw)
	}
}

func TestReviewRoutesRefuseForeignRepositoriesAndPaths(t *testing.T) {
	handler, _ := reviewHarness(t)
	foreignRepo := reviewRepo(t)
	status(t, handler, "GET", reviewURL("", url.Values{"repo": {foreignRepo}}), "", 400)
	status(t, handler, "GET", reviewURL("/diff", url.Values{"repo": {foreignRepo}, "path": {"garde.txt"}}), "", 400)
	status(t, handler, "GET", reviewURL("/diff", url.Values{"path": {"../x"}}), "", 400)
	status(t, handler, "GET", reviewURL("", url.Values{"base": {"upstream"}}), "", 400)
	status(t, handler, "GET", "/v1/sessions/"+id2+"/review?dir=-p", "", 400)
}

// Le diff montre le contenu des fichiers (droit fs_read, comme l'espace de travail) ; la liste dépend du transcript de la
// session (droit sessions_read, comme la lecture d'une conversation).
func TestReviewReadRoutesRightsAndGuests(t *testing.T) {
	valeurAttendue := map[string]Right{
		"GET /v1/sessions/{id}/review": RightSessionsRead, "GET /v1/sessions/{id}/review/diff": RightFsRead,
	}
	for pattern, right := range valeurAttendue {
		if guestRoutes[pattern] || routeRights[pattern] != right {
			t.Errorf("%s : invité %v, droit %v, attendu %v", pattern, guestRoutes[pattern], routeRights[pattern], right)
		}
	}
}

// Le home et la config Claude sont interdits à l'espace de travail : la revue n'y lance pas git non plus.
func TestReviewIgnoresRepositoriesForbiddenToTheWorkspace(t *testing.T) {
	handler, _ := reviewHarness(t)
	home, _ := os.UserHomeDir()
	git(t, home, "init", "-q", "-b", "main")
	writeReviewFile(t, home, "secret.txt", "x\n")
	put(t, filepath.Join(home, ".claude", "projects", "-p", id1+".jsonl"),
		`{"type":"user","cwd":"`+home+`","message":{"content":"corrige"}}`+"\n", old)
	_, response, raw := call(t, handler, "GET", reviewURL("", url.Values{}), "")
	repos, _ := response["repos"].([]any)
	if slices.Contains(repos, any(home)) || response["repo"] == home {
		t.Fatalf("dépôt interdit proposé : %s", raw)
	}
	status(t, handler, "GET", reviewURL("/diff", url.Values{"repo": {home}, "path": {"secret.txt"}}), "", 400)
}

// Les filtres du compte sont neutralisés eux aussi : un réglage local du dépôt (lfs.extension.*) peut leur faire lancer une
// commande.
func TestReviewFilterEnvNeutralisesEveryFilter(t *testing.T) {
	repo := reviewRepo(t)
	t.Setenv("HOME", t.TempDir())
	home, _ := os.UserHomeDir()
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[filter \"compte\"]\n\tclean = cat\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitConfigPath := filepath.Join(repo, ".git", "config")
	gitConfig, _ := os.ReadFile(gitConfigPath)
	localFilters := "[filter \"depot\"]\n\tclean = cat\n[filter \"a=b\"]\n\tprocess = cat\n[filter \"\xffz\"]\n\tsmudge = cat\n[filter \"\"]\n\tclean = cat\n"
	if err := os.WriteFile(gitConfigPath, append(gitConfig, []byte(localFilters)...), 0o644); err != nil {
		t.Fatal(err)
	}
	environment, err := reviewFilterEnv(repo)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(environment, "\n")
	for _, neutralisedKey := range []string{"=filter.compte.clean", "=filter.depot.clean", "=filter.a=b.process", "=filter.\xffz.clean", "=filter..clean"} {
		if !strings.Contains(joined, neutralisedKey+"\n") {
			t.Errorf("%q non neutralisé :\n%q", neutralisedKey, joined)
		}
	}
}

// core.worktree ferait lire à git un autre dossier que celui qu'on a vérifié : un tel dépôt n'est pas proposé.
func TestReviewIgnoresARepositoryWhoseWorktreeIsElsewhere(t *testing.T) {
	handler, repo := reviewHarness(t)
	elsewhere := t.TempDir()
	writeReviewFile(t, elsewhere, "garde.txt", "contenu d'ailleurs\n")
	git(t, repo, "config", "core.worktree", elsewhere)
	_, response, raw := call(t, handler, "GET", reviewURL("", url.Values{}), "")
	if repos, _ := response["repos"].([]any); len(repos) != 0 {
		t.Fatalf("dépôt au dossier de travail déplacé proposé : %s", raw)
	}
	status(t, handler, "GET", reviewURL("/diff", url.Values{"repo": {repo}, "path": {"garde.txt"}}), "", 400)
}

func TestGitVersionAtLeast(t *testing.T) {
	versions := map[string]bool{
		"git version 2.56.1": true, "git version 2.31.0": true, "git version 2.30.9": false, "git version 1.9.5": false,
		"git version 3.0.0": true, "git version 2.39.5 (Apple Git-154)": true, "": false, "n'importe quoi": false,
	}
	for versionOutput, valeurAttendue := range versions {
		if valeurObtenue := gitVersionAtLeast(versionOutput, 2, 31); valeurObtenue != valeurAttendue {
			t.Errorf("%q : %v, attendu %v", versionOutput, valeurObtenue, valeurAttendue)
		}
	}
}

// Un fichier .git peut renvoyer vers le dépôt d'un dossier interdit (le home) : ses versions enregistrées seraient lisibles.
func TestReviewIgnoresARepositoryWhoseGitDirBelongsToAForbiddenRoot(t *testing.T) {
	handler, repo := reviewHarness(t)
	home, _ := os.UserHomeDir()
	git(t, home, "init", "-q", "-b", "main")
	writeReviewFile(t, home, "secret.txt", "x\n")
	git(t, home, "add", "secret.txt")
	git(t, home, "commit", "-q", "-m", "secret")
	if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
		t.Fatal(err)
	}
	writeReviewFile(t, repo, ".git", "gitdir: "+filepath.Join(home, ".git")+"\n")
	_, response, raw := call(t, handler, "GET", reviewURL("", url.Values{}), "")
	if repos, _ := response["repos"].([]any); len(repos) != 0 {
		t.Fatalf("dépôt dont le .git appartient au home proposé : %s", raw)
	}
}

// Seul un dépôt dont git lit les objets sur place est revu : <dépôt>/.git, ou un worktree lié dont le dépôt principal est
// lui-même autorisé.
func TestIsReviewableRepoAcceptsAPlainRepositoryAndItsLinkedWorktree(t *testing.T) {
	repo := reviewRepo(t)
	worktree := filepath.Join(t.TempDir(), "arbre")
	git(t, repo, "worktree", "add", "-q", "-b", "essai", worktree)
	if !isReviewableRepo(repo) || !isReviewableRepo(worktree) {
		t.Fatalf("dépôt %v, worktree lié %v : les deux devraient être revus", isReviewableRepo(repo), isReviewableRepo(worktree))
	}
	writeReviewFile(t, worktree, "garde.txt", "un\nDEUX\ntrois\n")
	if files, _, err := reviewFiles(worktree, ReviewBase{Kind: "head"}); err != nil || reviewStatuses(files)["garde.txt"] != "M" {
		t.Fatalf("diff du worktree : %v, %v", files, err)
	}
}

func TestIsReviewableRepoRefusesObjectsReadFromElsewhere(t *testing.T) {
	foreign := reviewRepo(t)
	refusedSetups := map[string]func(repo string){
		"alternates": func(repo string) {
			writeReviewFile(t, filepath.Join(repo, ".git", "objects", "info"), "alternates", filepath.Join(foreign, ".git", "objects")+"\n")
		},
		"dossier objects en lien symbolique": func(repo string) {
			objects := filepath.Join(repo, ".git", "objects")
			if err := os.Rename(objects, objects+".vrai"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(foreign, ".git", "objects"), objects); err != nil {
				t.Fatal(err)
			}
		},
		"dossier refs en lien symbolique": func(repo string) {
			refs := filepath.Join(repo, ".git", "refs")
			if err := os.Rename(refs, refs+".vrai"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(foreign, ".git", "refs"), refs); err != nil {
				t.Fatal(err)
			}
		},
		"fichier .git vers un dossier git étranger": func(repo string) {
			if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
				t.Fatal(err)
			}
			writeReviewFile(t, repo, ".git", "gitdir: "+filepath.Join(foreign, ".git")+"\n")
		},
		"objects/pack en lien symbolique": func(repo string) {
			replaceBySymlink(t, filepath.Join(repo, ".git", "objects", "pack"), filepath.Join(foreign, ".git", "objects", "pack"))
		},
		"dossier d'objets à deux caractères en lien symbolique": func(repo string) {
			fanOuts, _ := filepath.Glob(filepath.Join(repo, ".git", "objects", "[0-9a-f][0-9a-f]"))
			if len(fanOuts) == 0 {
				t.Fatal("aucun dossier d'objets")
			}
			replaceBySymlink(t, fanOuts[0], filepath.Join(foreign, ".git", "objects", "pack"))
		},
		"refs/heads en lien symbolique": func(repo string) {
			replaceBySymlink(t, filepath.Join(repo, ".git", "refs", "heads"), filepath.Join(foreign, ".git", "refs", "heads"))
		},
		"packed-refs en lien symbolique": func(repo string) {
			writeReviewFile(t, foreign, "refs-etrangeres", "")
			if err := os.Symlink(filepath.Join(foreign, "refs-etrangeres"), filepath.Join(repo, ".git", "packed-refs")); err != nil {
				t.Fatal(err)
			}
		},
		"fichier .git vers l'entrée de worktree d'un autre dossier": func(repo string) {
			registered := filepath.Join(t.TempDir(), "arbre")
			git(t, foreign, "worktree", "add", "-q", "-b", "essai-"+filepath.Base(repo), registered)
			if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
				t.Fatal(err)
			}
			writeReviewFile(t, repo, ".git", "gitdir: "+filepath.Join(foreign, ".git", "worktrees", "arbre")+"\n")
		},
		"dossier .git en lien symbolique": func(repo string) {
			if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(foreign, ".git"), filepath.Join(repo, ".git")); err != nil {
				t.Fatal(err)
			}
		},
	}
	for caseName, setUp := range refusedSetups {
		repo := reviewRepo(t)
		if err := os.MkdirAll(filepath.Join(repo, ".git", "objects", "info"), 0o755); err != nil {
			t.Fatal(err)
		}
		setUp(repo)
		if isReviewableRepo(repo) {
			t.Errorf("%s : dépôt accepté", caseName)
		}
	}
}

func TestIsReviewableRepoRefusesAWorktreeOfAForbiddenRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git absent")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	git(t, home, "init", "-q", "-b", "main")
	writeReviewFile(t, home, "secret.txt", "x\n")
	git(t, home, "add", "secret.txt")
	git(t, home, "commit", "-q", "-m", "secret")
	worktree := filepath.Join(t.TempDir(), "arbre")
	git(t, home, "worktree", "add", "-q", "-b", "essai", worktree)
	if isReviewableRepo(worktree) {
		t.Fatal("worktree d'un dépôt interdit accepté")
	}
}

func replaceBySymlink(t *testing.T, path, target string) {
	t.Helper()
	if err := os.Rename(path, path+".vrai"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

func TestHasNoSymlinkToleratesOnlyAMissingRoot(t *testing.T) {
	dir := t.TempDir()
	if !hasNoSymlink(filepath.Join(dir, "absent")) || !hasNoSymlink(dir) {
		t.Fatal("dossier absent ou vide refusé")
	}
	if err := os.Symlink(filepath.Join(dir, "nulle-part"), filepath.Join(dir, "lien")); err != nil {
		t.Fatal(err)
	}
	if hasNoSymlink(dir) {
		t.Fatal("lien symbolique cassé accepté")
	}
}

// Un nom de fichier n'est pas un motif : « [id] » désigne ce dossier, « :x » ce fichier.
func TestReviewFileDiffReadsPathsLiterally(t *testing.T) {
	repo := reviewRepo(t)
	paths := []string{"[id]/page.ts", "i/page.ts", ":x.ts"}
	for _, dir := range []string{"[id]", "i"} {
		if err := os.Mkdir(filepath.Join(repo, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range paths {
		writeReviewFile(t, repo, path, "avant\n")
	}
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "pages")
	for _, path := range paths {
		writeReviewFile(t, repo, path, "après\n")
	}
	for _, path := range paths {
		fileDiff, err := reviewFileDiff(repo, ReviewBase{Kind: "head"}, path)
		fileCount := strings.Count(fileDiff.Diff, "diff --git ")
		if err != nil || fileCount != 1 || !strings.Contains(fileDiff.Diff, "+++ b/"+path) {
			t.Errorf("%s : %d fichier(s) dans le diff, attendu 1 (%v)\n%s", path, fileCount, err, fileDiff.Diff)
		}
	}
}

// Le diff ne vérifie que le dépôt demandé, avec les mêmes refus que la liste.
func TestRequestedReviewRepoKeepsTheRefusalsOfTheList(t *testing.T) {
	sessionDir := t.TempDir()
	for _, name := range []string{"sain", "emprunte"} {
		if err := os.Rename(reviewRepo(t), filepath.Join(sessionDir, name)); err != nil {
			t.Fatal(err)
		}
	}
	safeRepo, borrowingRepo, foreignRepo := filepath.Join(sessionDir, "sain"), filepath.Join(sessionDir, "emprunte"), reviewRepo(t)
	writeReviewFile(t, borrowingRepo, ".git/objects/info/alternates", filepath.Join(foreignRepo, ".git", "objects")+"\n")

	expectedRepos := map[string][]string{safeRepo: {safeRepo}, borrowingRepo: nil, foreignRepo: nil, "": {safeRepo}}
	for requestedRepo, valeurAttendue := range expectedRepos {
		if valeurObtenue := requestedReviewRepo(sessionDir, requestedRepo); !slices.Equal(valeurObtenue, valeurAttendue) {
			t.Errorf("dépôt %q : %v, attendu %v", requestedRepo, valeurObtenue, valeurAttendue)
		}
	}
}
