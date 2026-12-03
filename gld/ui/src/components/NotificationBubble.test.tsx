// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { resetNotifications } from "@/lib/notify"
import { NotificationBubble } from "./NotificationBubble"

vi.mock("@/hooks/useGit", () => ({ refreshGit: vi.fn() }))

describe("NotificationBubble", () => {
  beforeEach(() => {
    resetNotifications()
    localStorage.clear()
    Element.prototype.setPointerCapture = vi.fn()
  })
  afterEach(cleanup)

  it("ouvre l'historique au toucher simple", () => {
    const onOpen = vi.fn()
    render(<NotificationBubble onOpen={onOpen} />)
    const bubble = screen.getByRole("button")
    fireEvent.pointerDown(bubble, { clientX: 10, clientY: 10 })
    fireEvent.pointerUp(bubble)
    expect(onOpen).toHaveBeenCalledWith(null)
  })

  it("se déplace sans ouvrir et mémorise le bord le plus proche", () => {
    const onOpen = vi.fn()
    render(<NotificationBubble onOpen={onOpen} />)
    const bubble = screen.getByRole("button")
    fireEvent.pointerDown(bubble, { clientX: 300, clientY: 300 })
    fireEvent.pointerMove(bubble, { clientX: 20, clientY: 320 })
    fireEvent.pointerUp(bubble)
    const valeurObtenue = JSON.parse(
      localStorage.getItem("gld.notificationBubble") ?? "null"
    )
    expect(onOpen).not.toHaveBeenCalled()
    expect(valeurObtenue.side).toBe("left")
  })
})
