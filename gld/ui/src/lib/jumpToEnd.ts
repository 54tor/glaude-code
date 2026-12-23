export function jumpToEnd(
  viewportElement: HTMLElement | null | undefined,
  scrollToBottom: (animation: "instant") => unknown
) {
  // La bibliothèque ignore ses propres défilements : seul un défilement natif vers le bas lui fait reprendre le suivi.
  if (viewportElement) viewportElement.scrollTop = viewportElement.scrollHeight
  void scrollToBottom("instant")
}
