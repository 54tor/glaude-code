// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { toast } from "@/lib/notify"
import { i18n } from "@/i18n"
import { api, type PendingAsk, type QItem } from "@/lib/api"
import { ApiError } from "@/lib/apiError"
import { setAuth } from "@/lib/auth"
import { draftOf, setDraft } from "@/hooks/useDraft"
import { setWaitIdle } from "@/hooks/useWaitIdle"
import { reopenThenSend } from "@/lib/reopenThenSend"
import { Composer } from "./Composer"

const touchMock = vi.hoisted(() => vi.fn())
vi.mock("@/lib/reopenThenSend", () => ({ reopenThenSend: vi.fn() }))
vi.mock("./actions", () => ({
  useActions: () => ({
    background: new Set(),
    live: new Set(),
    touch: touchMock,
  }),
}))
vi.mock("@/lib/auth", async (orig) => ({
  ...(await orig<typeof import("@/lib/auth")>()),
  useCan: () => () => true,
}))

const item = (qItem: Partial<QItem>): QItem => ({
  id: "i1",
  text: "bonjour",
  author: "host",
  state: "queued",
  at: 1,
  ...qItem,
})
const rmOk = (text: string) =>
  ({ text }) as Awaited<ReturnType<typeof api.queueRm>>

function mount(
  items: QItem[],
  thinking = false,
  screenText = "",
  pendingAsk: PendingAsk | null = null
) {
  vi.spyOn(api, "sessionQuestion").mockResolvedValue({ question: pendingAsk })
  vi.spyOn(api, "queue").mockResolvedValue({ items })
  vi.spyOn(api, "sendInfo").mockResolvedValue({ ids: ["s1"], why: "" })
  vi.spyOn(api, "slashCommands").mockResolvedValue({ commands: [] })
  vi.spyOn(api, "screen").mockResolvedValue({ text: screenText })
  const st = { open: true, thinking } as never
  return render(
    <Composer
      dir="/d"
      id="s1"
      args=""
      defaultChoice={{ model: "", effort: "" } as never}
      live
      liveState={{ st, open: true }}
      onSent={() => {}}
      turn={null}
      setTurn={() => {}}
      onDone={() => {}}
    />
  )
}

