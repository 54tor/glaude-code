import { i18n } from "@/i18n"
import { readResponse } from "@/lib/apiError"
import { authFetch } from "@/lib/auth"
import { http, qs, seg, v1 } from "@/lib/http"

// Accès aux routes du serveur Go (gld/main.go).

// Fournisseurs d'agents de code (provider.go) : ce que chacun sait faire ; l'interface masque le reste.
export type Caps = {
  hotCache: boolean
  keepWarm: boolean
  config: boolean
  memory: boolean
  tuiPrompts: boolean
  resume: boolean
}
type ProviderInfo = { id: string; name: string; caps: Caps }
export type Session = {
  provider?: string
  id: string
  dir: string
  title: string
  named: boolean
  cwd: string
  mtime: number
  ask?: number
  kb: number
  tok: Tokens
  parent?: string
}
export type Tokens = { in: number; out: number; cr: number; cw: number }
export type Group = { project: string; missing: boolean; sessions: Session[] }
export type Project = { name: string; dirs: string[] } // ensemble nommé de dossiers de travail
export type VGroup = {
  name: string
  project: string
  ids: string[]
  fav?: boolean
}
export type Data = {
  home: string
  root: string
  groups: Group[]
  dirs: string[]
  live: string[]
  background?: string[]
  waiting: string[]
  shell?: string[]
  rc?: string[]
  asking?: string[]
  vgroups: VGroup[]
  favs: string[]
  forks?: Record<string, ForkOrigin>
  projects: Project[]
  providers: ProviderInfo[]
  lang?: string
}
// Snippet = commande Claude Code. key : u/<chemin> (personnelle) ou p/<dossier>/<chemin> (d'un projet).
export type Snippet = {
  key: string
  scope: string
  project: string
  path: string
  command: string
  description: string
  kb: number
  mtime: number
}
export type SnipScope = { dir: string; project: string }
export type MemFile = {
  key: string
  name: string
  kb: number
  mtime: number
  path: string
  type?: string // metadata.type du front matter
  paths?: string[] // règle scopée : globs du champ paths:
  tokens: number // estimation calibrée, ou compte réel si exact
  exact?: boolean // tokens est un compte réel (Haiku)
  always?: boolean // chargé à chaque session
  off?: boolean // règle désactivée (.md.off)
  gld?: boolean // règle livrée par gld (metadata.source: gld)
  warn?: string // front matter invalide
}
export type DocEntry = {
  path: string
  name: string
  ts?: string
  size: number
  missing?: boolean
  tooBig?: boolean
}
export type LoadEvent = {
  at: number
  session: string
  file: string
  type?: string
  reason?: string
  globs?: string[]
  trigger?: string
}
export type FileLoads = { sessions: number; last: number }
// Skills (skills.go)
export type PluginInst = {
  id: string
  version: string
  scope: string
  enabled: boolean
  project?: string
}
export type PluginAvail = {
  id: string
  name: string
  description: string
  marketplace: string
  installs: number
  installed: boolean
}
export type Marketplace = {
  name: string
  source: string
  repo?: string
  url?: string
}
export type Skill = {
  key: string
  name: string
  dir: string
  scope: "user" | "project" | "plugin" | "store"
  origin: "store" | "plugin" | "install" | "custom" // d'où vient le skill
  source?: string
  project?: string
  plugin?: string
  readOnly?: boolean
  description: string
  chars: number
  descTokens: number
  tokens: number
  manual?: boolean
  hidden?: boolean
  tools?: string
  files: number
  kb: number
  mtime: number
  path: string
  warn?: string
  lock?: SkillLock // posé par npx skills
}
type SkillLock = {
  source: string
  sourceType: string
  skillPath: string
  hash: string
  installedAt: string
  updatedAt: string
  link: boolean
  global: boolean
  managed: boolean
}
export type SkillHit = {
  ref: string
  source: string
  skill: string
  installs: string
  url: string
}
export type SkillFile = { rel: string; kb: number }

// Ce que chaque projet configure en propre (configproj.go)
export type ProjectCfg = {
  dir: string
  project: string
  files: {
    id: string
    label: string
    rows: { path: string; value: string }[]
  }[]
  perms: Record<string, { rule: string; scope: string }[]>
  hooks: HookInfo[]
  mcp: McpServer[]
  rules: { name: string; paths?: string[]; warn?: string }[]
  skills: string[]
  skillTools?: Record<string, string>
  docs: string[]
  specific: number
}

