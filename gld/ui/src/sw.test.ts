import { describe, expect, it, vi } from "vitest"
import sourceDuServiceWorker from "../public/sw.js?raw"

const ORIGIN = "https://gld.example.com"
const SHELL_HTML = '<html><body><div id="root"></div></body></html>'
const TOKEN_PAGE_HTML = "<html><body><form>jeton</form></body></html>"
const APPLE_ENDPOINT = "https://web.push.apple.com/abc"
const CHROME_ENDPOINT = "https://fcm.googleapis.com/fcm/send/abc"

type Ecouteur = (evenement: Record<string, unknown>) => void

function fenetre(visibilityState: "visible" | "hidden") {
  const client = {
    visibilityState,
    focus: vi.fn(async () => client),
    navigate: vi.fn(async () => client),
  }
  return client
}

function lancerServiceWorker({
  fenetres = [] as ReturnType<typeof fenetre>[],
  endpointAbonnement = CHROME_ENDPOINT,
  reponseReseau = undefined as Response | Error | undefined,
} = {}) {
  const ecouteurs = new Map<string, Ecouteur>()
  const entreesDuCache = new Map<string, Response>()
  const cleDe = (requete: { url: string } | string) =>
    typeof requete === "string" ? requete : new URL(requete.url).pathname
  const cache = {
    match: async (requete: { url: string } | string) =>
      entreesDuCache.get(cleDe(requete))?.clone(),
    put: async (requete: { url: string } | string, reponse: Response) => {
      entreesDuCache.set(cleDe(requete), reponse)
    },
  }
  const notificationsAffichees: { tag?: string }[] = []
  const registration = {
    showNotification: vi.fn(
      async (_titre: string, options: { tag?: string }) => {
        notificationsAffichees.push(options)
      }
    ),
    getNotifications: vi.fn(async () => notificationsAffichees),
    pushManager: {
      getSubscription: vi.fn(async () => ({ endpoint: endpointAbonnement })),
      subscribe: vi.fn(),
    },
  }
  const fauxSelf = {
    location: { origin: ORIGIN },
    registration,
    skipWaiting: vi.fn(),
    clients: {
      claim: vi.fn(),
      matchAll: vi.fn(async () => fenetres),
      openWindow: vi.fn(async () => undefined),
    },
    addEventListener: (type: string, ecouteur: Ecouteur) =>
      ecouteurs.set(type, ecouteur),
  }
  const fauxFetch = vi.fn(async (...argumentsDeFetch: unknown[]) => {
    void argumentsDeFetch
    if (reponseReseau instanceof Error) throw reponseReseau
    return reponseReseau ?? new Response("", { status: 404 })
  })
  const fauxNavigator = { setAppBadge: vi.fn(), clearAppBadge: vi.fn() }
  new Function(
    "self",
    "caches",
    "fetch",
    "location",
    "navigator",
    sourceDuServiceWorker
  )(
    fauxSelf,
    { open: async () => cache, keys: async () => [], delete: async () => true },
    fauxFetch,
    fauxSelf.location,
    fauxNavigator
  )

  async function emettre(type: string, proprietes: Record<string, unknown>) {
    const attentes: Promise<unknown>[] = []
    let reponse: Promise<Response> | undefined
    ecouteurs.get(type)?.({
      ...proprietes,
      waitUntil: (attente: Promise<unknown>) => attentes.push(attente),
      respondWith: (promesse: Promise<Response>) => (reponse = promesse),
    })
    await Promise.all(attentes)
    return reponse
  }
  const naviguer = (chemin: string) =>
    emettre("fetch", {
      request: { url: ORIGIN + chemin, method: "GET", mode: "navigate" },
    })
  const pousser = (charge: Record<string, unknown>) =>
    emettre("push", { data: { json: () => charge } })

  return {
    emettre,
    naviguer,
    pousser,
    registration,
    entreesDuCache,
    fauxSelf,
    fauxFetch,
    fauxNavigator,
  }
}

const pageHtml = (html: string) =>
  new Response(html, { headers: { "Content-Type": "text/html" } })
const CHARGE_PUSH = {
  title: "Claude attend votre réponse",
  body: "Ma session",
  tag: "s1",
  url: "/?s=s1",
  actions: [
    { action: "open", title: "Ouvrir" },
    { action: "dismiss", title: "Ignorer" },
  ],
}

describe("push", () => {
  it("n'affiche rien quand l'application est visible hors Apple", async () => {
    const worker = lancerServiceWorker({ fenetres: [fenetre("visible")] })

    await worker.pousser(CHARGE_PUSH)

    expect(worker.registration.showNotification).not.toHaveBeenCalled()
  })

  it("affiche toujours la notification sur un abonnement Apple", async () => {
    const worker = lancerServiceWorker({
      fenetres: [fenetre("visible")],
      endpointAbonnement: APPLE_ENDPOINT,
    })

    await worker.pousser(CHARGE_PUSH)

    expect(worker.registration.showNotification).toHaveBeenCalledTimes(1)
  })

  it("affiche icône, badge et boutons puis met la pastille à jour", async () => {
    const worker = lancerServiceWorker({ fenetres: [fenetre("hidden")] })

    await worker.pousser(CHARGE_PUSH)

    const optionsAttendues = {
      body: "Ma session",
      tag: "s1",
      renotify: true,
      icon: "/icons/gld-192.png",
      badge: "/icons/gld-badge.png",
      actions: CHARGE_PUSH.actions,
      data: { url: "/?s=s1" },
    }
    expect(worker.registration.showNotification).toHaveBeenCalledWith(
      "Claude attend votre réponse",
      optionsAttendues
    )
    expect(worker.fauxNavigator.setAppBadge).toHaveBeenCalledWith(1)
  })
})

