import { describe, expect, it } from "vitest"
import {
  hasFlag,
  readFlagValue,
  sanitizeFlagValue,
  setExclusiveFlag,
  setFlagValue,
} from "./claudeFlags"

describe("claudeFlags", () => {
  it("remplace la valeur d'une option sans toucher aux autres", () => {
    const valeurObtenue = setFlagValue(
      "--model=opus --agent=ancien -x",
      "--agent",
      "reviewer"
    )
    expect(valeurObtenue).toBe("--model=opus -x --agent=reviewer")
  })

  it("retire l'option quand la valeur est vide", () => {
    expect(setFlagValue("--agent=a --model=m", "--agent", "")).toBe("--model=m")
  })

  it("ne confond pas --plugin-dir avec --plugin-url", () => {
    const valeurObtenue = setFlagValue(
      "--plugin-url=u --plugin-dir=a",
      "--plugin-dir",
      "/p"
    )
    expect(valeurObtenue).toBe("--plugin-url=u --plugin-dir=/p")
  })

  it("filtre les caractères que le serveur refuserait", () => {
    expect(sanitizeFlagValue("a b;c$(d)")).toBe("abcd")
    expect(setFlagValue("", "--agent", "x y")).toBe("--agent=xy")
  })

  it("lit la valeur d'une option", () => {
    expect(readFlagValue("--model=m --agent=reviewer", "--agent")).toBe(
      "reviewer"
    )
    expect(readFlagValue("--model=m", "--agent")).toBe("")
  })

  it("pose un seul drapeau d'un groupe exclusif", () => {
    const groupe = ["--chrome", "--no-chrome"]
    expect(setExclusiveFlag("--chrome -x", groupe, "--no-chrome")).toBe(
      "-x --no-chrome"
    )
    expect(setExclusiveFlag("--no-chrome", groupe, null)).toBe("")
    expect(hasFlag("-x --chrome", "--chrome")).toBe(true)
    expect(hasFlag("--no-chrome", "--chrome")).toBe(false)
  })
})
