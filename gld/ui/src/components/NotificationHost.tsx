import { useEffect, useState } from "react"
import { NotificationDialog } from "./NotificationDialog"
import { NotificationBubble } from "./NotificationBubble"
import { StatusBar } from "./StatusBar"
import { useOfflineNotice } from "@/hooks/useOfflineNotice"
import { onHistoryRequest } from "@/lib/notify"

export function NotificationHost() {
  const [target, setTarget] = useState<string | null | undefined>(undefined)
  useOfflineNotice()
  useEffect(() => onHistoryRequest(() => setTarget(null)), [])
  return (
    <>
      <StatusBar onOpen={setTarget} />
      <NotificationBubble onOpen={setTarget} />
      <NotificationDialog target={target} onTarget={setTarget} />
    </>
  )
}
