// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest"
import { renderHook, waitFor } from "@testing-library/react"
import { getNotifications, resetNotifications } from "@/lib/notify"
import type { Row } from "@/components/actions"
import { useAppBadge } from "./useAppBadge"
import { useOfflineNotice } from "./useOfflineNotice"
import { useVersionNotice } from "./useVersionNotice"

const CURRENT_SCRIPT = "/assets/app-AAAA.js"
const pageServie = (script: string) =>
  `<html><head><script type="module" crossorigin src="${script}"></script></head></html>`
const lignesConnues = (...sessionIds: string[]) =>
  new Map(sessionIds.map((sessionId) => [sessionId, {} as Row]))
const idsVisibles = () =>
  getNotifications().visible.map((notification) => notification.id)

afterEach(() => {
  resetNotifications()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  Reflect.deleteProperty(navigator, "serviceWorker")
  Reflect.deleteProperty(navigator, "setAppBadge")
  Reflect.deleteProperty(navigator, "clearAppBadge")
  Reflect.deleteProperty(navigator, "onLine")
  document.head.innerHTML = ""
})

function installerPastille() {
  const setAppBadge = vi.fn().mockResolvedValue(undefined)
  const clearAppBadge = vi.fn().mockResolvedValue(undefined)
  Object.defineProperty(navigator, "setAppBadge", {
    configurable: true,
    value: setAppBadge,
  })
  Object.defineProperty(navigator, "clearAppBadge", {
    configurable: true,
    value: clearAppBadge,
  })
  return { setAppBadge, clearAppBadge }
}

function installerNotificationsAffichees(...tags: string[]) {
  const notifications = tags.map((tag) => ({ tag, close: vi.fn() }))
  Object.defineProperty(navigator, "serviceWorker", {
    configurable: true,
    value: {
      getRegistration: async () => ({
        getNotifications: async () => notifications,
      }),
    },
  })
  return notifications
}

