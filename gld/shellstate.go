package main

// Session au repos derrière un shell de fond : le tour de Claude est fini, mais une commande lancée en arrière-plan tourne
// encore. Elle reste « en attente » pour la file d'envoi et les notifications ; seul l'affichage la distingue.

const (
	shellFileStatus   = "shell"
	shellIdleActivity = "au repos, shell de fond actif"
)

func isBehindBackgroundShell(sessionID string) bool {
	rawStatus, isOpen := sessionFileStatus(sessionID)
	return isOpen && rawStatus == shellFileStatus
}

// shellWaitingSessions : parmi les sessions en attente, celles qui gardent un shell de fond actif.
func shellWaitingSessions(waitingIDs []string) []string {
	shellIDs := []string{}
	fileStatuses := sessionFileStatuses()
	for _, sessionID := range waitingIDs {
		if fileStatuses[sessionID] == shellFileStatus {
			shellIDs = append(shellIDs, sessionID)
		}
	}
	return shellIDs
}
