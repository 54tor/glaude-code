import { useEffect, useState } from "react"
import { useTranslation } from "react-i18next"
import { api, type SlashReportName } from "@/lib/api"
import { errMsg } from "@/lib/apiError"
import { Markdown } from "./Message"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

type SlashReport = { cost: number; report?: string; error?: string }

// /cost, /usage, /context : sortie de `claude -p /nom` ; /cost y ajoute le coût cumulé des tours joués depuis gld + sortie de `claude -p /cost` (limites d'usage du compte avec un abonnement).
// La lecture est asynchrone : la fenêtre s'ouvre tout de suite, la sortie de claude arrive après quelques secondes.
export function SlashDialog({
  dir,
  id,
  name,
  open,
  onClose,
}: {
  dir: string
  id: string
  name: SlashReportName
  open: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [report, setReport] = useState<SlashReport | null>(null)
  const [failure, setFailure] = useState("")
  useEffect(() => {
    if (!open) return
    let isCurrent = true
    setReport(null)
    setFailure("")
    api.sessionSlash(dir, id, name).then(
      (loaded) => isCurrent && setReport(loaded),
      (error) => isCurrent && setFailure(errMsg(error))
    )
    return () => {
      isCurrent = false
    }
  }, [open, dir, id, name])
  const error = failure || report?.error
  return (
    <Dialog open={open} onOpenChange={(isOpen) => !isOpen && onClose()}>
      <DialogContent className="sm:max-w-5xl">
        <DialogHeader>
          <DialogTitle>{t(`conversation.slash.${name}.label`)}</DialogTitle>
          <DialogDescription>
            {!report
              ? t("conversation.cost.loading")
              : name === "cost"
                ? t("conversation.cost.session", {
                    cost: report.cost.toFixed(2),
                  })
                : t(`conversation.slash.${name}.hint`)}
          </DialogDescription>
        </DialogHeader>
        {error ? <p className="text-sm text-destructive">{error}</p> : null}
        {report?.report ? (
          <ScrollArea className="max-h-[60vh]">
            {name === "context" ? (
              <Markdown t={report.report} />
            ) : (
              <pre className="text-xs whitespace-pre-wrap">{report.report}</pre>
            )}
          </ScrollArea>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
