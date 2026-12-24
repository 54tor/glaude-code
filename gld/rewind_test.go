package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRewind(t *testing.T) {
	cfg := t.TempDir()
	use(cfg)
	path := filepath.Join(cfg, "projects", "-p", id1+".jsonl")
	ls := []string{
		`{"type":"user","message":{"content":"un"}}`,
		`{"type":"assistant","message":{"id":"a1","content":[{"type":"text","text":"je lance"}]}}`,
		`{"type":"assistant","message":{"id":"a1","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}`,
		`{"type":"assistant","message":{"id":"a2","content":[{"type":"text","text":"fini"}]}}`,
		`{"type":"user","message":{"content":"deux"}}`,
		`{"type":"custom-title","customTitle":"T"}`,
		`{"type":"assistant","message":{"id":"a3","content":[{"type":"text","text":"réponse"}]}}`,
	}
	put(t, path, strings.Join(ls, "\n")+"\n", old)

	// Clic sur « je lance » : l'appel d'outil du même message et son résultat restent, le titre aussi.
	count, err := rewind(path, int64(len(ls[0])+1))
	if err != nil || count != 3 {
		t.Fatalf("rewind = %d, %v", count, err)
	}
	data, _ := os.ReadFile(path)
	if want := strings.Join(append(ls[:4:4], ls[6]), "\n") + "\n"; string(data) != want {
		t.Fatalf("transcript =\n%s", data)
	}
	if _, err := rewind(path, 3); err == nil {
		t.Fatal("un décalage hors début de ligne doit être refusé")
	}
}

func TestConversationCutEndKeepsTheWholeAnswerAndItsToolResults(t *testing.T) {
	lines := []string{
		`{"type":"user","message":{"content":"un"}}`,
		`{"type":"assistant","message":{"id":"a1","content":[{"type":"text","text":"je lance"}]}}`,
		`{"type":"assistant","message":{"id":"a1","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}`,
		`{"type":"assistant","message":{"id":"a2","content":[{"type":"text","text":"fini"}]}}`,
		`{"type":"custom-title","customTitle":"T"}`,
	}
	content := []byte(strings.Join(lines, "\n") + "\n")
	offsetOf := func(lineIndex int) int64 {
		return int64(len(strings.Join(lines[:lineIndex], "\n")) + min(lineIndex, 1))
	}
	valeurAttendue := int(offsetOf(4))
	valeurObtenue, err := conversationCutEnd(content, offsetOf(1))
	if err != nil || valeurObtenue != valeurAttendue {
		t.Fatalf("fin de coupe %d (%v), attendu %d", valeurObtenue, err, valeurAttendue)
	}
	refusedOffsets := map[string]int64{
		"milieu d'une ligne": offsetOf(1) + 3, "négatif": -1, "hors du fichier": int64(len(content)), "ligne de titre": offsetOf(5),
	}
	for caseName, refusedOffset := range refusedOffsets {
		if _, refusedErr := conversationCutEnd(content, refusedOffset); refusedErr == nil {
			t.Errorf("%s : coupe acceptée", caseName)
		}
	}
}
