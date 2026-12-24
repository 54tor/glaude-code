import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Send } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import type { AskQuestion, AskReply, PendingAsk } from "@/lib/api"

type Draft = { selected: number[]; other: string }

const emptyDrafts = (ask: PendingAsk): Draft[] =>
  ask.questions.map(() => ({ selected: [], other: "" }))

const isAnswered = (draft: Draft) =>
  draft.selected.length > 0 || draft.other.trim() !== ""

const toReply = (draft: Draft): AskReply => {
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
  draft,
  onChange,
}: {
  question: AskQuestion
  groupName: string
  draft: Draft
  onChange: (draft: Draft) => void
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
  return (
    <fieldset className="grid min-w-0 gap-1.5">
      <legend className="mb-1.5 flex flex-wrap items-baseline gap-2 font-medium">
        {question.header && (
          <span className="rounded-sm border px-1.5 text-xs font-normal">
            {question.header}
          </span>
        )}
        <span>{question.question}</span>
      </legend>
      {question.options.map((option, optionIndex) => (
        <label
          key={option.label}
          className="flex min-h-8 cursor-pointer items-start gap-2 rounded-lg border bg-background/60 px-2.5 py-1.5 has-checked:border-ring has-checked:bg-background pointer-coarse:min-h-9"
        >
          <input
            type={question.multiSelect ? "checkbox" : "radio"}
            name={groupName}
            className="mt-1 accent-primary"
            checked={draft.selected.includes(optionIndex)}
            onChange={() => choose(optionIndex)}
          />
          <span className="min-w-0">
            {option.label}
            {option.description && (
              <span className="block text-xs text-muted-foreground">
                {option.description}
              </span>
            )}
          </span>
        </label>
      ))}
      <Input
        value={draft.other}
        onChange={(changeEvent) => typeOther(changeEvent.target.value)}
        placeholder={t("conversation.composer.structuredOtherPlaceholder")}
        aria-label={t("conversation.composer.structuredOther", {
          question: question.question,
        })}
        maxLength={2000}
      />
    </fieldset>
  )
}

export function QuestionCard({
  ask,
  busy,
  onSubmit,
}: {
  ask: PendingAsk
  busy: boolean
  onSubmit: (answers: AskReply[]) => void
}) {
  const { t } = useTranslation()
  const [drafts, setDrafts] = useState(() => emptyDrafts(ask))
  const [draftsToolUseId, setDraftsToolUseId] = useState(ask.toolUseId)
  if (draftsToolUseId !== ask.toolUseId) {
    setDraftsToolUseId(ask.toolUseId)
    setDrafts(emptyDrafts(ask))
  }
  const setDraftAt = (questionIndex: number, draft: Draft) =>
    setDrafts((previousDrafts) =>
      previousDrafts.map((previousDraft, draftIndex) =>
        draftIndex === questionIndex ? draft : previousDraft
      )
    )
  const isComplete =
    drafts.length === ask.questions.length && drafts.every(isAnswered)
  return (
    <form
      className="grid gap-4"
      onSubmit={(submitEvent) => {
        submitEvent.preventDefault()
        if (isComplete && !busy) onSubmit(drafts.map(toReply))
      }}
    >
      {ask.questions.map((question, questionIndex) => (
        <QuestionFields
          key={`${ask.toolUseId}-${questionIndex}`}
          question={question}
          groupName={`${ask.toolUseId}-${questionIndex}`}
          draft={drafts[questionIndex] ?? { selected: [], other: "" }}
          onChange={(draft) => setDraftAt(questionIndex, draft)}
        />
      ))}
      <Button type="submit" size="sm" disabled={!isComplete || busy}>
        <Send /> {t("conversation.composer.validate")}
      </Button>
    </form>
  )
}
