// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import "@/i18n"
import { api, type Review, type ReviewComment } from "@/lib/api"
import { ReviewView } from "./ReviewView"

const repo = "/home/bob/p"
const flush = () => act(async () => {})

const review: Review = {
  repos: [repo],
  repo,
  base: "head",
  commit: "",
  bases: { upstream: false },
  commits: [{ hash: "abc1234", subject: "depart", date: "2026-11-23" }],
  files: [
    { path: "a.go", status: "M", touched: true },
    { path: "b.go", status: "M", touched: false },
  ],
  more: 0,
}

const diffOfA = [
  "diff --git a/a.go b/a.go",
  "--- a/a.go",
  "+++ b/a.go",
  "@@ -1,3 +1,3 @@",
  " un",
  "-deux",
  "+DEUX",
  " trois",
].join("\n")

const commentOnAdded: ReviewComment = {
  repo,
  path: "a.go",
  side: "new",
  line: 2,
  lineText: "DEUX",
  text: "pourquoi ?",
}

let savedComments: ReviewComment[][] = []

function mockApi(comments: ReviewComment[] = []) {
  savedComments = []
  vi.spyOn(api, "review").mockResolvedValue(review)
  vi.spyOn(api, "reviewDiff").mockResolvedValue({
    diff: diffOfA,
    binary: false,
    truncated: false,
  })
  vi.spyOn(api, "reviewComments").mockResolvedValue({ comments })
  vi.spyOn(api, "saveReviewComments").mockImplementation(
    async (_dir, _id, nextComments) => {
      savedComments.push(nextComments)
    }
  )
  vi.spyOn(api, "clearReviewComments").mockResolvedValue()
}

async function openView(onSend = vi.fn(), onClose = vi.fn()) {
  render(<ReviewView dir="-p" id="s1" open onClose={onClose} onSend={onSend} />)
  await flush()
  return { onSend, onClose }
}

async function openFile(path: string) {
  fireEvent.click(screen.getByRole("button", { name: new RegExp(path) }))
  await flush()
}

