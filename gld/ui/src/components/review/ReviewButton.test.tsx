// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import "@/i18n"
import { api, type ReviewComment } from "@/lib/api"
import { draftOf, setDraft } from "@/hooks/useDraft"
import { ReviewButton } from "./ReviewButton"

const repo = "/home/bob/p"
const flush = () => act(async () => {})
const pending: ReviewComment[] = [
  {
    repo,
    path: "a.go",
    side: "new",
    line: 2,
    lineText: "DEUX",
    text: "pourquoi ?",
  },
]

beforeEach(() => {
  vi.spyOn(api, "reviewComments").mockResolvedValue({ comments: pending })
  vi.spyOn(api, "clearReviewComments").mockResolvedValue()
  vi.spyOn(api, "review").mockResolvedValue({
    repos: [repo],
    repo,
    base: "head",
    commit: "",
    bases: { upstream: false },
    commits: [],
    files: [{ path: "a.go", status: "M", touched: true }],
    more: 0,
  })
})
afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  setDraft("s1", { text: "" })
})

describe("ReviewButton", () => {
  it("n'affiche rien et n'interroge rien pour une session sans dépôt git", async () => {
    const { container } = render(
      <ReviewButton dir="-p" id="s1" hasRepo={false} />
    )
    await flush()
    expect(container.textContent).toBe("")
    expect(api.reviewComments).not.toHaveBeenCalled()
  })

  it("affiche le nombre de commentaires en attente", async () => {
    render(<ReviewButton dir="-p" id="s1" hasRepo />)
    await flush()
    const button = screen.getByRole("button", { name: /Changements/ })
    expect(button.textContent).toContain("1")
  })

  it("dépose la revue à la suite du brouillon de la session", async () => {
    setDraft("s1", { text: "déjà écrit" })
    render(<ReviewButton dir="-p" id="s1" hasRepo />)
    await flush()
    fireEvent.click(screen.getByRole("button", { name: /Changements/ }))
    await flush()
    fireEvent.click(screen.getByRole("button", { name: "Envoyer la revue" }))
    await flush()
    const valeurAttendue =
      "déjà écrit\n\nRevue des changements (1 commentaire)\n\na.go:2\n> DEUX\npourquoi ?"
    expect(draftOf("s1").text).toBe(valeurAttendue)
    expect(
      screen.queryByRole("button", { name: "Envoyer la revue" })
    ).toBeNull()
  })
})