// Configuration de Claude Code (config*.go)
type ConfigFile = {
  id: string
  scope: "user" | "project" | "local"
  dir?: string
  label: string
  path: string
  exists: boolean
  error?: string
  data?: unknown
}
export type HookInfo = {
  scope: string
  file: string
  event: string
  matcher?: string
  type: string
  command: string
  missing?: string
}
export type CfgIssue = { file: string; kind: string; msg: string; dir?: string }
export type EffRow = {
  path: string
  values: Record<string, string>
  winner: string
  merged?: boolean
}
export type McpServer = {
  name: string
  scope: string
  project?: string
  type: string
  command?: string
  url?: string
  envKeys?: string[]
}
export type OutputStyle = {
  name: string
  description: string
  scope: "builtin" | "user" | "project"
  project?: string
}
export type PermSuggest = {
  rule: string
  count: number
  readOnly: boolean
  example: string
}
export type BackupInfo = { name: string; at: string; file: string; kb: number }
export type CfgOverview = {
  files: ConfigFile[]
  hooks: HookInfo[]
  issues: CfgIssue[]
  backups: BackupInfo[]
  plugins: { id: string; enabled: boolean; installed: boolean }[]
  projects: { dir: string; project: string }[]
}
export type CfgEdit = {
  file: string
  op: "set" | "delete" | "add" | "remove"
  path: string[]
  value?: unknown
}
export type Finding = { kind: string; keys: string[]; why: string }
export type Issue = { key: string; kind: string; msg: string; dir?: string }
export type MemProject = {
  dir: string
  project: string
  missing: boolean
  files: MemFile[]
}
export type TabSession = {
  id: string
  dir: string
  project: string
  title: string
}
export type TabSave = {
  name: string
  auto: boolean
  at: string
  sessions: TabSession[]
}
export type MemTarget = { dir: string; project: string }
export type Trashed = {
  id: string
  key: string
  path: string
  reason: string
  at: number
  kb: number
}
export type Hit = { dir: string; id: string; n: number; snip: string }
export type Item = { dir: string; id: string }
export type Detail = {
  prompts: string[]
  n: number
  branch: string
  models: string[]
  t0: string
  t1: string
  subagents: number
}
export type SubLive = {
  id: string
  desc: string
  type: string
  running: boolean
  activity: string
  context: number
  out: number
  mtime: number
}
type WfAgent = {
  label: string
  phase: string
  state: string
  model: string
  tokens: number
  toolCalls: number
  durationMs: number
  lastTool: string
}
export type Workflow = {
  runId: string
  taskId: string
  name: string
  summary: string
  status: string
  startTime: number
  durationMs: number
  totalTokens: number
  totalToolCalls: number
  phases: { title: string; detail: string }[]
  agents: WfAgent[]
  logs: string[]
}
export type PushPreferences = { asking: boolean; waiting: boolean }
export type PushState = PushPreferences & { subscribed: boolean }
export type PushSubscriptionBody = PushPreferences & {
  endpoint: string
  keys: { p256dh: string; auth: string }
  lang: string
}
export type BgTask = {
  id: string
  tool?: string
  desc: string
  status: string
  summary?: string
  start?: string
  end?: string
  hasOutput: boolean
}
export type LiveState = {
  said?: string
  open: boolean
  shell?: boolean
  status: string
  activity: string
  thinking: boolean
  generic?: boolean
  exec?: boolean
  since: number
  context: number
  out: number
  model: string
  tool?: string
  toolRunning?: boolean
  subs: SubLive[]
  tasks?: BgTask[]
  verbs?: string[]
  queue?: { t: string; ts: string }[]
  pending?: QItem[]
}
// File de messages côté serveur (queue.go) : auteur, et état d'envoi (uncertain : parti sans réponse, à trancher).
export type QItem = {
  id: string
  text: string
  author: "host" | "guest"
  guest?: string
  label?: string
  state: "queued" | "sending" | "uncertain"
  at: number
  sentAt?: number
}
type UsageLimit = {
  key: string
  label: string
  percent: number
  resetsAt?: string
  limitDollars?: number
  usedDollars?: number
  lockedWhy?: string
}
export type Account = {
  email: string
  name?: string
  org?: string
  orgType?: string
  tier?: string
  billing?: string
  extraUsage: boolean
  extraWhy?: string
  since?: string
  limits: UsageLimit[]
  limitsAt?: number
  refreshing?: boolean
  totalSessions: number
  totalMessages: number
  firstSession?: string
  days: {
    date: string
    messages: number
    sessions: number
    tools: number
    tokens?: Record<string, number>
  }[]
  statsAt?: string
  models: {
    model: string
    in: number
    out: number
    cacheRead: number
    cacheWrite: number
  }[]
}
// cut/len : texte coupé à l'octet cut d'un texte de len octets (message démesuré) ; la suite vient de api.convText.
export type Msg = {
  r: "user" | "assistant" | "tool" | "doc" | "ask"
  t: string
  ts?: string
  o?: number
  n?: number
  img?: string
  k?: number
  cut?: number
  len?: number
}
export type Ls = {
  path: string
  parent: string
  dirs: string[]
  sep: string
  error?: string
}
// Réponse textuelle d'une action de l'API /v1 (toast).
export type Said = { message: string }
export type ForkOrigin = { session: string; dir: string; after: number }
type AskOption = { label: string; description?: string }
export type AskQuestion = {
  question: string
  header?: string
  multiSelect: boolean
  options: AskOption[]
}
export type PendingAsk = { toolUseId: string; questions: AskQuestion[] }
export type AskReply = { selected: number[]; other?: string }
export type AskOutcome = {
  recorded: { q: string; a: string }[]
  mismatch: boolean
}
// La suite de touches est jouée côté serveur, puis la réponse enregistrée est attendue : plus long qu'un appel ordinaire.
const ANSWERS_TIMEOUT_MS = 60_000
export type SentNote = { id: string; at: number; text: string; to: string }
// Le serveur plafonne une requête multiple à 100 éléments ; les ?item= restent sous ~6 Ko d'URL pour les proxys.
const BULK_MAX = 100
const BULK_URL = 6000
function batches<T>(list: T[], size: (element: T) => number = () => 0): T[][] {
  const allBatches: T[][] = []
  let currentBatch: T[] = []
  let currentBatchSize = 0
  for (const element of list) {
    const elementSize = size(element)
    const isBatchFull =
      currentBatch.length >= BULK_MAX ||
      currentBatchSize + elementSize > BULK_URL
    if (currentBatch.length > 0 && isBatchFull) {
      allBatches.push(currentBatch)
      currentBatch = []
      currentBatchSize = 0
    }
    currentBatch.push(element)
    currentBatchSize += elementSize
  }
  if (currentBatch.length > 0) allBatches.push(currentBatch)
  return allBatches
}
// Longueur d'un « &item=<valeur> » dans l'URL.
const ITEM_PARAM_OVERHEAD = "&item=".length
const itemLen = (value: string) =>
  encodeURIComponent(value).length + ITEM_PARAM_OVERHEAD
