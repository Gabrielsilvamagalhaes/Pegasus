import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../locales/createTranslations'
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

test('leaves out regions nobody uses', () => {
  const wrapper = mountShell([entry('workspace', 'terminal')])
  expect(wrapper.find('[data-region=sidebar]').exists()).toBe(false)
})