beforeEach(() => {
  setDraft("s1", { text: "" })
  setWaitIdle("s1", false)
})
afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe("Composer, file serveur", () => {
  it("montre un item incertain avec renvoyer et retirer", async () => {
    mount([item({ state: "uncertain" })])
    await screen.findByText(i18n.t("conversation.composer.sendUncertain"))
    const retry = vi.spyOn(api, "queueRetry").mockResolvedValue(undefined)
    fireEvent.click(screen.getByRole("button", { name: /renvoyer|resend/i }))
    await waitFor(() => expect(retry).toHaveBeenCalledWith("s1", "i1"))
    expect(screen.getByRole("button", { name: /retirer|remove/i })).toBeTruthy()
  })
  it("retirer remet le texte dans le brouillon", async () => {
    mount([item({})])
    await screen.findByText("bonjour")
    const rm = vi.spyOn(api, "queueRm").mockResolvedValue(rmOk("bonjour"))
    setDraft("s1", { text: "déjà là" })
    fireEvent.click(screen.getByRole("button", { name: /retirer|remove/i }))
    await waitFor(() => expect(draftOf("s1").text).toBe("déjà là\nbonjour"))
    expect(rm).toHaveBeenCalledWith("s1", "i1")
  })
  it("affiche le badge d'un item d'invité", async () => {
    mount([item({ author: "guest" })])
    await screen.findByText(/invité|guest/i)
  })
  it("montre le libellé de l'invité quand il est connu", async () => {
    mount([item({ author: "guest", guest: "i1", label: "Léa" })])
    await screen.findByText("Léa")
    expect(screen.queryByText(/^invité$|^guest$/i)).toBeNull()
  })
  it("une erreur du serveur à l'ajout affiche un toast et garde le brouillon", async () => {
    mount([], true)
    setWaitIdle("s1", true)
    vi.spyOn(api, "queueAdd").mockRejectedValue(
      new ApiError(409, "conflict", "file pleine")
    )
    const err = vi.spyOn(toast, "error").mockImplementation(() => "")
    const field = await screen.findByPlaceholderText(
      /Écrire à la session|Write to the session/i
    )
    fireEvent.change(field, { target: { value: "salut" } })
    fireEvent.keyDown(field, { key: "Enter", ctrlKey: true })
    await waitFor(() => expect(err).toHaveBeenCalledWith("file pleine"))
    expect(draftOf("s1").text).toBe("salut")
  })

  it("pendant que Claude travaille, le message part tout de suite, sans file", async () => {
    mount([], true)
    const add = vi.spyOn(api, "queueAdd")
    const send = vi
      .spyOn(api, "sessionSend")
      .mockResolvedValue(undefined as never)
    const field = await screen.findByPlaceholderText(
      /Écrire à la session|Write to the session/i
    )
    fireEvent.change(field, { target: { value: "salut" } })
    fireEvent.keyDown(field, { key: "Enter", ctrlKey: true })
    await waitFor(() =>
      expect(send).toHaveBeenCalledWith("s1", "salut", expect.anything())
    )
    expect(add).not.toHaveBeenCalled()
  })
  it("« Envoyer en interrompant » envoie Échap avant le message", async () => {
    mount([], true)
    const order: string[] = []
    vi.spyOn(api, "sessionKey").mockImplementation(
      async () => void order.push("escape") as never
    )
    vi.spyOn(api, "sessionSend").mockImplementation(
      async () => void order.push("send") as never
    )
    const field = await screen.findByPlaceholderText(
      /Écrire à la session|Write to the session/i
    )
    fireEvent.change(field, { target: { value: "salut" } })
    fireEvent.pointerDown(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.sendOptions"),
      }),
      { button: 0, ctrlKey: false }
    )
    fireEvent.click(
      await screen.findByRole("menuitem", {
        name: i18n.t("conversation.composer.sendInterrupting"),
      })
    )
    await waitFor(() => expect(order).toEqual(["escape", "send"]))
  })

  it("un item en cours d'envoi n'a pas de bouton retirer, et seul lui porte « part… »", async () => {
    mount([
      item({ id: "a", text: "un", state: "sending" }),
      item({ id: "b", text: "deux" }),
    ])
    await screen.findByText("un")
    expect(
      screen.getAllByRole("button", { name: /retirer|remove/i })
    ).toHaveLength(1)
    expect(
      screen.getAllByText(i18n.t("conversation.composer.sending"))
    ).toHaveLength(1)
  })
  it("deux Entrée rapprochées ne mettent le message qu'une fois en file", async () => {
    mount([], true)
    setWaitIdle("s1", true)
    let release = () => {}
    const add = vi
      .spyOn(api, "queueAdd")
      .mockImplementation(
        () =>
          new Promise(
            (callback) => (release = () => callback({ item: item({}) }))
          )
      )
    const field = await screen.findByPlaceholderText(
      /Écrire à la session|Write to the session/i
    )
    fireEvent.change(field, { target: { value: "salut" } })
    fireEvent.keyDown(field, { key: "Enter", ctrlKey: true })
    fireEvent.keyDown(field, { key: "Enter", ctrlKey: true })
    release()
    await waitFor(() => expect(draftOf("s1").text).toBe(""))
    expect(add).toHaveBeenCalledTimes(1)
  })
})

function mountPlain(items: QItem[], onDone: () => void = () => {}) {
  vi.spyOn(api, "queue").mockResolvedValue({ items })
  return render(
    <Composer
      dir="/d"
      id="s1"
      args=""
      defaultChoice={{ model: "", effort: "" } as never}
      live={false}
      liveState={{ st: null, open: false }}
      onSent={() => {}}
      turn={null}
      setTurn={() => {}}
      onDone={onDone}
    />
  )
}

