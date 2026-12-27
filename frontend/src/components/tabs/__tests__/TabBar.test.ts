import { expect, test } from 'vitest'
import { defineComponent, h, type PropType } from 'vue'
import type { SessionTab } from '../../../types/tabs/tab'
import { mountWorkspace, submitLogin } from './mountWorkspace'

async function twoSessions() {
  const mounted = await mountWorkspace()
  await submitLogin(mounted.wrapper)
  await mounted.click('[name=new-tab]')
  await submitLogin(mounted.wrapper)
  const panels = () => mounted.wrapper.findAll('[data-panel]')
  return { ...mounted, panels }
}

test('each connection has its own tab and terminal, even to the same host', async () => {
  const { terminal, screens, wrapper } = await twoSessions()
  expect(wrapper.findAll('[role=tab]')).toHaveLength(2)
  terminal.print('one', 'fake-session')
  terminal.print('two', 'fake-session-2')
  expect(screens.map((screen) => screen.drawn)).toEqual(['one', 'two'])
})

test('switching tabs keeps both terminals, and the hidden one still receives', async () => {
  const { terminal, screens, panels, click } = await twoSessions()
  expect(panels().map((panel) => panel.attributes('inert') !== undefined)).toEqual([true, false])
  terminal.print('background', 'fake-session')
  await click('[data-tab] [name=activate-tab]')
  expect(panels().map((panel) => panel.attributes('inert') !== undefined)).toEqual([false, true])
  expect(screens.map((screen) => [screen.drawn, screen.disposed])).toEqual([
    ['background', false],
    ['', false],
  ])
})

test('each terminal resizes its own session', async () => {
  const { terminal, screens } = await twoSessions()
  screens[0]?.resizeTo({ columns: 100, rows: 30 })
  screens[1]?.resizeTo({ columns: 90, rows: 20 })
  expect(terminal.sizes).toEqual([
    { columns: 100, rows: 30 },
    { columns: 90, rows: 20 },
  ])
})

test('closing a tab closes its session only', async () => {
  const { terminal, screens, wrapper, click } = await twoSessions()
  await click('[data-tab] [name=close-tab]')
  expect(terminal.closed).toEqual(['fake-session'])
  expect(wrapper.findAll('[role=tab]')).toHaveLength(1)
  expect(screens.map((screen) => screen.disposed)).toEqual([true, false])
})

test('the font size reaches every terminal and is remembered', async () => {
  const { screens, fontSizes, click } = await twoSessions()
  await click('[name=font-larger]')
  expect(screens.map((screen) => screen.fontSize)).toEqual([15, 15])
  expect(fontSizes.saved).toBe(15)
})

const Mark = defineComponent({
  props: { tab: { type: Object as PropType<SessionTab>, required: true } },
  setup: (props) => () => h('em', props.tab.sessionId),
})

test('features mark tabs and lay over their terminals', async () => {
  const { wrapper } = await mountWorkspace({ decorations: [Mark], overlays: [Mark] })
  await submitLogin(wrapper)
  expect(wrapper.get('[data-tab] em').text()).toBe('fake-session')
  expect(wrapper.get('[data-panel] .overlays em').text()).toBe('fake-session')
})
