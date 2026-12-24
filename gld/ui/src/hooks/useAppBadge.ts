import { useEffect } from "react"
import type { Row } from "@/components/actions"

type BadgeNavigator = Navigator & {
  setAppBadge?: (count: number) => Promise<void>
  clearAppBadge?: () => Promise<void>
}

async function showBadge(pendingCount: number) {
  const badgeNavigator: BadgeNavigator = navigator
  if (pendingCount > 0) return badgeNavigator.setAppBadge?.(pendingCount)
  return badgeNavigator.clearAppBadge?.()
}

// Seules les sessions de ce home sont jugées : la notification d'un autre home porte un identifiant inconnu ici et reste affichée.
async function closeAnsweredNotifications(
  pendingIds: Set<string>,
  everyId: Map<string, Row>
) {
  const registration = await navigator.serviceWorker?.getRegistration()
  const shownNotifications = (await registration?.getNotifications?.()) ?? []
  for (const shownNotification of shownNotifications) {
    const isAnswered =
      everyId.has(shownNotification.tag) &&
      !pendingIds.has(shownNotification.tag)
    if (isAnswered) shownNotification.close()
  }
}

// Pastille de l'icône de l'application installée et retrait des notifications auxquelles l'opérateur a déjà répondu.
export function useAppBadge(
  waiting: Set<string>,
  asking: Set<string>,
  everyId: Map<string, Row>,
  isStateLoaded: boolean
) {
  useEffect(() => {
    if (!isStateLoaded) return
    const pendingIds = new Set([...waiting, ...asking])
    showBadge(pendingIds.size).catch(() => {})
    closeAnsweredNotifications(pendingIds, everyId).catch(() => {})
  }, [waiting, asking, everyId, isStateLoaded])
}
