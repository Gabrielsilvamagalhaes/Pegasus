import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { nextTick } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import type { BlockSurroundings } from '../../../services/terminal/blocks/drawCommandBlocks'
import { terminalScreenKey } from '../../../services/terminal/terminalScreen'
import { FakeThemeStorage } from '../../../services/themes/__tests__/FakeThemeStorage'
import { useFontStore } from '../../../stores/fonts/useFontStore'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import { useTerminalPreferencesStore } from '../../../stores/terminal/useTerminalPreferencesStore'
import { useThemeStore } from '../../../stores/themes/useThemeStore'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TerminalPane from '../TerminalPane.vue'

beforeEach(() => setActivePinia(createPinia()))

function mountPane() {
  const { terminal, preferences, provide } = terminalFakes()
  const surroundings: BlockSurroundings[] = []
  const screen = new FakeTerminalScreen()
  const openScreen = (_: HTMLElement, blocks: BlockSurroundings) => {
    surroundings.push(blocks)
    return screen
  }
  const wrapper = mount(TerminalPane, {
    props: { sessionId: terminal.sessionId, hostId: '', focused: false },
    global: {
      plugins: [createTranslations()],
      provide: { ...provide, [terminalScreenKey as symbol]: openScreen },
    },
  })
  return { terminal, preferences, surroundings, screen, wrapper }
}

test('knows the directory of the session while its terminal is there', () => {
  const { terminal, wrapper } = mountPane()
  const directories = useSessionDirectoryStore()
  terminal.print('$ ', terminal.sessionId, [
    { offset: 0, kind: 'prompt', exitCode: 0, directory: '/srv/app' },
  ])
  expect(directories.directoryOf(terminal.sessionId)).toBe('/srv/app')
  wrapper.unmount()
  expect(directories.directoryOf(terminal.sessionId)).toBe('')
})

test('a change of the cursor reaches the terminal that is open', async () => {
  const { preferences, screen } = mountPane()
  expect(screen.cursor).toBe('block, blinking')
  const change = { cursorShape: 'underline', isCursorBlinking: false } as const
  useTerminalPreferencesStore().change(preferences, change)
  await nextTick()
  expect(screen.cursor).toBe('underline')
})

test('has the colors of the theme, also when another is chosen', async () => {
  const { screen } = mountPane()
  expect(screen.theme).toBe('pegasus')
  useThemeStore().choose(new FakeThemeStorage(), 'nord')
  await nextTick()
  expect(screen.theme).toBe('nord')
})

test('has the font that is drawn, also when another one is', async () => {
  const { screen } = mountPane()
  expect(screen.fontFamily).toBe('JetBrains Mono')
  useFontStore().drawn = 'Fira Code'
  await nextTick()
  expect(screen.fontFamily).toBe('Fira Code')
})

test.each([
  ['a terminal beside it', '<div class="screen"><textarea></textarea></div>', true],
  ['a field', '<div><textarea></textarea></div>', false],
])('the keyboard goes to it from %s: %s', async (_, beside, isTaken) => {
  const { screen, wrapper } = mountPane()
  document.body.innerHTML = beside
  document.querySelector('textarea')?.focus()
  await wrapper.setProps({ focused: true })
  expect(screen.focused).toBe(isTaken)
  document.body.innerHTML = ''
})

test('gives the blocks their texts', () => {
  const texts = mountPane().surroundings[0]?.texts
  expect([texts?.agent, texts?.copyOutput, texts?.exitCode(130)]).toEqual([
    'Agent',
    'Copy output',
    'Exit code 130',
  ])
})
