package main

// Fichiers qu'une session a édités elle-même : ceux visés par ses outils d'écriture, sous-agents compris. Ce qu'une commande
// Bash a modifié n'y figure pas : rien dans le transcript ne le dit de façon fiable.

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
)

var writingToolPathFields = map[string]string{
	"Edit": "file_path", "Write": "file_path", "MultiEdit": "file_path", "NotebookEdit": "notebook_path",
}

type touchedToolPart struct {
	Type  string          `json:"type"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

func addTouchedPaths(transcriptContent []byte, touched map[string]bool) {
	toolUseMarker := []byte(`"tool_use"`)
	for position := 0; position < len(transcriptContent); {
		lineStop := lineEnd(transcriptContent, position)
		line := transcriptContent[position:lineStop]
		position = lineStop
		if !bytes.Contains(line, toolUseMarker) {
			continue
		}
		var entry rewindLine
		var parts []touchedToolPart
		if json.Unmarshal(line, &entry) != nil || json.Unmarshal(entry.Message.Content, &parts) != nil {
			continue
		}
		for _, part := range parts {
			pathField, isWritingTool := writingToolPathFields[part.Name]
			if part.Type != "tool_use" || !isWritingTool {
				continue
			}
			var input map[string]json.RawMessage
			var path string
			if json.Unmarshal(part.Input, &input) == nil && json.Unmarshal(input[pathField], &path) == nil && path != "" {
				touched[filepath.Clean(path)] = true
			}
		}
	}
}

// sessionTouchedPaths : chemins absolus édités par la session et par ses sous-agents (<session>/subagents/*.jsonl).
func sessionTouchedPaths(transcriptPath string) map[string]bool {
	touched := map[string]bool{}
	subagentTranscripts, _ := filepath.Glob(filepath.Join(strings.TrimSuffix(transcriptPath, ".jsonl"), "subagents", "*.jsonl"))
	for _, path := range append([]string{transcriptPath}, subagentTranscripts...) {
		if content, err := readTrusted(path); err == nil {
			addTouchedPaths(content, touched)
		}
	}
	return touched
}

// markTouched : un fichier renommé compte comme touché si la session a édité son ancien ou son nouveau nom.
func markTouched(files []ReviewFile, repoTop string, touched map[string]bool) {
	for fileIndex := range files {
		file := &files[fileIndex]
		file.Touched = touched[filepath.Join(repoTop, file.Path)] || (file.From != "" && touched[filepath.Join(repoTop, file.From)])
	}
}
