import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { type Component, defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabAccessStore } from '../../../stores/share/useTabAccessStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SessionOpener, TerminalEndReason } from '../../../types/terminal/terminal'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import TabBar from '../TabBar.vue'
import { tabDecorationEntries, tabOverlayEntries } from '../tabExtensions'
import { terminalFakes } from './mountWorkspace'

const openers: readonly SessionOpener[] = ['user', 'agent']
const hostIds = ['', 'a']
const endReasons: readonly (TerminalEndReason | null)[] = [
  null,
  'closed',
  'exited',
  'connection_lost',
]

/** One tab for every state an extension can react to. */
function openEveryKindOfTab(terminal: ReturnType<typeof terminalFakes>['terminal']): void {
  const tabs = useTabStore()
  for (const opener of openers) {
    for (const hostId of hostIds) {
      for (const endReason of endReasons) {
        const id = `${opener}-${hostId}-${endReason}`
        tabs.adopt(terminal, liveSession(id, { opener, hostId }))
        if (endReason) terminal.end(endReason, id)
      }
    }
  }
}

// An extension that needs a service either throws without it or shows nothing.
test('tabExtensionFakes has the services of every extension of a tab', async () => {
  const { terminal, provide } = terminalFakes()
  const pinia = createPinia()
  setActivePinia(pinia)
  openEveryKindOfTab(terminal)
  await useTabAccessStore().setPrivate(new FakeShareService(), 'user-a-null', true)
  const window = defineComponent(() => () => [h(TabBar), h(TerminalWorkspace)])
  const wrapper = mount(window, { global: { plugins: [pinia, createTranslations()], provide } })
  await flushPromises()
  const extensions: readonly Component[] = [...tabDecorationEntries, ...tabOverlayEntries]
  const silent = extensions.filter((extension) =>
    wrapper.findAllComponents(extension).every((shown) => !shown.text()),
  )
  // The file name the compiler gives a component, which its public type leaves out.
  const names = silent.map((extension) => String(Reflect.get(extension, '__name')))
  expect(names, 'extensions without a line in tabExtensionFakes.ts').toEqual([])
})
