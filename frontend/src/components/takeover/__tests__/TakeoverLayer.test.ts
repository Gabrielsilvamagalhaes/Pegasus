import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { takeoverServiceKey } from '../../../services/takeover/takeoverService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { pressDown, typeKeys } from '../../secretentry/__tests__/windowKeyboard'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import bannerSource from '../TerminalBanner.vue?raw'

const button = '[name=hand-back]'
const details = '[name=takeover-details]'

/** The window with a tab of the user and, on screen, one of the agent. */
async function mountWindow(takeover = new FakeTakeoverService()) {
  const { terminal, screens, provide } = terminalFakes()
  const pinia = createPinia()
  setActivePinia(pinia)
  const services = { ...provide, [takeoverServiceKey as symbol]: takeover }
  const wrapper = mount(
    defineComponent(() => () => [h(TabBar), h(TerminalWorkspace)]),
    {
      global: { plugins: [pinia, createTranslations()], provide: services },
      attachTo: document.body,
    },
  )
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('mine'))
  const agents = tabs.adopt(terminal, liveSession('agents', { opener: 'agent' }))
  tabs.activate(agents)
  await flushPromises()
  return { wrapper, terminal, screens, takeover, tabs, agents }
}

type Mounted = Awaited<ReturnType<typeof mountWindow>>

/** The textarea of the agent's terminal, whose first key the backend answers. */
function useTerminal({ wrapper, screens, takeover }: Mounted): HTMLTextAreaElement {
  const input = document.createElement('textarea')
  wrapper.findAll('.screen')[1]?.element.append(input)
  input.addEventListener('keydown', ({ key }) => {
    screens[1]?.type(key === 'Enter' ? '\r' : key)
    takeover.change(userControl())
  })
  input.focus()
  return input
}

function bannerText({ wrapper }: Mounted): string {
  return wrapper.get('.terminal-banner').text()
}

test('says who controls the terminal of the agent, and nothing in the others', async () => {
  const mounted = await mountWindow()
  const panels = mounted.wrapper.findAll('[data-panel]')
  expect(panels.map((panel) => panel.find('.terminal-banner').exists())).toEqual([false, true])
  expect(bannerText(mounted)).toContain('The agent types here.')
  expect(mounted.wrapper.find(button).exists()).toBe(false)
  mounted.takeover.change(userControl())
  await flushPromises()
  expect(bannerText(mounted)).toContain('You type here.')
})

test('tells what the agent will read before the terminal goes back', async () => {
  const mounted = await mountWindow(new FakeTakeoverService([userControl()]))
  expect(bannerText(mounted)).toContain('You type here. The agent waits.')
  await mounted.wrapper.get(details).trigger('click')
  expect(bannerText(mounted)).toContain(
    'it can read everything the terminal showed since that key, with what you typed',
  )
  // What Pegasus cannot tell is said where the button works.
  expect(bannerText(mounted)).toContain('behind a key that enters one by itself, such as a macro')
  await mounted.wrapper.get(button).trigger('click')
  await flushPromises()
  expect(mounted.takeover.handedBack).toEqual(['agents'])
  expect(bannerText(mounted)).toContain('The agent types here.')
})

test.each([
  ['command_running', 'until the command', 'or lost its prompt hook, only another session helps.'],
  ['line_waiting', 'press Ctrl+C.', 'let it continue at the new prompt'],
  ['other_prompt', 'leave the program', 'close this tab and ask the agent to open one.'],
  ['prompt_unknown', 'at an empty prompt to let', 'If this stays, only another session helps'],
  ['prompt_outdated', 'Press Ctrl+C to let', 'any key can start a program. Press Ctrl+C'],
] as const)(
  'without a clean prompt (%s) the button is off and says why',
  async (blocked, short, why) => {
    const mounted = await mountWindow(new FakeTakeoverService([userControl({ blocked })]))
    const { wrapper, takeover } = mounted
    expect(bannerText(mounted)).toContain('You type here.')
    expect(bannerText(mounted)).toContain(short)
    expect(bannerText(mounted)).not.toContain(why)
    await wrapper.get(details).trigger('click')
    expect(bannerText(mounted)).toContain(why)
    expect(wrapper.get<HTMLButtonElement>(button).element.disabled).toBe(true)
    await wrapper.get(button).trigger('click')
    expect(takeover.handedBack).toEqual([])
    takeover.change(userControl())
    await flushPromises()
    expect(bannerText(mounted)).toContain('it can read everything the terminal showed')
    expect(bannerText(mounted)).toContain('sudo asks for your password again')
    expect(wrapper.get<HTMLButtonElement>(button).element.disabled).toBe(false)
  },
)