beforeEach(() => mockApi())
afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe("ReviewView", () => {
  it("ne liste d'abord que les fichiers touchés par la session, puis tout le diff", async () => {
    await openView()
    expect(screen.queryByRole("button", { name: /a\.go/ })).not.toBeNull()
    expect(screen.queryByRole("button", { name: /b\.go/ })).toBeNull()
    expect(screen.getByText("1 fichier masqué par le filtre")).toBeTruthy()
    fireEvent.click(
      screen.getByRole("checkbox", { name: "Touchés par cette session" })
    )
    expect(screen.queryByRole("button", { name: /b\.go/ })).not.toBeNull()
  })

  it("charge le diff du fichier ouvert", async () => {
    await openView()
    await openFile("a.go")
    expect(api.reviewDiff).toHaveBeenCalledWith(
      "-p",
      "s1",
      { repo, base: "head", commit: "" },
      "a.go"
    )
    expect(screen.getByText("DEUX")).toBeTruthy()
  })

  it("pose, modifie puis supprime un commentaire sur une ligne", async () => {
    await openView()
    await openFile("a.go")
    fireEvent.click(
      screen.getByRole("button", { name: "Commenter la ligne 2" })
    )
    fireEvent.change(screen.getByRole("textbox"), {
      target: { value: "pourquoi ?" },
    })
    fireEvent.click(screen.getByRole("button", { name: "Enregistrer" }))
    expect(savedComments.at(-1)).toEqual([commentOnAdded])

    fireEvent.click(screen.getByRole("button", { name: "Modifier" }))
    fireEvent.change(screen.getByRole("textbox"), {
      target: { value: "à revoir" },
    })
    fireEvent.click(screen.getByRole("button", { name: "Enregistrer" }))
    expect(savedComments.at(-1)).toEqual([
      { ...commentOnAdded, text: "à revoir" },
    ])

    fireEvent.click(screen.getByRole("button", { name: "Supprimer" }))
    expect(savedComments.at(-1)).toEqual([])
  })

  it("commente une ligne retirée avec le numéro de l'ancienne version", async () => {
    await openView()
    await openFile("a.go")
    fireEvent.click(
      screen.getByRole("button", { name: "Commenter la ligne retirée 2" })
    )
    fireEvent.change(screen.getByRole("textbox"), {
      target: { value: "à garder" },
    })
    fireEvent.click(screen.getByRole("button", { name: "Enregistrer" }))
    expect(savedComments.at(-1)).toEqual([
      { ...commentOnAdded, side: "old", lineText: "deux", text: "à garder" },
    ])
  })

  it("signale un commentaire dont la ligne a changé, et un commentaire dont le fichier a quitté le diff", async () => {
    mockApi([
      { ...commentOnAdded, lineText: "Deux" },
      { ...commentOnAdded, path: "parti.go", text: "encore utile ?" },
    ])
    await openView()
    expect(screen.getByText("encore utile ?")).toBeTruthy()
    expect(screen.getByText(/parti\.go:2/)).toBeTruthy()
    await openFile("a.go")
    expect(screen.getByText("pourquoi ?")).toBeTruthy()
    expect(screen.getAllByText(/ligne modifiée depuis/).length).toBe(2)
  })

  it("annonce un fichier binaire et un diff tronqué", async () => {
    vi.mocked(api.reviewDiff).mockResolvedValue({
      diff: "",
      binary: true,
      truncated: false,
    })
    await openView()
    await openFile("a.go")
    expect(screen.getByText("Fichier binaire : pas de diff.")).toBeTruthy()
    cleanup()
    vi.mocked(api.reviewDiff).mockResolvedValue({
      diff: diffOfA,
      binary: false,
      truncated: true,
    })
    await openView()
    await openFile("a.go")
    expect(screen.getByText("Diff tronqué à 2 000 lignes.")).toBeTruthy()
  })

  it("envoie la revue, efface les commentaires et ferme", async () => {
    mockApi([commentOnAdded])
    const { onSend, onClose } = await openView()
    fireEvent.click(screen.getByRole("button", { name: "Envoyer la revue" }))
    await flush()
    expect(onSend).toHaveBeenCalledWith(
      "Revue des changements (1 commentaire)\n\na.go:2\n> DEUX\npourquoi ?"
    )
    expect(api.clearReviewComments).toHaveBeenCalledWith("-p", "s1")
    expect(onClose).toHaveBeenCalled()
  })

  it("n'envoie rien sans commentaire", async () => {
    await openView()
    const sendButton = screen.getByRole("button", { name: "Envoyer la revue" })
    expect((sendButton as HTMLButtonElement).disabled).toBe(true)
  })

  it("affiche l'erreur quand les changements ne se chargent pas", async () => {
    vi.mocked(api.review).mockRejectedValue(new Error("dépôt illisible"))
    await openView()
    expect(screen.getByText(/dépôt illisible/)).toBeTruthy()
  })

  it("relit les commentaires avant d'en ajouter un quand leur chargement a échoué", async () => {
    const storedComment = { ...commentOnAdded, path: "b.go", text: "déjà là" }
    vi.mocked(api.reviewComments)
      .mockRejectedValueOnce(new Error("réseau coupé"))
      .mockResolvedValue({ comments: [storedComment] })
    await openView()
    await openFile("a.go")
    fireEvent.click(
      screen.getByRole("button", { name: "Commenter la ligne 2" })
    )
    fireEvent.change(screen.getByRole("textbox"), {
      target: { value: "pourquoi ?" },
    })
    fireEvent.click(screen.getByRole("button", { name: "Enregistrer" }))
    await flush()
    expect(savedComments).toEqual([[storedComment, commentOnAdded]])
  })

  it("n'écrit rien tant que les commentaires enregistrés restent illisibles", async () => {
    vi.mocked(api.reviewComments).mockRejectedValue(new Error("réseau coupé"))
    await openView()
    await openFile("a.go")
    fireEvent.click(
      screen.getByRole("button", { name: "Commenter la ligne 2" })
    )
    fireEvent.change(screen.getByRole("textbox"), {
      target: { value: "pourquoi ?" },
    })
    fireEvent.click(screen.getByRole("button", { name: "Enregistrer" }))
    await flush()
    expect(savedComments).toEqual([])
  })

  it("retire l'erreur d'un fichier illisible quand un autre s'ouvre", async () => {
    vi.mocked(api.reviewDiff).mockRejectedValueOnce(new Error("diff refusé"))
    await openView()
    await openFile("a.go")
    expect(screen.getByText(/diff refusé/)).toBeTruthy()
    fireEvent.click(
      screen.getByRole("checkbox", { name: "Touchés par cette session" })
    )
    await openFile("b.go")
    expect(screen.queryByText(/diff refusé/)).toBeNull()
  })
})
