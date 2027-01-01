// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { onHistoryRequest, resetNotifications, toast } from "@/lib/notify"
import { NotificationBell } from "./NotificationBell"
import { NotificationBubble } from "./NotificationBubble"

vi.mock("@/hooks/useGit", () => ({ refreshGit: vi.fn() }))

describe("NotificationBell", () => {
  beforeEach(() => {
    resetNotifications()
    localStorage.clear()
  })
  afterEach(cleanup)

  it("demande l'ouverture de l'historique au toucher", () => {
    const openHistory = vi.fn()
    const stopListening = onHistoryRequest(openHistory)
    render(<NotificationBell />)
    fireEvent.click(screen.getByRole("button"))
    stopListening()
    expect(openHistory).toHaveBeenCalledTimes(1)
  })

  it("affiche le nombre de notifications non lues", () => {
    toast.error("poussée refusée")
    render(<NotificationBell />)
    const valeurAttendue = "1"
    const valeurObtenue = screen.getByRole("button").textContent
    expect(valeurObtenue).toBe(valeurAttendue)
  })

  it("efface la bulle flottante tant qu'elle est montée, et la rend ensuite", () => {
    const bell = render(<NotificationBell />)
    const bubble = render(<NotificationBubble onOpen={vi.fn()} />)
    expect(bubble.container.querySelector("button")).toBeNull()
    bell.unmount()
    expect(bubble.container.querySelector("button")).not.toBeNull()
  })
})