describe("useAppBadge", () => {
  it("affiche le nombre de sessions qui demandent ou attendent", async () => {
    const { setAppBadge } = installerPastille()
    const valeurAttendue = 2

    renderHook(() =>
      useAppBadge(new Set(["a", "b"]), new Set(["b"]), lignesConnues(), true)
    )

    await waitFor(() =>
      expect(setAppBadge).toHaveBeenCalledWith(valeurAttendue)
    )
  })

  it("retire la pastille quand plus rien n'attend", async () => {
    const { clearAppBadge } = installerPastille()

    renderHook(() => useAppBadge(new Set(), new Set(), lignesConnues(), true))

    await waitFor(() => expect(clearAppBadge).toHaveBeenCalled())
  })

  it("ne touche à rien tant que l'état n'est pas chargé", async () => {
    const { setAppBadge, clearAppBadge } = installerPastille()
    const [notification] = installerNotificationsAffichees("a")

    renderHook(() =>
      useAppBadge(new Set(), new Set(), lignesConnues("a"), false)
    )
    await Promise.resolve()

    expect(setAppBadge).not.toHaveBeenCalled()
    expect(clearAppBadge).not.toHaveBeenCalled()
    expect(notification.close).not.toHaveBeenCalled()
  })

  it("ferme la notification d'une session connue qui n'attend plus", async () => {
    installerPastille()
    const [repondue, enAttente, autreHome] = installerNotificationsAffichees(
      "repondue",
      "en-attente",
      "autre-home"
    )

    renderHook(() =>
      useAppBadge(
        new Set(["en-attente"]),
        new Set(),
        lignesConnues("repondue", "en-attente"),
        true
      )
    )

    await waitFor(() => expect(repondue.close).toHaveBeenCalled())
    expect(enAttente.close).not.toHaveBeenCalled()
    expect(autreHome.close).not.toHaveBeenCalled()
  })

  // Vitest fait échouer la suite sur un rejet non géré : le tour de boucle laisse aux promesses le temps de rejeter.
  it("ne lève rien sans API de pastille ni service worker", async () => {
    const rendre = () =>
      renderHook(() =>
        useAppBadge(new Set(["a"]), new Set(), lignesConnues(), true)
      )

    expect(rendre).not.toThrow()
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
})

describe("useOfflineNotice", () => {
  const definirReseau = (enLigne: boolean) =>
    Object.defineProperty(navigator, "onLine", {
      configurable: true,
      value: enLigne,
    })

  it("signale la perte du réseau puis retire l'avis à son retour", async () => {
    definirReseau(true)
    renderHook(() => useOfflineNotice())
    expect(idsVisibles()).toEqual([])

    definirReseau(false)
    window.dispatchEvent(new Event("offline"))
    await waitFor(() => expect(idsVisibles()).toEqual(["offline"]))

    definirReseau(true)
    window.dispatchEvent(new Event("online"))
    await waitFor(() => expect(idsVisibles()).toEqual([]))
  })

  it("signale l'absence de réseau dès l'ouverture", async () => {
    definirReseau(false)

    renderHook(() => useOfflineNotice())

    await waitFor(() => expect(idsVisibles()).toEqual(["offline"]))
  })
})

describe("useVersionNotice", () => {
  function installerPageCourante() {
    const script = document.createElement("script")
    script.type = "module"
    script.setAttribute("src", CURRENT_SCRIPT)
    document.head.append(script)
  }
  const revenirAuPremierPlan = () =>
    document.dispatchEvent(new Event("visibilitychange"))

  it("annonce une nouvelle version quand le script servi a changé", async () => {
    installerPageCourante()
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(pageServie("/assets/app-BBBB.js")))
    )

    renderHook(() => useVersionNotice(true))
    revenirAuPremierPlan()

    await waitFor(() => expect(idsVisibles()).toEqual(["app-version"]))
  })

  it("ne dit rien quand la version servie est la même", async () => {
    installerPageCourante()
    const fauxFetch = vi.fn(
      async () => new Response(pageServie(CURRENT_SCRIPT))
    )
    vi.stubGlobal("fetch", fauxFetch)

    renderHook(() => useVersionNotice(true))
    revenirAuPremierPlan()

    await waitFor(() => expect(fauxFetch).toHaveBeenCalled())
    expect(idsVisibles()).toEqual([])
  })

  it("ne dit rien sur la page de saisie du jeton ni sans réseau", async () => {
    installerPageCourante()
    const fauxFetch = vi
      .fn()
      .mockResolvedValueOnce(new Response("<html><form></form></html>"))
      .mockRejectedValueOnce(new TypeError("hors ligne"))
    vi.stubGlobal("fetch", fauxFetch)

    const { unmount } = renderHook(() => useVersionNotice(true))
    revenirAuPremierPlan()
    await waitFor(() => expect(fauxFetch).toHaveBeenCalledTimes(1))
    unmount()
    renderHook(() => useVersionNotice(true))
    revenirAuPremierPlan()
    await waitFor(() => expect(fauxFetch).toHaveBeenCalledTimes(2))

    expect(idsVisibles()).toEqual([])
  })

  it("ne vérifie pas plus d'une fois par intervalle", async () => {
    installerPageCourante()
    const fauxFetch = vi.fn(
      async () => new Response(pageServie(CURRENT_SCRIPT))
    )
    vi.stubGlobal("fetch", fauxFetch)

    renderHook(() => useVersionNotice(true))
    revenirAuPremierPlan()
    revenirAuPremierPlan()
    await waitFor(() => expect(fauxFetch).toHaveBeenCalled())

    expect(fauxFetch).toHaveBeenCalledTimes(1)
  })

  it("reste inactif hors build de production", async () => {
    const fauxFetch = vi.fn()
    vi.stubGlobal("fetch", fauxFetch)

    renderHook(() => useVersionNotice(false))
    revenirAuPremierPlan()
    await Promise.resolve()

    expect(fauxFetch).not.toHaveBeenCalled()
  })
})
