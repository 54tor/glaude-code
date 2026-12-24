package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

const idOrphelin = "99999999-9999-9999-9999-999999999999"

func TestScratchOrphansLaisseLesSessionsAvecTranscript(t *testing.T) {
	cfg := fixture(t)
	use(cfg)
	liveSessions = func() map[string]bool { return map[string]bool{} }
	tmp := t.TempDir()
	t.Setenv("CLAUDE_CODE_TMPDIR", tmp)
	put(t, filepath.Join(cfg, "projects", "-p", id1+".jsonl"), `{"cwd":"/p"}`+"\n", old)
	put(t, filepath.Join(baseTemp(), "-p", id1, "a.txt"), "x", old)
	put(t, filepath.Join(baseTemp(), "-p", idOrphelin, "b.txt"), "x", old)
	orphans, err := scratchOrphans()
	if err != nil || len(orphans) != 1 || filepath.Base(orphans[0].path) != idOrphelin {
		t.Fatalf("valeurObtenue=%v err=%v, valeurAttendue=[%s]", orphans, err, idOrphelin)
	}
}

func TestScratchOrphansEpargneLaSessionVivante(t *testing.T) {
	use(fixture(t))
	liveSessions = func() map[string]bool { return map[string]bool{idOrphelin: true} }
	tmp := t.TempDir()
	t.Setenv("CLAUDE_CODE_TMPDIR", tmp)
	put(t, filepath.Join(baseTemp(), "-p", idOrphelin, "b.txt"), "x", old)
	if orphans, _ := scratchOrphans(); len(orphans) != 0 {
		t.Fatalf("valeurObtenue=%v, valeurAttendue=aucun", orphans)
	}
}

func baseTemp() string {
	bases, _ := scratchDirs("", "")
	return bases[0]
}

func TestScratchOrphansIgnoreUneBaseLienSymbolique(t *testing.T) {
	use(fixture(t))
	liveSessions = func() map[string]bool { return map[string]bool{} }
	tmp := t.TempDir()
	t.Setenv("CLAUDE_CODE_TMPDIR", tmp)
	cible := t.TempDir()
	put(t, filepath.Join(cible, "-p", idOrphelin, "b.txt"), "x", old)
	if err := os.Symlink(cible, baseTemp()); err != nil {
		t.Skip("liens symboliques indisponibles")
	}
	if orphans, _ := scratchOrphans(); len(orphans) != 0 {
		t.Fatalf("valeurObtenue=%v, valeurAttendue=aucun", orphans)
	}
}

// Tous les dossiers de configuration d'un même compte partagent <tmp>/claude-<uid>.
func TestScratchOrphansSparesSessionsOfOtherHomes(t *testing.T) {
	cfg, otherConfig := fixture(t), t.TempDir()
	use(cfg)
	t.Setenv("CLAUDE_CODE_TMPDIR", t.TempDir())
	const idAutreOuverte, idAutreCorbeille = "88888888-8888-8888-8888-888888888888", "77777777-7777-7777-7777-777777777777"
	put(t, homesFile(), `{"homes":[{"name":"pro","dir":"`+otherConfig+`","id":"x"}]}`, 0)
	put(t, filepath.Join(otherConfig, "projects", "-p", id4Autre+".jsonl"), "{}\n", old)
	put(t, filepath.Join(otherConfig, "sessions", "1.json"), `{"pid":`+strconv.Itoa(os.Getpid())+`,"sessionId":"`+idAutreOuverte+`"}`, 0)
	put(t, filepath.Join(otherConfig, "gld-web-trash", "sessions", idAutreCorbeille, idAutreCorbeille+".jsonl"), "{}\n", old)
	for _, sessionID := range []string{id4Autre, idAutreOuverte, idAutreCorbeille} {
		put(t, filepath.Join(baseTemp(), "-p", sessionID, "a.txt"), "x", old)
	}
	if orphans, err := scratchOrphans(); err != nil || len(orphans) != 0 {
		t.Fatalf("valeurObtenue=%v err=%v, valeurAttendue=aucun", orphans, err)
	}
}

const id4Autre = "66666666-6666-6666-6666-666666666666"

func TestScratchOrphansSparesTrashedSession(t *testing.T) {
	use(fixture(t))
	t.Setenv("CLAUDE_CODE_TMPDIR", t.TempDir())
	put(t, filepath.Join(trashSessionPath(idOrphelin), idOrphelin+".jsonl"), "{}\n", old)
	put(t, filepath.Join(baseTemp(), "-p", idOrphelin, "b.txt"), "x", old)
	if orphans, _ := scratchOrphans(); len(orphans) != 0 {
		t.Fatalf("valeurObtenue=%v, valeurAttendue=aucun", orphans)
	}
}

func TestScratchOrphansRefusesWhenTheHomesFileIsUnreadable(t *testing.T) {
	use(fixture(t))
	t.Setenv("CLAUDE_CODE_TMPDIR", t.TempDir())
	put(t, homesFile(), "{", 0)
	put(t, filepath.Join(baseTemp(), "-p", idOrphelin, "b.txt"), "x", old)
	if orphans, err := scratchOrphans(); err == nil {
		t.Fatalf("valeurObtenue=%v sans erreur, valeurAttendue=refus", orphans)
	}
}
