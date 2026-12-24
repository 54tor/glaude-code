import { useEffect } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "@/lib/notify"

const OFFLINE_NOTICE_ID = "offline"

// Hors ligne, le service worker sert encore l'interface : sans cet avis, rien ne dit pourquoi les sessions ne répondent plus.
export function useOfflineNotice() {
  const { t } = useTranslation()
  useEffect(() => {
    const showNetworkState = () => {
      if (navigator.onLine) return toast.dismiss(OFFLINE_NOTICE_ID)
      toast.warning(t("shell.app.offline"), {
        id: OFFLINE_NOTICE_ID,
        duration: Infinity,
      })
    }
    showNetworkState()
    window.addEventListener("online", showNetworkState)
    window.addEventListener("offline", showNetworkState)
    return () => {
      window.removeEventListener("online", showNetworkState)
      window.removeEventListener("offline", showNetworkState)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])
}
