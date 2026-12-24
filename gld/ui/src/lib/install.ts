import { useSyncExternalStore } from "react"

type InstallPromptEvent = Event & { prompt: () => Promise<unknown> }
type InstallMode = "prompt" | "ios" | "none"

let pendingPrompt: InstallPromptEvent | null = null
const listeners = new Set<() => void>()
const notifyListeners = () => listeners.forEach((listener) => listener())

export const isStandalonePwa = () =>
  window.matchMedia?.("(display-mode: standalone)").matches ?? false

export const isAppleTouchDevice = () =>
  /iPhone|iPad/.test(navigator.userAgent) ||
  (/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1)

// Chrome n'émet l'événement qu'une fois par chargement, souvent avant le premier rendu : il est retenu dès le démarrage.
export function watchInstallPrompt() {
  window.addEventListener("beforeinstallprompt", (promptEvent) => {
    promptEvent.preventDefault()
    pendingPrompt = promptEvent as InstallPromptEvent
    notifyListeners()
  })
  window.addEventListener("appinstalled", forgetInstallPrompt)
}

export function forgetInstallPrompt() {
  pendingPrompt = null
  notifyListeners()
}

function installMode(): InstallMode {
  if (isStandalonePwa()) return "none"
  if (pendingPrompt) return "prompt"
  return isAppleTouchDevice() ? "ios" : "none"
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

async function install() {
  const prompt = pendingPrompt
  if (!prompt) return
  await prompt.prompt()
  forgetInstallPrompt()
}

export function useInstall() {
  return { mode: useSyncExternalStore(subscribe, installMode), install }
}
