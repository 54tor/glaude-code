// Journal des modifications (~/.claude/gld-web.log) et corbeille de la zone Mémoire (~/.claude/gld-web-trash/) :
// un fichier de mémoire supprimé, ou remplacé par un enregistrement, y est d'abord copié, et reste restaurable.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var journalMu sync.Mutex

const (
	journalMaxBytes  = 10 << 20
	journalKeepBytes = 1 << 20
)

// journal ajoute une ligne horodatée ; une erreur d'écriture n'empêche jamais l'action elle-même.
func journal(format string, formatArgs ...any) {
	journalMu.Lock()
	defer journalMu.Unlock()
	journalPath := filepath.Join(cfgDir(), "gld-web.log")
	trimLogTail(journalPath, journalMaxBytes, journalKeepBytes)
	logFile, err := rOpenFile(cfgDir(), journalPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer logFile.Close()
	entryText := strings.ReplaceAll(fmt.Sprintf(format, formatArgs...), "\n", " ")
	fmt.Fprintf(logFile, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), entryText)
}

type Trashed struct {
	ID     string  `json:"id"` // nom du dossier dans la corbeille
	Key    string  `json:"key"`
	Path   string  `json:"path"`
	Reason string  `json:"reason"` // « supprimé » ou « remplacé »
	At     float64 `json:"at"`
	KB     int64   `json:"kb"`
}

func trashDir() string { return trashIn(cfgDir()) }

func trashIn(configDir string) string { return filepath.Join(configDir, "gld-web-trash") }

// migrateData renomme les fichiers de données de l'ancien nom (cc-web) quand le nouveau n'existe pas encore.
func migrateData() {
	for _, suffix := range []string{"-groups.json", "-tabs.json", "-trash", ".log"} {
		oldPath, newPath := filepath.Join(cfgDir(), "cc-web"+suffix), filepath.Join(cfgDir(), "gld-web"+suffix)
		if _, err := os.Stat(newPath); err == nil {
			continue
		}
		if _, err := os.Stat(oldPath); err == nil {
			rRename(cfgDir(), oldPath, newPath)
		}
	}
}

// toTrash copie le contenu actuel d'un fichier de mémoire dans la corbeille, avant sa suppression ou son remplacement.
func toTrash(key, reason string) error {
	text, err := memRead(key)
	if errors.Is(err, os.ErrNotExist) {
		return nil // rien à garder
	}
	if err != nil {
		return err
	}
	base, rel, _ := memResolve(key)
	return saveTrash(key, filepath.Join(base, rel), reason, text)
}

// saveTrash range un contenu dans la corbeille ; key dit comment le restaurer (clé de mémoire, ou « s/<chemin> » d'un snippet).
func saveTrash(key, path, reason, text string) error {
	randomSuffix := make([]byte, 4)
	rand.Read(randomSuffix)
	entry := Trashed{time.Now().Format("20060102-150405") + "-" + hex.EncodeToString(randomSuffix), key, path, reason,
		float64(time.Now().UnixNano()) / 1e9, int64(len(text)) / 1024}
	entryDir := filepath.Join(trashDir(), entry.ID)
	if err := rMkdirAll(cfgDir(), entryDir, 0o700); err != nil {
		return err
	}
	meta, _ := json.Marshal(entry)
	if err := rWriteFile(cfgDir(), filepath.Join(entryDir, "content"), []byte(text), 0o600); err != nil {
		return err
	}
	return rWriteFile(cfgDir(), filepath.Join(entryDir, "meta.json"), meta, 0o600)
}

func trashList() []Trashed {
	entries := []Trashed{}
	dirEntries, _ := readDirTrusted(trashDir())
	for _, dirEntry := range dirEntries {
		var entry Trashed
		if metaJSON, err := readTrusted(filepath.Join(trashDir(), dirEntry.Name(), "meta.json")); err == nil && json.Unmarshal(metaJSON, &entry) == nil && entry.ID == dirEntry.Name() {
			entries = append(entries, entry)
		}
	}
	sort.Slice(entries, func(leftIndex, rightIndex int) bool { return entries[leftIndex].At > entries[rightIndex].At })
	return entries
}

func trashItem(id string) (Trashed, string, error) {
	for _, entry := range trashList() {
		if entry.ID == id {
			content, err := readTrusted(filepath.Join(trashDir(), id, "content"))
			return entry, string(content), err
		}
	}
	return Trashed{}, "", terr("srv.trash.introuvableDansLaCorbeille")
}

// trashRestore remet le fichier à sa place ; s'il existe déjà, sa version actuelle part à son tour à la corbeille.
func trashRestore(id string) (Trashed, error) {
	entry, text, err := trashItem(id)
	if err != nil {
		return entry, err
	}
	if strings.HasPrefix(entry.Key, "s/") { // un snippet
		err = saveSnippet(entry.Key[2:], text, false)
	} else if strings.HasPrefix(entry.Key, "k/") { // un skill
		err = saveSkill(entry.Key[2:], text, false)
	} else {
		err = memSave(entry.Key, text) // memSave met la version remplacée à la corbeille
	}
	if err != nil {
		return entry, err
	}
	return entry, rRemoveAll(cfgDir(), filepath.Join(trashDir(), id))
}

// trashPurge vide la corbeille (ou en retire un seul élément).
func trashPurge(id string) error {
	if id == "" {
		// sessions/ appartient à la corbeille de sessions (droit exec) : DELETE /v1/trash/sessions ne l'efface pas.
		dirEntries, readErr := readDirTrusted(trashDir())
		if readErr != nil {
			if os.IsNotExist(readErr) {
				return nil
			}
			return readErr
		}
		for _, dirEntry := range dirEntries {
			if dirEntry.Name() == filepath.Base(sessionTrashDir()) {
				continue
			}
			if removeErr := rRemoveAll(cfgDir(), filepath.Join(trashDir(), dirEntry.Name())); removeErr != nil {
				return removeErr
			}
		}
		return nil
	}
	if _, _, lookupErr := trashItem(id); lookupErr != nil {
		return lookupErr
	}
	return rRemoveAll(cfgDir(), filepath.Join(trashDir(), id))
}
