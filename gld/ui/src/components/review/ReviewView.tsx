import { useMemo, useState } from "react"
import { useTranslation } from "react-i18next"
import { Send } from "lucide-react"
import { cn } from "cn"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Choose } from "@/components/Choose"
import { tone } from "@/components/GitChanges"
import type { ReviewBaseKind } from "@/lib/api"
import { reviewText } from "@/lib/reviewText"
import { isAnchored, parseUnifiedDiff } from "@/lib/unifiedDiff"
import { ReviewDiff, StaleComment } from "./ReviewDiff"
import { commentKey, useReview } from "./useReview"

const repoName = (repo: string) => repo.split("/").filter(Boolean).pop() ?? repo

export function ReviewView({
  dir,
  id,
  open,
  canComment = true,
  onClose,
  onSend,
}: {
  dir: string
  id: string
  open: boolean
  canComment?: boolean
  onClose: () => void
  onSend: (text: string) => void
}) {
  const { t } = useTranslation()
  const state = useReview(dir, id, open, canComment)
  const { review, comments, openPath, fileDiff } = state
  const [isTouchedOnly, setTouchedOnly] = useState(true)

  const lines = useMemo(
    () => (fileDiff ? parseUnifiedDiff(fileDiff.diff) : []),
    [fileDiff]
  )
  const files = review?.files ?? []
  const visibleFiles = isTouchedOnly
    ? files.filter((file) => file.touched)
    : files
  const hiddenCount = files.length - visibleFiles.length
  const repoComments = comments.filter(
    (comment) => comment.repo === review?.repo
  )
  const orphanComments = review
    ? repoComments.filter(
        (comment) => !files.some((file) => file.path === comment.path)
      )
    : []
  const fileComments = repoComments.filter(
    (comment) => comment.path === openPath
  )
  const staleComments = fileDiff
    ? fileComments.filter((comment) => !isAnchored(comment, lines))
    : []

  const baseOptions: [ReviewBaseKind, string][] = [
    ["head", t("conversation.review.baseHead")],
    ...(review?.bases.upstream
      ? ([["upstream", t("conversation.review.baseUpstream")]] as [
          ReviewBaseKind,
          string,
        ][])
      : []),
    ...(review?.commits.length
      ? ([["commit", t("conversation.review.baseCommit")]] as [
          ReviewBaseKind,
          string,
        ][])
      : []),
  ]
  const changeBase = (nextBase: string) =>
    review &&
    state.changeTarget({
      repo: review.repo,
      base: nextBase as ReviewBaseKind,
      commit: nextBase === "commit" ? review.commits[0]?.hash : undefined,
    })

  const send = async () => {
    if (!review) return
    onSend(reviewText(comments, review.repos))
    await state.clearComments()
    onClose()
  }

  return (
    <Dialog open={open} onOpenChange={(isOpen) => !isOpen && onClose()}>
      <DialogContent
        sheet={false}
        className="safe-t safe-b safe-x flex h-[calc(var(--vvh,100dvh)*0.94)] w-[96vw] max-w-none flex-col gap-0 overflow-hidden p-0 sm:max-w-none max-md:top-[var(--vvt,0px)] max-md:left-0 max-md:h-[var(--vvh,100dvh)] max-md:w-screen max-md:translate-x-0 max-md:translate-y-0 max-md:rounded-none max-md:border-0 max-md:[&>[data-slot=dialog-close]]:top-[calc(env(safe-area-inset-top)+0.625rem)] max-md:[&>[data-slot=dialog-close]]:right-[calc(env(safe-area-inset-right)+0.625rem)]"
      >
        <DialogHeader className="gap-2 border-b px-4 pt-3 pr-12 pb-3 text-left">
          <DialogTitle>{t("conversation.review.title")}</DialogTitle>
          <DialogDescription className="sr-only">
            {t("conversation.review.description")}
          </DialogDescription>
          {review && review.repos.length > 0 && (
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2 text-sm">
              {review.repos.length > 1 && (
                <Choose
                  size="sm"
                  label={t("conversation.review.repo")}
                  value={review.repo}
                  onChange={(nextRepo) =>
                    state.changeTarget({ repo: nextRepo })
                  }
                  options={review.repos.map(
                    (repo) => [repo, repoName(repo)] as const
                  )}
                />
              )}
              <Choose
                size="sm"
                label={t("conversation.review.base")}
                value={review.base}
                onChange={changeBase}
                options={baseOptions}
              />
              {review.base === "commit" && (
                <Choose
                  size="sm"
                  label={t("conversation.review.commit")}
                  value={review.commit}
                  onChange={(nextCommit) =>
                    state.changeTarget({
                      repo: review.repo,
                      base: "commit",
                      commit: nextCommit,
                    })
                  }
                  options={review.commits.map(
                    (commit) =>
                      [commit.hash, `${commit.hash} ${commit.subject}`] as const
                  )}
                />
              )}
              {!review.bases.upstream && (
                <span className="text-xs text-muted-foreground">
                  {t("conversation.review.noUpstream")}
                </span>
              )}
              <label
                className="flex cursor-pointer items-center gap-2"
                title={t("conversation.review.touchedHint")}
              >
                <Checkbox
                  checked={isTouchedOnly}
                  onCheckedChange={(isChecked) =>
                    setTouchedOnly(isChecked === true)
                  }
                  aria-label={t("conversation.review.touchedOnly")}
                />
                <span>{t("conversation.review.touchedOnly")}</span>
              </label>
              {isTouchedOnly && hiddenCount > 0 && (
                <span className="text-xs text-muted-foreground">
                  {t("conversation.review.hidden", { count: hiddenCount })}
                </span>
              )}
            </div>
          )}
          {review && review.repos.length > 0 && (
            <p className="text-xs text-muted-foreground max-md:hidden">
              {t("conversation.review.touchedHint")}
            </p>
          )}
        </DialogHeader>

        {state.error && (
          <p
            role="alert"
            className="border-b px-4 py-2 text-sm text-destructive"
          >
            {t("conversation.review.loadError", { error: state.error })}
          </p>
        )}
        {!review && !state.error && (
          <p className="p-4 text-sm text-muted-foreground">
            {t("common.loading")}
          </p>
        )}
        {review && review.repos.length === 0 && (
          <p className="p-4 text-sm text-muted-foreground">
            {t("conversation.review.noRepo")}
          </p>
        )}

        {review && review.repos.length > 0 && (
          <div className="grid min-h-0 flex-1 grid-cols-1 grid-rows-[auto_minmax(0,1fr)] md:grid-cols-[minmax(14rem,22rem)_minmax(0,1fr)] md:grid-rows-1">
            <nav
              aria-label={t("conversation.review.files")}
              className="overflow-y-auto border-b p-1 md:border-r md:border-b-0 max-md:max-h-40"
            >
              {visibleFiles.length === 0 && (
                <p className="p-2 text-sm text-muted-foreground">
                  {files.length === 0
                    ? t("conversation.review.noFiles")
                    : t("conversation.review.noTouched")}
                </p>
              )}
              <ul className="space-y-px font-mono text-xs">
                {visibleFiles.map((file) => {
                  const commentCount = repoComments.filter(
                    (comment) => comment.path === file.path
                  ).length
                  return (
                    <li key={file.path}>
                      <button
                        type="button"
                        onClick={() => state.openFile(file.path)}
                        aria-current={file.path === openPath}
                        className={cn(
                          "flex w-full items-baseline gap-2 rounded px-1.5 py-1 text-left hover:bg-muted",
                          file.path === openPath && "bg-muted"
                        )}
                      >
                        <span
                          className={cn(
                            "w-4 shrink-0 text-center font-semibold",
                            tone(file.status === "?" ? "??" : file.status)
                          )}
                        >
                          {file.status}
                        </span>
                        <span className="min-w-0 flex-1 break-all">
                          {file.path}
                        </span>
                        {commentCount > 0 && (
                          <span className="shrink-0 rounded-full bg-primary px-1.5 text-primary-foreground">
                            {commentCount}
                          </span>
                        )}
                      </button>
                    </li>
                  )
                })}
              </ul>
              {review.more > 0 && (
                <p className="p-2 text-xs text-muted-foreground">
                  {t("conversation.review.more", { count: review.more })}
                </p>
              )}
            </nav>

            <section className="min-w-0 overflow-auto">
              {orphanComments.length > 0 && (
                <div className="space-y-2 border-b p-3">
                  <p className="text-sm font-medium">
                    {t("conversation.review.orphans")}
                  </p>
                  {orphanComments.map((comment) => (
                    <StaleComment
                      key={commentKey(comment)}
                      comment={comment}
                      onDelete={() => state.removeComment(comment)}
                    />
                  ))}
                </div>
              )}
              {!openPath && (
                <p className="p-4 text-sm text-muted-foreground">
                  {t("conversation.review.pickFile")}
                </p>
              )}
              {openPath && (
                <>
                  <p className="sticky top-0 z-10 border-b bg-background px-3 py-2 font-mono text-xs break-all">
                    {openPath}
                  </p>
                  {staleComments.length > 0 && (
                    <div className="space-y-2 border-b p-3">
                      {staleComments.map((comment) => (
                        <StaleComment
                          key={commentKey(comment)}
                          comment={comment}
                          onDelete={() => state.removeComment(comment)}
                        />
                      ))}
                    </div>
                  )}
                  {!fileDiff && !state.error && (
                    <p className="p-4 text-sm text-muted-foreground">
                      {t("common.loading")}
                    </p>
                  )}
                  {fileDiff?.binary && (
                    <p className="p-4 text-sm text-muted-foreground">
                      {t("conversation.review.binary")}
                    </p>
                  )}
                  {fileDiff && !fileDiff.binary && (
                    <ReviewDiff
                      repo={review.repo}
                      path={openPath}
                      lines={lines}
                      comments={fileComments}
                      onPut={canComment ? state.putComment : undefined}
                      onDelete={state.removeComment}
                    />
                  )}
                  {fileDiff?.truncated && (
                    <p className="border-t p-3 text-sm text-warning">
                      {t("conversation.review.truncated")}
                    </p>
                  )}
                </>
              )}
            </section>
          </div>
        )}

        {canComment && (
          <footer className="flex flex-wrap items-center justify-end gap-3 border-t px-4 py-2">
            <span className="text-sm text-muted-foreground">
              {t("conversation.review.pending", { count: comments.length })}
            </span>
            <Button
              size="sm"
              disabled={!review || comments.length === 0}
              onClick={() => void send()}
              title={t("conversation.review.sendHint")}
            >
              <Send /> {t("conversation.review.send")}
            </Button>
          </footer>
        )}
      </DialogContent>
    </Dialog>
  )
}
