package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tline(typ, ts, msg string) string {
	return fmt.Sprintf(`{"type":%q,"timestamp":%q,"message":%s}`, typ, ts, msg) + "\n"
}

func TestEtatEnDirect(t *testing.T) {
	cfg := t.TempDir()
	use(cfg)
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	assistantTool := tline("assistant", ts, `{"model":"claude-opus-4","stop_reason":"tool_use","content":[{"type":"thinking","thinking":"…"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go test ./..."}}],"usage":{"input_tokens":2,"output_tokens":300,"cache_read_input_tokens":480000,"cache_creation_input_tokens":2000}}`)
	result := tline("user", ts, `{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}`)
	done := tline("assistant", ts, `{"model":"claude-opus-4","stop_reason":"end_turn","content":[{"type":"text","text":"fini"}],"usage":{"input_tokens":3,"output_tokens":50,"cache_read_input_tokens":1000,"cache_creation_input_tokens":0}}`)
	tp := filepath.Join(cfg, "projects", "-p", id1+".jsonl")
	put(t, tp, `{"cwd":"/tmp"}`+"\n"+tline("user", ts, `{"role":"user","content":"salut"}`)+assistantTool, old)
	put(t, filepath.Join(cfg, "sessions", "1.json"), fmt.Sprintf(`{"pid":%d,"sessionId":%q,"status":"busy"}`, os.Getpid(), id1), old)

	st := sessionLive("-p", id1)
	if !st.Open || !st.Thinking || !strings.HasPrefix(st.Activity, "exécute Bash : go test") || st.Context != 482002 || st.Out != 300 || st.Model != "claude-opus-4" {
		t.Fatalf("outil en cours : %+v", st)
	}
	put(t, tp, `{"cwd":"/tmp"}`+"\n"+assistantTool+result, old)
	if st = sessionLive("-p", id1); st.Activity != "réfléchit au résultat" || !st.Thinking {
		t.Fatalf("résultat reçu : %+v", st)
	}
	put(t, tp, `{"cwd":"/tmp"}`+"\n"+assistantTool+result+done, old)
	put(t, filepath.Join(cfg, "sessions", "1.json"), fmt.Sprintf(`{"pid":%d,"sessionId":%q,"status":"idle"}`, os.Getpid(), id1), old)
	if st = sessionLive("-p", id1); st.Activity != "attend votre message" || st.Thinking || st.Status != "idle" {
		t.Fatalf("en attente : %+v", st)
	}
	// session fermée : aucun processus à ce pid
	put(t, filepath.Join(cfg, "sessions", "1.json"), fmt.Sprintf(`{"pid":%d,"sessionId":%q,"status":"busy"}`, 2147483000, id1), old)
	if st = sessionLive("-p", id1); st.Open || st.Thinking {
		t.Fatalf("session fermée : %+v", st)
	}
	// sous-agents
	sub := filepath.Join(cfg, "projects", "-p", id1, "subagents")
	put(t, filepath.Join(sub, "agent-aaa.meta.json"), `{"agentType":"Explore","description":"Chercher les routes","finished":false}`, old)
	put(t, filepath.Join(sub, "agent-aaa.jsonl"), assistantTool, 0)
	put(t, filepath.Join(sub, "agent-bbb.meta.json"), `{"agentType":"web-fetch","description":"Lire une page","finished":true}`, old)
	put(t, filepath.Join(sub, "agent-bbb.jsonl"), done, old)
	subs := sessionLive("-p", id1).Subs
	if len(subs) != 2 || !subs[0].Running || subs[0].Desc != "Chercher les routes" || !strings.HasPrefix(subs[0].Activity, "exécute Bash") || subs[1].Running || subs[1].Activity != "terminé" {
		t.Fatalf("sous-agents : %+v", subs)
	}
	if st := sessionLive("..", id1); st.Open && st.Activity != "" {
		t.Fatal("dossier invalide accepté")
	}
}

func TestCompte(t *testing.T) {
	cfg := t.TempDir()
	use(cfg)
	put(t, filepath.Join(cfg, ".claude.json"), `{"oauthAccount":{"emailAddress":"a@b.c","organizationType":"claude_max","organizationRateLimitTier":"default_claude_max_20x","hasExtraUsageEnabled":true,"accountUuid":"secret-id"},"cachedUsageUtilization":{"fetchedAtMs":1792568161473,"utilization":{"five_hour":{"utilization":21,"resets_at":"2026-10-21T08:50:00+00:00"},"seven_day":{"utilization":49,"resets_at":"x"},"seven_day_opus":null,"inconnue":{"utilization":1.5,"limit_dollars":250,"used_dollars":3.2}}}}`, old)
	put(t, filepath.Join(cfg, "stats-cache.json"), `{"lastComputedDate":"2026-10-20","totalSessions":10,"totalMessages":99,"dailyActivity":[{"date":"2026-10-19","messageCount":5,"sessionCount":2,"toolCallCount":3}],"dailyModelTokens":[{"date":"2026-10-19","tokensByModel":{"m":1000}}],"modelUsage":{"m":{"inputTokens":1,"outputTokens":2,"cacheReadInputTokens":3,"cacheCreationInputTokens":4}}}`, old)
	account := accountInfo()
	if account.Email != "a@b.c" || account.Tier != "default_claude_max_20x" || !account.ExtraUsage || len(account.Limits) != 3 || account.Limits[0].Key != "five_hour" || account.Limits[0].Percent != 21 || account.Limits[2].Used == nil || account.LimitsAt != 1792568161.473 {
		t.Fatalf("compte : %+v", account)
	}
	if account.TotalSess != 10 || len(account.Days) != 1 || account.Days[0].Tokens["m"] != 1000 || len(account.Models) != 1 || account.Models[0].Out != 2 {
		t.Fatalf("activité : %+v", account)
	}
	if body, _ := jsonOf(account); strings.Contains(body, "secret-id") {
		t.Fatal("identifiant interne exposé")
	}
	// fichiers absents : réponse vide mais valide
	use(t.TempDir())
	t.Setenv("HOME", t.TempDir()) // sinon le repli lirait le vrai ~/.claude.json
	if account := accountInfo(); account.Email != "" || account.Limits == nil {
		t.Fatalf("sans fichiers : %+v", account)
	}
}

