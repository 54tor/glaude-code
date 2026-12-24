// @vitest-environment jsdom
import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
} from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { ReactNode } from "react"
import "@/i18n"
import { api } from "@/lib/api"
import { toast } from "@/lib/notify"
import { ActionsCtx, type Actions, type Row } from "./actions"
import { ForkedFrom, useForkFromMessage } from "./SessionFork"

const originRow = {
  s: { id: "origine", title: "Migration REST" },
  g: { project: "/home/bob/p", missing: false, sessions: [] },
} as unknown as Row

function actionsWith(overrides: Partial<Actions>) {
  const read = vi.fn()
  const actions = {
    rows: [],
    forks: {},
    read,
    ...overrides,
  } as unknown as Actions
  const wrapper = ({ children }: { children: ReactNode }) => (
    <ActionsCtx.Provider value={actions}>{children}</ActionsCtx.Provider>
  )
  return { read, wrapper }
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe("useForkFromMessage", () => {
  it("crée la copie depuis le message puis l'ouvre dans le lecteur", async () => {
    const fork = vi
      .spyOn(api, "sessionFork")
      .mockResolvedValue({ id: "copie", dir: "-p", title: "T (bifurcation)" })
    const { read, wrapper } = actionsWith({})
    const { result } = renderHook(() => useForkFromMessage("-p", "origine"), {
      wrapper,
    })
    await act(async () => result.current(1234))
    expect(fork).toHaveBeenCalledWith("-p", "origine", 1234)
    expect(read).toHaveBeenCalledWith({ id: "copie" })
  })

  it("affiche le refus du serveur et n'ouvre rien", async () => {
    vi.spyOn(api, "sessionFork").mockRejectedValue(new Error("outil en cours"))
    const toastError = vi.spyOn(toast, "error").mockImplementation(() => "")
    const { read, wrapper } = actionsWith({})
    const { result } = renderHook(() => useForkFromMessage("-p", "origine"), {
      wrapper,
    })
    await act(async () => result.current(1234))
    expect(toastError).toHaveBeenCalledWith("outil en cours")
    expect(read).not.toHaveBeenCalled()
  })
})

describe("ForkedFrom", () => {
  const forks = { copie: { session: "origine", dir: "-p", after: 1234 } }

  it("nomme la session d'origine et l'ouvre au clic", () => {
    const { read, wrapper } = actionsWith({ rows: [originRow], forks })
    render(<ForkedFrom id="copie" />, { wrapper })
    fireEvent.click(
      screen.getByRole("button", { name: "bifurquée de Migration REST" })
    )
    expect(read).toHaveBeenCalledWith({ id: "origine" })
  })

  it("n'affiche rien pour une session qui n'est pas une bifurcation", () => {
    const { wrapper } = actionsWith({ rows: [originRow], forks })
    const { container } = render(<ForkedFrom id="autre" />, { wrapper })
    expect(container.textContent).toBe("")
  })

  it("n'affiche rien quand la session d'origine n'est plus connue", () => {
    const { wrapper } = actionsWith({ rows: [], forks })
    const { container } = render(<ForkedFrom id="copie" />, { wrapper })
    expect(container.textContent).toBe("")
  })
})
