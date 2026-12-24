import { useTranslation } from "react-i18next"
import { Download } from "lucide-react"
import { useInstall } from "@/lib/install"
import { Button } from "@/components/ui/button"

export function InstallSection() {
  const { t } = useTranslation()
  const { mode, install } = useInstall()
  if (mode === "none") return null
  return (
    <section className="space-y-3">
      <h3 className="border-b pb-1 text-md font-semibold">
        {t("shell.install.title")}
      </h3>
      {mode === "ios" ? (
        <p className="text-sm text-muted-foreground">
          {t("shell.install.ios")}
        </p>
      ) : (
        <Button variant="outline" size="sm" onClick={() => void install()}>
          <Download className="size-4" />
          {t("shell.install.button")}
        </Button>
      )}
    </section>
  )
}
