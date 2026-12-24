import type { ReviewComment } from "./api"

export type DiffLine = {
  kind: "hunk" | "add" | "del" | "ctx"
  text: string
  oldLine?: number
  newLine?: number
}

const HUNK_HEADER = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/

export function parseUnifiedDiff(diff: string): DiffLine[] {
  const lines: DiffLine[] = []
  let oldLine = 0
  let newLine = 0
  let isInsideHunk = false
  for (const rawLine of diff.split("\n")) {
    const hunkHeader = HUNK_HEADER.exec(rawLine)
    if (hunkHeader) {
      oldLine = Number(hunkHeader[1])
      newLine = Number(hunkHeader[2])
      isInsideHunk = true
      lines.push({ kind: "hunk", text: rawLine })
      continue
    }
    if (!isInsideHunk) continue
    const marker = rawLine[0]
    const text = rawLine.slice(1).replace(/\r$/, "")
    if (marker === "+") lines.push({ kind: "add", text, newLine: newLine++ })
    else if (marker === "-")
      lines.push({ kind: "del", text, oldLine: oldLine++ })
    else if (marker === " ")
      lines.push({ kind: "ctx", text, oldLine: oldLine++, newLine: newLine++ })
  }
  return lines
}

export function commentTargets(comment: ReviewComment, line: DiffLine) {
  if (line.kind === "hunk") return false
  return comment.side === "old"
    ? line.kind === "del" && line.oldLine === comment.line
    : line.kind !== "del" && line.newLine === comment.line
}

export function isAnchored(comment: ReviewComment, lines: DiffLine[]) {
  return lines.some(
    (line) => commentTargets(comment, line) && line.text === comment.lineText
  )
}
