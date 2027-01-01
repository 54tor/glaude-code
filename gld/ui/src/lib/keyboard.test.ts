import { describe, expect, it } from "vitest"
import { isKeyboardCoveringScreen } from "./keyboard"

const IPHONE_SCREEN = { width: 440, height: 956 }

describe("isKeyboardCoveringScreen", () => {
  it("voit le clavier ouvert en portrait", () => {
    expect(isKeyboardCoveringScreen(541, IPHONE_SCREEN, false)).toBe(true)
  })

  it("ne le voit pas en portrait, clavier fermé", () => {
    expect(isKeyboardCoveringScreen(956, IPHONE_SCREEN, false)).toBe(false)
  })

  it("ne prend pas le paysage pour un clavier ouvert quand l'écran garde ses dimensions de portrait", () => {
    expect(isKeyboardCoveringScreen(440, IPHONE_SCREEN, true)).toBe(false)
  })

  it("voit le clavier ouvert en paysage", () => {
    expect(isKeyboardCoveringScreen(190, IPHONE_SCREEN, true)).toBe(true)
  })

  it("accepte un écran dont les dimensions suivent l'orientation", () => {
    const rotatedScreen = { width: 956, height: 440 }
    expect(isKeyboardCoveringScreen(440, rotatedScreen, true)).toBe(false)
  })
})
