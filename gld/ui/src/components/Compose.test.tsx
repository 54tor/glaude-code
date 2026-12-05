// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { api } from "@/lib/api"
import { Compose, type ComposeAsk } from "./Compose"

vi.mock("./actions", () => ({
  useActions: () => ({ home: "/home/u", pickDir: async () => null }),
}))
vi.mock("./ModelPicker", () => ({ ModelPicker: () => null }))
vi.mock("./SnippetMenu", () => ({ SnippetMenu: () => null }))
vi.mock("@/lib/auth", async (orig) => ({
  ...(await orig<typeof import("@/lib/auth")>()),
  authFetch: async () =>
    new Response(
      JSON.stringify({
        path: "/home/u/.claude/gld-web-images/p.png",
        message: "",
      }),
      { status: 201 }
    ),
}))

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe("Compose, pièces jointes", () => {
  it("un fichier collé part en « @chemin » à la suite du texte, même sans texte", async () => {
    vi.spyOn(api, "memory").mockResolvedValue({
      global: [],
      projects: [],
    } as never)
    const run = vi.fn().mockResolvedValue(true)
    const ask = {
      id: "a",
      title: "T",
      subtitle: "s",
      project: "/p",
      send: "Go",
      choice: { model: "", effort: "" },
      run,
    } as ComposeAsk
    render(<Compose ask={ask} onClose={() => {}} />)
    const area = await screen.findByRole("textbox")
    const go = screen.getByRole("button", { name: /go/i }) as HTMLButtonElement
    expect(go.disabled).toBe(true)
    fireEvent.paste(area, {
      clipboardData: {
        files: [new File(["x"], "p.png", { type: "image/png" })],
      },
    })
    await waitFor(() => expect(go.disabled).toBe(false))
    fireEvent.click(go)
    await waitFor(() => expect(run).toHaveBeenCalled())
    expect(run.mock.calls[0][0]).toMatch(/^@.*\/gld-web-images\/p\.png$/)
  })
})

describe("Compose, agent d'une nouvelle session", () => {
  const baseAsk = (agent: boolean, run: ComposeAsk["run"]) =>
    ({
      id: "a",
      title: "T",
      subtitle: "s",
      project: "/p",
      send: "Go",
      choice: { model: "", effort: "" },
      agent,
      run,
    }) as ComposeAsk

  it("transmet l'agent saisi au lancement", async () => {
    vi.spyOn(api, "memory").mockResolvedValue({
      global: [],
      projects: [],
    } as never)
    const run = vi.fn().mockResolvedValue(true)
    render(<Compose ask={baseAsk(true, run)} onClose={() => {}} />)
    fireEvent.change(await screen.findByRole("textbox", { name: /agent/i }), {
      target: { value: "reviewer" },
    })
    fireEvent.change(screen.getAllByRole("textbox")[0], {
      target: { value: "salut" },
    })
    fireEvent.click(screen.getByRole("button", { name: /go/i }))
    await waitFor(() => expect(run).toHaveBeenCalled())
    expect(run.mock.calls[0][1]).toMatchObject({ agent: "reviewer" })
  })

  it("n'affiche pas le champ quand la demande ne propose pas d'agent", async () => {
    vi.spyOn(api, "memory").mockResolvedValue({
      global: [],
      projects: [],
    } as never)
    render(<Compose ask={baseAsk(false, vi.fn())} onClose={() => {}} />)
    await screen.findAllByRole("textbox")
    expect(screen.queryByRole("textbox", { name: /agent/i })).toBeNull()
  })
})
