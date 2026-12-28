import { afterEach, expect, it, vi } from 'vitest'
import { type FontLoader, loadTerminalFont } from '../loadTerminalFont'

class FakeFontLoader implements FontLoader {
  readonly asked: string[] = []

  constructor(private readonly outcome: Promise<FontFace[]>) {}

  load(font: string): Promise<FontFace[]> {
    this.asked.push(font)
    return this.outcome
  }
}

afterEach(() => vi.restoreAllMocks())

it('asks for the regular and the bold letters of the terminal', async () => {
  const fonts = new FakeFontLoader(Promise.resolve([]))
  await loadTerminalFont(fonts)
  expect(fonts.asked).toEqual(['400 14px "JetBrains Mono"', '700 14px "JetBrains Mono"'])
})

it('goes on when the font does not load', async () => {
  const log = vi.spyOn(console, 'info').mockImplementation(() => {})
  await loadTerminalFont(new FakeFontLoader(Promise.reject(new Error('no such file'))))
  expect(log.mock.calls[0]?.[0]).toContain('terminal_font_unavailable')
})

it('goes on when the font never arrives', async () => {
  await expect(loadTerminalFont(new FakeFontLoader(new Promise(() => {})), 1)).resolves.toBe(
    undefined,
  )
})
