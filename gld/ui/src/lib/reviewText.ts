import { i18n } from "@/i18n"
import type { ReviewComment } from "./api"

const repoName = (repo: string) => repo.split("/").filter(Boolean).pop() ?? repo

export function reviewText(comments: ReviewComment[], repos: string[]) {
  const hasSeveralRepos = repos.length > 1
  const sorted = [...comments].sort(
    (first, second) =>
      first.repo.localeCompare(second.repo) ||
      first.path.localeCompare(second.path) ||
      first.line - second.line
  )
  const blocks = sorted.map((comment) => {
    const file = hasSeveralRepos
      ? `${repoName(comment.repo)}/${comment.path}`
      : comment.path
    const removedMark = comment.side === "old" ? "-" : ""
    return `${file}:${comment.line}\n> ${removedMark}${comment.lineText}\n${comment.text}`
  })
  const title = i18n.t("conversation.review.messageTitle", {
    count: comments.length,
  })
  return [title, ...blocks].join("\n\n")
}
