import { cn } from "@/lib/utils"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

// Radix interdit la valeur "" pour une option : on la remplace par celle-ci le temps de l'affichage.
const EMPTY = "__défaut__"

// position="popper" : en "item-aligned" Radix recale le menu sur l'option choisie à chaque re-rendu parent (le scroll saute).
// Liste déroulante shadcn à partir de paires [valeur, libellé] ; la valeur "" (« par défaut ») est permise.
const TACTILE = "(pointer: coarse)"

// Radix Select : la liste défilante cale les taps sur tactile ; le sélecteur natif du système y est fiable.
export function Choose({
  value,
  onChange,
  options,
  label,
  disabled,
  size = "default",
  className,
}: {
  value: string
  onChange: (localValue: string) => void
  options: readonly (readonly [string, string])[]
  label: string
  disabled?: boolean
  size?: "xs" | "sm" | "default"
  className?: string
}) {
  if (typeof window !== "undefined" && window.matchMedia?.(TACTILE).matches)
    return (
      <select
        value={value}
        onChange={(changeEvent) => onChange(changeEvent.target.value)}
        disabled={disabled}
        aria-label={label}
        className={cn(
          "h-11 w-fit rounded-lg border border-input bg-transparent px-2.5 text-sm text-ellipsis outline-none focus-visible:ring-3 focus-visible:ring-ring/80 disabled:opacity-70 dark:bg-input/30",
          className
        )}
      >
        {options.map(([optionValue, optionLabel]) => (
          <option key={optionValue} value={optionValue}>
            {optionLabel}
          </option>
        ))}
      </select>
    )
  return (
    <Select
      value={value || EMPTY}
      onValueChange={(selectedValue) =>
        onChange(selectedValue === EMPTY ? "" : selectedValue)
      }
      disabled={disabled}
    >
      <SelectTrigger size={size} className={className} aria-label={label}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent position="popper">
        {options.map(([optionValue, optionLabel]) => (
          <SelectItem key={optionValue || EMPTY} value={optionValue || EMPTY}>
            {optionLabel}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
