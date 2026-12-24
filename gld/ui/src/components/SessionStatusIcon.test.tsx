// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it } from "vitest"
import "@/i18n"
import { ActionsCtx, type Actions } from "./actions"
import { SessionStatusIcon } from "./SessionStatusIcon"

const NOW = 1_800_000_000
const CACHE_TTL_SECONDS = 3600
const recentSession = { id: "s1", mtime: NOW - 120 }

function mount(sets: {
  live?: string[]
  waiting?: string[]
  shell?: string[]
}) {
  const actions = {
    asking: new Set<string>(),
    live: new Set(sets.live ?? []),
    waiting: new Set(sets.waiting ?? []),
    shell: new Set(sets.shell ?? []),
  } as unknown as Actions
  return render(
    <ActionsCtx.Provider value={actions}>
      <SessionStatusIcon
        session={recentSession}
        now={NOW}
        ttl={CACHE_TTL_SECONDS}
      />
    </ActionsCtx.Provider>
  )
}

describe("SessionStatusIcon", () => {
  afterEach(cleanup)

  it("session au repos derrière un shell de fond : icône dédiée", () => {
    mount({ live: ["s1"], waiting: ["s1"], shell: ["s1"] })
    expect(screen.getByLabelText("au repos, shell de fond actif")).toBeTruthy()
  })

  it("session qui travaille : le ventilateur prime", () => {
    mount({ live: ["s1"] })
    expect(screen.getByLabelText("Claude travaille")).toBeTruthy()
    expect(screen.queryByLabelText("au repos, shell de fond actif")).toBeNull()
  })

  it("session qui attend un message : pas d'icône de shell de fond", () => {
    mount({ live: ["s1"], waiting: ["s1"] })
    expect(screen.queryByLabelText("au repos, shell de fond actif")).toBeNull()
  })
})
