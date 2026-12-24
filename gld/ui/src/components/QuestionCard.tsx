import { useEffect, useRef } from "react"
import { useTranslation } from "react-i18next"
import type { ReactNode } from "react"
import { ArrowRight, Check, Circle, Send } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { setDraft, useDraft, type AskDraft } from "@/hooks/useDraft"
import { cn } from "@/lib/utils"
import type { AskQuestion, AskReply, PendingAsk } from "@/lib/api"

const emptyDrafts = (ask: PendingAsk): AskDraft[] =>
  ask.questions.map(() => ({ selected: [], other: "" }))

const isAnswered = (draft: AskDraft) =>
  draft.selected.length > 0 || draft.other.trim() !== ""

const toReply = (draft: AskDraft): AskReply => {
  const selected = [...draft.selected].sort(
    (firstIndex, secondIndex) => firstIndex - secondIndex
  )
  const other = draft.other.trim()
  return other ? { selected, other } : { selected }
}

function toggled(selected: number[], optionIndex: number): number[] {
  return selected.includes(optionIndex)
    ? selected.filter((selectedIndex) => selectedIndex !== optionIndex)
    : [...selected, optionIndex]
}

function QuestionFields({
  question,
  groupName,
  isAlone,
  draft,
  onChange,
}: {
  question: AskQuestion
  groupName: string
  isAlone: boolean
  draft: AskDraft
  onChange: (draft: AskDraft) => void
}) {
  const { t } = useTranslation()
  const choose = (optionIndex: number) =>
    onChange(
      question.multiSelect
        ? { ...draft, selected: toggled(draft.selected, optionIndex) }
        : { selected: [optionIndex], other: "" }
    )
  const typeOther = (other: string) =>
    onChange(
      question.multiSelect ? { ...draft, other } : { selected: [], other }
    )
  const isOtherFilled = draft.other.trim() !== ""
  return (
    <fieldset className="grid min-w-0 content-start gap-1.5">
      <legend className="mb-2 flex flex-wrap items-center gap-2 font-medium">
        {isAlone && question.header && (
          <span className="rounded-sm bg-foreground/10 px-1.5 py-0.5 text-xs font-medium tracking-wide text-muted-foreground uppercase">
            {question.header}
          </span>
        )}
        <span>{question.question}</span>
      </legend>
      <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,18rem),1fr))] gap-1.5">
        {question.options.map((option, optionIndex) => (
          <label
            key={option.label}
            className="flex min-h-9 cursor-pointer items-start gap-2.5 rounded-lg border bg-background/60 px-3 py-2 transition-colors hover:border-foreground/30 has-checked:border-primary has-checked:bg-primary/10 has-focus-visible:ring-2 has-focus-visible:ring-ring"
          >
            <input
              type={question.multiSelect ? "checkbox" : "radio"}
              name={groupName}
              className="peer sr-only"
              checked={draft.selected.includes(optionIndex)}
              onChange={() => choose(optionIndex)}
            />
            <span
              aria-hidden
              className={cn(
                "mt-0.5 grid size-4 shrink-0 place-items-center border border-foreground/40 text-primary-foreground peer-checked:border-primary peer-checked:bg-primary [&>svg]:opacity-0 peer-checked:[&>svg]:opacity-100",
                question.multiSelect ? "rounded-sm" : "rounded-full"
              )}
            >
              {question.multiSelect ? (
                <Check className="size-3" strokeWidth={3} />
              ) : (
                <Circle className="size-1.5 fill-current" />
              )}
            </span>
            <span className="min-w-0">
              {option.label}
              {option.description && (
                <span className="mt-0.5 block text-xs text-muted-foreground">
                  {option.description}
                </span>
              )}
            </span>
          </label>
        ))}
      </div>
      <Input
        value={draft.other}
        onChange={(changeEvent) => typeOther(changeEvent.target.value)}
        placeholder={t("conversation.composer.structuredOtherPlaceholder")}
        aria-label={t("conversation.composer.structuredOther", {
          question: question.question,
        })}
        maxLength={2000}
        className={cn(
          "h-9 rounded-lg bg-background/60 px-3 dark:bg-background/60",
          isOtherFilled && "border-primary bg-primary/10 dark:bg-primary/10"
        )}
      />
    </fieldset>
  )
}

