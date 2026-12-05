package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// cliEnv : une config Claude vide, un projet qui existe et le dossier de ses transcripts.
func cliEnv(t *testing.T) (cfg, proj, dir string) {
	cfg, proj = t.TempDir(), t.TempDir()
	use(cfg)
	t.Setenv("GLD_MATIN_PAUSE", "0")
	t.Setenv("GLD_MATIN_ARGS", "")
	t.Setenv("GLD_MATIN_EXCLURE", "")
	t.Setenv("GLD_MATIN_TERM", "")
	return cfg, proj, filepath.Join(cfg, "projects", nonAlnum.ReplaceAllString(proj, "-"))
}

func session(t *testing.T, dir, id, title, prompt string, age time.Duration) {
	var builder strings.Builder
	if title != "" {
		builder.WriteString(`{"type":"custom-title","customTitle":"` + title + `","sessionId":"` + id + `"}` + "\n")
	}
	builder.WriteString(`{"type":"user","cwd":"/p","message":{"content":"` + prompt + `"}}` + "\n")
	put(t, filepath.Join(dir, id+".jsonl"), builder.String(), age)
}

func run(t *testing.T, fn cliFunc, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := fn(context.Background(), args, &out)
	return out.String(), err
}

func contains(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, word := range want {
		if !strings.Contains(got, word) {
			t.Errorf("manque %q dans :\n%s", word, got)
		}
	}
}

func TestDispatch(t *testing.T) {
	for _, argv := range [][]string{{"gld"}, {"gld-web"}, {"/usr/bin/gld-web.exe"}, {"gld", "inconnu"}, {"/bin/gld.exe", "--listen", "x"}} {
		if _, ok := dispatchCLI(argv); ok {
			t.Errorf("%v ne doit pas être une commande", argv)
		}
	}
	for argv, want := range map[string]int{"gld-matin --bogus": 1, "gld matin --bogus": 1, "gld-web matin --bogus": 1, "/usr/bin/gld-matin.exe -h": 0} {
		if code, ok := dispatchCLI(strings.Fields(argv)); !ok || code != want {
			t.Errorf("%q : code %d (ok=%v), attendu %d", argv, code, ok, want)
		}
	}
}

func TestMatinIgnoreLesEquipiers(t *testing.T) {
	_, proj, dir := cliEnv(t)
	session(t, dir, id1, "Alpha", "a", time.Hour)
	put(t, filepath.Join(dir, id2+".jsonl"), `{"type":"user","cwd":"/p","teamName":"session-11111111","agentName":"impl-task-1","message":{"content":"travail"}}`+"\n", time.Hour)
	liveSessions = func() map[string]bool { return map[string]bool{} }
	out, err := run(t, cliMatin, "-n", "--min", "0", proj)
	if err != nil {
		t.Fatal(err)
	}
	contains(t, out, "Alpha", "1 sujet(s) seraient rouverts")
	if strings.Contains(out, "impl-task-1") {
		t.Errorf("une session d'équipier a été proposée :\n%s", out)
	}
}

