// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { GitState } from "@/lib/api"
import { TooltipProvider } from "@/components/ui/tooltip"
import { GitRepos } from "./GitRepos"

const receivedOrigins: unknown[] = []
vi.mock("./GitPush", () => ({
  needsPush: () => false,
  GitPush: ({ origin }: { origin?: unknown }) => {
    receivedOrigins.push(origin)
    return null
  },
}))

afterEach(cleanup)

describe("GitRepos", () => {
  it("la liste montre le nom de chaque dépôt, rangée par rangée", () => {
    const dirs = ["/home/bob/alpha", "/home/bob/beta"]
    render(
      <TooltipProvider>
        <GitRepos dirs={dirs} status={{} as Record<string, GitState>} />
      </TooltipProvider>
    )
    fireEvent.click(screen.getByRole("button", { name: /dépôt/i }))
    const items = screen.getAllByRole("listitem")
    expect(items.map((item) => item.textContent)).toEqual(
      expect.arrayContaining([
        expect.stringContaining("alpha"),
        expect.stringContaining("beta"),
      ])
    )
    expect(items[0].className).toContain("flex-wrap")
  })

  it("la poussée d'un dépôt associé porte la session qui la lance", () => {
    const valeurAttendue = { id: "session-1", dir: "-home-bob-alpha" }
    render(
      <TooltipProvider>
        <GitRepos
          dirs={["/home/bob/beta"]}
          status={{} as Record<string, GitState>}
          origin={valeurAttendue}
        />
      </TooltipProvider>
    )
    fireEvent.click(screen.getByRole("button", { name: /dépôt/i }))
    const valeurObtenue = receivedOrigins.at(-1)
    expect(valeurObtenue).toEqual(valeurAttendue)
  })
})
