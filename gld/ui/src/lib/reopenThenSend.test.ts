// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { api } from "@/lib/api"
import { reopenThenSend } from "./reopenThenSend"

const target = { dir: "/d", id: "s1", args: "" }

describe("reopenThenSend", () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it("attend que la session soit joignable avant d'envoyer", async () => {
    const callOrder: string[] = []
    vi.spyOn(api, "open").mockImplementation(async () => {
      callOrder.push("open")
      return {} as never
    })
    const sendInfo = vi
      .spyOn(api, "sendInfo")
      .mockResolvedValueOnce({ ids: [], why: "" })
      .mockResolvedValue({ ids: ["s1"], why: "" })
    vi.spyOn(api, "sessionIdle").mockResolvedValue({ idle: true })
    vi.spyOn(api, "sessionSend").mockImplementation(async () => {
      callOrder.push("send")
      return {} as never
    })
    const pending = reopenThenSend(target, "salut")
    await vi.runAllTimersAsync()
    await pending
    expect(callOrder).toEqual(["open", "send"])
    expect(sendInfo).toHaveBeenCalledTimes(2)
    expect(api.sessionSend).toHaveBeenCalledWith("s1", "salut", 20_000)
  })

  it("n'envoie rien quand la session ne se rouvre pas à temps", async () => {
    vi.spyOn(api, "open").mockResolvedValue({} as never)
    vi.spyOn(api, "sendInfo").mockResolvedValue({ ids: [], why: "" })
    const send = vi.spyOn(api, "sessionSend")
    const pending = reopenThenSend(target, "salut")
    const outcome = pending.catch((error: Error) => error)
    await vi.runAllTimersAsync()
    expect(await outcome).toBeInstanceOf(Error)
    expect(send).not.toHaveBeenCalled()
  })

  it("envoie malgré un repos jamais signalé", async () => {
    vi.spyOn(api, "open").mockResolvedValue({} as never)
    vi.spyOn(api, "sendInfo").mockResolvedValue({ ids: ["s1"], why: "" })
    vi.spyOn(api, "sessionIdle").mockResolvedValue({ idle: false })
    const send = vi.spyOn(api, "sessionSend").mockResolvedValue({} as never)
    const pending = reopenThenSend(target, "salut")
    await vi.runAllTimersAsync()
    await pending
    expect(send).toHaveBeenCalledTimes(1)
  })
})