func TestMatin(t *testing.T) {
	_, proj, dir := cliEnv(t)
	session(t, dir, id1, "Alpha", "a", time.Hour)
	session(t, dir, id2, "", "Déploie caddy", 2*time.Hour)
	session(t, dir, id3, "Alpha", "ancienne", 3*time.Hour) // homonyme plus ancien
	session(t, dir, "44444444-4444-4444-4444-444444444444", "Vieille", "v", 30*24*time.Hour)
	live4 := "55555555-5555-5555-5555-555555555555"
	session(t, dir, live4, "Ouverte", "o", time.Hour)
	liveSessions = func() map[string]bool { return map[string]bool{live4: true} }

	type tab struct {
		launcher, title string
		spec            tabSpec
	}
	var tabs []tab
	real := openTab
	openTab = func(line, title string, localTabSpec tabSpec) error {
		tabs = append(tabs, tab{line, title, localTabSpec})
		return nil
	}
	t.Cleanup(func() { openTab = real })

	out, err := run(t, cliMatin, "-n", "--min", "0", proj)
	if err != nil {
		t.Fatal(err)
	}
	contains(t, out, "ouvrirait", "Alpha", "~ Déploie caddy", "déjà ouverte", "2 sujet(s) seraient rouverts")
	if strings.Contains(out, "Vieille") || strings.Contains(out, id3[:8]) || len(tabs) != 0 {
		t.Errorf("une session trop vieille, un homonyme ou un dry-run a ouvert quelque chose :\n%s", out)
	}

	out, err = run(t, cliMatin, "--term", "tmux", "--min", "0", "--args", "--model=opus", "--nommees", proj)
	if err != nil || len(tabs) != 1 {
		t.Fatalf("%v %d onglets\n%s", err, len(tabs), out)
	}
	want := tab{"tmux", "Alpha", tabSpec{Cwd: proj, Args: []string{"--model=opus", "--resume", id1}}}
	if got := tabs[0]; got.launcher != want.launcher || got.title != want.title || got.spec.Cwd != want.spec.Cwd || strings.Join(got.spec.Args, " ") != strings.Join(want.spec.Args, " ") {
		t.Errorf("onglet %+v, attendu %+v", got, want)
	}

	// Une seule session, même vieille, avec un message.
	tabs = nil
	old4 := "44444444-4444-4444-4444-444444444444"
	if _, err = run(t, cliMatin, "--term", "tmux", "--id", old4, "--prompt", "suite; avec 'quotes'", proj); err != nil || len(tabs) != 1 ||
		strings.Join(tabs[0].spec.Args, "|") != "--resume|"+old4+"|--|suite; avec 'quotes'" {
		t.Fatalf("%v %+v", err, tabs)
	}

	// Une session précise déjà ouverte : un échec explicite, pas « 0 onglet lancé ».
	tabs = nil
	if out, err = run(t, cliMatin, "--term", "tmux", "--id", live4, proj); err == nil || !strings.Contains(err.Error(), "déjà ouverte") || len(tabs) != 0 {
		t.Fatalf("session ouverte : %v %q %+v", err, out, tabs)
	}
	if _, err = run(t, cliMatin, "--term", "tmux", "--id", "99999999-9999-9999-9999-999999999999", proj); err == nil || !strings.Contains(err.Error(), "introuvable") {
		t.Fatalf("id inconnu : %v", err)
	}

	// Nouvelle session : le prompt passe tel quel, sans shell.
	tabs = nil
	out, err = run(t, cliMatin, "--term", "kitty", "--prompt", "fusionne", proj)
	if err != nil || len(tabs) != 1 || tabs[0].title != "claude" || strings.Join(tabs[0].spec.Args, "|") != "--|fusionne" {
		t.Fatalf("%v %+v\n%s", err, tabs, out)
	}
	contains(t, out, "1 onglet lancé : nouvelle session dans "+proj)
	if out, _ = run(t, cliMatin, "-n", "--prompt", "x", proj); !strings.Contains(out, "ouvrirait une nouvelle session") {
		t.Error(out)
	}

	// Erreurs.
	if _, err = run(t, cliMatin, "--term", "tmux", filepath.Join(proj, "absent")); err == nil {
		t.Error("projet absent accepté")
	}
	if _, err = run(t, cliMatin, "--bogus"); err == nil {
		t.Error("option inconnue acceptée")
	}
	if out, err = run(t, cliMatin, "--term", "list"); err != nil || !strings.Contains(out, "lanceurs disponibles") {
		t.Error(out, err)
	}
	t.Setenv("GLD_MATIN_EXCLURE", "Alpha")
	tabs = nil
	run(t, cliMatin, "--term", "tmux", "--min", "0", proj)
	for _, tab := range tabs {
		if tab.title == "Alpha" {
			t.Error("titre exclu rouvert")
		}
	}
}

func TestMatinResume(t *testing.T) {
	cfg, proj, dir := cliEnv(t)
	session(t, dir, id1, "Alpha", "a", time.Hour)
	session(t, dir, id2, "Bêta", "b", time.Hour)
	data, _ := json.Marshal([]TabSave{
		{Name: "", Auto: true, At: "2026-10-21T09:00:00.123Z", Sessions: []TabSession{{ID: id1, Project: proj}}},
		{Name: "soir", At: "2026-10-20T18:00:00Z", Sessions: []TabSession{{ID: id2, Project: proj}}},
		{Name: "coupee", At: "2026-10-19T18:00:00Z", Sessions: []TabSession{{ID: id2, Project: proj, Busy: true}}},
	})
	os.WriteFile(filepath.Join(cfg, "gld-web-tabs.json"), data, 0o644)
	var ids []string
	real := openTab
	openTab = func(line, title string, localTabSpec tabSpec) error {
		ids = append(ids, localTabSpec.Args[len(localTabSpec.Args)-1])
		return nil
	}
	t.Cleanup(func() { openTab = real })

	out, err := run(t, cliMatin, "--term", "tmux", "--resume")
	if err != nil || strings.Join(ids, ",") != id1 {
		t.Fatalf("%v %v\n%s", err, ids, out)
	}
	contains(t, out, "sauvegarde : automatique du 2026-10-21 09:00, 1 session(s)")
	ids = nil
	if _, err = run(t, cliMatin, "--term", "tmux", "--resume", "soir"); err != nil || strings.Join(ids, ",") != id2 {
		t.Fatalf("%v %v", err, ids)
	}
	var args []string
	openTab = func(line, title string, localTabSpec tabSpec) error { args = localTabSpec.Args; return nil }
	if _, err = run(t, cliMatin, "--term", "tmux", "--resume", "coupee"); err != nil || !slices.Contains(args, id2) || !slices.Contains(args, "continue") {
		t.Fatalf("session coupée en plein tour : pas de message de reprise : %v %v", err, args)
	}
	if _, err = run(t, cliMatin, "--term", "tmux", "--resume", "inconnue"); err == nil {
		t.Error("sauvegarde inconnue acceptée")
	}
}

