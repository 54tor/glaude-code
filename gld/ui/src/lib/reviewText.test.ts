import { describe, expect, it } from "vitest"
import "@/i18n"
import { reviewText } from "./reviewText"
import type { ReviewComment } from "./api"

const repo = "/home/bob/glaude"
const comment = (overrides: Partial<ReviewComment>): ReviewComment => ({
  repo,
  path: "gld/fork.go",
  side: "new",
  line: 42,
  lineText: "renumbered := append([]byte{}, line[:valueStart]...)",
  text: "Pourquoi copier ici ?",
  ...overrides,
})

describe("reviewText", () => {
  it("liste chaque commentaire avec son fichier, sa ligne et l'extrait, triés par fichier puis ligne", () => {
    const valeurObtenue = reviewText(
      [
        comment({ line: 90, lineText: "\treturn nil", text: "Et l'erreur ?" }),
        comment({}),
        comment({
          path: "gld/a.go",
          side: "old",
          line: 7,
          lineText: "old()",
          text: "À garder.",
        }),
      ],
      [repo]
    )
    const valeurAttendue = [
      "Revue des changements (3 commentaires)",
      "",
      "gld/a.go:7",
      "> -old()",
      "À garder.",
      "",
      "gld/fork.go:42",
      "> renumbered := append([]byte{}, line[:valueStart]...)",
      "Pourquoi copier ici ?",
      "",
      "gld/fork.go:90",
      "> \treturn nil",
      "Et l'erreur ?",
    ].join("\n")
    expect(valeurObtenue).toBe(valeurAttendue)
  })

  it("accorde le titre au singulier", () => {
    expect(reviewText([comment({})], [repo]).split("\n")[0]).toBe(
      "Revue des changements (1 commentaire)"
    )
  })

  it("préfixe le nom du dépôt quand la session en a plusieurs", () => {
    const valeurObtenue = reviewText(
      [comment({}), comment({ repo: "/home/bob/outil", path: "main.go" })],
      [repo, "/home/bob/outil"]
    )
    expect(valeurObtenue).toContain("\nglaude/gld/fork.go:42\n")
    expect(valeurObtenue).toContain("\noutil/main.go:42\n")
  })
})
