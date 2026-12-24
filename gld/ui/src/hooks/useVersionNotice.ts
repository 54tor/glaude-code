import { useEffect, useRef } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "@/lib/notify"

const VERSION_NOTICE_ID = "app-version"
const CHECK_INTERVAL_MS = 5 * 60 * 1000
const ENTRY_SCRIPT_PATTERN = /<script[^>]+type="module"[^>]+src="([^"]+)"/

const runningEntryScript = () =>
  document.querySelector('script[type="module"][src]')?.getAttribute("src")

// undefined : passerelle injoignable, ou page sans script d'entrée (saisie du jeton) ; rien à comparer.
async function servedEntryScript() {
  const response = await fetch("/", { cache: "no-store" })
  if (!response.ok) return undefined
  return ENTRY_SCRIPT_PATTERN.exec(await response.text())?.[1]
}

// Une application installée reste ouverte des jours : au retour au premier plan, elle compare son script d'entrée à celui que sert la passerelle.
export function useVersionNotice(isEnabled: boolean = import.meta.env.PROD) {
  const { t } = useTranslation()
  const lastCheckAt = useRef(0)
  useEffect(() => {
    if (!isEnabled) return
    const checkVersion = async () => {
      const isTooSoon = Date.now() - lastCheckAt.current < CHECK_INTERVAL_MS
      if (document.hidden || isTooSoon) return
      lastCheckAt.current = Date.now()
      const servedScript = await servedEntryScript().catch(() => undefined)
      const runningScript = runningEntryScript()
      if (!servedScript || !runningScript || servedScript === runningScript)
        return
      toast.info(t("shell.app.newVersion"), {
        id: VERSION_NOTICE_ID,
        duration: Infinity,
        action: {
          label: t("shell.app.reload"),
          onClick: () => location.reload(),
        },
      })
    }
    const onVisibilityChange = () => void checkVersion()
    document.addEventListener("visibilitychange", onVisibilityChange)
    return () =>
      document.removeEventListener("visibilitychange", onVisibilityChange)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isEnabled])
}
