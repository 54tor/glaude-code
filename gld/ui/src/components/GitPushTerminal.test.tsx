// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"

const writtenToTerminal: Uint8Array[] = []
vi.mock("@xterm/xterm", () => ({
  Terminal: class {
    loadAddon() {}
    open() {}
    write(chunk: Uint8Array) {
      writtenToTerminal.push(chunk)
    }
    dispose() {}
  },
}))
vi.mock("@xterm/addon-fit", () => ({
  FitAddon: class {
    fit() {}
  },
}))
vi.mock("@xterm/xterm/css/xterm.css", () => ({}))
globalThis.ResizeObserver = class {
  observe() {}
  disconnect() {}
  unobserve() {}
}
vi.mock("@/hooks/useGit", () => ({ refreshGit: vi.fn() }))
vi.mock("@/lib/gitPushStream", () => ({
  streamGitPush: vi.fn(),
  interruptPushRun: vi.fn(),
  deletePushRun: vi.fn(() => Promise.resolve()),
}))

import { interruptPushRun, streamGitPush } from "@/lib/gitPushStream"
import {
  dismissGitPush,
  resetGitPushes,
  setGitPushTerminalOpen,
  startGitPush,
  listGitPushRuns,
  useGitPushRuns,
} from "@/hooks/useGitPush"
import { GitPushTerminal } from "./GitPushTerminal"

afterEach(() => {
  cleanup()
  listGitPushRuns().forEach((run) => dismissGitPush(run.id))
  resetGitPushes()
  writtenToTerminal.length = 0
  vi.mocked(streamGitPush).mockReset()
  vi.mocked(interruptPushRun).mockReset()
})

function TerminalOfFirstRun() {
  const run = useGitPushRuns()[0]
  return run ? <GitPushTerminal run={run} onSend={() => {}} /> : null
}

describe("GitPushTerminal", () => {
  it("interrompt la poussée en cours et l'annonce comme demandée", async () => {
    let failPush: (reason: Error) => void = () => {}
    vi.mocked(streamGitPush).mockImplementation(
      (_dir, _remotes, _onOutput, onServerId) => {
        onServerId?.("run1")
        return new Promise<number>((_resolve, reject) => {
          failPush = reject
        })
      }
    )
    vi.mocked(interruptPushRun).mockResolvedValue(undefined as never)
    render(<TerminalOfFirstRun />)
    await act(async () => startGitPush("/depot", "origin", "main"))

    await act(async () =>
      fireEvent.click(screen.getByRole("button", { name: "Interrompre" }))
    )
    expect(interruptPushRun).toHaveBeenCalledWith("run1")
    await act(async () => failPush(new Error("session tmux disparue")))

    const alert = await screen.findByRole("alert")
    expect(alert.textContent).toBe("Poussée interrompue à votre demande")
    expect(screen.queryByRole("button", { name: "Interrompre" })).toBeNull()
  })

  it("ne propose pas d'interrompre tant que le serveur n'a pas ouvert la poussée", async () => {
    vi.mocked(streamGitPush).mockReturnValue(new Promise<number>(() => {}))
    render(<TerminalOfFirstRun />)
    await act(async () => startGitPush("/depot", "origin", "main"))
    expect(screen.getByRole("button", { name: "Interrompre" })).toHaveProperty(
      "disabled",
      true
    )
  })

  it("affiche le code de retour d'un hook qui refuse", async () => {
    vi.mocked(streamGitPush).mockResolvedValue(1)
    render(<TerminalOfFirstRun />)

    await act(async () => startGitPush("/depot", "origin", "main"))

    expect(await screen.findByRole("alert")).toBeTruthy()
    expect(streamGitPush).toHaveBeenCalledWith(
      "/depot",
      ["origin"],
      expect.any(Function),
      expect.any(Function),
      [],
      false,
      undefined
    )
  })

  it("rejoue la sortie déjà reçue quand on rouvre le terminal après l'avoir réduit", async () => {
    vi.mocked(streamGitPush).mockImplementation(
      async (_dir, _remote, onOutput) => {
        onOutput(new TextEncoder().encode("sortie du hook"))
        return 0
      }
    )
    render(<TerminalOfFirstRun />)
    await act(async () => startGitPush("/depot", "origin", "main"))
    await act(async () =>
      setGitPushTerminalOpen(listGitPushRuns()[0].id, false)
    )
    writtenToTerminal.length = 0

    await act(async () => setGitPushTerminalOpen(listGitPushRuns()[0].id, true))

    expect(
      writtenToTerminal.map((chunk) => new TextDecoder().decode(chunk))
    ).toEqual(["sortie du hook"])
  })
})
