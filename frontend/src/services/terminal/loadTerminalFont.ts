/** How long the window waits: a terminal in another font is better than no window. */
const longestWaitMilliseconds = 1000

const terminalFaces = ['400 14px "JetBrains Mono"', '700 14px "JetBrains Mono"']

/** The part of `document.fonts` this module uses. */
export type FontLoader = Pick<FontFaceSet, 'load'>

/**
 * Loads the font of the terminal, which measures one letter when it opens and keeps
 * that size. Never rejects.
 *
 * @example await loadTerminalFont(document.fonts)
 */
export async function loadTerminalFont(
  fonts: FontLoader,
  longestWait: number = longestWaitMilliseconds,
): Promise<void> {
  const timeout = new Promise<void>((resolve) => setTimeout(resolve, longestWait))
  const loaded = Promise.all(terminalFaces.map((face) => fonts.load(face)))
  try {
    await Promise.race([loaded, timeout])
  } catch (error) {
    console.info(JSON.stringify({ event: 'terminal_font_unavailable', reason: String(error) }))
  }
}