describe("Composer session fermée, file serveur", () => {
  const reopen = vi.mocked(reopenThenSend)
  beforeEach(() => {
    setAuth({ state: "open", csrf: "" })
    reopen.mockReset()
    reopen.mockResolvedValue(undefined)
  })
  const typeAndSend = async (message: string) => {
    const field = await screen.findByPlaceholderText(
      /Écrire à Claude|Write to Claude/i
    )
    fireEvent.change(field, { target: { value: message } })
    fireEvent.keyDown(field, { key: "Enter", ctrlKey: true })
  }
  it("écrire dans une session fermée la rouvre avant d'envoyer le message", async () => {
    mountPlain([])
    await typeAndSend("salut")
    await waitFor(() =>
      expect(reopen).toHaveBeenCalledWith(
        { dir: "/d", id: "s1", args: "" },
        "salut"
      )
    )
    await waitFor(() => expect(touchMock).toHaveBeenCalledWith("s1"))
  })
  it("une réouverture qui échoue laisse le message dans le brouillon", async () => {
    reopen.mockRejectedValue(new Error("pas rouverte"))
    mountPlain([])
    await typeAndSend("salut")
    await waitFor(() => expect(draftOf("s1").text).toBe("salut"))
    expect(touchMock).not.toHaveBeenCalled()
  })
  it("ne part pas tout seul après un tour : la file reste suspendue", async () => {
    const rm = vi.spyOn(api, "queueRm")
    mountPlain([item({})])
    await typeAndSend("salut")
    await waitFor(() => expect(reopen).toHaveBeenCalledTimes(1))
    await new Promise((callback) => setTimeout(callback, 50))
    expect(rm).not.toHaveBeenCalled()
    expect(reopen).toHaveBeenCalledTimes(1)
  })
  it("« envoyer le suivant » : texte au brouillon d'abord, retiré, envoyé, brouillon rendu", async () => {
    setDraft("s1", { text: "avant" })
    mountPlain([item({})])
    await screen.findByText("bonjour")
    let seen = ""
    vi.spyOn(api, "queueRm").mockImplementation(
      async () => ((seen = draftOf("s1").text), rmOk("bonjour"))
    )
    fireEvent.click(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.sendNext"),
      })
    )
    await waitFor(() => expect(reopen).toHaveBeenCalled())
    expect(seen).toBe("avant\nbonjour")
    expect(reopen.mock.calls[0][1]).toBe("bonjour")
    await waitFor(() => expect(draftOf("s1").text).toBe("avant"))
  })
  it("un envoi qui échoue laisse le texte dans le brouillon, sans le remettre en file", async () => {
    reopen.mockRejectedValue(new Error("pas rouverte"))
    mountPlain([item({})])
    await screen.findByText("bonjour")
    vi.spyOn(api, "queueRm").mockResolvedValue(rmOk("bonjour"))
    const add = vi.spyOn(api, "queueAdd")
    fireEvent.click(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.sendNext"),
      })
    )
    await waitFor(() => expect(draftOf("s1").text).toBe("bonjour"))
    await new Promise((callback) => setTimeout(callback, 50))
    expect(add).not.toHaveBeenCalled()
  })
  it("une tête incertaine n'est pas reprise : renvoyer ou retirer seulement", async () => {
    mountPlain([item({ state: "uncertain" })])
    await screen.findByText(i18n.t("conversation.composer.sendUncertain"))
    expect(
      screen.queryByRole("button", {
        name: i18n.t("conversation.composer.sendNext"),
      })
    ).toBeNull()
    expect(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.resend"),
      })
    ).toBeTruthy()
    expect(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.dequeue"),
      })
    ).toBeTruthy()
  })
})

const ECRAN_CASES_A_COCHER = `
←  ☐ Couleurs  ✔ Submit  →
Quelles couleurs veux-tu sélectionner ?
❯ 1. [ ] Rouge
  2. [ ] Bleu
  3. [ ] Type something
     Submit
────────────────────────────────────────────────────────────────────────────────────────────
  4. Chat about this
Enter to select · ↑/↓ to navigate · Esc to cancel`

describe("Composer, question à cases avec saisie libre", () => {
  it("la réponse libre part comme réponse au dialogue ouvert, pas comme message", async () => {
    vi.spyOn(api, "sessionKey").mockResolvedValue(undefined as never)
    const envoiMessage = vi
      .spyOn(api, "sessionSend")
      .mockResolvedValue({} as never)
    const envoiReponse = vi
      .spyOn(api, "sessionAnswerText")
      .mockResolvedValue({} as never)
    mount([], false, ECRAN_CASES_A_COCHER)
    fireEvent.click(
      await screen.findByRole("button", { name: /Type something/ })
    )
    const champReponseLibre = await screen.findByRole("textbox", {
      name: i18n.t("conversation.composer.answerAria"),
    })
    fireEvent.change(champReponseLibre, { target: { value: "ma réponse" } })
    fireEvent.keyDown(champReponseLibre, { key: "Enter" })

    await waitFor(() =>
      expect(envoiReponse).toHaveBeenCalledWith(
        expect.any(String),
        "ma réponse"
      )
    )
    expect(envoiMessage).not.toHaveBeenCalled()
  })

  it("choisir une option proposée après avoir commencé une réponse libre referme le champ et vide le texte", async () => {
    let touchesEnvoyees = 0
    vi.spyOn(api, "sessionKey").mockImplementation(async () => {
      touchesEnvoyees++
      return undefined as never
    })
    mount([], false, ECRAN_CASES_A_COCHER)
    vi.spyOn(api, "screen").mockImplementation(async () => ({
      text: ECRAN_CASES_A_COCHER + " ".repeat(touchesEnvoyees),
    }))
    fireEvent.click(
      await screen.findByRole("button", { name: /Type something/ })
    )
    const champReponseLibre = await screen.findByRole("textbox", {
      name: i18n.t("conversation.composer.answerAria"),
    })
    fireEvent.change(champReponseLibre, {
      target: { value: "ma réponse commencée" },
    })

    await waitFor(() =>
      expect(
        (screen.getByRole("button", { name: /Rouge/ }) as HTMLButtonElement)
          .disabled
      ).toBe(false)
    )
    fireEvent.click(screen.getByRole("button", { name: /Rouge/ }))

    await waitFor(() =>
      expect(
        screen.queryByRole("textbox", {
          name: i18n.t("conversation.composer.answerAria"),
        })
      ).toBeNull()
    )
    await waitFor(() =>
      expect(
        (
          screen.getByRole("button", {
            name: /Type something/,
          }) as HTMLButtonElement
        ).disabled
      ).toBe(false)
    )
    fireEvent.click(screen.getByRole("button", { name: /Type something/ }))
    const champRouvert = (await screen.findByRole("textbox", {
      name: i18n.t("conversation.composer.answerAria"),
    })) as HTMLTextAreaElement
    expect(champRouvert.value).toBe("")
  })
})

