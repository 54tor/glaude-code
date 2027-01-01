import { useEffect } from "react"
import { History, Loader2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { mountBell, requestHistory } from "@/lib/notify"
import { useGitPushRuns } from "@/hooks/useGitPush"
import { useHistoryButton } from "./StatusBar"

// Téléphone : l'historique des notifications s'ouvre depuis l'en-tête. La bulle flottante couvrait les boutons des listes.
export function NotificationBell() {
  const { unreadCount, label } = useHistoryButton()
  const isPushRunning = useGitPushRuns().some((run) => run.status === "running")
  useEffect(mountBell, [])
  return (
    <Button
      variant="ghost"
      size="icon-sm"
      className="relative md:hidden"
      aria-label={label}
      title={label}
      onClick={requestHistory}
    >
      {isPushRunning ? (
        <Loader2 className="animate-spin text-success" />
      ) : (
        <History />
      )}
      {unreadCount > 0 && (
        <span
          aria-hidden
          className="absolute top-0 right-0 flex min-w-4 items-center justify-center rounded-full bg-primary px-1 text-2xs font-medium text-primary-foreground"
        >
          {unreadCount}
        </span>
      )}
    </Button>
  )
}