func TestLauncherCmd(t *testing.T) {
	argv := []string{"/b/gld", "_run", "/tmp/x it's.json"}
	cases := map[string]string{
		"tmux":           `tmux new-window -n T '/b/gld' '_run' '/tmp/x it'\''s.json'`,
		"kitty":          "kitty @ launch --type=tab --tab-title T /b/gld _run /tmp/x it's.json",
		"wezterm":        "wezterm cli spawn -- /b/gld _run /tmp/x it's.json",
		"gnome-terminal": "gnome-terminal --tab --title=T -- /b/gld _run /tmp/x it's.json",
		"konsole":        "konsole --new-tab -p tabtitle=T -e /b/gld _run /tmp/x it's.json",
		"terminator":     `terminator --new-tab -T T -e '/b/gld' '_run' '/tmp/x it'\''s.json'`,
	}
	for name, want := range cases {
		cmd, err := launcherCmd(name, "T", "", argv)
		if err != nil || strings.Join(cmd.Args, " ") != want {
			t.Errorf("%s : %v %q", name, err, strings.Join(cmd.Args, " "))
		}
	}
	if cmd, _ := launcherCmd("tmux", "x #(touch /tmp/pwn) #{a}", "", argv); cmd.Args[3] != "x ##(touch /tmp/pwn) ##{a}" {
		t.Errorf("tmux : titre non neutralisé : %q", cmd.Args[3])
	}
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	localCmd, _ := launcherCmd("wt", "a;b\"c", "", argv)
	if got := strings.Join(localCmd.Args, " "); !strings.HasPrefix(got, "wt.exe -w 0 new-tab --title a b c wsl.exe -d Ubuntu -- /b/gld _run") {
		t.Errorf("wt : %q", got)
	}
	if _, err := launcherCmd("inconnu", "T", "", argv); err == nil {
		t.Error("lanceur inconnu accepté")
	}
	oldHelp := claudeHelp
	t.Cleanup(func() { claudeHelp = oldHelp; teammateFlagOnce = sync.Once{}; teammateFlagKnown = false })
	claudeHelp = func() string { return "  --model <m>" }
	if got := claudeTabArgs([]string{"-x"}, "", "p"); strings.Join(got, "|") != "-x|--|p" {
		t.Error(got)
	}
}

func TestTeammateModeArgs(t *testing.T) {
	oldHelp := claudeHelp
	t.Cleanup(func() { claudeHelp = oldHelp; teammateFlagOnce = sync.Once{}; teammateFlagKnown = false })
	cases := []struct {
		name, help string
		extra      []string
		expected   string
	}{
		{"option connue", "  --teammate-mode <mode>", nil, "--teammate-mode=in-process"},
		{"option inconnue", "  --model <m>", nil, ""},
		{"mode fixé par l'appelant", "  --teammate-mode <mode>", []string{"--teammate-mode=tmux"}, ""},
	}
	for _, c := range cases {
		teammateFlagOnce, teammateFlagKnown = sync.Once{}, false
		claudeHelp = func() string { return c.help }
		if obtained := strings.Join(teammateModeArgs(c.extra), "|"); obtained != c.expected {
			t.Errorf("%s : attendu %q, obtenu %q", c.name, c.expected, obtained)
		}
	}
}

func TestRunTab(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.json")
	if code := runTab(missing); code != 1 { // stdin vide : « Entrée pour fermer » rend aussitôt la main
		t.Errorf("fichier absent : code %d", code)
	}
	filePath := filepath.Join(t.TempDir(), "s.json")
	os.WriteFile(filePath, []byte(`{"cwd":"/nexiste/pas","args":[]}`), 0o600)
	if code := runTab(filePath); code != 1 || exists(filePath) {
		t.Errorf("dossier absent : code %d, fichier gardé=%v", code, exists(filePath))
	}
}

func TestHelpEtErreurs(t *testing.T) {
	for name, fn := range cliCommands {
		out, err := run(t, fn, "--help")
		if !errors.Is(err, errHelp) || !strings.Contains(out, "gld-"+name) {
			t.Errorf("%s --help : %v\n%s", name, err, out)
		}
		if _, err := run(t, fn, "--nimporte"); err == nil || !strings.Contains(err.Error(), "option inconnue") {
			t.Errorf("%s : %v", name, err)
		}
	}
	cliEnv(t)
	if _, err := resolveProject(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Error("projet absent")
	}
	if _, err := resolveProject(t.TempDir()); err == nil || !strings.Contains(err.Error(), "aucune session Claude") {
		t.Error("projet sans session :", err)
	}
}

