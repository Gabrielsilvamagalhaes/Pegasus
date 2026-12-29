import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { createTranslations } from '../../locales/createTranslations'
import { FakeWindowFrame } from '../../services/window/__tests__/FakeWindowFrame'
import { windowFrameKey } from '../../services/window/windowFrame'
import { useSidebarStore } from '../../stores/window/useSidebarStore'
import type { ShellRegionEntry } from '../shellRegions'
import WindowShell from '../WindowShell.vue'

beforeEach(() => setActivePinia(createPinia()))

const mountShell = (entries: ShellRegionEntry[]) =>
  mount(WindowShell, { props: { entries }, global: { plugins: [createTranslations()] } })

function entry(region: ShellRegionEntry['region'], text: string): ShellRegionEntry {
  return { region, content: defineComponent(() => () => h('p', text)) }
}

test('renders entries in their region, in order', () => {
  const entries = [
    entry('sidebar', 'hosts'),
    entry('header', 'panic'),
    entry('sidebar', 'forwards'),
    entry('notices', 'one'),
    entry('workspace', 'terminal'),
  ]
  const wrapper = mountShell(entries)
  const textOf = (region: string) => wrapper.get(`[data-region=${region}]`).text()
  expect(textOf('sidebar')).toBe('hostsforwards')
  expect(textOf('header')).toBe('panic')
  expect(textOf('notices')).toBe('one')
  expect(textOf('workspace')).toBe('terminal')
})

test('the sidebar shows what belongs to its view, and to all views, without removing the rest', async () => {
  const wrapper = mountShell([
    { ...entry('sidebar', 'tabs'), view: 'sessions' },
    { ...entry('sidebar', 'tree'), view: 'files' },
    entry('sidebar', 'update'),
  ])
  const shown = () =>
    wrapper
      .findAll<HTMLElement>('[data-region=sidebar] > .view')
      .filter((view) => view.element.style.display !== 'none')
      .map((view) => view.text())
  expect(shown()).toEqual(['tabs', 'update'])
  useSidebarStore().view = 'files'
  await nextTick()
  expect(shown()).toEqual(['tree', 'update'])
})

test('what is beside the terminal stays out of its region', () => {
  const wrapper = mountShell([entry('workspace', 'terminal'), entry('side', 'chat')])
  expect(wrapper.get('[data-region=workspace]').text()).toBe('terminal')
  expect(wrapper.text()).toBe('terminalchat')
})

test('leaves out regions nobody uses', () => {
  const wrapper = mountShell([entry('workspace', 'terminal')])
  expect(wrapper.find('[data-region=sidebar]').exists()).toBe(false)
})

test('a double click on the header maximises the window, but not one on a button', async () => {
  const frame = new FakeWindowFrame()
  const content = defineComponent(() => () => h('button', 'search'))
  const wrapper = mount(WindowShell, {
    props: { entries: [{ region: 'header', content }] },
    global: { plugins: [createTranslations()], provide: { [windowFrameKey as symbol]: frame } },
  })
  await wrapper.get('header button').trigger('dblclick')
  expect(frame.maximised).toBe(false)
  await wrapper.get('header').trigger('dblclick')
  expect(frame.maximised).toBe(true)
})