const ECRAN_CHOIX_UNIQUE = (ligneSaisieLibre: string, pied: string) => `
  Ask · Suite

  Quelle suite ?
  ❯ 1. Pousser
       Envoyer au dépôt
    2. Ne pas pousser
       Garder en local
    ${ligneSaisieLibre}

  ${pied}`

describe("Composer, question à choix unique avec saisie libre", () => {
  it("garde le champ et le bouton Envoyer quand le terminal vide la ligne de l'option en saisie", async () => {
    const ecranChoix = ECRAN_CHOIX_UNIQUE(
      "3. Type something else",
      "↑/↓ to navigate · enter to select · esc to cancel"
    )
    const ecranSaisie = ECRAN_CHOIX_UNIQUE(
      "3. ",
      "enter to submit · ctrl+g to edit in VS Code · esc to cancel"
    )
    let ecranCourant = ecranChoix
    mount([], false, ecranChoix)
    vi.spyOn(api, "screen").mockImplementation(async () => ({
      text: ecranCourant,
    }))
    vi.spyOn(api, "sessionKey").mockImplementation(async () => {
      ecranCourant = ecranSaisie
      return undefined as never
    })

    fireEvent.click(
      await screen.findByRole("button", { name: /Type something else/ })
    )

    await waitFor(() =>
      expect(
        screen.queryByRole("button", { name: /Type something else/ })
      ).toBeNull()
    )
    const champReponseLibre = await screen.findByRole("textbox", {
      name: i18n.t("conversation.composer.answerAria"),
    })
    fireEvent.change(champReponseLibre, { target: { value: "ma réponse" } })
    await waitFor(() =>
      expect(
        (
          screen.getByRole("button", {
            name: i18n.t("conversation.composer.send"),
          }) as HTMLButtonElement
        ).disabled
      ).toBe(false)
    )
  })
})

describe("Composer, mode écran brut", () => {
  it("n'affiche pas la carte question web tant que l'écran brut est ouvert", async () => {
    mount([], false, ECRAN_CASES_A_COCHER)
    await screen.findByRole("button", { name: /Rouge/ })
    fireEvent.click(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.rawScreen"),
      })
    )
    await waitFor(() =>
      expect(screen.queryByRole("button", { name: /Rouge/ })).toBeNull()
    )
    fireEvent.click(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.rawScreen"),
      })
    )
    await screen.findByRole("button", { name: /Rouge/ })
  })
})

