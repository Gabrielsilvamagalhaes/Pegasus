import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import type { BlockSurroundings } from '../../../services/terminal/blocks/drawCommandBlocks'
import { terminalScreenKey } from '../../../services/terminal/terminalScreen'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TerminalPane from '../TerminalPane.vue'

beforeEach(() => setActivePinia(createPinia()))

function mountPane() {
  const { terminal, provide } = terminalFakes()
  const surroundings: BlockSurroundings[] = []
  const openScreen = (_: HTMLElement, blocks: BlockSurroundings) => {
    surroundings.push(blocks)
    return new FakeTerminalScreen()
  }
  const wrapper = mount(TerminalPane, {
    props: { sessionId: terminal.sessionId, hostId: '', focused: false },
    global: {
      plugins: [createTranslations()],
      provide: { ...provide, [terminalScreenKey as symbol]: openScreen },
    },
  })
  return { terminal, surroundings, wrapper }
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

test('gives the blocks their texts', () => {
  const texts = mountPane().surroundings[0]?.texts
  expect([texts?.agent, texts?.copyOutput, texts?.exitCode(130)]).toEqual([
    'Agent',
    'Copy output',
    'Exit code 130',
  ])
})
