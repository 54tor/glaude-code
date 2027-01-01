const CACHE = "gld-static-v6"
const SHELL_KEY = "/"
const SHELL_MARKER = 'id="root"'
const NOTIFICATION_ICON = "/icons/gld-192.png"
const NOTIFICATION_BADGE = "/icons/gld-badge.png"
const DISMISS_ACTION = "dismiss"
const APPLE_PUSH_HOST = "push.apple.com"
const SUBSCRIPTIONS_PATH = "/v1/push/subscriptions"
const CSRF_PATH = "/v1/auth/me"

const isHashedAsset = (url) => url.pathname.startsWith("/assets/")
const isStaticAsset = (url) =>
  isHashedAsset(url) ||
  url.pathname.startsWith("/icons/") ||
  url.pathname === "/favicon.ico"
const isApiPath = (url) => url.pathname.startsWith("/v1/")

async function deleteOldCaches() {
  const cacheNames = await caches.keys()
  await Promise.all(
    cacheNames
      .filter((cacheName) => cacheName !== CACHE)
      .map((cacheName) => caches.delete(cacheName))
  )
}

async function staticResponse(request, isHashed) {
  const cache = await caches.open(CACHE)
  const cached = await cache.match(request)
  const fromNetwork = async () => {
    const response = await fetch(request)
    if (response.ok) cache.put(request, response.clone())
    return response
  }
  if (!cached) return fromNetwork()
  if (!isHashed) fromNetwork().catch(() => {})
  return cached
}

async function rememberShell(cache, response) {
  const html = await response.clone().text()
  if (html.includes(SHELL_MARKER)) await cache.put(SHELL_KEY, response.clone())
}

async function pageResponse(request) {
  const cache = await caches.open(CACHE)
  try {
    const response = await fetch(request)
    if (response.ok) await rememberShell(cache, response)
    return response
  } catch (networkError) {
    const shell = await cache.match(SHELL_KEY)
    if (shell) return shell
    throw networkError
  }
}

async function appWindows() {
  return self.clients.matchAll({ type: "window", includeUncontrolled: true })
}

async function isAppleSubscription() {
  const subscription = await self.registration.pushManager.getSubscription()
  return (
    Boolean(subscription) &&
    new URL(subscription.endpoint).hostname.endsWith(APPLE_PUSH_HOST)
  )
}

async function refreshBadge() {
  if (!navigator.setAppBadge) return
  const shownNotifications = await self.registration.getNotifications()
  if (shownNotifications.length > 0)
    return navigator.setAppBadge(shownNotifications.length)
  return navigator.clearAppBadge()
}

async function showPush({ title = "gld", body = "", tag, url, actions = [] }) {
  const windows = await appWindows()
  const isAppVisible = windows.some(
    (appWindow) => appWindow.visibilityState === "visible"
  )
  if (isAppVisible && !(await isAppleSubscription())) return
  await self.registration.showNotification(title, {
    body,
    tag,
    renotify: Boolean(tag),
    icon: NOTIFICATION_ICON,
    badge: NOTIFICATION_BADGE,
    actions,
    data: { url },
  })
  await refreshBadge()
}

function sameOriginPath(rawUrl) {
  const target = new URL(rawUrl || "/", self.location.origin)
  const path = target.pathname + target.search + target.hash
  const isSameOrigin = target.origin === self.location.origin
  const isReadAsAnotherHost = path.startsWith("//")
  return isSameOrigin && !isReadAsAnotherHost ? path : "/"
}

async function openSession(rawUrl) {
  const path = sameOriginPath(rawUrl)
  const [existingWindow] = await appWindows()
  if (!existingWindow) return self.clients.openWindow(path)
  await existingWindow.focus()
  return existingWindow
    .navigate(path)
    .catch(() => self.clients.openWindow(path))
}

async function csrfToken() {
  const response = await fetch(CSRF_PATH)
  return response.ok ? (await response.json()).csrf || "" : ""
}

async function renewSubscription(oldSubscription, newSubscription) {
  if (!oldSubscription) return
  const renewed =
    newSubscription ||
    (await self.registration.pushManager.subscribe(oldSubscription.options))
  const { endpoint, keys } = renewed.toJSON()
  const headers = { "Content-Type": "application/json" }
  const csrf = await csrfToken()
  if (csrf) headers["X-Gld-CSRF"] = csrf
  await fetch(SUBSCRIPTIONS_PATH, {
    method: "PUT",
    headers,
    body: JSON.stringify({
      endpoint,
      keys,
      replaces: oldSubscription.endpoint,
    }),
  })
}

self.addEventListener("install", () => self.skipWaiting())
self.addEventListener("activate", (event) =>
  event.waitUntil(deleteOldCaches().then(() => self.clients.claim()))
)

self.addEventListener("fetch", (event) => {
  const url = new URL(event.request.url)
  if (event.request.method !== "GET" || url.origin !== location.origin) return
  if (isStaticAsset(url))
    return event.respondWith(staticResponse(event.request, isHashedAsset(url)))
  if (event.request.mode === "navigate" && !isApiPath(url))
    event.respondWith(pageResponse(event.request))
})

self.addEventListener("push", (event) =>
  event.waitUntil(showPush(event.data ? event.data.json() : {}))
)

self.addEventListener("notificationclick", (event) => {
  event.notification.close()
  const isDismissed = event.action === DISMISS_ACTION
  event.waitUntil(
    (isDismissed
      ? Promise.resolve()
      : openSession(event.notification.data?.url)
    ).then(refreshBadge)
  )
})

self.addEventListener("notificationclose", (event) =>
  event.waitUntil(refreshBadge())
)

self.addEventListener("pushsubscriptionchange", (event) =>
  event.waitUntil(
    renewSubscription(event.oldSubscription, event.newSubscription)
  )
)
