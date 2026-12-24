import { useEffect, useState } from "react"
import { useTranslation } from "react-i18next"
import { FileDiff } from "lucide-react"
import { Button } from "@/components/ui/button"
import { draftOf, setDraft } from "@/hooks/useDraft"
import { api } from "@/lib/api"
import { useCan } from "@/lib/auth"
import { ReviewView } from "./ReviewView"

export function ReviewButton({
  dir,
  id,
  hasRepo,
}: {
  dir: string
  id: string
  hasRepo: boolean
}) {
  const { t } = useTranslation()
  const can = useCan()
  const canRead = hasRepo && can("fs_read")
  const canComment = can("exec")
  const [isOpen, setOpen] = useState(false)
  const [pendingCount, setPendingCount] = useState(0)
  useEffect(() => {
    if (!canRead || !canComment || isOpen) return
    let isCurrent = true
    api.reviewComments(dir, id).then(
      (response) => isCurrent && setPendingCount(response.comments.length),
      () => isCurrent && setPendingCount(0)
    )
    return () => {
      isCurrent = false
    }
  }, [dir, id, canRead, canComment, isOpen])
  if (!canRead) return null
  const depositInDraft = (reviewMessage: string) => {
    const draftText = draftOf(id).text
    setDraft(id, {
      text: draftText.trim()
        ? `${draftText}\n\n${reviewMessage}`
        : reviewMessage,
    })
  }
  return (
    <>
      <Button
        size="xs"
        variant="ghost"
        onClick={() => setOpen(true)}
        className="text-muted-foreground"
        title={t("conversation.review.description")}
      >
        <FileDiff /> {t("conversation.review.title")}
        {pendingCount > 0 && (
          <span className="rounded-full bg-primary px-1.5 text-primary-foreground">
            {pendingCount}
          </span>
        )}
      </Button>
      {isOpen && (
        <ReviewView
          dir={dir}
          id={id}
          open
          canComment={canComment}
          onClose={() => setOpen(false)}
          onSend={depositInDraft}
        />
      )}
    </>
  )
}
