import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeEditorKit } from '../../../services/files/__tests__/FakeEditorKit'
import { FakeFilesService } from '../../../services/files/__tests__/FakeFilesService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SessionTab } from '../../../types/tabs/tab'
import { type FileTexts, useFileTexts } from '../useFileTexts'
import { type FolderTreeReader, useFolderTree } from '../useFolderTree'

/** Runs a composable in a component with translations and stores. */
export function withSetup<Result>(setup: () => Result) {
  let result: Result | undefined
  const host = defineComponent(() => {
    result = setup()
    return () => h('div')
  })
  const wrapper = mount(host, { global: { plugins: [createTranslations()] } })
  return { result: result as Result, wrapper }
}

/** Everything the composables of the files work with, over one tab of session "a". */
export interface FilesReach {
  service: FakeFilesService
  kit: FakeEditorKit
  terminal: FakeTerminalService
  clipboard: FakeTerminalClipboard
  texts: FileTexts
  reader: FolderTreeReader
  tab: () => SessionTab
}

/** Runs `setup` with a fresh store, a server in memory and one tab. */
export function withFiles<Result>(
  contents: Record<string, string>,
  setup: (reach: FilesReach) => Result,
) {
  setActivePinia(createPinia())
  const service = new FakeFilesService(contents)
  const kit = new FakeEditorKit()
  const terminal = new FakeTerminalService()
  const clipboard = new FakeTerminalClipboard()
  const tabs = useTabStore()
  tabs.activate(tabs.adopt(terminal, liveSession('a')))
  const tab = () => tabs.tabs[0] as SessionTab
  return withSetup(() => {
    const texts = useFileTexts(service, () => kit.load({}))
    const reader = useFolderTree(service, tab)
    const reach = { service, kit, terminal, clipboard, texts, reader, tab }
    return { ...reach, tested: setup(reach) }
  }).result
}