describe("notificationclick", () => {
  const clicSur = (action: string) => ({
    action,
    notification: { close: vi.fn(), data: { url: "/?s=s1" } },
  })

  it("ferme sans ouvrir la session sur le bouton « ignorer »", async () => {
    const fenetreOuverte = fenetre("hidden")
    const worker = lancerServiceWorker({ fenetres: [fenetreOuverte] })
    const clic = clicSur("dismiss")

    await worker.emettre("notificationclick", clic)

    expect(clic.notification.close).toHaveBeenCalled()
    expect(fenetreOuverte.focus).not.toHaveBeenCalled()
    expect(worker.fauxSelf.clients.openWindow).not.toHaveBeenCalled()
  })

  it("amène la fenêtre existante sur la session", async () => {
    const fenetreOuverte = fenetre("hidden")
    const worker = lancerServiceWorker({ fenetres: [fenetreOuverte] })

    await worker.emettre("notificationclick", clicSur(""))

    expect(fenetreOuverte.focus).toHaveBeenCalled()
    expect(fenetreOuverte.navigate).toHaveBeenCalledWith("/?s=s1")
  })

  it("ouvre une fenêtre quand la fenêtre existante refuse la navigation", async () => {
    const fenetreNonControlee = fenetre("hidden")
    fenetreNonControlee.navigate.mockRejectedValue(
      new TypeError("non contrôlée")
    )
    const worker = lancerServiceWorker({ fenetres: [fenetreNonControlee] })
    const valeurAttendue = "/?s=s1"

    await worker.emettre("notificationclick", clicSur(""))

    expect(worker.fauxSelf.clients.openWindow).toHaveBeenCalledWith(
      valeurAttendue
    )
    expect(worker.fauxNavigator.clearAppBadge).toHaveBeenCalled()
  })

  it("ouvre une fenêtre quand aucune n'existe", async () => {
    const worker = lancerServiceWorker()

    await worker.emettre("notificationclick", clicSur("open"))

    expect(worker.fauxSelf.clients.openWindow).toHaveBeenCalledWith("/?s=s1")
  })

  it.each(["/.//evil.example/x", `${ORIGIN}//evil.example/x`])(
    "n'ouvre jamais une autre origine pour l'adresse %s",
    async (adresseDeLaNotification) => {
      const worker = lancerServiceWorker()
      const valeurAttendue = "/"

      await worker.emettre("notificationclick", {
        action: "open",
        notification: {
          close: vi.fn(),
          data: { url: adresseDeLaNotification },
        },
      })

      expect(worker.fauxSelf.clients.openWindow).toHaveBeenCalledWith(
        valeurAttendue
      )
    }
  )
})

describe("navigation", () => {
  it("garde la page de l'application comme coquille", async () => {
    const worker = lancerServiceWorker({ reponseReseau: pageHtml(SHELL_HTML) })

    const reponse = await worker.naviguer("/toutes")

    expect(await reponse?.text()).toBe(SHELL_HTML)
    expect(await worker.entreesDuCache.get("/")?.text()).toBe(SHELL_HTML)
  })

  it("ne garde pas la page de saisie du jeton", async () => {
    const worker = lancerServiceWorker({
      reponseReseau: pageHtml(TOKEN_PAGE_HTML),
    })

    await worker.naviguer("/")

    expect(worker.entreesDuCache.has("/")).toBe(false)
  })

  it("sert la coquille sans réseau", async () => {
    const worker = lancerServiceWorker({
      reponseReseau: new TypeError("hors ligne"),
    })
    worker.entreesDuCache.set("/", pageHtml(SHELL_HTML))

    const reponse = await worker.naviguer("/en-cours")

    expect(await reponse?.text()).toBe(SHELL_HTML)
  })

  it("laisse une page d'API au réseau", async () => {
    const worker = lancerServiceWorker({
      reponseReseau: new TypeError("hors ligne"),
    })
    worker.entreesDuCache.set("/", pageHtml(SHELL_HTML))

    const reponse = await worker.naviguer("/v1/state")

    expect(reponse).toBeUndefined()
  })
})

describe("pushsubscriptionchange", () => {
  const nouvelAbonnement = {
    toJSON: () => ({
      endpoint: "https://fcm.googleapis.com/fcm/send/nouveau",
      keys: { p256dh: "cle", auth: "secret" },
    }),
  }

  it("déclare le nouvel abonnement en remplacement de l'ancien", async () => {
    const worker = lancerServiceWorker({
      reponseReseau: Response.json({ csrf: "jeton-csrf" }),
    })

    await worker.emettre("pushsubscriptionchange", {
      oldSubscription: { endpoint: CHROME_ENDPOINT },
      newSubscription: nouvelAbonnement,
    })

    const [chemin, options] = worker.fauxFetch.mock.calls.at(-1) as unknown as [
      string,
      RequestInit,
    ]
    const corpsAttendu = {
      endpoint: "https://fcm.googleapis.com/fcm/send/nouveau",
      keys: { p256dh: "cle", auth: "secret" },
      replaces: CHROME_ENDPOINT,
    }
    expect(chemin).toBe("/v1/push/subscriptions")
    expect(options.method).toBe("PUT")
    expect(JSON.parse(String(options.body))).toEqual(corpsAttendu)
    expect(new Headers(options.headers).get("X-Gld-CSRF")).toBe("jeton-csrf")
  })

  it("ne fait rien sans ancien abonnement", async () => {
    const worker = lancerServiceWorker()

    await worker.emettre("pushsubscriptionchange", {
      oldSubscription: null,
      newSubscription: null,
    })

    expect(worker.fauxFetch).not.toHaveBeenCalled()
  })
})
