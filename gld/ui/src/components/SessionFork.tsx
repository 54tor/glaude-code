import { useCallback } from "react"
import { useTranslation } from "react-i18next"
import { GitBranch } from "lucide-react"
import { api } from "@/lib/api"
import { errMsg } from "@/lib/apiError"
import { toast } from "@/lib/notify"
import { useActions } from "./actions"

export function useForkFromMessage(dir: string, id: string) {
  const { read } = useActions()
  return useCallback(
    (messageOffset: number) =>
      api.sessionFork(dir, id, messageOffset).then(
        (forked) => read({ id: forked.id }),
        (forkError) => void toast.error(errMsg(forkError))
      ),
    [dir, id, read]
  )
}

export function ForkedFrom({ id }: { id: string }) {
  const { t } = useTranslation()
  const { forks, rows, read } = useActions()
  const origin = forks[id]
  const originRow =
    origin && rows.find((candidate) => candidate.s.id === origin.session)
  if (!originRow) return null
  return (
    <button
      type="button"
      onClick={() => read({ id: originRow.s.id })}
      className="inline-flex min-w-0 items-center gap-1 underline-offset-2 hover:underline"
    >
      <GitBranch className="size-3.5 shrink-0" />
      <span className="truncate">
        {t("conversation.view.forkedFrom", { title: originRow.s.title })}
      </span>
    </button>
  )
}