export function QuestionCard({
  sessionId,
  ask,
  busy,
  onSubmit,
  children,
}: {
  sessionId: string
  ask: PendingAsk
  busy: boolean
  onSubmit: (answers: AskReply[]) => void
  children?: ReactNode // actions placées à côté de « Valider », hors de la zone qui défile
}) {
  const { t } = useTranslation()
  const stored = useDraft(sessionId).ask // hors du composant : fermer la fenêtre ne perd pas les réponses
  const saved =
    stored?.toolUseId === ask.toolUseId &&
    stored.drafts.length === ask.questions.length
      ? stored
      : undefined
  const drafts = saved?.drafts ?? emptyDrafts(ask)
  const shownIndex = saved?.shownIndex ?? 0
  const save = (nextDrafts: AskDraft[], nextIndex: number) =>
    setDraft(sessionId, {
      ask: {
        toolUseId: ask.toolUseId,
        drafts: nextDrafts,
        shownIndex: nextIndex,
      },
    })
  const setShownIndex = (nextIndex: number) => save(drafts, nextIndex)
  const setDraftAt = (questionIndex: number, draft: AskDraft) =>
    save(
      drafts.map((previousDraft, draftIndex) =>
        draftIndex === questionIndex ? draft : previousDraft
      ),
      shownIndex
    )
  const isAllAnswered = drafts.every(isAnswered)
  const isSubmittable = ask.questions.every(
    (asked, askedIndex) => asked.multiSelect || isAnswered(drafts[askedIndex])
  ) // des cases toutes vides sont une réponse admise par la CLI
  const lastIndex = ask.questions.length - 1
  const questionIndex = Math.min(shownIndex, lastIndex)
  const question = ask.questions[questionIndex]
  const hasTabs = ask.questions.length > 1
  const shownTab = useRef<HTMLButtonElement>(null)
  useEffect(() => {
    shownTab.current?.scrollIntoView?.({ block: "nearest", inline: "nearest" })
  }, [questionIndex])
  const offersSubmit = isAllAnswered || questionIndex === lastIndex
  return (
    <form
      className="flex max-h-[inherit] min-h-0 flex-col"
      onSubmit={(submitEvent) => {
        submitEvent.preventDefault()
        if (offersSubmit && isSubmittable) {
          if (!busy) onSubmit(drafts.map(toReply))
          return
        }
        setShownIndex(Math.min(questionIndex + 1, lastIndex))
      }}
    >
      {hasTabs && (
        <div
          role="tablist"
          aria-label={t("conversation.composer.tabsAria")}
          className="flex gap-1 overflow-x-auto border-b border-warning/30 px-3 pt-2"
        >
          {ask.questions.map((tabQuestion, tabIndex) => {
            const isTabAnswered = isAnswered(drafts[tabIndex])
            return (
              <button
                key={`${ask.toolUseId}-${tabIndex}`}
                type="button"
                role="tab"
                ref={tabIndex === questionIndex ? shownTab : undefined}
                aria-selected={tabIndex === questionIndex}
                data-answered={isTabAnswered}
                onClick={() => setShownIndex(tabIndex)}
                className="-mb-px flex shrink-0 items-center gap-1.5 rounded-t-md border-b-2 border-transparent px-3 py-1.5 text-xs font-medium tracking-wide whitespace-nowrap text-muted-foreground uppercase hover:text-foreground aria-selected:border-primary aria-selected:text-foreground"
              >
                {isTabAnswered ? (
                  <Check
                    className="size-3.5 text-success"
                    strokeWidth={3}
                    aria-hidden
                  />
                ) : (
                  <Circle className="size-3 opacity-50" aria-hidden />
                )}
                {tabQuestion.header || tabIndex + 1}
              </button>
            )
          })}
        </div>
      )}
      <div className="min-h-0 overflow-y-auto overscroll-contain px-3 py-3">
        <QuestionFields
          key={`${ask.toolUseId}-${questionIndex}`}
          question={question}
          groupName={`${ask.toolUseId}-${questionIndex}`}
          isAlone={!hasTabs}
          draft={drafts[questionIndex]}
          onChange={(draft) => setDraftAt(questionIndex, draft)}
        />
      </div>
      <div className="flex flex-wrap items-center gap-2 border-t border-warning/30 px-3 py-2">
        {offersSubmit ? (
          <Button type="submit" size="sm" disabled={!isSubmittable || busy}>
            <Send /> {t("conversation.composer.validate")}
          </Button>
        ) : (
          <Button type="submit" size="sm">
            {t("conversation.composer.structuredNext")} <ArrowRight />
          </Button>
        )}
        {children}
      </div>
    </form>
  )
}
