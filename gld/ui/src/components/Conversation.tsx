import { lazy, Suspense, useCallback, useEffect, useRef, useState } from "react"
import { useTranslation } from "react-i18next"
import { useStickToBottom } from "use-stick-to-bottom"
import { cn } from "cn"
import { swipeHandlers } from "@/lib/swipe"
import {
  ArrowDown,
  SquareChevronsDown,
  ArrowUpToLine,
  Copy,
  GitBranch,
  Undo2,
  BarChart3,
  Bug,
  ChevronLeft,
  ChevronRight,
  FolderOpen,
  Power,
  FileText,
  FileStack,
  Fan,
  MessageSquarePlus,
  MoreHorizontal,
  MessagesSquare,
  GalleryHorizontalEnd,
  SquareTerminal,
  Wrench,
  RefreshCcwDot,
} from "lucide-react"
import { focusRow } from "@/lib/focusRow"
import { jumpToEnd } from "@/lib/jumpToEnd"
import { type Choice } from "@/lib/models"
import { api, type Detail, type Msg, type Session } from "@/lib/api"
import { errMsg } from "@/lib/apiError"
import { HOT } from "@/lib/sessionsView"
import { ago, brief, compact, dedupeDocs, full, tilde } from "@/lib/format"
import { Chip } from "@/components/ui/chip"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenuCheckboxItem,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu"
import { toast } from "@/lib/notify"
import { copyText } from "@/lib/utils"
import { Confirm, type Ask } from "./Confirm"
import { Skeleton } from "@/components/ui/skeleton"
import { useActions } from "./actions"
import { ForkedFrom, useForkFromMessage } from "./SessionFork"
import { ReviewButton } from "./review/ReviewButton"
import { SessionDropdown } from "./SessionMenu"
import { BgBadge } from "./SessionList"
import type { Row } from "./actions"
import { Message } from "./Message"
import { Composer, focusComposer, type Turn } from "./Composer"
import { LiveTasks } from "./LiveTasks"
import {
  LiveAgents,
  LiveBar,
  LiveStats,
  StatsButton,
  useLive,
} from "./LiveStatus"
import { LoadedDialog } from "./LoadedDialog"
import { DocumentsDialog } from "./DocumentsDialog"
import { CacheState, KeepWarmBanner, KeepWarmItem } from "./KeepWarm"
import { NotificationBell } from "./NotificationBell"
import { useLocal } from "@/hooks/useLocal"
import { revealPendingAnswer } from "@/lib/pendingAnswer"
import { useGit } from "@/hooks/useGit"
import { useDoubleTapContextMenu } from "@/hooks/useDoubleTapContextMenu"
import { groupTools, ToolAnchor } from "./ToolAnchor"
import { GitRepo } from "./GitRepo"
import { GitRepos } from "./GitRepos"

const FullTerminal = lazy(() => import("./FullTerminal")) // xterm n'est chargé qu'à l'ouverture du terminal

// Messages chargés d'un coup (par la fin) : une session de plusieurs Go compte des milliers de messages.
const PAGE = 200
const COMPACT_WINDOW = 200_000
// Fenêtre par modèle : la famille 5 en a une de 1 M ; le transcript ne porte jamais le suffixe « [1m] » des modèles plus anciens.
const windowOf = (model: string, ctx: number) => {
  const hasLargeWindow =
    /-5-\d/.test(model) || model.includes("[1m]") || ctx > COMPACT_WINDOW
  return hasLargeWindow ? LARGE_WINDOW : COMPACT_WINDOW
}
const COLD_HINT_MIN_TOKENS = 50_000 // en dessous, reprendre une session froide coûte trop peu pour la signaler
const COMPACT_HINT_AT = 0.6 // part de la fenêtre à partir de laquelle on conseille de compacter
const LARGE_WINDOW = 1_000_000
const RELOAD_EXTRA_MESSAGES = 50
const LIVE_RELOAD_INTERVAL_MS = 2000
const LIVE_RELOAD_MAX_DURATION_MS = 15 * 60_000
const LIVE_IDLE_GRACE_MS = 4000
const FINAL_RELOAD_DELAY_MS = 1500
const PIN_END_DURATION_MS = 3000
const RESTORE_INTERVAL_MS = 50
const RESTORE_DURATION_MS = 1500
const SETTLE_DELAY_MS = 250
const LAST_PIXEL_PX = 2
const FROM_TOP_THRESHOLD_PX = 200
const TURN_RELOAD_ATTEMPTS = 5
const TURN_RELOAD_DELAY_MS = 1000
const RECENT_MESSAGES_CHECKED = 12
const SENT_PREFIX_LENGTH = 60
const USER_INPUT_EVENTS = ["wheel", "touchstart", "keydown", "pointerdown"]

const distanceToEnd = (viewportElement: HTMLElement) =>
  viewportElement.scrollHeight -
  viewportElement.scrollTop -
  viewportElement.clientHeight

function metaBitClassName(bitIndex: number, hasFolderButton: boolean) {
  if (bitIndex !== 0) return "shrink-0 max-md:hidden @max-[60rem]:hidden"
  return hasFolderButton ? "min-w-0 max-w-full" : "min-w-0 truncate"
}

