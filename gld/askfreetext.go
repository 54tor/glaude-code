package main

// Réponse libre à un dialogue tiré de l'écran (demande d'autorisation, question sans hook) : sendToSession refuse d'écrire
// dans un dialogue ouvert, cette voie le fait quand l'appelant le demande, curseur déjà posé sur la ligne de saisie.

import (
	"strings"
	"time"
)

const askFreeTextProbeRunes = 12

// freeTextProbe : le début du texte, tel qu'il doit apparaître sur la ligne de saisie.
// ponytail: un début coupé par un retour à la ligne du terminal n'est pas reconnu ; comparer sur les lignes jointes si ça arrive.
func freeTextProbe(text string) string {
	firstLine, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	probeRunes := []rune(collapseSpaces(firstLine))
	return string(probeRunes[:min(len(probeRunes), askFreeTextProbeRunes)])
}

func dialogTail(screen string) string {
	lines := strings.Split(strings.TrimRight(screen, "\n "), "\n")
	firstLineKept := max(0, len(lines)-askScreenTailLines)
	return collapseSpaces(strings.Join(lines[firstLineKept:], " "))
}

// awaitTextOnScreen : le texte collé apparaît une fois de plus qu'avant dans le dialogue.
func awaitTextOnScreen(sessionID, probe string, countBefore int) bool {
	deadline := time.Now().Add(askGuardWait)
	for {
		screen, screenErr := screenFn(sessionID)
		if screenErr == nil && screenAsks(screen) && strings.Count(dialogTail(screen), probe) > countBefore {
			return true
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false
		}
		time.Sleep(min(askGuardPoll, remaining))
	}
}

// answerDialogWithText colle le texte dans le dialogue ouvert puis valide. Entrée ne part que si le texte est apparu :
// collé sur une ligne qui n'est pas une saisie, il serait ignoré et Entrée validerait l'option sous le curseur.
func answerDialogWithText(sessionID, text string) error {
	if checkErr := checkSendText(text); checkErr != nil {
		return checkErr
	}
	if !beginAskSend(sessionID) {
		return terr("srv.askanswer.envoiEnCours")
	}
	defer endAskSend(sessionID)
	defer lockSessionWrites(sessionID)()
	screen, screenErr := screenFn(sessionID)
	if screenErr != nil || !screenAsks(screen) {
		return terr("srv.askanswer.aucuneQuestion")
	}
	probe := freeTextProbe(text)
	countBefore := strings.Count(dialogTail(screen), probe)
	if pasteErr := askPasteText(sessionID, text); pasteErr != nil {
		return pasteErr
	}
	if !awaitTextOnScreen(sessionID, probe, countBefore) {
		return terr("srv.askanswer.interrompu")
	}
	return askSendKey(sessionID, "Enter")
}
