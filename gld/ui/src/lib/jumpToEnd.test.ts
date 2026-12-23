// @vitest-environment jsdom
import { act, renderHook } from "@testing-library/react"
import { useStickToBottom } from "use-stick-to-bottom"
import { expect, test, vi } from "vitest"
import { jumpToEnd } from "./jumpToEnd"

const CONTENT_HEIGHT = 5000
const VIEWPORT_HEIGHT = 500

vi.stubGlobal(
  "ResizeObserver",
  class {
    observe() {}
    disconnect() {}
  }
)

function scrollableViewport() {
  const viewportElement = document.createElement("div")
  viewportElement.append(document.createElement("div"))
  let scrollTop = 0
  Object.defineProperties(viewportElement, {
    scrollHeight: { get: () => CONTENT_HEIGHT },
    clientHeight: { get: () => VIEWPORT_HEIGHT },
    scrollTop: {
      get: () => scrollTop,
      set: (requestedTop: number) => {
        const maximumTop = CONTENT_HEIGHT - VIEWPORT_HEIGHT
        scrollTop = Math.min(requestedTop, maximumTop)
        requestAnimationFrame(() =>
          viewportElement.dispatchEvent(new Event("scroll"))
        )
      },
    },
  })
  return viewportElement
}

test("jumping to the end resumes following after the reader scrolled away", async () => {
  const viewportElement = scrollableViewport()
  const { result } = renderHook(() => useStickToBottom({ initial: false }))
  act(() => {
    result.current.scrollRef(viewportElement)
    result.current.contentRef(viewportElement.firstElementChild as HTMLElement)
    result.current.stopScroll()
  })

  await act(async () => {
    viewportElement.scrollTop = 100
    await new Promise((resolve) => setTimeout(resolve, 50))
  })

  act(() => jumpToEnd(viewportElement, result.current.scrollToBottom))

  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 100))
  })

  expect(result.current.escapedFromLock).toBe(false)
  expect(result.current.isAtBottom).toBe(true)
})