function Meta({
  session,
  onFolder,
  extra,
  hiddenOnPhone,
}: {
  session: Session
  onFolder?: () => void
  extra?: React.ReactNode
  hiddenOnPhone?: boolean // terminal pleine page : la rangée cède sa hauteur
}) {
  const { t } = useTranslation()
  const actions = useActions()
  const bits = [tilde(session.cwd, actions.home), brief(session.mtime)]
  return (
    <div
      className={cn(
        "@container flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground in-data-[kb]:hidden max-md:col-span-2 max-md:row-start-2 max-md:flex-nowrap max-md:overflow-x-auto max-md:overscroll-x-contain phone-landscape:hidden max-md:pointer-coarse:[&_button]:h-9 max-md:[&>*]:shrink-0",
        hiddenOnPhone && "max-md:hidden"
      )}
    >
      {bits.map((bit, bitIndex) => (
        <span
          key={bitIndex}
          title={bitIndex === 1 ? full(session.mtime) : undefined}
          className={metaBitClassName(bitIndex, !!onFolder)}
        >
          {bitIndex === 0 && onFolder ? (
            <Button
              variant="outline"
              size="xs"
              onClick={onFolder}
              title={t("shell.common.showFolder")}
              className="max-w-full justify-start max-md:[&>svg]:hidden"
            >
              <FolderOpen /> <span className="truncate">{bit}</span>
            </Button>
          ) : (
            bit
          )}
        </span>
      ))}
      {extra}
    </div>
  )
}

// Position de lecture par session, gardée à la fermeture de la fenêtre : `end` vaut vrai quand on était à moins d'une demi-page de la fin.
const scrollMem = new Map<string, { top: number; end: boolean }>()

