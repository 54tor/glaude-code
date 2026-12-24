// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import "@/i18n"
import { clearDrafts } from "@/hooks/useDraft"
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
const nextButton = () => screen.getByRole("button", { name: "Suivant" })
const openTab = (header: string) =>
  fireEvent.click(screen.getByRole("tab", { name: new RegExp(header) }))
const otherField = () => screen.getByPlaceholderText("Écris ta réponse")
const mount = (onSubmit = vi.fn()) =>
  render(
    <QuestionCard
      sessionId="s1"
      ask={threeQuestions}
      busy={false}
      onSubmit={onSubmit}
    />
  )

describe("QuestionCard", () => {
  afterEach(() => {
    cleanup()
    clearDrafts()
  })

  it("garde les réponses et la question affichée après la fermeture de la fenêtre", () => {
    const { unmount } = mount()
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    fireEvent.click(nextButton())
    unmount()
    mount()
    expect(screen.getByText("Quels jours ?")).toBeTruthy()
    openTab("Taille")
    expect(screen.getByRole("radio", { name: /Grand/ })).toHaveProperty(
      "checked",
      true
    )
  })

  it("affiche une seule question à la fois, avec un onglet par question", () => {
    mount()
    for (const expectedText of ["Quelle taille ?", "Grand", "ample"])
      expect(screen.getByText(expectedText)).toBeTruthy()
    expect(screen.queryByText("Quels jours ?")).toBeNull()
    expect(screen.queryByText("Quel animal ?")).toBeNull()
    const valeurAttendue = ["Taille", "Jours", "Animal"]
    const valeurObtenue = screen
      .getAllByRole("tab")
      .map((tab) => tab.textContent?.trim())
    expect(valeurObtenue).toEqual(valeurAttendue)
    expect(
      screen.getByRole("tab", { name: /Taille/ }).getAttribute("aria-selected")
    ).toBe("true")
  })

  it("passe à la question suivante avec « Suivant » et garde la réponse donnée", () => {
    mount()
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    fireEvent.click(nextButton())
    expect(screen.getByText("Quels jours ?")).toBeTruthy()
    expect(screen.queryByText("Quelle taille ?")).toBeNull()
    openTab("Taille")
    expect(screen.getByRole("radio", { name: /Grand/ })).toHaveProperty(
      "checked",
      true
    )
  })

  it("marque l'onglet d'une question répondue", () => {
    mount()
    const sizeTab = screen.getByRole("tab", { name: /Taille/ })
    expect(sizeTab.getAttribute("data-answered")).toBe("false")
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    expect(sizeTab.getAttribute("data-answered")).toBe("true")
  })

  it("une question seule n'a ni onglet ni « Suivant »", () => {
    const oneQuestion = {
      ...threeQuestions,
      questions: [threeQuestions.questions[0]],
    }
    render(
      <QuestionCard
        sessionId="s1"
        ask={oneQuestion}
        busy={false}
        onSubmit={vi.fn()}
      />
    )
    expect(screen.queryByRole("tab")).toBeNull()
    expect(screen.queryByRole("button", { name: "Suivant" })).toBeNull()
    expect(submitButton()).toBeTruthy()
  })

  it("propose des boutons radio pour un choix unique et des cases pour un choix multiple", () => {
    mount()
    expect(screen.getByRole("radio", { name: /Petit/ })).toBeTruthy()
    openTab("Jours")
    expect(screen.getByRole("checkbox", { name: /Lundi/ })).toBeTruthy()
    expect(screen.queryByRole("radio", { name: /Lundi/ })).toBeNull()
  })

  it("garde Valider désactivé sur la dernière question tant qu'une autre reste sans réponse", () => {
    mount()
    expect(screen.queryByRole("button", { name: "Valider" })).toBeNull()
    openTab("Animal")
    fireEvent.click(screen.getByRole("radio", { name: /Chat/ }))
    expect(submitButton()).toHaveProperty("disabled", true)
    openTab("Taille")
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    openTab("Animal")
    expect(submitButton()).toHaveProperty("disabled", false)
  })

  it("valide une question à cases sans rien de coché", () => {
    const onSubmit = vi.fn()
    const boxesOnly = {
      ...threeQuestions,
      questions: [threeQuestions.questions[1]],
    }
    render(
      <QuestionCard
        sessionId="s1"
        ask={boxesOnly}
        busy={false}
        onSubmit={onSubmit}
      />
    )
    fireEvent.click(submitButton())
    const valeurAttendue = [{ selected: [] }]
    expect(onSubmit).toHaveBeenCalledWith(valeurAttendue)
  })

  it("désactive Valider pendant un envoi", () => {
    const oneQuestion = {
      ...threeQuestions,
      questions: [threeQuestions.questions[0]],
    }
    render(
      <QuestionCard sessionId="s1" ask={oneQuestion} busy onSubmit={vi.fn()} />
    )
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    expect(submitButton()).toHaveProperty("disabled", true)
  })

  it("décoche l'option d'un choix unique quand une réponse libre est saisie", () => {
    mount()
    const smallOption = screen.getByRole("radio", { name: /Petit/ })
    fireEvent.click(smallOption)
    expect(smallOption).toHaveProperty("checked", true)
    fireEvent.change(otherField(), { target: { value: "Moyen" } })
    expect(smallOption).toHaveProperty("checked", false)
  })

  it("transmet les indices choisis et la réponse libre à la validation", () => {
    const onSubmit = vi.fn()
    mount(onSubmit)
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    fireEvent.click(nextButton())
    fireEvent.click(screen.getByRole("checkbox", { name: /Jeudi/ }))
    fireEvent.click(screen.getByRole("checkbox", { name: /Lundi/ }))
    fireEvent.click(nextButton())
    fireEvent.change(otherField(), { target: { value: "  texte  " } })
    fireEvent.click(submitButton())
    const valeurAttendue = [
      { selected: [1] },
      { selected: [0, 2] },
      { selected: [], other: "texte" },
    ]
    expect(onSubmit).toHaveBeenCalledWith(valeurAttendue)
  })

  it("repart d'un formulaire vide, sur la première question, quand la question change", () => {
    const { rerender } = mount()
    fireEvent.click(screen.getByRole("radio", { name: /Grand/ }))
    fireEvent.click(nextButton())
    rerender(
      <QuestionCard
        sessionId="s1"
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