func jsonOf(value any) (string, error) { data, err := json.Marshal(value); return string(data), err }

func TestRafraichirLesLimites(t *testing.T) {
	reset := func() {
		usageMu.Lock()
		usageLast, usageBusy = time.Time{}, false
		usageMu.Unlock()
	}
	use(t.TempDir()) // le journal du rafraîchissement ne doit pas tomber dans le dossier du paquet
	old := usageStart
	defer func() { usageWG.Wait(); usageStart = old; reset() }()
	calls := make(chan struct{}, 4)
	usageStart = func() error { calls <- struct{}{}; return nil }
	reset()
	fresh := float64(time.Now().Unix())
	if refreshUsage(fresh, false) {
		t.Fatal("relevé récent : rien à faire")
	}
	if !refreshUsage(fresh-3600, false) {
		t.Fatal("relevé vieux d'une heure : doit partir")
	}
	select {
	case <-calls:
	case <-time.After(2 * time.Second):
		t.Fatal("la commande n'a pas été lancée")
	}
	usageWG.Wait() // la goroutine a journalisé et rendu la main
	if refreshUsage(fresh-3600, false) {
		t.Fatal("deux lancements à moins d'une minute")
	}
	reset()
	if !refreshUsage(fresh, true) {
		t.Fatal("refresh forcé ignoré")
	}
	<-calls
	usageWG.Wait()
}

func TestMessagesEnAttente(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	ev := `{"type":"queue-operation","operation":"enqueue","timestamp":"t1","content":"premier"}
{"type":"queue-operation","operation":"enqueue","timestamp":"t2","content":"deuxième"}
{"type":"queue-operation","operation":"dequeue","timestamp":"t3"}
{"type":"queue-operation","operation":"enqueue","timestamp":"t4","content":"repris"}
{"type":"queue-operation","operation":"remove","timestamp":"t5","content":"repris"}
{"type":"queue-operation","operation":"enqueue","timestamp":"t6","content":"<task-notification>x</task-notification>"}
`
	os.WriteFile(path, []byte(ev), 0o600)
	if queueds := pendingQueue(path); len(queueds) != 1 || queueds[0].T != "deuxième" {
		t.Fatalf("file d'attente : %v", queueds)
	}
}

func TestMessageBaliseEnAttenteNonCoupe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	body := "<agent-message from=\\\"a1\\\">" + strings.Repeat("x", 2000) + "</agent-message>"
	os.WriteFile(path, []byte(`{"type":"queue-operation","operation":"enqueue","timestamp":"t1","content":"`+body+`"}`+"\n"), 0o600)
	if queueds := pendingQueue(path); len(queueds) != 1 || !strings.HasSuffix(queueds[0].T, "</agent-message>") {
		t.Fatalf("message balisé coupé : %d", len(queueds))
	}
	long := "<div>" + strings.Repeat("y", 2000)
	path = filepath.Join(t.TempDir(), "s2.jsonl")
	os.WriteFile(path, []byte(`{"type":"queue-operation","operation":"enqueue","timestamp":"t1","content":"`+long+`"}`+"\n"), 0o600)
	if queueds := pendingQueue(path); len(queueds) != 1 || len([]rune(queueds[0].T)) != 400 {
		t.Fatalf("un prompt commençant par < doit rester coupé : %v", queueds)
	}
}

func TestFileDAttenteAuDelaDeLaFenetre(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	filler := strings.Repeat(`{"type":"assistant","message":"`+strings.Repeat("x", 1000)+`"}`+"\n", 600) // ~600 Ko
	ev := `{"type":"queue-operation","operation":"enqueue","timestamp":"t1","content":"A"}` + "\n" + filler +
		`{"type":"queue-operation","operation":"enqueue","timestamp":"t2","content":"B"}` + "\n" +
		`{"type":"queue-operation","operation":"dequeue","timestamp":"t3"}` + "\n"
	os.WriteFile(path, []byte(ev), 0o600)
	if queueds := pendingQueue(path); len(queueds) != 1 || queueds[0].T != "B" {
		t.Fatalf("file d'attente : %v", queueds)
	}
	file, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	file.WriteString(`{"type":"queue-operation","operation":"enqueue","timestamp":"t4","content":"C"}` + "\n" + `{"type":"queue-op`)
	file.Close()
	if queueds := pendingQueue(path); len(queueds) != 2 || queueds[1].T != "C" {
		t.Fatalf("après ajout : %v", queueds)
	}
}

