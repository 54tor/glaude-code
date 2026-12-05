import { api } from "@/lib/api"

// Indicateur du terminal de Claude Code quand l'écran est remonté alors qu'une question attend : Ctrl+Fin ramène en bas.
const WAITING_FOR_ANSWER = /Waiting for your answer \(ctrl\+End\)/

// Au retour du terminal vers le mode visuel : si le terminal est resté remonté sur une question en attente, on le ramène en bas.
export async function revealPendingAnswer(sessionId: string): Promise<boolean> {
  try {
    const { text } = await api.screen(sessionId)
    if (!WAITING_FOR_ANSWER.test(text)) return false
    await api.sessionKey(sessionId, "CtrlEnd")
    return true
  } catch {
    return false // session non ouverte dans tmux, ou droit d'exécution absent : rien à ramener
  }
}
