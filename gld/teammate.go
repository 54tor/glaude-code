package main

import (
	"strings"
	"sync"
)

const teammateModeFlag = "--teammate-mode"

var (
	teammateFlagOnce  sync.Once
	teammateFlagKnown bool
)

// teammateModeArgs : sessions normales sans volets tmux par sous-agent. Vide si l'appelant fixe déjà le mode
// (page Équipes) ou si claude ne connaît pas l'option (une option inconnue empêcherait de lancer la session).
func teammateModeArgs(extra []string) []string {
	for _, extraArg := range extra {
		if extraArg == teammateModeFlag || strings.HasPrefix(extraArg, teammateModeFlag+"=") {
			return nil
		}
	}
	teammateFlagOnce.Do(func() {
		teammateFlagKnown = strings.Contains(claudeHelp(), teammateModeFlag)
	})
	if !teammateFlagKnown {
		return nil
	}
	return []string{teammateModeFlag + "=in-process"}
}