export function Conversation({
  row,
  onClose,
  onFolder,
  args,
  choice,
  carousel,
}: {
  row: Row | null
  onClose: () => void
  onFolder?: () => void
  args: string
  choice: Choice
  carousel?: { n: number; next: () => void; prev: () => void; stop: () => void }
}) {
  const { t } = useTranslation()
  const actions = useActions()
  const session = row?.s ?? null
  // Les effets dépendent des identifiants, pas de l'objet : le rafraîchissement périodique de la liste
  // recrée les sessions sans que la conversation affichée doive être rechargée.
  const dir = session?.dir ?? ""
  const id = session?.id ?? ""
  const live = useLive(dir, id, actions.live.has(id))
  // État git du dossier de la session et de ses dépôts, si ce sont des dépôts : on peut voir les changements et pousser d'ici.
  const git = useGit()
  const gitDirs = row
    ? [row.g.project].filter((repoDir) => git.status[repoDir])
    : []
  const gitSubs = row
    ? (git.repos[row.g.project] ?? []).filter((repoDir) => git.status[repoDir])
    : []
  // Ce qui se trouvait sous le clic droit : sélection, bloc de code, lien.
  const [hit, setHit] = useState({ sel: "", code: "", link: "" })
  const copy = (text: string) =>
    copyText(text).then(
      () => toast.success(t("common.copied")),
      () => toast.error(t("conversation.view.copyFail"))
    )
  const lastId = useRef("") // à la fermeture, session vaut déjà null : le focus revient à la ligne de cette session
  useEffect(() => {
    if (id) lastId.current = id
  }, [id])
  const [tools, setTools] = useState(false)
  const [questionLead, setQuestionLead] = useState<string | null>(null)
  const [view, setView] = useLocal("gld.session-view", "visuel") // choix gardé dans ce navigateur
  const [termOn, setTermOn] = useState(false) // GLD_WEB_TERMINAL=1 côté serveur
  const previousView = useRef(view)
  useEffect(() => {
    const leftTerminal =
      previousView.current === "terminal" && view !== "terminal"
    previousView.current = view
    if (leftTerminal && id) void revealPendingAnswer(id) // indépendant de termOn : la vue enregistrée peut venir d'une autre session
  }, [view, id])
  useEffect(() => {
    api.termInfo().then(
      (terminalInfo) => setTermOn(terminalInfo.enabled),
      () => {}
    )
  }, [])
  const [documentsOpen, setDocumentsOpen] = useState(false)
  const [loadedOpen, setLoadedOpen] = useState(false) // instructions réellement chargées (hook InstructionsLoaded)
  const [statsOpen, setStatsOpen] = useState(false)
  // Les messages sont rangés avec la clé (session, outils) qui les a produits : tant qu'elle ne correspond
  // pas à la demande courante, on affiche le chargement, sans remise à zéro synchrone dans un effet.
  // start/more : décalage de la première ligne lue et existence de messages plus anciens (lecture par la fin).
  const [loaded, setLoaded] = useState<{
    key: string
    msgs: Msg[]
    start: number
    more: boolean
  } | null>(null)
  const [loadingOlder, setLoadingOlder] = useState(false)
  const idRef = useRef(id)
  useEffect(() => {
    idRef.current = id // lu par le gestionnaire de défilement, qui ne se réabonne pas à chaque changement de session
  }, [id])
  const restoring = useRef(false) // position mémorisée en cours de rétablissement : le suivi de la fin attend
  const keepScroll = useRef(false) // le chargement de messages plus anciens ne doit pas ramener à la fin
  const [info, setInfo] = useState<{ id: string; detail: Detail } | null>(null)
  const area = useRef<HTMLDivElement | null>(null)
  // La modale monte son contenu dans un rendu ultérieur à celui qui a ouvert la session : sans cet état, les effets de défilement
  // s'exécutent quand la zone n'existe pas encore (messages déjà en cache) et ne se relancent jamais.
  const [areaMounted, setAreaMounted] = useState(false)
  const setArea = useCallback((node: HTMLDivElement | null) => {
    area.current = node
    setAreaMounted(!!node)
  }, [])
  const key = id ? `${dir}/${id}/${tools}` : ""
  // Même session, autre clé (outils affichés ou masqués) : l'ancien contenu reste à l'écran jusqu'à l'arrivée du nouveau.
  const isSameSessionLoaded = !!id && !!loaded?.key.startsWith(`${dir}/${id}/`)
  const msgs = loaded?.key === key || isSameSessionLoaded ? loaded!.msgs : null
  const detail = info && info.id === id ? info.detail : null
  // Tour en cours (ou dernier tour) écrit depuis le navigateur, affiché à la suite de la conversation.
  const [chat, setChat] = useState<Turn | null>(null)
  const [ask, setAsk] = useState<Ask | null>(null)
  const forkFromMessage = useForkFromMessage(dir, id)
  const rewind = (messageOffset: number) =>
    setAsk({
      title: t("conversation.view.rewind"),
      body: t("conversation.view.rewindBody"),
      confirm: t("conversation.view.rewind"),
      run: () =>
        void api.convRewind(dir, id, messageOffset).then(
          (response) => {
            toast.success(response.message)
            setChat(null)
            void reloadRef.current()
          },
          (error) => toast.error(errMsg(error))
        ),
    })
  const turn = chat?.id === id ? chat : null
  // Message envoyé à une session ouverte (tmux) : on relit son transcript tant qu'elle travaille, pour montrer la réponse au fil de l'eau.
  const [sentAt, setSentAt] = useState<{ id: string; at: number } | null>(null)
  const viewport = useCallback(
    () =>
      area.current?.querySelector<HTMLElement>(
        '[data-slot="scroll-area-viewport"]'
      ),
    []
  )
  const loadedNow = loaded?.key === key ? loaded : null
  // Relecture (après un tour) : au moins la page de base, plus de quoi garder ce qui est déjà affiché.
  // Les relectures se chevauchent (toutes les 2 s pendant qu'une session travaille, plus celle de l'envoi) : sur un serveur lent, une
  // réponse plus ancienne arrivait après une plus récente et faisait disparaître les derniers messages. Seule la dernière demande
  // compte ; renvoie les messages lus, ou null si une demande plus récente l'a remplacée.
  const seq = useRef(0)
  const reload = () => {
    seq.current += 1
    const requestNumber = seq.current
    const limit = Math.max(
      PAGE,
      (loadedNow?.msgs.length ?? 0) + RELOAD_EXTRA_MESSAGES
    )
    return api
      .conv({ dir, id }, tools, { limit, anchors: true })
      .then((conversation) => {
        if (requestNumber !== seq.current) return null
        setLoaded({
          key,
          msgs: conversation.msgs,
          start: conversation.start ?? 0,
          more: !!conversation.more,
        })
        return conversation.msgs
      })
  }
  const reloadRef = useRef(reload)
  useEffect(() => {
    reloadRef.current = reload
  })
  const older = useCallback(async () => {
    if (!loadedNow || loadingOlder) return
    setLoadingOlder(true)
    seq.current += 1 // une relecture en vol, plus ancienne que ce chargement, ne doit pas l'écraser
    const requestNumber = seq.current
    const olderPage = await api.conv({ dir, id }, tools, {
      limit: PAGE,
      before: loadedNow.start,
      anchors: true,
    })
    if (requestNumber !== seq.current) {
      setLoadingOlder(false) // une relecture plus récente est passée : on redemandera
      return
    }
    keepScroll.current = true
    setLoaded({
      key,
      msgs: [...olderPage.msgs, ...loadedNow.msgs],
      start: olderPage.start ?? 0,
      more: !!olderPage.more,
    })
    setLoadingOlder(false)
    // Pas de correction manuelle du défilement : le navigateur garde tout seul l'ancrage sur le message affiché
    // (une correction à la main s'ajoutait à la sienne et faisait sauter la vue).
  }, [loadedNow, loadingOlder, dir, id, tools, key])

  useEffect(() => {
    if (!id) return
    let isMounted = true
    api
      .conv({ dir, id }, tools, { limit: PAGE, anchors: true })
      .then((conversation) => {
        if (isMounted)
          setLoaded({
            key,
            msgs: conversation.msgs,
            start: conversation.start ?? 0,
            more: !!conversation.more,
          })
      })
    return () => {
      isMounted = false
    }
  }, [dir, id, tools, key])

  useEffect(() => {
    if (!id) return
    let isMounted = true
    api
      .info({ dir, id })
      .then(
        (sessionDetail) => isMounted && setInfo({ id, detail: sessionDetail })
      )
    return () => {
      isMounted = false
    }
  }, [dir, id])

  useEffect(() => {
    if (!sentAt || sentAt.id !== id) return
    let isMounted = true
    const reloadTimer = setInterval(async () => {
      const elapsedMs = Date.now() - sentAt.at
      if (elapsedMs > LIVE_RELOAD_MAX_DURATION_MS) {
        setSentAt(null)
        void reloadRef.current() // onglet resté en arrière-plan : le transcript a pu avancer sans qu'aucun tick le relise
        return
      }
      const idleState = await Promise.all([
        reloadRef.current(),
        api.sessionIdle(id),
      ]).then(
        ([, sessionIdle]) => sessionIdle,
        () => null
      ) // serveur coupé : on réessaie au tour suivant
      // Le premier relevé suit de près l'envoi : la session n'a pas encore commencé, on laisse quelques secondes.
      const isIdleAfterGrace =
        isMounted &&
        !!idleState?.idle &&
        Date.now() - sentAt.at > LIVE_IDLE_GRACE_MS
      if (!isIdleAfterGrace) return
      setSentAt(null)
      // Le relevé a pu précéder l'écriture de la dernière réponse dans le transcript : une relecture de plus, juste après.
      setTimeout(() => void reloadRef.current(), FINAL_RELOAD_DELAY_MS)
    }, LIVE_RELOAD_INTERVAL_MS)
    return () => {
      isMounted = false
      clearInterval(reloadTimer)
    }
  }, [sentAt, id])

  // Un onglet masqué voit ses minuteurs ralentis ou gelés par le navigateur : au retour, on relit tout de suite le transcript.
  useEffect(() => {
    if (!id) return
    const reloadWhenVisible = () => {
      if (document.visibilityState === "visible") void reloadRef.current()
    }
    document.addEventListener("visibilitychange", reloadWhenVisible)
    return () =>
      document.removeEventListener("visibilitychange", reloadWhenVisible)
  }, [id])

  // Session qui passe en attente alors qu'elle est affichée (même pilotée depuis son terminal) : sa dernière réponse vient d'être écrite.
  const idle = !!id && actions.waiting.has(id)
  useEffect(() => {
    if (!idle) return
    void reloadRef.current()
    const reloadTimer = setTimeout(
      () => void reloadRef.current(),
      FINAL_RELOAD_DELAY_MS
    )
    return () => clearTimeout(reloadTimer)
  }, [idle, id])

  // Le suivi de la fin (aimant, recollage pendant que les hauteurs se précisent, échappement quand l'utilisateur remonte) vient de
  // use-stick-to-bottom, branché sur la zone de défilement et son contenu dès que la modale les a montés.
  const {
    scrollRef,
    contentRef,
    scrollToBottom,
    stopScroll,
    isAtBottom,
    escapedFromLock,
  } = useStickToBottom({ initial: "instant", resize: "instant" })
  // La file du composeur qui grandit rétrécit la zone sans changer le contenu, que use-stick-to-bottom n'observe pas : on recolle à la fin.
  const wasAtEnd = useRef(true)
  useEffect(() => {
    wasAtEnd.current = isAtBottom && !escapedFromLock
  }, [isAtBottom, escapedFromLock])
  useEffect(() => {
    const viewportElement = viewport()
    if (!viewportElement) return
    scrollRef(viewportElement)
    contentRef(viewportElement.firstElementChild as HTMLElement | null)
    const viewportObserver =
      typeof ResizeObserver === "undefined"
        ? null
        : new ResizeObserver(
            () => wasAtEnd.current && void scrollToBottom("instant")
          )
    viewportObserver?.observe(viewportElement)
    return () => {
      viewportObserver?.disconnect()
      scrollRef(null)
      contentRef(null)
    }
  }, [areaMounted, viewport, scrollRef, contentRef, scrollToBottom])
  const toEnd = useCallback(
    () => jumpToEnd(viewport(), scrollToBottom),
    [viewport, scrollToBottom]
  )
  // À l'ouverture : la vue reste collée à la fin pendant que la hauteur du contenu se précise (rendu paresseux, images, code), sauf si
  // l'utilisateur remonte.
  const pinEnd = useCallback(
    () =>
      void scrollToBottom({
        animation: "instant",
        duration: PIN_END_DURATION_MS,
      }),
    [scrollToBottom]
  )
  // Rétablit la position mémorisée pendant que les hauteurs se précisent (rendu paresseux), jusqu'à ce que l'utilisateur prenne la main
  // ou au bout de 1,5 s.
  const restore = useCallback(
    (top: number) => {
      const viewportElement = viewport()
      if (!viewportElement) return
      restoring.current = true
      void stopScroll()
      const scrollToSavedTop = () => {
        viewportElement.scrollTop = top
      }
      scrollToSavedTop()
      const restoreInterval = setInterval(scrollToSavedTop, RESTORE_INTERVAL_MS)
      const stop = () => {
        clearInterval(restoreInterval)
        clearTimeout(restoreTimer)
        restoring.current = false
        USER_INPUT_EVENTS.forEach((eventName) =>
          viewportElement.removeEventListener(eventName, stop)
        )
      }
      const restoreTimer = setTimeout(stop, RESTORE_DURATION_MS)
      USER_INPUT_EVENTS.forEach((eventName) =>
        viewportElement.addEventListener(eventName, stop, { passive: true })
      )
    },
    [viewport, stopScroll]
  )
  // Chargement paresseux : les messages plus anciens arrivent d'eux-mêmes quand on remonte près du début.
  const top = useRef<HTMLDivElement>(null)
  const more = !!loadedNow?.more
  useEffect(() => {
    const topSentinel = top.current
    const viewportElement = viewport()
    if (!topSentinel || !viewportElement || !more) return
    const intersectionObserver = new IntersectionObserver(
      ([sentinelEntry]) => {
        if (sentinelEntry.isIntersecting) void older()
      },
      { root: viewportElement, rootMargin: "600px 0px 0px 0px" }
    )
    intersectionObserver.observe(topSentinel)
    return () => intersectionObserver.disconnect()
  }, [more, older, viewport])
  const doubleTapMenu = useDoubleTapContextMenu()
  const toTop = () => viewport()?.scrollTo({ top: 0 })
  // La vue descend à l'ouverture, à l'envoi d'un message, et suit la fin tant que l'utilisateur y est. Dès qu'il remonte lire, elle ne
  // bouge plus ; le bouton « Aller à la fin » prend le relais.
  const opened = useRef("") // session déjà amenée à la fin une fois
  // isAtBottom vaut aussi vrai à moins de 70 px de la fin : échappé du suivi, la vue doit proposer le bouton, pas l'indicateur
  const away = !isAtBottom || escapedFromLock
  const [fromTop, setFromTop] = useState(false)
  const ready = !!session && msgs !== null
  // Des hauteurs se précisent après l'ouverture (rendu paresseux, images) : la zone reste masquée le temps que la session soit à sa place.
  const [settledId, setSettledId] = useState("")
  if (!id && settledId) setSettledId("") // fermée : la prochaine ouverture masque de nouveau la zone
  const isSettling = ready && !!id && settledId !== id
  useEffect(() => {
    const viewportElement = viewport()
    if (!viewportElement) return
    const onScroll = () => {
      // use-stick-to-bottom vise scrollHeight - 1 : on comble ce dernier pixel, sinon la fin reste à 1 px
      const remainingPx = distanceToEnd(viewportElement)
      if (remainingPx > 0 && remainingPx < LAST_PIXEL_PX && !restoring.current)
        viewportElement.scrollTop = viewportElement.scrollHeight
      setFromTop(viewportElement.scrollTop > FROM_TOP_THRESHOLD_PX)
      // à moins d'une page de la fin : la réouverture redescend à la fin
      // pas avant que la session ait été amenée à sa place : le défilement à 0 d'une zone fraîchement montée serait mémorisé et rétabli à la réouverture
      if (
        idRef.current &&
        opened.current === idRef.current &&
        !restoring.current
      )
        scrollMem.set(idRef.current, {
          top: viewportElement.scrollTop,
          end: distanceToEnd(viewportElement) < viewportElement.clientHeight,
        })
    }
    onScroll()
    viewportElement.addEventListener("scroll", onScroll, { passive: true })
    return () => viewportElement.removeEventListener("scroll", onScroll)
  }, [viewport, ready, areaMounted])
  useEffect(() => {
    if (!id) opened.current = ""
    // Messages plus anciens chargés : la position reste. Mais jamais avant que la session ait été amenée à la fin (ou à sa position mémorisée) :
    // sinon un chargement déclenché dès l'ouverture sautait l'ancrage et laissait la vue à une demi-ligne de la fin.
    const keepsOlderPagePosition = keepScroll.current && opened.current === id
    keepScroll.current = false
    if (keepsOlderPagePosition) return
    if (!msgs) return
    if (opened.current === id || !viewport()) return
    opened.current = id
    const savedPosition = scrollMem.get(id)
    if (savedPosition && !savedPosition.end) restore(savedPosition.top)
    else pinEnd()
    setTimeout(() => setSettledId(id), SETTLE_DELAY_MS)
  }, [msgs, pinEnd, restore, viewport, id, ready, areaMounted])
  const inTerm = termOn && view === "terminal" && !!id && actions.live.has(id)
  // Envoi d'un message : on descend pour voir la réponse arriver ; la bibliothèque garde ensuite la vue collée à la fin.
  const sentDown = toEnd

  // Contexte du dernier appel : fenêtre de 1 M de tokens si le modèle l'indique ou si on l'a déjà dépassée de 200 k, sinon 200 k.
  const ctx = live.st?.context ?? 0
  const win = windowOf(live.st?.model ?? "", ctx)
  const shouldHintCompact = actions.live.has(id) && ctx >= win * COMPACT_HINT_AT
  const hint = shouldHintCompact
    ? t("conversation.view.compactHint", {
        ctx: compact(ctx),
        pct: Math.round((ctx / win) * 100),
      })
    : null
  // Cache expiré (voir HOT) sur une session qui a déjà un gros contexte : la reprendre le réécrit entièrement au tarif plein.
  const isColdWithLargeContext =
    !!session &&
    actions.now > 0 &&
    actions.now - session.mtime >= HOT &&
    session.tok.cr + session.tok.cw >= COLD_HINT_MIN_TOKENS
  const cold = isColdWithLargeContext
    ? {
        text: t("conversation.view.coldHint", { when: ago(session.mtime) }),
        onNew: () => row && actions.newSession(row.g.project),
      }
    : null
  // Le bandeau de cache expiré du Composer propose déjà « Nouvelle session » : l'en-tête ne le répète pas.
  const coldHintOffersNewSession = !!cold && !inTerm
  const metaExtra = session && (
    <>
      {(live.st?.model || detail?.models.at(-1)) && (
        <Chip asChild>
          <code title={t("conversation.live.model")}>
            {live.st?.model || detail?.models.at(-1)}
          </code>
        </Chip>
      )}
      <ForkedFrom id={id} />
      <LiveAgents live={live} dir={dir} id={id} />
      <LiveTasks live={live} dir={dir} id={id} />
      {gitDirs.map((repoDir) => (
        <span
          key={repoDir}
          className="flex min-w-0 flex-wrap items-center gap-1.5 text-xs md:shrink-0 max-md:flex-nowrap"
          title={repoDir}
        >
          <GitRepo
            dir={repoDir}
            st={git.status[repoDir]}
            origin={{ id, dir }}
            chip
          />
        </span>
      ))}
      <GitRepos dirs={gitSubs} status={git.status} origin={{ id, dir }} />
      <ReviewButton
        dir={dir}
        id={id}
        hasRepo={gitDirs.length + gitSubs.length > 0}
      />
    </>
  )
  const moreMenu = row && (
    <SessionDropdown
      row={row}
      after={onClose}
      extra={
        <>
          {session && (
            <DropdownMenuItem
              onSelect={() =>
                actions.open({ dir: session.dir, id: session.id })
              }
            >
              <RefreshCcwDot /> {t("conversation.view.resume")}
            </DropdownMenuItem>
          )}
          <DropdownMenuItem
            onSelect={() => setLoadedOpen(true)}
            title={t("conversation.view.instructionsTitle")}
          >
            <FileText /> {t("conversation.view.instructions")}
          </DropdownMenuItem>
          <DropdownMenuGroup className="md:hidden">
            <DropdownMenuCheckboxItem
              checked={tools}
              onCheckedChange={(checked) => setTools(checked === true)}
            >
              {t("conversation.view.showTools")}
            </DropdownMenuCheckboxItem>
            <DropdownMenuItem onSelect={() => setStatsOpen(true)}>
              <BarChart3 /> {t("conversation.live.stats")}
            </DropdownMenuItem>
            {session && <KeepWarmItem s={session} />}
            {actions.live.has(id) && !actions.background.has(id) && (
              <DropdownMenuItem
                onSelect={() => actions.stop([id], onClose)}
                title={t("conversation.composer.closeTitle")}
              >
                <Power /> {t("conversation.composer.close")}
              </DropdownMenuItem>
            )}
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
        </>
      }
    >
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={t("conversation.view.moreActions")}
      >
        <MoreHorizontal />
      </Button>
    </SessionDropdown>
  )

  return (
    <Dialog open={!!session} onOpenChange={(isOpen) => !isOpen && onClose()}>
      <DialogContent
        sheet={false}
        {...swipeHandlers(
          (swipeDirection) => swipeDirection === "right" && onClose(),
          true
        )}
        className="safe-t safe-b safe-x flex h-[calc(var(--vvh,100dvh)*0.94)] w-[96vw] max-w-none flex-col gap-0 overflow-hidden p-0 sm:max-w-none max-md:top-[var(--vvt,0px)] max-md:left-0 max-md:h-[var(--vvh,100dvh)] max-md:w-screen max-md:translate-x-0 max-md:translate-y-0 max-md:rounded-none max-md:border-0 max-md:[&>[data-slot=dialog-close]]:top-[calc(env(safe-area-inset-top)+0.625rem)] max-md:[&>[data-slot=dialog-close]]:right-[calc(env(safe-area-inset-right)+0.625rem)] phone-landscape:in-data-[kb]:[&>[data-slot=dialog-close]]:hidden"
        onOpenAutoFocus={(focusEvent) => {
          focusEvent.preventDefault()
          focusComposer()
          // Zone de saisie absente (écran tactile, question en cours) : le focus resterait sur la ligne cliquée, masquée par aria-hidden.
          const dialogContent = focusEvent.currentTarget as HTMLElement
          if (!dialogContent.contains(document.activeElement))
            dialogContent.focus()
        }}
        onCloseAutoFocus={(focusEvent) =>
          focusRow(lastId.current) && focusEvent.preventDefault()
        }
      >
        <DialogHeader className="gap-1 border-b px-4 pt-2.5 pr-12 pb-3 md:px-6 md:pr-12 md:pb-4 max-md:pr-[3.75rem] phone-landscape:in-data-[kb]:hidden">
          {/* Téléphone : titre et boutons sur la première ligne, pastilles sur toute la largeur en dessous. */}
          <div className="flex items-start gap-4 max-md:grid max-md:grid-cols-[minmax(0,1fr)_auto] max-md:items-center max-md:gap-x-2 max-md:gap-y-1">
            <div className="min-w-0 flex-1 space-y-1 max-md:contents">
              <DialogTitle className="truncate text-lg tracking-tight">
                {session?.title}
              </DialogTitle>
              <DialogDescription className="sr-only">
                {t("conversation.view.description")}
              </DialogDescription>
              {session && (
                <Meta
                  session={session}
                  onFolder={onFolder}
                  extra={metaExtra}
                  hiddenOnPhone={inTerm}
                />
              )}
            </div>
            {session && (
              <div className="flex shrink-0 flex-col items-end gap-1 text-xs text-muted-foreground max-md:col-start-2 max-md:row-start-1">
                <div className="flex min-h-7 items-center gap-2 max-md:hidden">
                  <CacheState s={session} />
                  {actions.background.has(id) ? (
                    <>
                      <BgBadge id={id} />
                      <Button
                        variant="outline"
                        size="xs"
                        className="text-destructive"
                        onClick={() => actions.stop([id])}
                        title={t("shell.list.backgroundHint")}
                      >
                        <Power /> {t("conversation.view.stopBackground")}
                      </Button>
                    </>
                  ) : null}
                </div>
                <div className="flex items-center gap-1 md:-mr-[38px]">
                  <StatsButton
                    live={live}
                    s={session}
                    onClick={() => setStatsOpen(true)}
                  />
                  <Button
                    variant="outline"
                    size="xs"
                    onClick={() => setDocumentsOpen(true)}
                    title={t("conversation.documents.buttonTitle")}
                  >
                    <FileStack />{" "}
                    <span className="max-md:hidden">
                      {t("conversation.documents.button")}
                    </span>
                  </Button>
                  {row && !row.g.missing && !coldHintOffersNewSession && (
                    <Button
                      variant="outline"
                      size="xs"
                      className="max-md:hidden"
                      onClick={() => actions.newSession(row.g.project)}
                      title={t("conversation.view.newSessionTitle")}
                    >
                      <MessageSquarePlus /> {t("conversation.view.newSession")}
                    </Button>
                  )}
                  <NotificationBell />
                  {moreMenu}
                </div>
              </div>
            )}
          </div>
        </DialogHeader>
        {session && <KeepWarmBanner s={session} />}
        {carousel && (
          <div className="flex flex-wrap items-center gap-2 border-b bg-warning/10 px-4 py-1.5 text-sm">
            <GalleryHorizontalEnd className="size-4 text-warning" aria-hidden />{" "}
            {t("conversation.view.carousel", { count: carousel.n })}
            <Button
              variant="outline"
              size="icon-sm"
              className="ml-auto"
              onClick={carousel.prev}
              title={t("conversation.view.prev")}
              aria-label={t("conversation.view.prev")}
            >
              <ChevronLeft />
            </Button>
            <Button
              variant="outline"
              size="icon-sm"
              onClick={carousel.next}
              title={t("conversation.view.next")}
              aria-label={t("conversation.view.next")}
            >
              <ChevronRight />
            </Button>
            <Button variant="ghost" size="sm" onClick={carousel.stop}>
              {t("conversation.view.quitCarousel")}
            </Button>
          </div>
        )}
        {session && (
          <LiveStats
            live={live}
            s={session}
            project={row?.g.project ?? session.cwd}
            detail={detail}
            shown={statsOpen}
            onShown={setStatsOpen}
          />
        )}
        {/* Paysage, clavier ouvert : 148 px visibles, tout va à la saisie et à son bouton d'envoi. Invisible et non masqué, pour garder la position de défilement. */}
        <div
          className={cn(
            "relative flex min-h-0 flex-1 flex-col phone-landscape:in-data-[kb]:invisible",
            // Téléphone : le terminal prend toute la page. Hauteur nulle plutôt que masqué, pour garder la position de défilement.
            inTerm && "max-md:invisible max-md:h-0 max-md:flex-none"
          )}
        >
          {fromTop && (
            <Button
              size="sm"
              variant="secondary"
              className="absolute top-2 right-2 z-10 size-8 rounded-full p-0 opacity-80 shadow-md md:top-3 md:right-4 md:h-8 md:w-auto md:px-3 md:opacity-100"
              onClick={toTop}
              title={t("conversation.view.toTop")}
              aria-label={t("conversation.view.toTop")}
            >
              <ArrowUpToLine />{" "}
              <span className="hidden md:inline">
                {t("conversation.view.toTop")}
              </span>
            </Button>
          )}
          <ScrollArea
            ref={setArea}
            className={cn("min-h-0 flex-1", isSettling && "invisible")}
          >
            <div className="session-text mx-auto max-w-page space-y-6 px-3 py-4 md:px-8 md:py-6">
              {msgs === null && (
                <>
                  <Skeleton className="ml-auto h-10 w-2/3" />
                  <Skeleton className="h-24 w-full" />
                  <Skeleton className="ml-auto h-10 w-1/2" />
                </>
              )}
              {loadedNow?.more && (
                <div ref={top} className="text-center">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={older}
                    disabled={loadingOlder}
                  >
                    {loadingOlder ? (
                      <Fan className="animate-spin" />
                    ) : (
                      <ArrowUpToLine />
                    )}{" "}
                    {t("conversation.view.loadOlder")}
                  </Button>
                </div>
              )}
              {msgs &&
                groupTools(dedupeDocs(msgs)).map((entry, entryIndex) =>
                  "count" in entry ? (
                    <ToolAnchor
                      key={`a${entry.from}`}
                      dir={dir}
                      id={id}
                      g={entry}
                    />
                  ) : entry.o === undefined ? (
                    <Message
                      key={entryIndex}
                      m={entry}
                      conv={{ dir, id, tools }}
                    />
                  ) : (
                    <ContextMenu key={`${entry.o}.${entry.n ?? 0}`}>
                      <ContextMenuTrigger asChild className="select-text">
                        <div
                          {...doubleTapMenu}
                          onContextMenu={(contextMenuEvent) => {
                            const clickedElement =
                              contextMenuEvent.target as HTMLElement
                            setHit({
                              sel: window.getSelection()?.toString() ?? "",
                              code:
                                clickedElement.closest("pre")?.textContent ??
                                "",
                              link: clickedElement.closest("a")?.href ?? "",
                            })
                          }}
                        >
                          <Message m={entry} conv={{ dir, id, tools }} />
                        </div>
                      </ContextMenuTrigger>
                      <ContextMenuContent>
                        {hit.sel.trim() && (
                          <ContextMenuItem onSelect={() => copy(hit.sel)}>
                            <Copy /> {t("conversation.view.copySelection")}
                          </ContextMenuItem>
                        )}
                        {hit.code && (
                          <ContextMenuItem
                            onSelect={() => copy(hit.code.replace(/\n$/, ""))}
                          >
                            <Copy /> {t("conversation.view.copyBlock")}
                          </ContextMenuItem>
                        )}
                        {hit.link && (
                          <ContextMenuItem onSelect={() => copy(hit.link)}>
                            <Copy /> {t("conversation.view.copyLink")}
                          </ContextMenuItem>
                        )}
                        <ContextMenuItem onSelect={() => copy(entry.t)}>
                          <Copy /> {t("conversation.view.copyMessage")}
                        </ContextMenuItem>
                        <ContextMenuItem
                          onSelect={() => void forkFromMessage(entry.o!)}
                        >
                          <GitBranch /> {t("conversation.view.fork")}
                        </ContextMenuItem>
                        <ContextMenuSeparator />
                        <ContextMenuItem
                          variant="destructive"
                          onSelect={() => rewind(entry.o!)}
                        >
                          <Undo2 /> {t("conversation.view.rewind")}
                        </ContextMenuItem>
                      </ContextMenuContent>
                    </ContextMenu>
                  )
                )}
              {msgs?.length === 0 && !turn && (
                <p className="text-center text-muted-foreground">
                  {t("conversation.view.empty")}
                </p>
              )}
              {turn?.msgs
                .filter((turnMessage) => tools || turnMessage.r !== "tool")
                .map((turnMessage, turnMessageIndex) => (
                  <Message
                    key={`t${turnMessageIndex}`}
                    m={turnMessage}
                    conv={{ dir, id, tools }}
                  />
                ))}
              {turn?.running && (
                <p
                  role="status"
                  className="flex items-center gap-2 text-muted-foreground"
                >
                  <Fan className="size-4 animate-spin" aria-hidden />{" "}
                  {t("conversation.view.replying")}
                </p>
              )}
              {questionLead && (
                <Message m={{ r: "assistant", t: questionLead }} />
              )}
              <LiveBar live={live} id={id} />
              {turn?.error && (
                <p className="rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-destructive">
                  {turn.error}
                </p>
              )}
            </div>
          </ScrollArea>
          {away ? (
            <Button
              size="sm"
              variant="secondary"
              className="absolute right-4 bottom-3 rounded-full shadow-md"
              onClick={toEnd}
              aria-label={t("conversation.view.toEndAria")}
            >
              <ArrowDown /> {t("conversation.view.toEnd")}
            </Button>
          ) : (
            <SquareChevronsDown
              role="status"
              aria-label={t("conversation.view.following")}
              className="absolute right-4 bottom-3 size-5 text-success"
            />
          )}
        </div>
        {inTerm && (
          <div className="flex h-1/2 min-h-48 shrink-0 flex-col border-t max-md:h-auto max-md:min-h-0 max-md:flex-1 max-md:shrink max-md:border-t-0">
            <Suspense fallback={null}>
              <FullTerminal
                key={id}
                id={id}
                leading={
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => setView("visuel")}
                    title={t("conversation.view.modeTitle")}
                  >
                    <MessagesSquare /> {t("conversation.view.modeVisual")}
                  </Button>
                }
              />
            </Suspense>
          </div>
        )}
        {session && !inTerm && (
          <Composer
            dir={dir}
            id={id}
            args={args}
            defaultChoice={choice}
            live={actions.live.has(id)}
            liveState={live}
            onSent={() => {
              actions.touch(id)
              setSentAt({ id, at: Date.now() })
              sentDown()
              void reloadRef.current()
              carousel?.next()
            }}
            onStart={() => actions.touch(id)}
            onWrite={sentDown}
            onLead={setQuestionLead}
            compactHint={hint}
            coldHint={cold}
            extra={
              <>
                {termOn && actions.live.has(id) && (
                  <Button
                    variant="ghost"
                    size="xs"
                    className="text-muted-foreground max-md:pointer-coarse:w-11"
                    onClick={() => setView("terminal")}
                    title={t("conversation.view.modeTitle")}
                  >
                    <SquareTerminal />{" "}
                    <span className="max-md:pointer-coarse:sr-only">
                      {t("conversation.view.modeTerminal")}
                    </span>
                  </Button>
                )}
                {!actions.live.has(id) && (
                  <Button
                    size="xs"
                    variant="ghost"
                    disabled
                    className="text-muted-foreground max-md:pointer-coarse:hidden"
                    title={t("conversation.composer.rawScreenTitle")}
                  >
                    <Bug /> {t("conversation.composer.rawScreen")}
                  </Button>
                )}
                <Button
                  variant="ghost"
                  size="xs"
                  className={cn(
                    "max-md:hidden",
                    tools ? "text-primary" : "text-muted-foreground"
                  )}
                  onClick={() => setTools(!tools)}
                  aria-pressed={tools}
                >
                  <Wrench /> {t("conversation.view.tools")}
                </Button>
              </>
            }
            turn={turn}
            setTurn={(update) =>
              setChat((currentChat) =>
                update(currentChat?.id === id ? currentChat : null)
              )
            }
            // Le transcript contient maintenant le tour : on le relit, et le tour affiché à part disparaît (sauf erreur).
            onDone={async () => {
              // Le tour affiché à part ne disparaît que lorsque le transcript relu le contient (Claude l'écrit parfois avec retard) :
              // sinon la réponse s'effaçait un instant, voire jusqu'à la relecture suivante.
              const sent = turn?.msgs
                .find((turnMessage) => turnMessage.r === "user")
                ?.t.trim()
              let sentIsInTranscript = false
              for (let attempt = 0; attempt < TURN_RELOAD_ATTEMPTS; attempt++) {
                const reloadedMessages = await reload()
                if (reloadedMessages === null || !sent) break
                const sentPrefix = sent.slice(0, SENT_PREFIX_LENGTH)
                const transcriptHasSent = reloadedMessages
                  .slice(-RECENT_MESSAGES_CHECKED)
                  .some(
                    (reloadedMessage) =>
                      reloadedMessage.r === "user" &&
                      reloadedMessage.t.includes(sentPrefix)
                  )
                if (transcriptHasSent) {
                  sentIsInTranscript = true
                  break
                }
                await new Promise((resolve) =>
                  setTimeout(resolve, TURN_RELOAD_DELAY_MS)
                )
              }
              setChat((currentChat) =>
                currentChat?.id === id &&
                (!currentChat.error || sentIsInTranscript)
                  ? { ...currentChat, msgs: [] }
                  : currentChat
              )
            }}
          />
        )}
        <Confirm ask={ask} onClose={() => setAsk(null)} />
        <DocumentsDialog
          id={id}
          dir={session?.dir ?? ""}
          open={documentsOpen}
          onClose={() => setDocumentsOpen(false)}
        />
        <LoadedDialog
          id={id}
          home={actions.home}
          open={loadedOpen}
          onClose={() => setLoadedOpen(false)}
        />
      </DialogContent>
    </Dialog>
  )
}
