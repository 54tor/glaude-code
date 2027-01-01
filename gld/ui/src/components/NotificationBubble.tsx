import { useRef, useState, type PointerEvent } from "react"
import { useTranslation } from "react-i18next"
import { History, Loader2 } from "lucide-react"
import { useNotifications } from "@/lib/notify"
import { useGitPushRuns } from "@/hooks/useGitPush"
import { keepDialogsOpen } from "./StatusBar"

const STORAGE_KEY = "gld.notificationBubble"
const BUBBLE_SIZE = 48
const EDGE_MARGIN = 8
const TOP_RESERVE = 72
const BOTTOM_RESERVE = 112
const DRAG_THRESHOLD = 6

type Side = "left" | "right"
type Anchor = { side: Side; y: number }
type Dragging = { x: number; y: number }

const clampY = (y: number) =>
  Math.min(
    Math.max(y, TOP_RESERVE),
    Math.max(TOP_RESERVE, window.innerHeight - BUBBLE_SIZE - BOTTOM_RESERVE)
  )

function readAnchor(): Anchor {
  // Mi-hauteur : plus bas, la bulle couvrait les contrôles de la zone de saisie d'une session.
  const fallback: Anchor = {
    side: "right",
    y: (window.innerHeight - BUBBLE_SIZE) / 2,
  }
  try {
    const stored = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? "null")
    const isValid =
      stored &&
      (stored.side === "left" || stored.side === "right") &&
      Number.isFinite(stored.y)
    return isValid ? { side: stored.side, y: stored.y } : fallback
  } catch {
    return fallback
  }
}

function saveAnchor(anchor: Anchor) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(anchor))
  } catch {
    // stockage indisponible : la bulle reprend sa place par défaut
  }
}

// Bulle flottante des notifications (mobile) : glisser la déplace et l'aimante au bord, toucher ouvre l'historique.
export function NotificationBubble({
  onOpen,
}: {
  onOpen: (notificationId: string | null) => void
}) {
  const { t } = useTranslation()
  const { history } = useNotifications()
  const isPushRunning = useGitPushRuns().some((run) => run.status === "running")
  const unreadCount = history.filter((entry) => !entry.read).length
  const [anchor, setAnchor] = useState(readAnchor)
  const [dragging, setDragging] = useState<Dragging | null>(null)
  const gesture = useRef<{
    startX: number
    startY: number
    offsetX: number
    offsetY: number
    moved: boolean
  } | null>(null)

  const label =
    unreadCount > 0
      ? `${t("shell.statusBar.history")}, ${t("shell.statusBar.unread", { count: unreadCount })}`
      : t("shell.statusBar.history")

  const onPointerDown = (event: PointerEvent<HTMLButtonElement>) => {
    const box = event.currentTarget.getBoundingClientRect()
    gesture.current = {
      startX: event.clientX,
      startY: event.clientY,
      offsetX: event.clientX - box.left,
      offsetY: event.clientY - box.top,
      moved: false,
    }
    event.currentTarget.setPointerCapture(event.pointerId)
  }
  const onPointerMove = (event: PointerEvent<HTMLButtonElement>) => {
    const current = gesture.current
    if (!current) return
    const distance = Math.hypot(
      event.clientX - current.startX,
      event.clientY - current.startY
    )
    if (!current.moved && distance < DRAG_THRESHOLD) return
    current.moved = true
    setDragging({
      x: event.clientX - current.offsetX,
      y: clampY(event.clientY - current.offsetY),
    })
  }
  const onPointerUp = () => {
    const current = gesture.current
    gesture.current = null
    if (!current?.moved) return onOpen(null)
    if (!dragging) return
    const side: Side =
      dragging.x + BUBBLE_SIZE / 2 < window.innerWidth / 2 ? "left" : "right"
    const next = { side, y: dragging.y }
    setAnchor(next)
    saveAnchor(next)
    setDragging(null)
  }

  const position = dragging
    ? { left: dragging.x, top: dragging.y }
    : {
        top: clampY(anchor.y),
        [anchor.side]: EDGE_MARGIN,
      }

  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      onPointerDown={(event) => {
        keepDialogsOpen(event)
        onPointerDown(event)
      }}
      onPointerMove={onPointerMove}
      onPointerUp={onPointerUp}
      onPointerCancel={() => {
        gesture.current = null
        setDragging(null)
      }}
      style={position}
      className="fixed z-[60] flex size-12 touch-none items-center justify-center rounded-full border bg-background text-muted-foreground shadow-lg select-none md:hidden"
    >
      {isPushRunning ? (
        <Loader2 className="size-5 animate-spin text-success" />
      ) : (
        <History className="size-5" />
      )}
      {unreadCount > 0 && (
        <span
          aria-hidden
          className="absolute -top-1 -right-1 flex min-w-5 items-center justify-center rounded-full bg-primary px-1 text-xs font-medium text-primary-foreground"
        >
          {unreadCount}
        </span>
      )}
    </button>
  )
}
