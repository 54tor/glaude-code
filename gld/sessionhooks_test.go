package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func useTempConfigDir(t *testing.T) string {
	t.Helper()
	previousRoot := root
	root = filepath.Join(t.TempDir(), "projects")
	t.Cleanup(func() { root = previousRoot })
	return filepath.Join(cfgDir(), "settings.json")
}

func TestSyncSessionHooksInstallsAndRemovesOnlyGldEntries(t *testing.T) {
	settingsPath := useTempConfigDir(t)
	userSettings := `{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo mien"}]}]}}`
	os.MkdirAll(filepath.Dir(settingsPath), 0o755)
	os.WriteFile(settingsPath, []byte(userSettings), 0o600)

	if changed, err := syncSessionHooks(true); err != nil || !changed {
		t.Fatalf("installation : changed=%v err=%v", changed, err)
	}
	installed, _ := os.ReadFile(settingsPath)
	if strings.Count(string(installed), gldEventCommandEscaped()) != len(gldEventHookEvents)+len(gldAskHookEvents) || !strings.Contains(string(installed), "echo mien") {
		t.Fatalf("hooks de gld absents ou hook de l'utilisateur perdu :\n%s", installed)
	}
	if changed, _ := syncSessionHooks(true); changed {
		t.Fatal("une seconde installation ne doit rien réécrire")
	}

	if changed, err := syncSessionHooks(false); err != nil || !changed {
		t.Fatalf("désinstallation : changed=%v err=%v", changed, err)
	}
	removed, _ := os.ReadFile(settingsPath)
	if strings.Contains(string(removed), "_event") || !strings.Contains(string(removed), "echo mien") || !strings.Contains(string(removed), `"model"`) {
		t.Fatalf("la désinstallation doit ne retirer que les entrées de gld :\n%s", removed)
	}
}

func TestSyncSessionHooksNeverOverwritesUnreadableSettings(t *testing.T) {
	settingsPath := useTempConfigDir(t)
	os.MkdirAll(filepath.Dir(settingsPath), 0o755)
	os.WriteFile(settingsPath, []byte("{pas du json"), 0o600)
	if _, err := syncSessionHooks(true); err == nil {
		t.Fatal("un settings.json illisible doit être refusé")
	}
	if content, _ := os.ReadFile(settingsPath); string(content) != "{pas du json" {
		t.Fatalf("fichier modifié : %s", content)
	}
}

func TestSyncSessionHooksUninstallWithoutSettingsCreatesNothing(t *testing.T) {
	settingsPath := useTempConfigDir(t)
	if changed, err := syncSessionHooks(false); err != nil || changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if _, err := os.Stat(settingsPath); err == nil {
		t.Fatal("la désinstallation ne doit pas créer settings.json")
	}
}

func gldEventCommandEscaped() string {
	return strings.ReplaceAll(gldEventCommand, `"`, `\"`)
}

type settingsHookGroup struct {
	Matcher string `json:"matcher"`
	Hooks   []struct {
		Command string `json:"command"`
	} `json:"hooks"`
}

func readHookGroups(t *testing.T, settingsPath string) map[string][]settingsHookGroup {
	t.Helper()
	content, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var settings struct {
		Hooks map[string][]settingsHookGroup `json:"hooks"`
	}
	if err := json.Unmarshal(content, &settings); err != nil {
		t.Fatal(err)
	}
	return settings.Hooks
}

// Sans filtre, le hook de gld tournerait à chaque appel d'outil de chaque session.
func TestSyncSessionHooksLimitsToolHooksToAskUserQuestion(t *testing.T) {
	settingsPath := useTempConfigDir(t)
	userSettings := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo garde"}]}]}}`
	os.MkdirAll(filepath.Dir(settingsPath), 0o755)
	os.WriteFile(settingsPath, []byte(userSettings), 0o600)
	if _, err := syncSessionHooks(true); err != nil {
		t.Fatal(err)
	}
	hookGroups := readHookGroups(t, settingsPath)
	for _, eventName := range []string{"PreToolUse", "PostToolUse"} {
		gldGroupCount := 0
		for _, group := range hookGroups[eventName] {
			isGldGroup := len(group.Hooks) == 1 && group.Hooks[0].Command == gldEventCommand
			if !isGldGroup {
				continue
			}
			gldGroupCount++
			if group.Matcher != "AskUserQuestion" {
				t.Errorf("%s : hook de gld avec le filtre %q, attendu AskUserQuestion", eventName, group.Matcher)
			}
		}
		if gldGroupCount != 1 {
			t.Errorf("%s : %d hook(s) de gld, attendu 1", eventName, gldGroupCount)
		}
	}
	if userGroup := hookGroups["PreToolUse"][0]; userGroup.Matcher != "Bash" || userGroup.Hooks[0].Command != "echo garde" {
		t.Errorf("hook de l'utilisateur modifié : %+v", userGroup)
	}
	if _, err := syncSessionHooks(false); err != nil {
		t.Fatal(err)
	}
	afterRemoval := readHookGroups(t, settingsPath)
	if len(afterRemoval["PreToolUse"]) != 1 || len(afterRemoval["PostToolUse"]) != 0 {
		t.Errorf("désinstallation incomplète : %+v", afterRemoval)
	}
}

func TestSyncSessionHooksLeavesASymlinkedSettingsFileAlone(t *testing.T) {
	settingsPath := useTempConfigDir(t)
	os.MkdirAll(filepath.Dir(settingsPath), 0o755)
	cible := filepath.Join(t.TempDir(), "settings.json")
	const contenuCible = `{"model":"x"}`
	os.WriteFile(cible, []byte(contenuCible), 0o600)
	if err := os.Symlink(cible, settingsPath); err != nil {
		t.Skip("liens symboliques indisponibles")
	}
	if changed, err := syncSessionHooks(true); err == nil || changed {
		t.Errorf("changed=%v err=%v, valeurAttendue=refus", changed, err)
	}
	if valeurObtenue, err := os.Readlink(settingsPath); err != nil || valeurObtenue != cible {
		t.Errorf("lien remplacé : %q %v", valeurObtenue, err)
	}
	if valeurObtenue, _ := os.ReadFile(cible); string(valeurObtenue) != contenuCible {
		t.Errorf("cible modifiée : %s", valeurObtenue)
	}
	if changed, err := syncSessionHooks(false); err != nil || changed {
		t.Errorf("rien à retirer : changed=%v err=%v, valeurAttendue=aucune erreur", changed, err)
	}
}
