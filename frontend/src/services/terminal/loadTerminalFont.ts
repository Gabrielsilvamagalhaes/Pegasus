import type { FontFamily } from '../../types/fonts/font'

/** How long the window waits: a terminal in another font is better than no window. */
const longestWaitMilliseconds = 1000

/** The part of `document.fonts` this module uses. */
export type FontLoader = Pick<FontFaceSet, 'load'>

/**
 * Loads the font of the terminal, which measures one letter when it opens or gets
 * another font, and keeps that size. Never rejects.
 *
 * @example await loadTerminalFont(document.fonts, 'JetBrains Mono')
 */
export async function loadTerminalFont(
  fonts: FontLoader,
  family: FontFamily,
  longestWait: number = longestWaitMilliseconds,
): Promise<void> {
  const timeout = new Promise<void>((resolve) => setTimeout(resolve, longestWait))
  const faces = [`400 14px "${family}"`, `700 14px "${family}"`]
  const loaded = Promise.all(faces.map((face) => fonts.load(face)))
  try {
    await Promise.race([loaded, timeout])
  } catch (error) {
    console.info(JSON.stringify({ event: 'terminal_font_unavailable', reason: String(error) }))
  }
}
