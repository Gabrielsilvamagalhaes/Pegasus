import { expect, test } from 'vitest'
import { createLocalFontSizeStorage } from '../fontSizeStorage'
import { createWailsTerminalClipboard } from '../terminalClipboard'

class FakeWebStorage {
  private items = new Map<string, string>()

  getItem(key: string): string | null {
    return this.items.get(key) ?? null
  }

  setItem(key: string, value: string): void {
    this.items.set(key, value)
  }
}

class FakeClipboardRuntime {
  held = 'before'

  async Text(): Promise<string> {
    return this.held
  }

  async SetText(text: string): Promise<void> {
    this.held = text
  }
}

test('remembers the font size, and nothing that is not a number', () => {
  const web = new FakeWebStorage()
  const storage = createLocalFontSizeStorage(web)
  expect(storage.load()).toBeNull()
  storage.save(18)
  expect(createLocalFontSizeStorage(web).load()).toBe(18)
  web.setItem('pegasus.terminal.fontSize', 'huge')
  expect(storage.load()).toBeNull()
})

test('reads and writes the desktop clipboard', async () => {
  const clipboard = createWailsTerminalClipboard(new FakeClipboardRuntime())
  expect(await clipboard.read()).toBe('before')
  await clipboard.write('after')
  expect(await clipboard.read()).toBe('after')
})
