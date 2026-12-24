package main

import (
	"sync"
	"testing"
	"time"
)

const lockObservationDelay = 60 * time.Millisecond

func returnsWithin(done <-chan struct{}, delay time.Duration) bool {
	select {
	case <-done:
		return true
	case <-time.After(delay):
		return false
	}
}

func TestSessionWriteLockSerialisesOneSessionOnly(t *testing.T) {
	unlockFirst := lockSessionWrites("session-a")
	sameSessionLocked, otherSessionLocked := make(chan struct{}), make(chan struct{})
	go func() {
		defer lockSessionWrites("session-a")()
		close(sameSessionLocked)
	}()
	go func() {
		defer lockSessionWrites("session-b")()
		close(otherSessionLocked)
	}()
	if !returnsWithin(otherSessionLocked, time.Second) {
		t.Fatal("une autre session est bloquée par le verrou de session-a")
	}
	if returnsWithin(sameSessionLocked, lockObservationDelay) {
		t.Fatal("deux écritures simultanées dans la même session")
	}
	unlockFirst()
	if !returnsWithin(sameSessionLocked, time.Second) {
		t.Fatal("l'écriture en attente n'a pas repris après la libération")
	}
}

func TestSessionWriteLockKeepsNoEntryOnceReleased(t *testing.T) {
	lockSessionWrites("session-c")()
	waitUntilLocksAreForgotten := time.Now().Add(time.Second)
	for {
		sessionWritesMu.Lock()
		remainingLocks := len(sessionWrites)
		sessionWritesMu.Unlock()
		if remainingLocks == 0 {
			return
		}
		if time.Now().After(waitUntilLocksAreForgotten) {
			t.Fatalf("%d verrou(s) gardé(s) après libération", remainingLocks)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// startBlockedAnswerSequence lance une réponse dont la première touche reste suspendue jusqu'à l'appel de release.
func startBlockedAnswerSequence(t *testing.T) (release func(), answerDone <-chan struct{}) {
	t.Helper()
	harness := newAskHarness(t, "single.jsonl")
	sequenceStarted, sequenceReleased, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	release = func() { releaseOnce.Do(func() { close(sequenceReleased) }) }
	askSendKey = func(string, string) error { close(sequenceStarted); <-sequenceReleased; return nil }
	go func() {
		defer close(done)
		call(t, harness.handler, "POST", askAnswersPath(), `{"toolUseId":"toolu_question","answers":[{"selected":[1]}]}`)
	}()
	t.Cleanup(func() { release(); <-done })
	if !returnsWithin(sequenceStarted, 2*time.Second) {
		t.Fatal("la suite de touches n'a pas démarré")
	}
	return release, done
}

// Une touche isolée ne doit pas tomber au milieu de la suite de touches d'une réponse.
func TestKeystrokeWaitsForTheAnswerSequence(t *testing.T) {
	releaseSequence, answerDone := startBlockedAnswerSequence(t)
	keystrokeDone := make(chan struct{})
	go func() {
		defer close(keystrokeDone)
		sendKey(id1, "Escape") // sans tmux dans le test, l'appel échoue : seul compte le moment où il rend la main
	}()
	if returnsWithin(keystrokeDone, lockObservationDelay) {
		t.Fatal("la touche est passée pendant la suite de touches de la réponse")
	}
	releaseSequence()
	if !returnsWithin(keystrokeDone, time.Second) {
		t.Fatal("la touche est restée bloquée après la fin de la suite")
	}
	<-answerDone
}

func TestMessageWaitsForTheAnswerSequence(t *testing.T) {
	releaseSequence, answerDone := startBlockedAnswerSequence(t)
	messageDone := make(chan struct{})
	go func() {
		defer close(messageDone)
		sendToSession(id1, "bonjour")
	}()
	if returnsWithin(messageDone, lockObservationDelay) {
		t.Fatal("le message est passé pendant la suite de touches de la réponse")
	}
	releaseSequence()
	if !returnsWithin(messageDone, time.Second) {
		t.Fatal("le message est resté bloqué après la fin de la suite")
	}
	<-answerDone
}
