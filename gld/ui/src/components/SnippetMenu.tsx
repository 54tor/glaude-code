import { FileText } from "lucide-react"
import { useTranslation } from "react-i18next"
import { tilde } from "@/lib/format"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { useActions } from "./actions"

// Menu « Insérer un snippet » : rend `/nom ` à onInsert, la commande s'appelle comme dans Claude Code.
export function SnippetMenu({
  onInsert,
}: {
  onInsert: (text: string) => void
}) {
  const { t } = useTranslation()
  const actions = useActions()
  if (actions.snippets.length === 0) return null
  const insertSnippet = (snippetKey: string) => {
    const chosen = actions.snippets.find((entry) => entry.key === snippetKey)
    if (chosen) onInsert(`/${chosen.command.replace(/^\//, "")} `)
  }
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="outline" size="sm">
          <FileText /> {t("skills.snippetMenu.insert")}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent
        onCloseAutoFocus={(focusEvent) => focusEvent.preventDefault()}
        align="start"
        className="max-h-72 w-72 overflow-y-auto"
      >
        {actions.snippets.map((snippet) => (
          <DropdownMenuItem
            key={snippet.key}
            onSelect={() => insertSnippet(snippet.key)}
            title={snippet.description || snippet.path}
          >
            <FileText /> <span className="truncate">{snippet.command}</span>
            {snippet.scope && (
              <span className="ml-auto truncate text-xs text-muted-foreground">
                {tilde(snippet.project, actions.home)}
              </span>
            )}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
