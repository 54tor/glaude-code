const KEYBOARD_OPEN_SCREEN_RATIO = 0.6

type ScreenSize = { width: number; height: number }

// Clavier virtuel ouvert : la zone visible tombe sous 60 % de la hauteur d'écran. iOS ne permute pas screen.width et
// screen.height en paysage, d'où la hauteur prise selon l'orientation.
export function isKeyboardCoveringScreen(
  visibleHeight: number,
  screenSize: ScreenSize,
  isLandscape: boolean
) {
  const orientedScreenHeight = isLandscape
    ? Math.min(screenSize.width, screenSize.height)
    : Math.max(screenSize.width, screenSize.height)
  return visibleHeight < orientedScreenHeight * KEYBOARD_OPEN_SCREEN_RATIO
}
