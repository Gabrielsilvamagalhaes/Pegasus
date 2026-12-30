import { afterEach, expect, it, vi } from 'vitest'
import { loadTerminalFont } from '../loadTerminalFont'
import { FakeFontLoader } from './FakeFontLoader'

afterEach(() => vi.restoreAllMocks())

it('asks for the regular and the bold letters of the terminal', async () => {
  const fonts = new FakeFontLoader(Promise.resolve([]))
  await loadTerminalFont(fonts, 'Fira Code')
  expect(fonts.asked).toEqual(['400 14px "Fira Code"', '700 14px "Fira Code"'])
})

it('goes on when the font does not load', async () => {
  const log = vi.spyOn(console, 'info').mockImplementation(() => {})
  await loadTerminalFont(new FakeFontLoader(Promise.reject(new Error('no such file'))), 'Fira Code')
  expect(log.mock.calls[0]?.[0]).toContain('terminal_font_unavailable')
})

it('goes on when the font never arrives', async () => {
  await expect(
    loadTerminalFont(new FakeFontLoader(new Promise(() => {})), 'Fira Code', 1),
  ).resolves.toBe(undefined)
})
