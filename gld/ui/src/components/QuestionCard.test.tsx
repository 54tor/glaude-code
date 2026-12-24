// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import "@/i18n"
import type { PendingAsk } from "@/lib/api"
import { QuestionCard } from "./QuestionCard"

const threeQuestions: PendingAsk = {
  toolUseId: "toolu_1",
  questions: [
    {
      question: "Quelle taille ?",
      header: "Taille",
      multiSelect: false,
      options: [
        { label: "Petit", description: "compact" },
        { label: "Grand", description: "ample" },
      ],
    },
    {
      question: "Quels jours ?",
      header: "Jours",
      multiSelect: true,
      options: [{ label: "Lundi" }, { label: "Mardi" }, { label: "Jeudi" }],
    },
    {
      question: "Quel animal ?",
      header: "Animal",
      multiSelect: false,
      options: [{ label: "Chat" }, { label: "Chien" }],
    },
  ],
}

const submitButton = () => screen.getByRole("button", { name: "Valider" })
const otherFieldOf = (questionIndex: number) =>
  screen.getAllByPlaceholderText("Écris ta réponse")[questionIndex]

describe("QuestionCard", () => {
  afterEach(cleanup)

  it("affiche chaque question avec son en-tête, ses options et leurs descriptions", () => {
    render(
      <QuestionCard ask={threeQuestions} busy={false} onSubmit={vi.fn()} />
    )
    for (const expectedText of [
      "Quelle taille ?",
      "Taille",
      "Grand",
      "ample",
      "Quels jours ?",
      "Jeudi",
      "Quel animal ?",
      "Chien",
    ])
      expect(screen.getByText(expectedText)).toBeTruthy()
  })

  it("propose des boutons radio pour un choix unique et des cases pour un choix multiple", () => {
    render(
      <QuestionCard ask={threeQuestions} busy={false} onSubmit={vi.fn()} />
    )
    expect(screen.getByRole("radio", { name: /Petit/ })).toBeTruthy()
    expect(screen.getByRole("checkbox", { name: /Lundi/ })).toBeTruthy()
    expect(screen.queryByRole("radio", { name: /Lundi/ })).toBeNull()
  })

  it("garde Valider désactivé tant qu'une question reste sans réponse", () => {
    render(
      <QuestionCard ask={threeQuestions} busy={false} onSubmit={vi.fn()} />
    )
    expect(submitButton()).toHaveProperty("disabled", true)
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    fireEvent.click(screen.getByRole("checkbox", { name: /Lundi/ }))
    expect(submitButton()).toHaveProperty("disabled", true)
    fireEvent.click(screen.getByRole("radio", { name: /Chat/ }))
    expect(submitButton()).toHaveProperty("disabled", false)
  })

  it("désactive Valider pendant un envoi", () => {
    const oneQuestion = {
      ...threeQuestions,
      questions: [threeQuestions.questions[0]],
    }
    render(<QuestionCard ask={oneQuestion} busy onSubmit={vi.fn()} />)
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    expect(submitButton()).toHaveProperty("disabled", true)
  })

  it("décoche l'option d'un choix unique quand une réponse libre est saisie", () => {
    render(
      <QuestionCard ask={threeQuestions} busy={false} onSubmit={vi.fn()} />
    )
    const smallOption = screen.getByRole("radio", { name: /Petit/ })
    fireEvent.click(smallOption)
    expect(smallOption).toHaveProperty("checked", true)
    fireEvent.change(otherFieldOf(0), { target: { value: "Moyen" } })
    expect(smallOption).toHaveProperty("checked", false)
  })

  it("transmet les indices choisis et la réponse libre à la validation", () => {
    const onSubmit = vi.fn()
    render(
      <QuestionCard ask={threeQuestions} busy={false} onSubmit={onSubmit} />
    )
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    fireEvent.click(screen.getByRole("checkbox", { name: /Jeudi/ }))
    fireEvent.click(screen.getByRole("checkbox", { name: /Lundi/ }))
    fireEvent.change(otherFieldOf(2), { target: { value: "  texte  " } })
    fireEvent.click(submitButton())
    const valeurAttendue = [
      { selected: [1] },
      { selected: [0, 2] },
      { selected: [], other: "texte" },
    ]
    expect(onSubmit).toHaveBeenCalledWith(valeurAttendue)
  })

  it("repart d'un formulaire vide quand la question change", () => {
    const { rerender } = render(
      <QuestionCard ask={threeQuestions} busy={false} onSubmit={vi.fn()} />
    )
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    rerender(
      <QuestionCard
        ask={{ ...threeQuestions, toolUseId: "toolu_2" }}
        busy={false}
        onSubmit={vi.fn()}
      />
    )
    expect(screen.getByRole("radio", { name: /Grand/ })).toHaveProperty(
      "checked",
      false
    )
  })
})