// Lots à la suite ; les compteurs et les listes des réponses s'additionnent, et un lot en échec arrête la suite.
async function inBatches<T, R extends { message?: string }>(
  list: T[],
  run: (batch: T[]) => Promise<R>,
  size?: (element: T) => number
): Promise<R> {
  const listBatches = batches(list, size)
  if (listBatches.length <= 1) return run(listBatches[0] ?? [])
  const replies: R[] = []
  for (const batch of listBatches) replies.push(await run(batch))
  const merged: Record<string, unknown> = {}
  for (const reply of replies) {
    for (const [field, value] of Object.entries(reply)) {
      if (typeof value === "number")
        merged[field] = ((merged[field] as number) ?? 0) + value
      else if (Array.isArray(value))
        merged[field] = [...((merged[field] as unknown[]) ?? []), ...value]
      else if (field !== "message") merged[field] = value
    }
  }
  const firstLines = replies
    .map((reply) => (reply.message ?? "").split("\n")[0])
    .filter(Boolean)
  merged.message = [
    i18n.t("shell.act.batches", { n: replies.length }),
    ...firstLines,
  ].join("\n")
  return merged as R
}
export type Bulk = {
  done: string[]
  failed: { item: string; error: { code: string; message: string } }[]
}
export type CfgReply = {
  out: string
  before: string
  after: string
  warnings?: CfgIssue[]
}
// État git d'un dossier (gitstatus.go)
type GitRemoteSync = {
  name: string
  ahead: number
  behind: number
  missing?: boolean
}
export type GitState = {
  branch: string
  detached?: boolean
  upstream: boolean
  ahead: number
  behind: number
  changed: number
  untracked: number
  remotes?: GitRemoteSync[]
}
// Maintien au chaud d'une session (keepwarm.go) : pings automatiques, comptés et plafonnés.
export type WarmState = {
  dir: string
  on: boolean
  pings: number
  max: number
  lastPing: number
  note?: string
}
export type GitRemote = { name: string; url: string }
type UnpushedCommit = { hash: string; subject: string; date: string }
export type RemoteUnpushed = {
  name: string
  tracked: boolean
  total: number
  commits: UnpushedCommit[]
}
type ReviewFile = {
  path: string
  status: string
  from?: string
  touched: boolean
}
export type ReviewBaseKind = "head" | "upstream" | "commit"
export type ReviewTarget = {
  repo?: string
  base?: ReviewBaseKind
  commit?: string
}
export type Review = {
  repos: string[]
  repo: string
  base: ReviewBaseKind
  commit: string
  bases: { upstream: boolean }
  commits: UnpushedCommit[]
  files: ReviewFile[]
  more: number
}
export type ReviewFileDiff = {
  diff: string
  binary: boolean
  truncated: boolean
}
export type ReviewComment = {
  repo: string
  path: string
  side: "old" | "new"
  line: number
  lineText: string
  text: string
}
export type GitChange = { path: string; status: string; from?: string } // status : « XY » comme git status --short
// Dossiers de configuration Claude (homes.go) : current "" = celui du processus principal (main).
// main "" et mainId : mode multi-utilisateur, le principal sans droit dessus ; id : clé des droits, connue du serveur.
// Appareil jumelé par QR code en mode jeton (pair.go) ; seen : dernière visite, en secondes Unix.
export type Device = {
  id: string
  name: string
  ip: string
  created: number
  seen: number
}
export type BackupPlan = {
  id: string
  manifest: { format: number; gld: string; date: string; cats: string[] }
  items: SyncItem[]
  targets: MemTarget[]
  skipped: string[]
}
export type ScratchStats = { count: number; kb: number }
export type BackupResult = {
  id: string
  status: "ok" | "failed" | "skipped"
  message?: string
}
export type SyncItem = {
  id: string
  kind: string
  label: string
  status: "new" | "diff" | "same"
  risk?: string
  merge: boolean
  cat?: string
  from: string
  to: string
}
export type HomesInfo = {
  current: string
  main: string
  mainId?: string
  homes: { name: string; dir: string; id?: string; running: boolean }[]
}

// status : 403 dit un droit manquant (mode multi-utilisateur), à distinguer d'un serveur injoignable.
type InviteQueued = {
  id: string
  text: string
  state: "queued" | "sending" | "uncertain"
  at: number
}
export type InviteInfo = {
  id: string
  seq: number
  name: string
  label: string
  mode: "rw" | "ro"
  state: "connected" | "away" | "pending"
  lastSeen: number
  redeemed: boolean
  queue: InviteQueued[]
}
export type ShareInfo = {
  id: string
  dir: string
  title: string
  handle: string
  open: boolean
  invites: InviteInfo[]
}
export type GuestShare = { handle: string; title: string; mode: "rw" | "ro" }

export type FsTrashItem = { id: string; path: string; mtime: number }
export type FsEntry = {
  name: string
  type: "dir" | "file" | "symlink"
  size: number
  mtime: number
}
export type FsFile = {
  content: string
  etag: string
  size: number
  mtime: number
}

export type SlashReportName = "cost" | "usage" | "context"

