package main

import (
	"path/filepath"
	"testing"
)

func touchedToolLine(toolName, pathField, path string) string {
	return `{"type":"assistant","message":{"content":[{"type":"text","text":"je modifie"},{"type":"tool_use","id":"t","name":"` + toolName + `","input":{"` + pathField + `":"` + path + `"}}]}}`
}

func TestSessionTouchedPathsReadTheSessionAndItsSubagents(t *testing.T) {
	cfg := t.TempDir()
	use(cfg)
	transcriptPath := filepath.Join(cfg, "projects", "-p", id1+".jsonl")
	put(t, transcriptPath,
		touchedToolLine("Edit", "file_path", "/home/u/p/edite.go")+"\n"+
			"pas du JSON\n"+
			touchedToolLine("Read", "file_path", "/home/u/p/lu.go")+"\n"+
			touchedToolLine("Bash", "command", "sed -i s/a/b/ /home/u/p/bash.go")+"\n"+
			touchedToolLine("NotebookEdit", "notebook_path", "/home/u/p/carnet.ipynb")+"\n"+
			touchedToolLine("MultiEdit", "file_path", "/home/u/p/multi.go")+"\n", old)
	put(t, filepath.Join(cfg, "projects", "-p", id1, "subagents", "agent-a1.jsonl"),
		touchedToolLine("Write", "file_path", "/home/u/p/sous-agent.go")+"\n", old)
	put(t, filepath.Join(cfg, "projects", "-p", id1, "subagents", "agent-a1.meta.json"), `{"finished":true}`, old)

	valeurObtenue := sessionTouchedPaths(transcriptPath)
	valeurAttendue := []string{"/home/u/p/edite.go", "/home/u/p/carnet.ipynb", "/home/u/p/multi.go", "/home/u/p/sous-agent.go"}
	if len(valeurObtenue) != len(valeurAttendue) {
		t.Fatalf("chemins %v, attendu %v", valeurObtenue, valeurAttendue)
	}
	for _, path := range valeurAttendue {
		if !valeurObtenue[path] {
			t.Errorf("%s absent de %v", path, valeurObtenue)
		}
	}
}

func TestSessionTouchedPathsWithoutSubagents(t *testing.T) {
	cfg := t.TempDir()
	use(cfg)
	transcriptPath := filepath.Join(cfg, "projects", "-p", id1+".jsonl")
	put(t, transcriptPath, touchedToolLine("Write", "file_path", "/home/u/p/seul.go")+"\n", old)
	if valeurObtenue := sessionTouchedPaths(transcriptPath); len(valeurObtenue) != 1 || !valeurObtenue["/home/u/p/seul.go"] {
		t.Fatalf("chemins %v", valeurObtenue)
	}
}

func TestMarkTouchedMatchesTheExactFile(t *testing.T) {
	files := []ReviewFile{{Path: "a/x.go"}, {Path: "b/x.go"}, {Path: "nouveau.go", From: "ancien.go"}}
	markTouched(files, "/home/u/p", map[string]bool{"/home/u/p/a/x.go": true, "/home/u/p/ancien.go": true, "/home/u/autre/b/x.go": true})
	valeurAttendue := []bool{true, false, true}
	for index, file := range files {
		if file.Touched != valeurAttendue[index] {
			t.Errorf("%s : touché %v, attendu %v", file.Path, file.Touched, valeurAttendue[index])
		}
	}
}
