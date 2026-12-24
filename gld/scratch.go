package main

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

type scratchOrphan struct {
	base, path string
	kb         int64
}

func dirSizeKB(dir string) int64 {
	var total int64
	filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return nil
		}
		if info, infoErr := entry.Info(); infoErr == nil {
			total += info.Size()
		}
		return nil
	})
	return total / 1024
}

// scratchBases : racines temporaires réelles (ni lien symbolique, ni dossier d'un autre compte).
func scratchBases() []string {
	candidates, _ := scratchDirs("", "")
	var bases []string
	for _, base := range candidates {
		info, err := os.Lstat(base)
		if err == nil && info.IsDir() && ownedByMe(info) {
			bases = append(bases, base)
		}
	}
	return bases
}

// configDirsSharingTmp : <tmp>/claude-<uid> est commun à tous les homes du compte. Une liste de homes illisible est une erreur :
// les sessions d'un home inconnu passeraient pour des restes.
func configDirsSharingTmp() ([]string, error) {
	homesFiles := []string{homesFile()}
	if mainConfigDir := os.Getenv(ideMainCfgEnv); filepath.IsAbs(mainConfigDir) {
		homesFiles = append(homesFiles, filepath.Join(mainConfigDir, homesFileName))
	}
	for _, path := range homesFiles {
		if _, err := readHomesStrict(path); err != nil {
			return nil, err
		}
	}
	return cfgDirs(), nil
}

// hasTranscriptIn : le transcript existe dans l'un de ces dossiers, ou dans sa corbeille (la session peut être restaurée).
func hasTranscriptIn(configDirs []string, projectDir, sessionID string) bool {
	for _, configDir := range configDirs {
		for _, path := range []string{
			filepath.Join(configDir, "projects", projectDir, sessionID+".jsonl"),
			filepath.Join(sessionTrashIn(configDir), sessionID, sessionID+".jsonl"),
		} {
			if _, statErr := os.Stat(path); statErr == nil {
				return true
			}
		}
	}
	return false
}

// scratchOrphans : dossiers temporaires <base>/<projet>/<session> dont le transcript n'existe plus et dont la session n'est pas vivante.
func scratchOrphans() ([]scratchOrphan, error) {
	live, err := liveCheck()
	if err != nil {
		return nil, err
	}
	configDirs, err := configDirsSharingTmp()
	if err != nil {
		return nil, err
	}
	for _, configDir := range configDirs {
		for sessionID := range sessionFileStatusesIn(configDir) {
			live[sessionID] = true
		}
	}
	var orphans []scratchOrphan
	for _, base := range scratchBases() {
		projectEntries, _ := os.ReadDir(base)
		for _, projectEntry := range projectEntries {
			sessionEntries, _ := os.ReadDir(filepath.Join(base, projectEntry.Name()))
			for _, sessionEntry := range sessionEntries {
				sessionID := sessionEntry.Name()
				sessionInfo, infoErr := sessionEntry.Info()
				if infoErr != nil || !sessionEntry.IsDir() || !ownedByMe(sessionInfo) || !idRe.MatchString(sessionID) || live[sessionID] {
					continue
				}
				if hasTranscriptIn(configDirs, projectEntry.Name(), sessionID) {
					continue
				}
				path := filepath.Join(base, projectEntry.Name(), sessionID)
				orphans = append(orphans, scratchOrphan{base: base, path: path, kb: dirSizeKB(path)})
			}
		}
	}
	return orphans, nil
}

func routesScratch(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/scratch", func(responseWriter http.ResponseWriter, request *http.Request) {
		orphans, err := scratchOrphans()
		if err != nil {
			writeErr(responseWriter, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		var totalKB int64
		for _, orphan := range orphans {
			totalKB += orphan.kb
		}
		writeJSON(responseWriter, 200, map[string]any{"count": len(orphans), "kb": totalKB})
	})
	mux.HandleFunc("DELETE /v1/scratch", func(responseWriter http.ResponseWriter, request *http.Request) {
		sessionsMu.Lock()
		defer sessionsMu.Unlock()
		orphans, err := scratchOrphans()
		if err != nil {
			writeErr(responseWriter, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		var removedCount int
		var freedKB int64
		for _, orphan := range orphans {
			if rRemoveAll(orphan.base, orphan.path) == nil {
				removedCount++
				freedKB += orphan.kb
			}
		}
		journal("scratch-purge : %d dossier(s), %d Ko", removedCount, freedKB)
		writeJSON(responseWriter, 200, map[string]any{"count": removedCount, "kb": freedKB})
	})
}
