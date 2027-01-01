import {
  Menu,
  MessageSquarePlus,
  MoreHorizontal,
  TriangleAlert,
  RefreshCcwDot,
} from "lucide-react"
import { useTranslation } from "react-i18next"
import type { Group, Item, VGroup } from "@/lib/api"
import type { Route } from "@/lib/route"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import type { Actions, GroupActions } from "./actions"
import { AccountButton } from "./AccountDialog"
import { NotificationBell } from "./NotificationBell"
import { UserMenu } from "./auth/Profile"
import { useCan } from "@/lib/auth"
import { DD, GroupItems } from "./SessionMenu"
import { cn } from "@/lib/utils"

const SEARCHABLE_ROUTE_KINDS: Route["kind"][] = [
  "recent",
  "all",
  "active",
  "project",
  "group",
  "dir",
]

// En-tête de la page : titre, sous-titre, actions du dossier ou du groupe affiché, et avertissement d'un dossier disparu.
export function PageHeader({
  onMenu,
  title,
  sub,
  qt,
  route,
  g: group,
  vg: viewGroup,
  firstDir,
  own,
  rowCount,
  actions,
  groupActs,
  split,
  searchBox,
}: {
  onMenu: () => void // mobile : ouvre le menu
  title: string
  sub: string
  qt: string
  route: Route
  g: Group | null // dossier affiché
  vg: VGroup | undefined // groupe affiché
  firstDir: string | undefined // dossier de transcripts de la première session du dossier
  own: Item[] // sessions du dossier
  rowCount: number
  actions: Actions
  groupActs: GroupActions
  searchBox?: React.ReactNode // champ de recherche de la vue
  split?: boolean // vue en deux colonnes pleine largeur : l'en-tête suit leur bord gauche plutôt que le conteneur centré
}) {
  const { t } = useTranslation()
  const can = useCan()
  const exec = can("exec") // sans ce droit sur le home, sessions et terminal sont refusés : on ne les propose pas
  // Même axe que le contenu de la vue : le titre ne reste pas collé à gauche quand la liste est centrée sur grand écran.
  const isSearchableRoute = SEARCHABLE_ROUTE_KINDS.includes(route.kind)
  const canActInFolder = group && !group.missing && exec
  const box = cn(
    "flex flex-wrap items-center gap-x-3 px-3 md:px-6",
    !split && "mx-auto w-full max-w-page"
  )
  return (
    <>
      <header className="border-b bg-background">
        <div className={cn(box, "gap-y-2 pt-[13px] pb-3 md:py-4")}>
          <Button
            variant="ghost"
            size="icon-sm"
            className="md:hidden"
            onClick={onMenu}
            aria-label={t("shell.header.openMenu")}
            data-menu-trigger
          >
            <Menu />
          </Button>
          <div className="min-w-0 flex-1 md:basis-56">
            <h1 className="truncate text-xl font-semibold tracking-tight">
              {title}
            </h1>
            <p className="truncate text-sm text-muted-foreground">
              {sub}
              {qt && isSearchableRoute && t("shell.header.search", { q: qt })}
            </p>
          </div>
          {/* Petit écran : avec le titre sur la première ligne ; grand écran : en fin de ligne. */}
          <div className="flex items-center gap-1 md:order-last">
            <NotificationBell />
            <AccountButton />
            <UserMenu />
          </div>
          {searchBox}
          {canActInFolder && (
            <Button
              size="sm"
              onClick={() => actions.newSession(group.project)}
              title={t("shell.header.newInDirHint")}
            >
              <MessageSquarePlus /> {t("shell.header.newSession")}
            </Button>
          )}
          {canActInFolder && (
            <Button
              variant="outline"
              size="sm"
              onClick={() => actions.open({ dir: firstDir! })}
              title={t("shell.header.resumeRecentHint")}
            >
              <RefreshCcwDot /> {t("shell.tree.resumeRecent")}
            </Button>
          )}
          {viewGroup && rowCount > 0 && exec && (
            <>
              <Button
                size="sm"
                onClick={() => groupActs.prompt(viewGroup)}
                title={t("shell.header.newWithRefsHint")}
              >
                <MessageSquarePlus /> {t("shell.header.newSession")}
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={() => groupActs.open(viewGroup)}
                title={t("shell.header.resumeAllHint")}
              >
                <RefreshCcwDot /> {t("shell.header.resumeAll")}
              </Button>
            </>
          )}
          {viewGroup && exec && (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={t("shell.header.groupActions")}
                >
                  <MoreHorizontal />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-64">
                <GroupItems M={DD} vg={viewGroup} page />
              </DropdownMenuContent>
            </DropdownMenu>
          )}
        </div>
      </header>

      {group?.missing && (
        <div className="border-b bg-warning/10 text-sm">
          <div className={cn(box, "gap-3 py-3")}>
            <TriangleAlert className="size-4 shrink-0 text-warning" />
            <p className="flex-1">{t("shell.header.missing")}</p>
            <Button
              size="sm"
              variant="outline"
              onClick={() => actions.moveGroup(group, own)}
            >
              {t("shell.header.reassignShort")}
            </Button>
          </div>
        </div>
      )}
    </>
  )
}
