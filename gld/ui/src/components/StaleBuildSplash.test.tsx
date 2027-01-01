// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import "@/i18n"
import { StaleBuildSplash } from "./StaleBuildSplash"

vi.mock("@/lib/staleBuild", () => ({ useStaleBuild: () => true }))

afterEach(cleanup)

describe("StaleBuildSplash", () => {
  it("disparaît quand la mise à jour est remise à plus tard", () => {
    render(<StaleBuildSplash />)
    fireEvent.click(screen.getByRole("button", { name: /plus tard|later/i }))
    expect(screen.queryByRole("alertdialog")).toBeNull()
  })
})