export const api = {
  fsTree: (dir: string, path: string) =>
    http.get<{ entries: FsEntry[]; truncated: boolean }>(
      `/fs/tree${qs({ dir, path })}`
    ),
  fsFile: (dir: string, path: string) =>
    http.get<FsFile>(`/fs/entries/content${qs({ dir, path })}`),
  fsSave: (
    dir: string,
    path: string,
    content: string,
    etag: string,
    force?: boolean
  ) =>
    http.put<{ etag: string }>(`/fs/entries/content${qs({ dir, path })}`, {
      content,
      etag,
      force,
    }),
  fsNew: (dir: string, path: string, kind: "file" | "dir") =>
    http.post(`/fs/entries${qs({ dir })}`, { path, kind }),
  fsRename: (dir: string, from: string, to: string) =>
    http.patch(`/fs/entries${qs({ dir })}`, { from, to }),
  fsRm: (dir: string, path: string) =>
    http.del<Bulk>(`/fs/entries${qs({ dir, item: path })}`),
  fsTrash: (dir: string) =>
    http.get<{ items: FsTrashItem[] }>(`/fs/trash${qs({ dir })}`),
  fsTrashRestore: (dir: string, id: string) =>
    http.patch(`/fs/trash/${seg(id)}${qs({ dir })}`, { trashed: false }),
  fsTrashPurge: (dir: string, id: string) =>
    http.del<Bulk>(`/fs/trash${qs({ dir, item: id })}`),
  fsIndex: (dir: string) =>
    http.get<{
      state: string
      files: { path: string; size: number; mtime: number }[]
    }>(`/fs/index${qs({ dir })}`),
  fsFiles: (dir: string, paths: string[]) =>
    http.post<{ files: { path: string; content: string }[] }>(
      `/fs/files${qs({ dir })}`,
      { paths }
    ),
  data: () => http.get<Data>("/state"),
  banAlerts: (after: number) =>
    http.get<{
      cursor: number
      bans: { at: number; ip: string }[]
      pairings: { at: number; ip: string }[]
    }>(`/auth/alerts${qs({ after })}`),
  cleanupWarning: () =>
    http.get<{
      days: number
      sessions: {
        dir: string
        id: string
        title: string
        cwd: string
        expires: number
      }[]
    }>("/cleanup-warning"),
  sessionsStamp: () => http.get<{ stamp: number }>("/state/stamp"),
  sessionTrash: () =>
    http.get<{
      sessions: {
        dir: string
        id: string
        title: string
        cwd: string
        at: number
        kb: number
      }[]
      days: number
    }>("/trash/sessions"),
  info: (session: Item) =>
    http.get<Detail>(`/info${qs({ dir: session.dir, id: session.id })}`),
  // Lecture par la fin, `before` = « start » rendu par la page précédente. Avec `limit` : autant de messages, textes coupés à
  // 64 Kio (le lecteur). Sans `limit` : pages de 1000 messages aux textes entiers (l'export).
  conv: (
    session: Item & { sub?: string },
    tools: boolean,
    page?: { limit?: number; before?: number; anchors?: boolean }
  ) => {
    const before = page ? (page.before ?? 0) : undefined
    const anchors = !!page?.anchors && !tools
    const query = qs({
      dir: session.dir,
      sub: session.sub,
      tools,
      limit: page?.limit || undefined,
      before,
      anchors,
    })
    return http.get<{ msgs: Msg[]; start?: number; more?: boolean }>(
      `/sessions/${seg(session.id)}/conversation${query}`
    )
  },
  // Messages d'outil des lignes [from, until) du transcript, pour déplier une ancre.
  convTools: (session: Item, from: number, until: number) =>
    http.get<{ msgs: Msg[] }>(
      `/sessions/${seg(session.id)}/conversation/tools${qs({ dir: session.dir, from, until })}`
    ),
  // Suite d'un message coupé, à partir de l'octet from ; cut = 0 : fin du texte.
  convText: (session: Item, tools: boolean, message: Msg, from: number) =>
    http.get<{ t: string; cut: number }>(
      `/sessions/${seg(session.id)}/conversation/text${qs({ dir: session.dir, o: message.o ?? 0, n: message.n ?? 0, from, tools })}`
    ),
  ls: (path: string) => http.get<Ls>(`/directories${qs({ path })}`),
  homes: () => http.get<HomesInfo>("/homes"),
  devices: () => http.get<{ devices: Device[] | null }>("/devices"),
  builtinRules: () => http.get<{ enabled: boolean }>("/builtin-rules"),
  setBuiltinRules: (enabled: boolean) =>
    http.put<{ enabled: boolean }>("/builtin-rules", { enabled }),
  sessionHooks: () => http.get<{ enabled: boolean }>("/session-hooks"),
  setSessionHooks: (enabled: boolean) =>
    http.put<{ enabled: boolean }>("/session-hooks", { enabled }),
  keepWarm: () =>
    http.get<{ items: Record<string, WarmState>; ttl: number; below: number }>(
      "/keepwarm"
    ),
  review: (dir: string, id: string, target: ReviewTarget = {}) =>
    http.get<Review>(`/sessions/${seg(id)}/review${qs({ dir, ...target })}`),
  reviewDiff: (dir: string, id: string, target: ReviewTarget, path: string) =>
    http.get<ReviewFileDiff>(
      `/sessions/${seg(id)}/review/diff${qs({ dir, ...target, path })}`
    ),
  reviewComments: (dir: string, id: string) =>
    http.get<{ comments: ReviewComment[] }>(
      `/sessions/${seg(id)}/review/comments${qs({ dir })}`
    ),
  saveReviewComments: (dir: string, id: string, comments: ReviewComment[]) =>
    http.put(`/sessions/${seg(id)}/review/comments${qs({ dir })}`, {
      comments,
    }),
  clearReviewComments: (dir: string, id: string) =>
    http.del(`/sessions/${seg(id)}/review/comments${qs({ dir })}`),
  gitChanges: (dir: string) =>
    http.get<{ files: GitChange[]; more?: number; prefix?: string }>(
      `/git/changes${qs({ dir })}`
    ),
  notes: () => http.get<{ notes: Record<string, string> }>("/notes"),
  notesSent: (key: string) =>
    http.get<{ sent: SentNote[] }>(`/notes/sent${qs({ key })}`),
  trustPending: () => http.get<{ dirs: string[] }>("/trust/pending"),
  gitRemotes: (dir: string) =>
    http.get<{ remotes: GitRemote[] }>(`/git/remotes${qs({ dir })}`),
  gitTags: (dir: string) =>
    http.get<{ tags: string[] }>(`/git/tags${qs({ dir })}`),
  gitUnpushed: (dir: string) =>
    http.get<{ remotes: RemoteUnpushed[] }>(`/git/unpushed${qs({ dir })}`),
  gitStatus: () =>
    http.get<{
      status: Record<string, GitState>
      repos: Record<string, string[]>
    }>("/git/status"),
  snippets: () =>
    http.get<{ dir: string; files: Snippet[]; scopes: SnipScope[] }>(
      "/snippets"
    ),
  snippet: (key: string) =>
    http.get<{ text: string; missing?: boolean }>(`/snippets/${seg(key)}`),
  snippetSearch: (query: string) =>
    http.get<{ hits: Record<string, string> }>(
      `/snippets/search${qs({ q: query })}`
    ),
  snippetSave: (key: string, text: string, create: boolean) =>
    http.put<Said>(`/snippets/${seg(key)}`, { text, create }),
  snippetRename: (from: string, to: string) =>
    http.patch<Said>(`/snippets/${seg(from)}`, { to }),
  snippetRemove: (keys: string[]) =>
    inBatches(
      keys,
      (batch) => http.del<Said & Bulk>(`/snippets${qs({ item: batch })}`),
      itemLen
    ),
  snippetMerge: (body: {
    keys: string[]
    out?: string
    launch: boolean
    prompt?: string
    args?: string
  }) => http.post<Said & { prompt: string }>("/snippets/merges", body),
  snippetDraft: (body: { model: string; instruction: string; text: string }) =>
    http.post<Said & { text: string; cost?: number }>("/snippets/drafts", body),
  memory: () =>
    http.get<{
      global: MemFile[]
      projects: MemProject[]
      targets: MemTarget[]
    }>("/memory/files"),
  memoryFile: (key: string) =>
    http.get<{ text: string; missing?: boolean }>(`/memory/files/${seg(key)}`),
  memoryLoaded: () =>
    http.get<{ hook: boolean; files: Record<string, FileLoads> }>(
      "/memory/loaded"
    ),
  memorySave: (key: string, text: string, index = false) =>
    http.put<Said>(`/memory/files/${seg(key)}`, { text, index }),
  memoryRename: (key: string, name: string) =>
    http.patch<Said & { key: string }>(`/memory/files/${seg(key)}`, { name }),
  memoryMove: (key: string, to: string, copy = false) =>
    http.patch<Said & { key: string }>(`/memory/files/${seg(key)}`, {
      to,
      copy,
    }),
  memoryToggle: (key: string, enabled: boolean) =>
    http.patch<Said & { key: string }>(`/memory/files/${seg(key)}`, {
      enabled,
    }),
  memoryType: (key: string, type: string) =>
    http.patch<Said>(`/memory/files/${seg(key)}`, { type }),
  memoryPaths: (key: string, paths: string[]) =>
    http.patch<Said>(`/memory/files/${seg(key)}`, { paths }),
  memoryRemove: (keys: string[]) =>
    inBatches(
      keys,
      (batch) => http.del<Said & Bulk>(`/memory/files${qs({ item: batch })}`),
      itemLen
    ),
  memoryFix: (key: string) => http.post<Said>("/memory/fixes", { key }),
  memoryRepair: (dir: string) => http.post<Said>("/memory/repairs", { dir }),
  memoryDraft: (body: {
    model: string
    instruction: string
    key: string
    refs: string[]
  }) =>
    http.post<Said & { text: string; cost?: number }>("/memory/drafts", body),
  memoryMerge: (body: {
    keys: string[]
    out?: string
    launch: boolean
    prompt?: string
    args?: string
  }) => http.post<Said & { prompt: string }>("/memory/merges", body),
  memoryTokens: (keys: string[]) =>
    http.post<{
      counts: Record<string, number>
      errors: Record<string, string>
      cost: number
    }>("/memory/token-counts", { keys }),
  memoryLint: (scope: string) =>
    http.post<{ findings: Finding[]; cost?: number }>("/memory/lints", {
      scope,
    }),
  sessionDocuments: (id: string, dir: string) =>
    http.get<{ documents: DocEntry[] }>(
      `/sessions/${seg(id)}/conversation/documents${qs({ dir })}`
    ),
  sessionLoaded: (id: string) =>
    http.get<{ files: LoadEvent[] }>(`/sessions/${seg(id)}/loaded`),
  sessionLoadedFile: (id: string, file: string) =>
    http.get<{ text?: string }>(
      `/sessions/${seg(id)}/loaded/files/${seg(file)}`
    ),
  configRaw: (file: string) =>
    http.get<{ text: string }>(`/config/raw${qs({ file })}`),
  slashCommands: () =>
    http.get<{ commands: { cmd: string; desc: string; origin: string }[] }>(
      "/slash-commands"
    ),
  skills: () =>
    http.get<{ skills: Skill[]; projects: { dir: string; project: string }[] }>(
      "/skills"
    ),
  skill: (key: string) =>
    http.get<{ text: string; files?: SkillFile[] }>(`/skills/${seg(key)}`),
  skillSave: (key: string, text: string, create: boolean) =>
    http.put<Said>(`/skills/${seg(key)}`, { text, create }),
  skillRemove: (keys: string[]) =>
    inBatches(
      keys,
      (batch) => http.del<Said & Bulk>(`/skills${qs({ item: batch })}`),
      itemLen
    ),
  skillCopy: (key: string, to: string) =>
    http.post<Said & { key: string }>("/skills/copies", { key, to }),
  skillDraft: (body: { model: string; instruction: string; key: string }) =>
    http.post<Said & { text: string; cost?: number }>("/skills/drafts", body),
  skillNpx: (body: {
    Action: string
    Source: string
    Skill: string
    Scope: string
    Project: string
  }) => http.post<Said>("/skills/installations", body),
  skillsFind: (query: string) =>
    http.get<{ hits?: SkillHit[] }>(`/skills/catalog${qs({ q: query })}`),
  skillsUpdates: (force = false) =>
    http.get<{ states?: Record<string, string> }>(
      `/skills/updates${qs({ force })}`
    ),
  marketplaces: () =>
    http.get<{ marketplaces?: Marketplace[] }>("/marketplaces"),
  plugins: (query = "") =>
    http.get<{ installed?: PluginInst[]; available?: PluginAvail[] }>(
      `/plugins${qs({ q: query })}`
    ),
  pluginAct: (
    action: "install" | "uninstall" | "enable" | "disable" | "update",
    id: string,
    scope: string,
    project: string
  ) => {
    const pluginPath = `/plugins/${seg(id)}`
    switch (action) {
      case "install":
        return http.put<Said>(pluginPath, { scope, project })
      case "uninstall":
        return http.del<Said>(`${pluginPath}${qs({ scope, project })}`)
      case "update":
        return http.post<Said>(`${pluginPath}/updates`, { scope, project })
      default:
        return http.patch<Said>(pluginPath, {
          enabled: action === "enable",
          scope,
          project,
        })
    }
  },
  marketAct: (
    action: "add" | "remove" | "update",
    source: string,
    name: string
  ) => {
    if (action === "add") return http.post<Said>("/marketplaces", { source })
    if (action === "remove") return http.del<Said>(`/marketplaces/${seg(name)}`)
    const updatePath = name
      ? `/marketplaces/${seg(name)}/updates`
      : "/marketplaces/updates"
    return http.post<Said>(updatePath)
  },
  configProjects: () =>
    http.get<{ projects: ProjectCfg[] }>("/config/projects"),
  sessionIdle: (id: string) =>
    http.get<{ idle: boolean }>(`/sessions/${seg(id)}/state`),
  workflows: (dir: string, id: string) =>
    http.get<{ workflows: Workflow[] }>(
      `/sessions/${seg(id)}/workflows${qs({ dir })}`
    ),
  taskOutput: (dir: string, id: string, task: string) =>
    http.get<{ text?: string }>(
      `/sessions/${seg(id)}/tasks/${seg(task)}/output${qs({ dir })}`
    ),
  queue: (id: string) =>
    http.get<{ items: QItem[] }>(`/sessions/${seg(id)}/queue`),
  queueAdd: (id: string, text: string) =>
    http.post<{ item: QItem }>(`/sessions/${seg(id)}/queue`, { text }),
  queueRm: (id: string, item: string) =>
    http.del<{ text: string }>(`/sessions/${seg(id)}/queue/${seg(item)}`),
  queueRetry: (id: string, item: string) =>
    http.patch(`/sessions/${seg(id)}/queue/${seg(item)}`, { state: "queued" }),
  sessionFork: (dir: string, id: string, afterOffset: number) =>
    http.post<{ id: string; dir: string; title: string }>(
      `/sessions/${seg(id)}/forks`,
      { dir, after: afterOffset }
    ),
  convRewind: (dir: string, id: string, afterOffset: number) =>
    http.del<{ n: number; message: string }>(
      `/sessions/${seg(id)}/conversation${qs({ dir, after: afterOffset })}`
    ),
  sessionSend: (id: string, text: string, timeoutMs?: number) =>
    http.post<Said>(`/sessions/${seg(id)}/messages`, { text }, timeoutMs),
  sessionAnswerText: (id: string, text: string) =>
    http.post<Said>(`/sessions/${seg(id)}/messages`, { text, answer: true }),
  sessionSlash: (dir: string, id: string, name: SlashReportName) =>
    http.get<{ report?: string; error?: string }>(
      `/sessions/${seg(id)}/slash/${name}${qs({ dir })}`
    ),
  sessionKey: (id: string, key: string) =>
    http.post<Said>(`/sessions/${seg(id)}/keystrokes`, { key }),
  sessionQuestion: (id: string) =>
    http.get<{ question: PendingAsk | null }>(`/sessions/${seg(id)}/question`),
  sessionAnswers: (id: string, toolUseId: string, answers: AskReply[]) =>
    http.post<AskOutcome>(
      `/sessions/${seg(id)}/answers`,
      { toolUseId, answers },
      ANSWERS_TIMEOUT_MS
    ),
  sessionClose: (id: string) => http.del<Said>(`/sessions/${seg(id)}/process`),
  open: (target: {
    dir: string
    id?: string
    args?: string
    prompt?: string
  }) => {
    const launchBody = { args: target.args, prompt: target.prompt }
    if (target.id)
      return http.put<Said>(
        `/sessions/${seg(target.id)}/process${qs({ dir: target.dir })}`,
        launchBody
      )
    return http.put<Said>(`/projects/${seg(target.dir)}/process`, launchBody)
  },
  newSession: (body: {
    dir?: string
    id?: string
    cwd?: string
    prompt: string
    args?: string
  }) => http.post<Said>("/sessions", body),
  rename: (
    session: Item,
    body: { title?: string; auto?: boolean; keep?: boolean }
  ) =>
    http.patch<Said & { title: string }>(
      `/sessions/${seg(session.id)}${qs({ dir: session.dir })}`,
      body
    ),
  reassign: (items: Item[], to: string) =>
    inBatches(items, (batch) =>
      http.patch<Said & { n: number }>(`/sessions${qs({ reopen: true })}`, {
        items: batch,
        to,
      })
    ),
  rmSessions: (items: Item[]) => {
    const itemRef = (item: Item) => `${item.dir}:${item.id}`
    return inBatches(
      items,
      (batch) =>
        http.del<Said & { deleted: number; spared: number }>(
          `/sessions${qs({ item: batch.map(itemRef) })}`
        ),
      (item) => itemLen(itemRef(item))
    )
  },
  trashSessionsAdd: (items: Item[]) =>
    inBatches(items, (batch) =>
      http.post<Said>(`/trash/sessions${qs({ close: true })}`, { items: batch })
    ),
  trashSessionsRestore: (ids: string[]) =>
    inBatches(
      ids,
      (batch) =>
        http.patch<Said>(`/trash/sessions${qs({ item: batch })}`, {
          trashed: false,
        }),
      itemLen
    ),
  trashSessionsPurge: (ids: string[]) =>
    inBatches(
      ids,
      (batch) => http.del<Said>(`/trash/sessions${qs({ item: batch })}`),
      itemLen
    ),
  orphanFiles: () =>
    http.get<{
      files: {
        name: string
        bytes: number
        at: number
        owner?: string
        trashed: boolean
      }[]
      days: number
    }>("/uploads/orphans"),
  orphanFilesTrash: (names: string[]) =>
    inBatches(names, (batch) =>
      http.post<Said>(`/uploads/orphans${qs({ item: batch })}`)
    ),
  orphanFilesRestore: (names: string[]) =>
    inBatches(names, (batch) =>
      http.patch<Said>(`/uploads/orphans${qs({ item: batch })}`)
    ),
  orphanFilesPurge: (names: string[]) =>
    inBatches(names, (batch) =>
      http.del<Said>(`/uploads/orphans${qs({ item: batch })}`)
    ),
  vgroups: (body: { groups: VGroup[]; favs: string[]; projects?: Project[] }) =>
    http.put("/vgroups", body),
  dirsAdd: (dir: string, children = false) =>
    http.post<Said & { n: number }>("/directories", { dir, children }),
  dirsRemove: (dir: string) => http.del<Said>(`/directories${qs({ dir })}`),
  updateInfo: (force = false) =>
    http.get<{
      current: string
      latest: string
      url: string
      newer: boolean
      claudeCurrent?: string
      claudeLatest?: string
      claudeNewer?: boolean
    }>(`/update${force ? "?force=1" : ""}`),
  keepWarmSet: (body: {
    dir: string
    id: string
    on: boolean
    max?: number
    reheat?: boolean
  }) => http.put<Said>("/keepwarm", body),
  trustAnswer: (dir: string, yes: boolean) =>
    http.post<Said>("/trust/answers", { dir, yes }),
  termOpen: (id: string) =>
    http.post<{ token: string; cols: number; rows: number }>("/terminal", {
      id,
    }),
  notesSave: (body: { key: string; text?: string; to?: string }) =>
    http.put<Said>("/notes", body),
  notesSentAdd: (body: { key: string; text: string; to: string }) =>
    http.post<{ entry: SentNote }>("/notes/sent", body),
  notesSentRemove: (key: string, id: string) =>
    http.del<Said>(`/notes/sent${qs({ key, id })}`),
  tabsSave: (name: string) => http.put<Said & { n: number }>("/tabs", { name }),
  tabsRm: (at: string) => http.del<Said>(`/tabs/${seg(at)}`),
  trashRestore: (id: string) =>
    http.patch<Said & { key: string }>(`/trash/memory/${seg(id)}`, {
      trashed: false,
    }),
  trashPurge: (id?: string) =>
    http.del<Said>(`/trash/memory${qs(id ? { item: id } : { all: true })}`),
  inviteCreate: (id: string, dir: string, title?: string, name?: string) =>
    http.post<{
      token: string
      invite: { id: string; seq: number; label: string }
    }>("/invites", {
      id,
      dir,
      ...(title ? { title } : {}),
      ...(name ? { name } : {}),
    }),
  inviteRegen: (id: string, invite: string) =>
    http.put<{ token: string }>(`/invites/${seg(invite)}/token`, { id }),
  inviteMode: (id: string, invite: string, mode: "rw" | "ro") =>
    http.patch(`/invites/${seg(invite)}`, { id, mode }),
  inviteRevoke: (id: string, invite: string) =>
    http.del(`/invites/${seg(invite)}${qs({ id })}`),
  homesSave: (body: {
    homes: { name: string; dir: string }[]
    removed?: string[]
  }) => http.put("/homes", body),
  homeSelect: (name: string) => http.put("/homes/current", { name }),
  backupExportUrl: (cats: string[]) =>
    v1(`/backup/export${qs({ cats: cats.join(",") })}`),
  backupStage: async (file: File) => {
    const formData = new FormData()
    formData.set("file", file)
    return readResponse<BackupPlan>(
      await authFetch(v1("/backup/imports"), { method: "POST", body: formData })
    )
  },
  backupApply: (
    id: string,
    picks: { id: string; mode: string }[],
    targets: Record<string, string>
  ) =>
    http.post<{ results: BackupResult[] }>(
      `/backup/imports/${seg(id)}/applications`,
      { picks, targets }
    ),
  backupDrop: (id: string) => http.del(`/backup/imports/${seg(id)}`),
  scratchStats: () => http.get<ScratchStats>("/scratch"),
  scratchPurge: () => http.del<ScratchStats>("/scratch"),
  syncPlan: (from: string, to: string) =>
    http.post<{ items: SyncItem[] }>("/homes/sync-plans", { from, to }),
  syncApply: (
    from: string,
    to: string,
    picks: { id: string; mode: string }[]
  ) => http.post<Said>("/homes/syncs", { from, to, picks }),
  pairCode: () =>
    http.post<{ code: string; url: string; ttl: number }>("/pairing/codes", {}),
  deviceRevoke: (id: string) => http.del(`/devices/${seg(id)}`),
  pushKey: () => http.get<{ key: string }>("/push/key"),
  pushGet: (endpoint: string) =>
    http.get<PushState>(`/push/subscriptions${qs({ endpoint })}`),
  pushPut: (body: PushSubscriptionBody) =>
    http.put(`/push/subscriptions`, body),
  pushDel: (endpoint: string) =>
    http.del(`/push/subscriptions${qs({ endpoint })}`),
  shares: () => http.get<{ shares: ShareInfo[] }>("/shares"),
  guestMe: () =>
    http.get<{
      id: string
      dir: string
      mode: "rw" | "ro"
      csrf: string
      handle: string
      title: string
      invite: string
      label: string
    }>("/guest/me"),
  // Sans X-Gld-Share : la liste concerne le navigateur entier, pas un partage.
  guestList: async (): Promise<GuestShare[]> =>
    readResponse<GuestShare[]>(await fetch(v1("/guest/sessions"))),
  guestLeave: () => http.del("/guest/me"),
  shareEnd: (id: string) => http.del(`/shares/${seg(id)}`),
  sessionLive: (dir: string, id: string) =>
    http.get<LiveState>(`/sessions/${seg(id)}/live${qs({ dir })}`),
  // refresh : relevé demandé par un POST (un GET ne doit rien déclencher), puis lecture de l'état, qui dit « refreshing ».
  account: async (refresh = false) => {
    if (refresh) await http.post("/account/refreshes")
    return http.get<Account>("/account")
  },
  screen: (id: string) =>
    http.get<{ text: string }>(`/sessions/${seg(id)}/screen`),
  termInfo: () => http.get<{ enabled: boolean }>("/terminal"),
  sendInfo: () =>
    http.get<{ ids: string[]; why: string }>("/sessions/send-info"),
  config: () => http.get<CfgOverview>("/config"),
  configEffective: (dir: string) =>
    http.get<{ rows: EffRow[] }>(`/config/effective${qs({ dir })}`),
  configMcp: () => http.get<{ servers: McpServer[] }>("/config/mcp"),
  configOutputStyles: () =>
    http.get<{ styles: OutputStyle[] }>("/config/output-styles"),
  configPermSuggest: () =>
    http.get<{ suggestions: PermSuggest[] }>("/config/permissions/suggestions"),
  configEdit: (edit: CfgEdit) => http.post<CfgReply>("/config/edits", edit),
  configRawEdit: (body: { file: string; text: string; dry: boolean }) =>
    http.put<CfgReply>("/config/raw", body),
  configPermImport: (body: {
    file: string
    text: string
    mode: string
    dry: boolean
  }) => http.post<CfgReply>("/config/permissions/imports", body),
  configPermExplain: (kind: string, rule: string) =>
    http.post<{ out: string }>("/config/permissions/explanations", {
      kind,
      rule,
    }),
  configRestore: (name: string) =>
    http.post<{ out: string }>("/config/restorations", { name }),
  configMcpCheck: () =>
    http.post<{ status: Record<string, string> }>("/config/mcp/checks"),
  memoryHealth: () => http.get<{ issues: Issue[] }>("/memory/health"),
  memoryMatches: (key: string, dir: string) =>
    http.get<{ files?: string[]; total?: number; truncated?: boolean }>(
      `/memory/matches${qs({ key, dir })}`
    ),
  memorySearch: (query: string) =>
    http.get<{ hits: Record<string, string> }>(
      `/memory/search${qs({ q: query })}`
    ),
  tabs: () => http.get<{ saves: TabSave[] }>("/tabs"),
  trash: () => http.get<{ items: Trashed[] }>("/trash/memory"),
  trashFile: (id: string) =>
    http.get<{ text?: string }>(`/trash/memory/${seg(id)}/file`),
  search: (query: string) =>
    http.get<{ hits: Hit[] }>(`/sessions${qs({ q: query })}`),
}
