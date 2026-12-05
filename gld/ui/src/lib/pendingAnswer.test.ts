import { afterEach, describe, expect, it, vi } from "vitest"
import { api } from "@/lib/api"
import { revealPendingAnswer } from "./pendingAnswer"

afterEach(() => vi.restoreAllMocks())

describe("revealPendingAnswer", () => {
  it("envoie Ctrl+Fin quand l'écran signale une réponse attendue", async () => {
    vi.spyOn(api, "screen").mockResolvedValue({
      text: "Waiting for your answer (ctrl+End) ↓",
    })
    const sessionKey = vi
      .spyOn(api, "sessionKey")
      .mockResolvedValue({} as never)
    const valeurObtenue = await revealPendingAnswer("s1")
    expect(valeurObtenue).toBe(true)
    expect(sessionKey).toHaveBeenCalledWith("s1", "CtrlEnd")
  })

  it("n'envoie rien quand aucune réponse n'est attendue", async () => {
    vi.spyOn(api, "screen").mockResolvedValue({ text: "❯ " })
    const sessionKey = vi
      .spyOn(api, "sessionKey")
      .mockResolvedValue({} as never)
    expect(await revealPendingAnswer("s1")).toBe(false)
    expect(sessionKey).not.toHaveBeenCalled()
  })

  it("renvoie false sans lever quand la session n'a pas de panneau tmux", async () => {
    vi.spyOn(api, "screen").mockRejectedValue(new Error("409"))
    expect(await revealPendingAnswer("s1")).toBe(false)
  })
})
