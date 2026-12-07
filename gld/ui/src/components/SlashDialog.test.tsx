// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import "@/i18n"
import { api } from "@/lib/api"
import { SlashDialog } from "./SlashDialog"

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe("SlashDialog", () => {
  it("affiche la sortie de /context en tableau Markdown", async () => {
    vi.spyOn(api, "sessionSlash").mockResolvedValue({
      cost: 0,
      report: "| Category | Tokens |\n|---|---|\n| Messages | 77.5k |",
    })
    render(
      <SlashDialog dir="d" id="s1" name="context" open onClose={() => {}} />
    )
    const cellule = await screen.findByText("77.5k")
    expect(cellule.tagName).toBe("TD")
    expect(screen.queryByText(/name ===/)).toBeNull()
  })

  it("affiche l'erreur renvoyée par le serveur", async () => {
    vi.spyOn(api, "sessionSlash").mockResolvedValue({
      cost: 1.5,
      error: "délai dépassé",
    })
    render(<SlashDialog dir="d" id="s1" name="cost" open onClose={() => {}} />)
    expect(await screen.findByText("délai dépassé")).toBeTruthy()
  })
})
