import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeEditorKit } from '../../../services/files/__tests__/FakeEditorKit'
import {
  FakeFileIconSet,
  FakeFileIconStorage,
} from '../../../services/files/__tests__/FakeFileIcons'
import { FakeFilesService } from '../../../services/files/__tests__/FakeFilesService'
import { editorKitKey } from '../../../services/files/editorKit'
import { filesServiceKey } from '../../../services/files/filesService'
import { fileIconSetKey } from '../../../services/files/icons/fileIconSet'
import { fileIconStorageKey } from '../../../services/files/icons/fileIconStorage'
import { FakeSudoService } from '../../../services/sudo/__tests__/FakeSudoService'
import { sudoServiceKey } from '../../../services/sudo/sudoService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { FakeEditorShareStorage } from '../../../services/window/__tests__/FakeEditorShareStorage'
import { editorShareStorageKey } from '../../../services/window/editorShareStorage'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useSidebarStore } from '../../../stores/window/useSidebarStore'
import type { SessionTab } from '../../../types/tabs/tab'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import EditorSection from '../EditorSection.vue'
import FilesSection from '../FilesSection.vue'
import UnsavedTabDialog from '../UnsavedTabDialog.vue'

/** The files of a server beside the editor of its tab, as the window has them. */
export async function mountFiles(contents: Record<string, string>) {
  setActivePinia(createPinia())
  const fakes = terminalFakes()
  const service = new FakeFilesService(contents)
  const kit = new FakeEditorKit()
  const sudo = new FakeSudoService()
  const shares = new FakeEditorShareStorage()
  const tabs = useTabStore()
  tabs.activate(
    tabs.adopt(fakes.terminal, liveSession('a', { label: 'web-1', hostId: 'h1', user: 'deploy' })),
  )
  useSidebarStore().view = 'files'
  const window = defineComponent(() => () => [
    h(FilesSection),
    tabs.tabs.map((tab: SessionTab) => h(EditorSection, { key: tab.sessionId, tab, active: true })),
    h(UnsavedTabDialog),
  ])
  const provide = {
    ...fakes.provide,
    [filesServiceKey as symbol]: service,
    [sudoServiceKey as symbol]: sudo,
    [editorKitKey as symbol]: kit.load,
    [fileIconSetKey as symbol]: new FakeFileIconSet().load,
    [fileIconStorageKey as symbol]: new FakeFileIconStorage(),
    [editorShareStorageKey as symbol]: shares,
  }
  const global = { plugins: [createTranslations()], provide }
  const wrapper = mount(window, { global, attachTo: document.body })
  await flushPromises()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  const rows = () => wrapper.findAll('[role=treeitem]')
  const row = (name: string) => {
    const found = rows().find((item) => item.find('.name').exists() && item.text().includes(name))
    if (!found) throw new Error(`no row ${name}; expected one of ${rows().map((r) => r.text())}`)
    return found
  }
  const openRow = async (name: string) => {
    await row(name).trigger('click')
    await flushPromises()
  }
  return { ...fakes, service, kit, sudo, shares, tabs, wrapper, click, rows, row, openRow }
}