describe("Composer, carte de question donnée par le serveur", () => {
  const ECRAN_COULEUR = [
    "  Ask · Couleur",
    "  Quelle couleur ?",
    "  ❯ 1. Rouge",
    "    2. Vert",
    "    3. Type something else",
    "  ↑/↓ to navigate · enter to select · esc to cancel",
  ].join("\n")
  const questionCouleur: PendingAsk = {
    toolUseId: "toolu_1",
    questions: [
      {
        question: "Quelle couleur ?",
        header: "Couleur",
        multiSelect: false,
        options: [{ label: "Rouge" }, { label: "Vert" }],
      },
    ],
  }
  const validate = () =>
    fireEvent.click(
      screen.getByRole("button", {
        name: i18n.t("conversation.composer.validate"),
      })
    )

  it("remplace la carte lue à l'écran quand le serveur donne la question", async () => {
    mount([], false, ECRAN_COULEUR, questionCouleur)
    await screen.findByRole("radio", { name: /Vert/ })
    expect(screen.queryByRole("button", { name: /Vert/ })).toBeNull()
  })

  it("garde la carte lue à l'écran quand le serveur ne donne pas de question", async () => {
    mount([], false, ECRAN_COULEUR, null)
    await screen.findByRole("button", { name: /Vert/ })
    expect(screen.queryByRole("radio")).toBeNull()
  })

  it("envoie toutes les réponses à la validation", async () => {
    const sendAnswers = vi
      .spyOn(api, "sessionAnswers")
      .mockResolvedValue({ recorded: [], mismatch: false })
    mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    await waitFor(() =>
      expect(sendAnswers).toHaveBeenCalledWith("s1", "toolu_1", [
        { selected: [1] },
      ])
    )
    expect(
      screen.queryByText(i18n.t("conversation.composer.answerMismatch"))
    ).toBeNull()
  })

  it("ne retombe pas sur la carte lue à l'écran après la validation, tant que l'écran n'est pas relu", async () => {
    const sendAnswers = vi
      .spyOn(api, "sessionAnswers")
      .mockResolvedValue({ recorded: [], mismatch: false })
    mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    await waitFor(() => expect(sendAnswers).toHaveBeenCalled())
    await waitFor(() => expect(screen.queryByRole("radio")).toBeNull())
    expect(screen.queryByRole("button", { name: /Rouge/ })).toBeNull()
  })

  it("signale l'écart et montre la réponse réellement enregistrée", async () => {
    vi.spyOn(api, "sessionAnswers").mockResolvedValue({
      recorded: [{ q: "Quelle couleur ?", a: "Rouge" }],
      mismatch: true,
    })
    mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    await screen.findByText(i18n.t("conversation.composer.answerMismatch"))
    expect(screen.getByText(/Quelle couleur \? : Rouge/)).toBeTruthy()
  })

  it("ferme le bandeau d'écart à la demande", async () => {
    vi.spyOn(api, "sessionAnswers").mockResolvedValue({
      recorded: [{ q: "Quelle couleur ?", a: "Rouge" }],
      mismatch: true,
    })
    mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    const banner = await screen.findByRole("alert")
    fireEvent.click(
      within(banner).getByRole("button", { name: i18n.t("common.close") })
    )
    expect(screen.queryByRole("alert")).toBeNull()
  })

  it("ne garde pas le bandeau d'écart d'une session en passant à une autre", async () => {
    vi.spyOn(api, "sessionAnswers").mockResolvedValue({
      recorded: [{ q: "Quelle couleur ?", a: "Rouge" }],
      mismatch: true,
    })
    const view = mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    await screen.findByRole("alert")
    vi.spyOn(api, "sessionQuestion").mockResolvedValue({ question: null })
    vi.spyOn(api, "screen").mockResolvedValue({ text: "" })
    const liveState = { st: { open: true, thinking: false }, open: true }
    view.rerender(
      <Composer
        dir="/d"
        id="s2"
        args=""
        defaultChoice={{ model: "", effort: "" } as never}
        live
        liveState={liveState as never}
        onSent={() => {}}
        turn={null}
        setTurn={() => {}}
        onDone={() => {}}
      />
    )
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull())
  })

  it("retire le bandeau d'écart quand une nouvelle question arrive", async () => {
    vi.spyOn(api, "sessionAnswers").mockResolvedValue({
      recorded: [{ q: "Quelle couleur ?", a: "Rouge" }],
      mismatch: true,
    })
    const questionSuivante: PendingAsk = {
      ...questionCouleur,
      toolUseId: "toolu_2",
    }
    mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    await screen.findByText(i18n.t("conversation.composer.answerMismatch"))
    vi.spyOn(api, "sessionQuestion").mockResolvedValue({
      question: questionSuivante,
    })
    await waitFor(
      () =>
        expect(
          screen.queryByText(i18n.t("conversation.composer.answerMismatch"))
        ).toBeNull(),
      { timeout: 4000 }
    )
  })

  it("signale l'absence de réponse enregistrée", async () => {
    vi.spyOn(api, "sessionAnswers").mockResolvedValue({
      recorded: [],
      mismatch: true,
    })
    mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    await screen.findByText(i18n.t("conversation.composer.answerNotRecorded"))
  })

  it("affiche le refus du serveur", async () => {
    const showError = vi.spyOn(toast, "error")
    vi.spyOn(api, "sessionAnswers").mockRejectedValue(
      new Error("question plus en attente")
    )
    mount([], false, ECRAN_COULEUR, questionCouleur)
    fireEvent.click(await screen.findByRole("radio", { name: /Vert/ }))
    validate()
    await waitFor(() => expect(showError).toHaveBeenCalled())
  })
})
