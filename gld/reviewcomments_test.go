package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func reviewCommentsURL() string { return "/v1/sessions/" + id1 + "/review/comments?dir=-p" }

func reviewCommentJSON(text string) string {
	return fmt.Sprintf(`{"repo":"/home/u/p","path":"a.go","side":"new","line":4,"lineText":"x := 1","text":%q}`, text)
}

func TestReviewCommentsAreKeptUntilCleared(t *testing.T) {
	handler, _, _ := web(t)
	status(t, handler, "PUT", reviewCommentsURL(), `{"comments":[`+reviewCommentJSON("pourquoi ?")+`]}`, 204)
	_, response, raw := call(t, handler, "GET", reviewCommentsURL(), "")
	comments, _ := response["comments"].([]any)
	first, _ := comments[0].(map[string]any)
	if len(comments) != 1 || first["text"] != "pourquoi ?" || first["lineText"] != "x := 1" || first["line"] != float64(4) {
		t.Fatalf("commentaires relus : %s", raw)
	}
	status(t, handler, "DELETE", reviewCommentsURL(), "", 204)
	_, response, raw = call(t, handler, "GET", reviewCommentsURL(), "")
	if comments, _ := response["comments"].([]any); len(comments) != 0 {
		t.Fatalf("commentaires après effacement : %s", raw)
	}
	if stored, _ := os.ReadFile(reviewsFile()); strings.Contains(string(stored), id1) {
		t.Fatalf("la clé de la session reste dans le fichier : %s", stored)
	}
}

func TestReviewCommentsRefuseInvalidLists(t *testing.T) {
	handler, _, _ := web(t)
	tooMany := strings.TrimSuffix(strings.Repeat(reviewCommentJSON("x")+",", reviewCommentsMax+1), ",")
	refusedBodies := map[string]string{
		"trop de commentaires": `{"comments":[` + tooMany + `]}`,
		"texte trop long":      `{"comments":[` + reviewCommentJSON(strings.Repeat("a", reviewCommentTextMax+1)) + `]}`,
		"texte vide":           `{"comments":[` + reviewCommentJSON(" ") + `]}`,
		"côté inconnu":         `{"comments":[{"repo":"/home/u/p","path":"a.go","side":"milieu","line":4,"text":"x"}]}`,
		"ligne nulle":          `{"comments":[{"repo":"/home/u/p","path":"a.go","side":"new","line":0,"text":"x"}]}`,
		"sans fichier":         `{"comments":[{"repo":"/home/u/p","path":"","side":"new","line":1,"text":"x"}]}`,
		"sans liste":           `{}`,
	}
	for caseName, body := range refusedBodies {
		if statusCode, _, raw := call(t, handler, "PUT", reviewCommentsURL(), body); statusCode != 400 {
			t.Errorf("%s : %d %s", caseName, statusCode, raw)
		}
	}
	status(t, handler, "PUT", "/v1/sessions/"+id2+"/review/comments?dir=-p", `{"comments":[]}`, 400)
}

func TestReviewCommentsSurviveConcurrentWrites(t *testing.T) {
	_, _, _ = web(t)
	var writers sync.WaitGroup
	for writerIndex := range 8 {
		writers.Add(1)
		go func() {
			defer writers.Done()
			_ = saveReviewComments(id1, []ReviewComment{{Repo: "/home/u/p", Path: "a.go", Side: "new", Line: writerIndex + 1, Text: "x"}})
		}()
	}
	writers.Wait()
	stored, err := os.ReadFile(reviewsFile())
	var bySession map[string][]ReviewComment
	if err != nil || json.Unmarshal(stored, &bySession) != nil || len(bySession[id1]) != 1 {
		t.Fatalf("fichier après écritures concurrentes (%v) : %s", err, stored)
	}
}

func TestReviewCommentsNeverOverwriteAnUnreadableFile(t *testing.T) {
	_, _, _ = web(t)
	damaged := "{pas du JSON"
	put(t, reviewsFile(), damaged, old)
	if err := saveReviewComments(id1, []ReviewComment{{Repo: "/home/u/p", Path: "a.go", Side: "new", Line: 1, Text: "x"}}); err == nil {
		t.Fatal("écriture acceptée par-dessus un fichier illisible")
	}
	if stored, _ := os.ReadFile(reviewsFile()); string(stored) != damaged {
		t.Fatalf("fichier illisible réécrit : %s", stored)
	}
}

func TestPurgingASessionForgetsItsReviewComments(t *testing.T) {
	_, cfg, _ := web(t)
	keptComment := []ReviewComment{{Repo: "/home/u/p", Path: "a.go", Side: "new", Line: 1, Text: "x"}}
	if err := saveReviewComments(id1, keptComment); err != nil {
		t.Fatal(err)
	}
	if err := saveReviewComments(id2, keptComment); err != nil {
		t.Fatal(err)
	}
	purgeOne(filepath.Join(cfg, "projects", "-p"), id1, map[string]bool{})
	if len(reviewComments(id1)) != 0 || len(reviewComments(id2)) != 1 {
		t.Fatalf("après purge : %v et %v", reviewComments(id1), reviewComments(id2))
	}
}

func TestReviewCommentRoutesRefuseGuest(t *testing.T) {
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		pattern := method + " /v1/sessions/{id}/review/comments"
		if guestRoutes[pattern] || routeRights[pattern] != RightExec {
			t.Errorf("%s : invité %v, droit %v", pattern, guestRoutes[pattern], routeRights[pattern])
		}
	}
}
