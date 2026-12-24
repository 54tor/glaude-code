import { useState } from "react"
import { useTranslation } from "react-i18next"
import { MessageSquarePlus, Pencil, Trash2 } from "lucide-react"
import { cn } from "cn"
import { Button } from "@/components/ui/button"
import type { ReviewComment } from "@/lib/api"
import { commentTargets, type DiffLine } from "@/lib/unifiedDiff"

type CommentableLine = DiffLine & { kind: "add" | "del" | "ctx" }

const LINE_TONE: Record<DiffLine["kind"], string> = {
  hunk: "bg-muted text-muted-foreground",
  add: "bg-success/10",
  del: "bg-destructive/10",
  ctx: "",
}
const LINE_MARK: Record<DiffLine["kind"], string> = {
  hunk: "",
  add: "+",
  del: "-",
  ctx: " ",
}

const sideOf = (line: CommentableLine) => (line.kind === "del" ? "old" : "new")
const numberOf = (line: CommentableLine) =>
  (line.kind === "del" ? line.oldLine : line.newLine) ?? 0

export function StaleComment({
  comment,
  onDelete,
}: {
  comment: ReviewComment
  onDelete: () => void
}) {
  const { t } = useTranslation()
  return (
    <div className="flex items-start gap-2 rounded-md border border-warning/50 bg-warning/5 p-2 text-sm">
      <div className="min-w-0 flex-1 space-y-1">
        <p className="font-mono text-xs break-all text-muted-foreground">
          {comment.path}:{comment.line} · {t("conversation.review.stale")}
        </p>
        <p className="font-mono text-xs break-all whitespace-pre-wrap text-muted-foreground">
          {comment.lineText}
        </p>
        <p className="break-words whitespace-pre-wrap">{comment.text}</p>
      </div>
      <Button
        size="xs"
        variant="ghost"
        className="text-destructive"
        onClick={onDelete}
      >
        <Trash2 /> {t("common.delete")}
      </Button>
    </div>
  )
}

function CommentEditor({
  initialText,
  onSave,
  onCancel,
}: {
  initialText: string
  onSave: (text: string) => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const [text, setText] = useState(initialText)
  return (
    <div className="space-y-2 border-y bg-background p-2 font-sans">
      <textarea
        autoFocus
        value={text}
        onChange={(changeEvent) => setText(changeEvent.target.value)}
        placeholder={t("conversation.review.commentPlaceholder")}
        aria-label={t("conversation.review.commentPlaceholder")}
        maxLength={4000}
        rows={3}
        className="w-full rounded-md border bg-background p-2 font-sans text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
      />
      <div className="flex gap-2">
        <Button
          size="xs"
          disabled={!text.trim()}
          onClick={() => onSave(text.trim())}
        >
          {t("common.save")}
        </Button>
        <Button size="xs" variant="ghost" onClick={onCancel}>
          {t("common.cancel")}
        </Button>
      </div>
    </div>
  )
}

export function ReviewDiff({
  repo,
  path,
  lines,
  comments,
  onPut,
  onDelete,
}: {
  repo: string
  path: string
  lines: DiffLine[]
  comments: ReviewComment[]
  onPut?: (comment: ReviewComment) => void // absent : lecture seule
  onDelete: (comment: ReviewComment) => void
}) {
  const { t } = useTranslation()
  const [editedLine, setEditedLine] = useState(-1)
  return (
    <div className="font-mono text-xs">
      {lines.map((line, lineIndex) => {
        if (line.kind === "hunk")
          return (
            <div key={lineIndex} className={cn("px-2 py-1", LINE_TONE.hunk)}>
              {line.text}
            </div>
          )
        const commentable = line as CommentableLine
        const comment = comments.find(
          (candidate) =>
            commentTargets(candidate, line) && candidate.lineText === line.text
        )
        const isEditing = editedLine === lineIndex
        const lineNumber = numberOf(commentable)
        return (
          <div key={lineIndex}>
            <div
              className={cn(
                "group grid grid-cols-[2.75rem_2.75rem_minmax(0,1fr)_auto] items-start",
                LINE_TONE[line.kind]
              )}
            >
              <span className="px-1 text-right text-muted-foreground select-none">
                {line.oldLine ?? ""}
              </span>
              <span className="px-1 text-right text-muted-foreground select-none">
                {line.newLine ?? ""}
              </span>
              <span className="min-w-0 px-2 break-all whitespace-pre-wrap">
                <span className="select-none">{LINE_MARK[line.kind]}</span>
                {line.text}
              </span>
              {onPut && (
                <button
                  type="button"
                  onClick={() => setEditedLine(lineIndex)}
                  aria-label={t(
                    line.kind === "del"
                      ? "conversation.review.commentRemovedLine"
                      : "conversation.review.commentLine",
                    { line: lineNumber }
                  )}
                  className="px-2 text-muted-foreground opacity-60 hover:text-foreground hover:opacity-100 focus-visible:opacity-100 md:opacity-0 md:group-hover:opacity-100"
                >
                  <MessageSquarePlus className="size-4" />
                </button>
              )}
            </div>
            {isEditing && onPut && (
              <CommentEditor
                initialText={comment?.text ?? ""}
                onCancel={() => setEditedLine(-1)}
                onSave={(text) => {
                  onPut({
                    repo,
                    path,
                    side: sideOf(commentable),
                    line: lineNumber,
                    lineText: line.text,
                    text,
                  })
                  setEditedLine(-1)
                }}
              />
            )}
            {comment && !isEditing && (
              <div className="flex items-start gap-2 border-y bg-background p-2 font-sans text-sm">
                <p className="min-w-0 flex-1 break-words whitespace-pre-wrap">
                  {comment.text}
                </p>
                <Button
                  size="xs"
                  variant="ghost"
                  onClick={() => setEditedLine(lineIndex)}
                >
                  <Pencil /> {t("conversation.review.edit")}
                </Button>
                <Button
                  size="xs"
                  variant="ghost"
                  className="text-destructive"
                  onClick={() => onDelete(comment)}
                >
                  <Trash2 /> {t("common.delete")}
                </Button>
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}
