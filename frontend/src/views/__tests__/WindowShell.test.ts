import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import type { ShellRegionEntry } from '../shellRegions'
import WindowShell from '../WindowShell.vue'

function entry(region: ShellRegionEntry['region'], text: string): ShellRegionEntry {
  return { region, content: defineComponent(() => () => h('p', text)) }
}

test('renders entries in their region, in order', () => {
  const entries = [
    entry('sidebar', 'hosts'),
    entry('header', 'panic'),
    entry('sidebar', 'forwards'),
    entry('tabs', 'one'),
    entry('workspace', 'terminal'),
  ]
  const wrapper = mount(WindowShell, { props: { entries } })
  const textOf = (region: string) => wrapper.get(`[data-region=${region}]`).text()
  expect(textOf('sidebar')).toBe('hostsforwards')
  expect(textOf('header')).toBe('panic')
  expect(textOf('tabs')).toBe('one')
  expect(textOf('workspace')).toBe('terminal')
})

test('leaves out regions nobody uses', () => {
  const wrapper = mount(WindowShell, { props: { entries: [entry('workspace', 'terminal')] } })
  expect(wrapper.find('[data-region=sidebar]').exists()).toBe(false)
})
