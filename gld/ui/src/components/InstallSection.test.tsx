// @vitest-environment jsdom
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest"
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react"
import { forgetInstallPrompt, watchInstallPrompt } from "@/lib/install"
import manifestSource from "../../public/site.webmanifest?raw"
import { InstallSection } from "./InstallSection"

const IPHONE_USER_AGENT =
  "Mozilla/5.0 (iPhone; CPU iPhone OS 27_2 like Mac OS X) AppleWebKit/605.1.15"
const iconesPubliques = Object.keys(
  import.meta.glob("../../public/icons/*.png")
).map((chemin) => chemin.replace("../../public", ""))

function definirModeStandalone(estStandalone: boolean) {
  vi.stubGlobal("matchMedia", () => ({ matches: estStandalone }))
}

function emettreInvitationDInstallation() {
  const invitation = Object.assign(new Event("beforeinstallprompt"), {
    prompt: vi.fn().mockResolvedValue(undefined),
  })
  act(() => void window.dispatchEvent(invitation))
  return invitation
}

beforeAll(watchInstallPrompt)
afterEach(() => {
  cleanup()
  act(forgetInstallPrompt)
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe("InstallSection", () => {
  it("propose le bouton quand le navigateur offre l'installation", async () => {
    definirModeStandalone(false)
    render(<InstallSection />)
    const invitation = emettreInvitationDInstallation()

    fireEvent.click(screen.getByRole("button", { name: "Installer" }))

    await vi.waitFor(() => expect(invitation.prompt).toHaveBeenCalled())
  })

  it("donne la consigne d'ajout à l'écran d'accueil sur iPhone", () => {
    definirModeStandalone(false)
    vi.spyOn(navigator, "userAgent", "get").mockReturnValue(IPHONE_USER_AGENT)

    render(<InstallSection />)

    expect(screen.getByText(/écran d'accueil/)).toBeTruthy()
    expect(screen.queryByRole("button")).toBeNull()
  })

  it("ne montre rien dans l'application déjà installée", () => {
    definirModeStandalone(true)
    render(<InstallSection />)
    emettreInvitationDInstallation()

    expect(document.body.textContent).toBe("")
  })

  it("ne montre rien sans moyen d'installer", () => {
    definirModeStandalone(false)

    render(<InstallSection />)

    expect(document.body.textContent).toBe("")
  })
})

describe("site.webmanifest", () => {
  const manifeste = JSON.parse(manifestSource) as {
    id: string
    scope: string
    icons: { src: string; purpose: string }[]
    shortcuts: { url: string }[]
  }

  it("identifie l'application et borne sa portée", () => {
    expect(manifeste.id).toBe("/")
    expect(manifeste.scope).toBe("/")
  })

  it("ne désigne que des icônes présentes", () => {
    const iconesAbsentes = manifeste.icons
      .map((icone) => icone.src)
      .filter((source) => !iconesPubliques.includes(source))

    expect(iconesAbsentes).toEqual([])
  })

  it("sépare les icônes maskable des icônes ordinaires", () => {
    const sourcesMaskable = manifeste.icons
      .filter((icone) => icone.purpose === "maskable")
      .map((icone) => icone.src)
    const valeurAttendue = [
      "/icons/gld-maskable-192.png",
      "/icons/gld-maskable-512.png",
    ]

    expect(sourcesMaskable).toEqual(valeurAttendue)
  })

  it("ouvre ses raccourcis sur des pages de l'application", () => {
    const valeurAttendue = ["/en-cours", "/toutes"]

    expect(manifeste.shortcuts.map((raccourci) => raccourci.url)).toEqual(
      valeurAttendue
    )
  })
})
