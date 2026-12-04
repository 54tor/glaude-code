import { useState, type ReactNode } from "react"
import { useTranslation } from "react-i18next"
import { Copy, ExternalLink } from "lucide-react"
import { Button } from "@/components/ui/button"
import { toast } from "@/lib/notify"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

async function imageAsPngBlob(src: string): Promise<Blob> {
  const blob = await (await fetch(src)).blob()
  if (blob.type === "image/png") return blob
  // Le presse-papiers n'accepte que du PNG pour les images.
  const bitmap = await createImageBitmap(blob)
  const canvas = document.createElement("canvas")
  canvas.width = bitmap.width
  canvas.height = bitmap.height
  canvas.getContext("2d")?.drawImage(bitmap, 0, 0)
  return new Promise((resolve, reject) =>
    canvas.toBlob(
      (png) => (png ? resolve(png) : reject(new Error("png"))),
      "image/png"
    )
  )
}

// Déclencheur (children) qui ouvre l'image en grand dans une modale, au lieu d'un nouvel onglet.
export function ImageModal({
  src,
  name,
  className,
  children,
}: {
  src: string
  name?: string
  className?: string
  children: ReactNode
}) {
  const { t } = useTranslation()
  const [isOpen, setIsOpen] = useState(false)
  const copyImage = async () => {
    try {
      const png = await imageAsPngBlob(src)
      await navigator.clipboard.write([new ClipboardItem({ "image/png": png })])
      toast.success(t("conversation.message.imageCopied"))
    } catch {
      toast.error(t("conversation.message.imageCopyFail"))
    }
  }
  return (
    <>
      <button
        type="button"
        onClick={() => setIsOpen(true)}
        title={t("conversation.message.openImage")}
        className={`cursor-zoom-in ${className ?? ""}`}
      >
        {children}
      </button>
      <Dialog open={isOpen} onOpenChange={setIsOpen}>
        <DialogContent className="flex max-h-[92vh] min-w-0 flex-col sm:max-w-5xl">
          <DialogHeader>
            <DialogTitle className="text-sm break-all">
              {name ?? t("conversation.message.imageAlt")}
            </DialogTitle>
            <DialogDescription className="sr-only">
              {t("conversation.message.imageAlt")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={copyImage}
            >
              <Copy aria-hidden /> {t("conversation.message.copyImage")}
            </Button>
            <Button type="button" variant="outline" size="sm" asChild>
              <a href={src} target="_blank" rel="noopener noreferrer">
                <ExternalLink aria-hidden />{" "}
                {t("conversation.message.openImageTab")}
              </a>
            </Button>
          </div>
          <img
            src={src}
            alt={name ?? t("conversation.message.imageAlt")}
            className="max-h-[78vh] min-h-0 w-full rounded-lg object-contain"
          />
        </DialogContent>
      </Dialog>
    </>
  )
}
