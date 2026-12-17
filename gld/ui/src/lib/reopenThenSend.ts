import { api } from "@/lib/api"
import { i18n } from "@/i18n"

const POLL_INTERVAL_MS = 500
const REOPEN_TIMEOUT_MS = 30_000
const IDLE_TIMEOUT_MS = 10_000
const SEND_TIMEOUT_MS = 20_000

const wait = (delayMs: number) =>
  new Promise((resolve) => setTimeout(resolve, delayMs))

async function pollUntil(
  condition: () => Promise<boolean>,
  timeoutMs: number
): Promise<boolean> {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    if (await condition().catch(() => false)) return true
    await wait(POLL_INTERVAL_MS)
  }
  return false
}

// Une session fermée (tiède) est rouverte dans tmux, puis le message y est collé comme dans une session ouverte :
// écrire avant que le terminal existe échoue. Le repos est attendu au mieux (la TUI a fini de s'afficher), sans bloquer l'envoi.
export async function reopenThenSend(
  target: { dir: string; id: string; args: string },
  text: string
): Promise<void> {
  await api.open(target)
  const isSendable = await pollUntil(
    async () => (await api.sendInfo()).ids.includes(target.id),
    REOPEN_TIMEOUT_MS
  )
  if (!isSendable)
    throw new Error(i18n.t("conversation.composer.reopenTimeout"))
  await pollUntil(
    async () => (await api.sessionIdle(target.id)).idle,
    IDLE_TIMEOUT_MS
  )
  await api.sessionSend(target.id, text, SEND_TIMEOUT_MS)
}