test('the reason in force replaces the failure of an earlier try', async () => {
  const takeover = new FakeTakeoverService([userControl()])
  takeover.error = new Error('x', { cause: { code: 'takeover.not_clean', detail: 'x' } })
  const mounted = await mountWindow(takeover)
  await mounted.wrapper.get(button).trigger('click')
  await flushPromises()
  expect(bannerText(mounted)).toContain('was on its way to the shell')
  takeover.change(userControl({ blocked: 'command_running' }))
  await flushPromises()
  expect(bannerText(mounted)).toContain('until the command that runs here ends')
})

test('the banner never takes the focus, and no key of the terminal hands it back', async () => {
  const mounted = await mountWindow()
  const input = useTerminal(mounted)
  await typeKeys('sudo x\ny \n')
  expect(mounted.wrapper.find(button).exists()).toBe(true)
  expect(document.activeElement).toBe(input)
  await typeKeys(' \n')
  expect(mounted.terminal.typed.join('')).toBe('sudo x\ry \r \r')
  expect(mounted.takeover.handedBack).toEqual([])
  expect(mounted.wrapper.find('.terminal-banner [autofocus]').exists()).toBe(false)
})

test('keys pressed with nothing focused hand nothing back', async () => {
  const { takeover } = await mountWindow()
  takeover.change(userControl())
  await flushPromises()
  for (const key of ['Enter', ' ', 'y', 'Escape']) await pressDown(key)
  expect(document.activeElement).toBe(document.body)
  expect(takeover.handedBack).toEqual([])
})

test('the focus stays off the banner after the hand-back too', async () => {
  const { wrapper } = await mountWindow(new FakeTakeoverService([userControl()]))
  wrapper.get<HTMLButtonElement>(button).element.focus()
  await wrapper.get(button).trigger('click')
  await flushPromises()
  expect(document.activeElement).toBe(document.body)
})

test('there is nobody to hand back to once the agent disconnected', async () => {
  const mounted = await mountWindow(new FakeTakeoverService([userControl({ agentGone: true })]))
  expect(bannerText(mounted)).toContain('has disconnected')
  expect(mounted.wrapper.find(button).exists()).toBe(false)
})

test('leaves with the session, and does not come back with a reconnection', async () => {
  const { wrapper, terminal, tabs, agents, takeover } = await mountWindow()
  takeover.change(userControl())
  terminal.end('connection_lost', 'agents')
  await flushPromises()
  expect(wrapper.find('.terminal-banner').exists()).toBe(false)
  tabs.replaceSession(terminal, agents, liveSession('again'))
  await flushPromises()
  expect(wrapper.find('.terminal-banner').exists()).toBe(false)
  tabs.replaceSession(terminal, agents, liveSession('other', { opener: 'agent' }))
  await flushPromises()
  expect(wrapper.get('.terminal-banner').text()).toContain('The agent types here.')
})

test('a hand-back that failed is explained and leaves the terminal with the user', async () => {
  const takeover = new FakeTakeoverService([userControl()])
  takeover.error = new Error('x', { cause: { code: 'takeover.session_over', detail: 'gone' } })
  const mounted = await mountWindow(takeover)
  await mounted.wrapper.get(button).trigger('click')
  await flushPromises()
  expect(bannerText(mounted)).toContain('This terminal has already ended.')
  expect(mounted.wrapper.find(button).exists()).toBe(true)
})

// happy-dom does not lay anything out, so this reads the rules.
test('the terminal makes as much room as the banner takes', () => {
  expect(/\.terminal-banner \{[^}]*\bheight: (\w+);/.exec(bannerSource)?.[1]).toBe('40px')
  expect(
    /:has\(> \.overlays > \.terminal-banner\)\) \{\s*padding-top: (\w+);/.exec(bannerSource)?.[1],
  ).toBe('40px')
})
