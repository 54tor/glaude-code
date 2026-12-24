import { describe, expect, it } from "vitest"
import { isAnchored, parseUnifiedDiff } from "./unifiedDiff"
import type { ReviewComment } from "./api"

const twoHunks = [
  "diff --git a/a.go b/a.go",
  "index 1111111..2222222 100644",
  "--- a/a.go",
  "+++ b/a.go",
  "@@ -1,3 +1,3 @@",
  " un",
  "-deux",
  "+DEUX",
  " trois",
  "@@ -10,2 +10,3 @@ func x() {",
  " dix",
  "+onze bis\r",
  " onze",
  "\\ No newline at end of file",
].join("\n")

const comment = (overrides: Partial<ReviewComment>): ReviewComment => ({
  repo: "/home/bob/p",
  path: "a.go",
  side: "new",
  line: 2,
  lineText: "DEUX",
  text: "pourquoi ?",
  ...overrides,
})

describe("parseUnifiedDiff", () => {
  it("numérote les lignes de l'ancienne et de la nouvelle version sur chaque bloc", () => {
    const valeurObtenue = parseUnifiedDiff(twoHunks)
    const valeurAttendue = [
      { kind: "hunk", text: "@@ -1,3 +1,3 @@" },
      { kind: "ctx", text: "un", oldLine: 1, newLine: 1 },
      { kind: "del", text: "deux", oldLine: 2 },
      { kind: "add", text: "DEUX", newLine: 2 },
      { kind: "ctx", text: "trois", oldLine: 3, newLine: 3 },
      { kind: "hunk", text: "@@ -10,2 +10,3 @@ func x() {" },
      { kind: "ctx", text: "dix", oldLine: 10, newLine: 10 },
      { kind: "add", text: "onze bis", newLine: 11 },
      { kind: "ctx", text: "onze", oldLine: 11, newLine: 12 },
    ]
    expect(valeurObtenue).toEqual(valeurAttendue)
  })

  it("rend une liste vide pour un diff vide", () => {
    expect(parseUnifiedDiff("")).toEqual([])
  })
})

describe("isAnchored", () => {
  const lines = parseUnifiedDiff(twoHunks)

  it("retrouve un commentaire posé sur une ligne ajoutée, retirée ou de contexte", () => {
    expect(isAnchored(comment({}), lines)).toBe(true)
    expect(
      isAnchored(comment({ side: "old", line: 2, lineText: "deux" }), lines)
    ).toBe(true)
    expect(isAnchored(comment({ line: 12, lineText: "onze" }), lines)).toBe(
      true
    )
  })

  it("signale un commentaire dont la ligne a changé ou n'existe plus", () => {
    expect(isAnchored(comment({ lineText: "deux" }), lines)).toBe(false)
    expect(isAnchored(comment({ line: 99 }), lines)).toBe(false)
    expect(
      isAnchored(comment({ side: "old", line: 2, lineText: "DEUX" }), lines)
    ).toBe(false)
  })
})