func TestAliasDeProjet(t *testing.T) {
	cfg, proj, dir := cliEnv(t)
	canon := filepath.Join(cfg, "projects", "-canon")
	session(t, canon, id1, "Alpha", "x", time.Hour)
	put(t, filepath.Join(dir, ".session-aliases"), canon+"\n", time.Hour)
	project, err := resolveProject(proj)
	if err != nil || project.Transcripts != canon || project.Alias != canon {
		t.Fatalf("%+v %v", project, err)
	}
}

func TestLanceurEmulateurTmux(t *testing.T) {
	cmd, err := launcherCmd("konsole+tmux", "T #(x)", "", []string{"/b/gld", "_run", "/tmp/a b.json"})
	if err != nil {
		t.Fatal(err)
	}
	want := `konsole --new-tab -p tabtitle=T  x -e tmux new-session -n T ##(x) '/b/gld' '_run' '/tmp/a b.json' ; set-option set-titles on ; set-option set-titles-string #T`
	if got := strings.Join(cmd.Args, " "); got != want {
		t.Errorf("\n%s\n%s", got, want)
	}
}

func TestLanceurTerminatorTmux(t *testing.T) {
	cmd, err := launcherCmd("terminator-tmux", "Mon #(x) titre", "", []string{"/bin/gld", "_run", "/tmp/a b.json"})
	if err != nil {
		t.Fatal(err)
	}
	entry := cmd.Args[len(cmd.Args)-1]
	want := `tmux new-session -n 'Mon ##(x) titre' ''\''/bin/gld'\'' '\''_run'\'' '\''/tmp/a b.json'\''' \; set-option set-titles on \; set-option set-titles-string '#T'`
	if entry != want {
		t.Errorf("\n%s\n%s", entry, want)
	}
}

func TestSauvegardeTabsIgnoreLesEquipiers(t *testing.T) {
	_, proj, dir := cliEnv(t)
	session(t, dir, id1, "Alpha", "a", time.Hour)
	put(t, filepath.Join(dir, id2+".jsonl"), `{"type":"user","cwd":"`+proj+`","teamName":"session-11111111","agentName":"impl-task-1","message":{"content":"travail"}}`+"\n", time.Hour)
	real := openSessions
	openSessions = func() []string { return []string{id1, id2} }
	t.Cleanup(func() { openSessions = real })
	if got := liveTabs(); len(got) != 1 || got[0].ID != id1 {
		t.Fatalf("liveTabs : %v", got)
	}
	localDir := filepath.Base(dir)
	old := `[{"name":"","sessions":[{"id":"` + id1 + `","dir":"` + localDir + `","title":"Alpha"},{"id":"` + id2 + `","dir":"` + localDir + `","title":"impl-task-1"}]}]`
	got, err := readTabs([]byte(old))
	if err != nil || len(got) != 1 || len(got[0].Sessions) != 1 || got[0].Sessions[0].ID != id1 {
		t.Fatalf("readTabs : %v %v", got, err)
	}
}

func TestLanceursTmuxPartentDuDossierDuProjet(t *testing.T) {
	argv := []string{"/b/gld", "_run", "/tmp/x.json"}
	cases := map[string]string{
		"tmux":            "tmux new-window -c /p/projet -n T ",
		"konsole+tmux":    "-e tmux new-session -c /p/projet -n T ",
		"terminator-tmux": "tmux new-session -c '/p/projet' -n 'T' ",
	}
	for launcher, fragmentAttendu := range cases {
		cmd, err := launcherCmd(launcher, "T", "/p/projet", argv)
		if err != nil {
			t.Fatal(err)
		}
		valeurObtenue := strings.Join(cmd.Args, " ")
		if !strings.Contains(valeurObtenue, fragmentAttendu) {
			t.Errorf("%s : valeurAttendue contient %q, valeurObtenue %q", launcher, fragmentAttendu, valeurObtenue)
		}
	}
}

func TestLanceurTmuxEchappeLesFormatsDuDossier(t *testing.T) {
	cmd, err := launcherCmd("tmux", "T", "/p/#(touch /tmp/pwn)", []string{"/b/gld"})
	if err != nil {
		t.Fatal(err)
	}
	valeurAttendue := "/p/##(touch /tmp/pwn)"
	if valeurObtenue := cmd.Args[3]; valeurObtenue != valeurAttendue {
		t.Errorf("valeurAttendue %q, valeurObtenue %q", valeurAttendue, valeurObtenue)
	}
}
