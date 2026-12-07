import { useEffect, useState } from "react"
import { useTranslation } from "react-i18next"
import { api } from "@/lib/api"
import { errMsg } from "@/lib/apiError"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

type CostReport = { cost: number; report?: string; error?: string }

// /cost : coût cumulé des tours joués depuis gld + sortie de `claude -p /cost` (limites d'usage du compte avec un abonnement).
// La lecture est asynchrone : la fenêtre s'ouvre tout de suite, la sortie de claude arrive après quelques secondes.
export function CostDialog({
  id,
  open,
  onClose,
}: {
  id: string
  open: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [report, setReport] = useState<CostReport | null>(null)
  const [failure, setFailure] = useState("")
  useEffect(() => {
    if (!open) return
    let isCurrent = true
    setReport(null)
    setFailure("")
    api.sessionCost(id).then(
      (loaded) => isCurrent && setReport(loaded),
      (error) => isCurrent && setFailure(errMsg(error))
    )
    return () => {
      isCurrent = false
    }
  }, [open, id])
  const error = failure || report?.error
  return (
    <Dialog open={open} onOpenChange={(isOpen) => !isOpen && onClose()}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>{t("conversation.cost.title")}</DialogTitle>
          <DialogDescription>
            {report
              ? t("conversation.cost.session", {
                  cost: report.cost.toFixed(2),
                })
              : t("conversation.cost.loading")}
          </DialogDescription>
        </DialogHeader>
        {error ? <p className="text-sm text-destructive">{error}</p> : null}
        {report?.report ? (
          <ScrollArea className="max-h-[60vh]">
            <pre className="text-xs whitespace-pre-wrap">{report.report}</pre>
          </ScrollArea>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