// Deux notifications et un prompt en file, puis des dequeue : le prompt pris aussitôt (même milliseconde) ne doit pas rester affiché.
func TestPendingQueueImmediateDequeue(t *testing.T) {
	var queueds []Queued
	for _, line := range []string{
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-10-28T03:27:44.579Z","content":"N1"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-10-28T03:27:48.809Z","content":"N2"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-10-28T03:27:48.831Z","content":"U"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-10-28T03:27:48.832Z"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-10-28T03:27:50.937Z"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-10-28T03:29:34.480Z","content":"V"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-10-28T03:29:34.481Z"}`,
	} {
		queueds = applyQueueOp(queueds, []byte(line))
	}
	if len(queueds) != 1 || queueds[0].T != "N2" {
		t.Fatalf("file = %+v, veut seulement N2 (aucun prompt résiduel)", queueds)
	}
}

// Hand-back de sous-agent : dequeue 12 ms après l'enqueue, pris avec un résidu plus ancien en file.
func TestPendingQueueServiceMessageDequeue(t *testing.T) {
	var queueds []Queued
	for _, line := range []string{
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-10-30T00:50:00.000Z","content":"X"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-10-30T00:59:55.968Z","content":"<agent-message from=\"a2\">r</agent-message>"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-10-30T00:59:55.981Z"}`,
	} {
		queueds = applyQueueOp(queueds, []byte(line))
	}
	if len(queueds) != 1 || queueds[0].T != "X" {
		t.Fatalf("résidu : %v", queueds)
	}
}

// Claude Code 2.1.339 écrit l'enqueue d'un message d'agent sans contenu ; le contenu n'arrive que dans le remove « absorbed_mid_turn ».
func TestPendingQueueRemoveOfContentlessEnqueue(t *testing.T) {
	var queueds []Queued
	for _, line := range []string{
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-08T08:55:55.933Z"}`,
		`{"type":"queue-operation","operation":"remove","timestamp":"2026-12-08T08:55:56.055Z","content":"<agent-message from=\"a1\">r</agent-message>","reason":"absorbed_mid_turn"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-08T08:56:10.000Z","content":"A"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-08T08:56:12.000Z","content":"B"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-12-08T08:56:20.000Z"}`,
	} {
		queueds = applyQueueOp(queueds, []byte(line))
	}
	if len(queueds) != 1 || queueds[0].T != "B" {
		t.Fatalf("file = %+v, veut seulement B (le remove doit retirer l'enqueue sans contenu)", queueds)
	}
}

// Une notification de tâche jamais dépilée et un enqueue vide plus tard : le dequeue du vrai message ne doit pas retirer le résidu masqué.
func TestPendingQueueDequeueSkipsHiddenResidue(t *testing.T) {
	var queueds []Queued
	for _, line := range []string{
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-17T03:54:27.279Z","content":"<task-notification>\n<task-id>b</task-id>"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-17T05:28:20.642Z"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-12-17T05:28:56.364Z"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-17T07:59:58.794Z","content":"x265 ?"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-12-17T08:00:03.483Z"}`,
		`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-17T08:18:16.795Z","content":"terminé ?"}`,
		`{"type":"queue-operation","operation":"dequeue","timestamp":"2026-12-17T08:18:18.975Z"}`,
	} {
		queueds = applyQueueOp(queueds, []byte(line))
	}
	for _, queued := range queueds {
		if !isHiddenQueued(queued.T) {
			t.Fatalf("message pris resté affiché : %+v", queued)
		}
	}
}

func TestPendingQueueBorneLesEtatsGardes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(path, []byte(`{"type":"queue-operation","operation":"enqueue","content":"gardé","timestamp":"t"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pqMu.Lock()
	etatsAvant := pqSeen
	pqSeen = map[string]pqState{}
	for indexTranscript := range pqSeenMax {
		pqSeen[fmt.Sprintf("/absent/%d.jsonl", indexTranscript)] = pqState{}
	}
	pqMu.Unlock()
	t.Cleanup(func() {
		pqMu.Lock()
		pqSeen = etatsAvant
		pqMu.Unlock()
	})

	messagesEnAttente := pendingQueue(path)

	if len(messagesEnAttente) != 1 || messagesEnAttente[0].T != "gardé" {
		t.Fatalf("file relue après la purge : %+v", messagesEnAttente)
	}
	pqMu.Lock()
	valeurObtenue := len(pqSeen)
	pqMu.Unlock()
	if valeurAttendue := 1; valeurObtenue != valeurAttendue {
		t.Fatalf("états gardés : %d, attendu %d", valeurObtenue, valeurAttendue)
	}
}
