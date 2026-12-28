import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import {
  attachQuestion,
  FakeShareService,
  shareAgent,
} from '../../../services/share/__tests__/FakeShareService'
import { typeKeys, useControlledTime, wait } from '../../secretentry/__tests__/windowKeyboard'
import { type MountedSharing, mountSharing, useMyTerminal } from './mountSharing'

const approve = '[name=approve-request]'
const tabs = '[name^=attach-tab]'

beforeEach(useControlledTime)
// happy-dom has no layout: the box fits.
beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(100)
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(100)
})
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  document.body.innerHTML = ''
})

const noAlways = { code: 'approval.asked_every_time', detail: '', params: {} }

function attachRequest() {
  return approvalRequest('web-1', { kind: 'attach', sessionId: 'mine', noAlways })
}

/** The window while an agent asks for one of `offered`. */
async function mountRequest(offered: string[]) {
  const mounted = await mountSharing({
    sharing: new FakeShareService([], attachQuestion(offered)),
    approvals: new FakeApprovalService([attachRequest()]),
  })
  await wait(700)
  return mounted
}

const isApproveOff = ({ wrapper }: MountedSharing) =>
  wrapper.get<HTMLButtonElement>(approve).element.disabled

test('names the only tab and its host, and is never for good', async () => {
  const mounted = await mountRequest(['mine'])
  const prompt = mounted.wrapper.get('.approval')
  expect(prompt.get('h2').text()).toBe('The agent asks you to share one of your tabs')
  expect(prompt.text()).toContain('It would get this tab, on web-1:')
  expect(prompt.text()).toContain('web-1 (root@10.0.0.1:22), tab 3 in the tab bar (this one).')
  expect(prompt.text()).toContain('The agent does not get what the terminal shows now.')
  expect(prompt.find('[name=always-allow]').exists()).toBe(false)
  await mounted.click(approve)
  expect(mounted.approvals.answers).toEqual([{ id: 'request-web-1', choice: 'once', tab: 'mine' }])
})

test('tells which agent asks, and in which tab a command runs', async () => {
  const mounted = await mountRequest(['other', 'mine'])
  const prompt = mounted.wrapper.get('.approval')
  expect(prompt.text()).toMatch(/Who asks: Agent ASKINGAG, connected at .*, 0 sessions/)
  const states = () => mounted.wrapper.findAll('label').map((label) => label.text())
  expect(states()[0]).toContain('tab 1 in the tab bar. No command runs in it now.')
  mounted.sharing.question = {
    agent: shareAgent('ASKINGAGENT', { sessions: 2 }),
    tabs: [
      { id: 'other', isBusy: true },
      { id: 'mine', isBusy: false },
    ],
  }
  await wait(2000)
  expect(states()[0]).toContain('A command runs in it now.')
  expect(states()[1]).toContain('No command runs in it now.')
  expect(prompt.text()).toContain('2 sessions')
})

test('the approval names the tab on screen, however fast the user changes it', async () => {
  const mounted = await mountRequest(['other', 'mine'])
  expect(isApproveOff(mounted)).toBe(true)
  const [other, mine] = mounted.wrapper.findAll(tabs)
  void other?.setValue(true)
  void mine?.setValue(true)
  await other?.setValue(true)
  expect(isApproveOff(mounted)).toBe(false)
  await mounted.click(approve)
  expect(mounted.approvals.answers).toEqual([{ id: 'request-web-1', choice: 'once', tab: 'other' }])
  expect(mounted.sharing.calls).toEqual([])
})

test('the approval names the last tab the user chose, after each choice was shown', async () => {
  const mounted = await mountRequest(['other', 'mine'])
  const [other, mine] = mounted.wrapper.findAll(tabs)
  for (const tab of [other, mine, other, mine]) {
    await tab?.setValue(true)
    expect(isApproveOff(mounted)).toBe(false)
  }
  await mounted.click(approve)
  expect(mounted.approvals.answers).toEqual([{ id: 'request-web-1', choice: 'once', tab: 'mine' }])
})

// Issue #22: the browser keeps one choice for all radio buttons of a name.
test('two requests at once each keep a choice of their own', async () => {
  const mounted = await mountSharing({
    sharing: new FakeShareService([], attachQuestion(['other', 'mine'])),
    approvals: new FakeApprovalService([
      attachRequest(),
      approvalRequest('web-2', { kind: 'attach', sessionId: 'other', noAlways }),
    ]),
  })
  const show = async (sessionId: string) => {
    const tab = mounted.tabs.tabs.find((open) => open.sessionId === sessionId)
    if (tab) mounted.tabs.activate(tab.tabId)
    await wait(700)
  }
  const [inOther, inMine] = mounted.wrapper.findAll('.approval').map((prompt) => ({
    pick: (index: number) => prompt.findAll(tabs)[index]?.setValue(true),
    picked: () => prompt.findAll<HTMLInputElement>(tabs).map(({ element }) => element.checked),
    isOff: () => prompt.get<HTMLButtonElement>(approve).element.disabled,
    approve: () => prompt.get(approve).trigger('click'),
  }))
  await show('other')
  await inOther?.pick(1)
  expect(inOther?.isOff()).toBe(false)
  await show('mine')
  expect([inMine?.picked(), inMine?.isOff()]).toEqual([[false, false], true])
  await inMine?.pick(0)
  expect([inMine?.picked(), inMine?.isOff()]).toEqual([[true, false], false])
  await show('other')
  expect([inOther?.picked(), inOther?.isOff()]).toEqual([[false, true], false])
  await inOther?.approve()
  expect(mounted.approvals.answers).toEqual([{ id: 'request-web-2', choice: 'once', tab: 'mine' }])
})

test('nothing can be approved before the end of it was in view', async () => {
  const height = vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(300)
  const mounted = await mountRequest(['mine'])
  expect(isApproveOff(mounted)).toBe(true)
  expect(mounted.wrapper.get('.approval').text()).toContain('scroll to the end')
  const box = mounted.wrapper.get('.request')
  box.element.scrollTop = 200
  await box.trigger('scroll')
  expect(isApproveOff(mounted)).toBe(false)
  height.mockRestore()
})

test('a tab that ended meanwhile cannot be approved anymore', async () => {
  const mounted = await mountRequest(['other', 'mine'])
  await mounted.wrapper.findAll(tabs)[0]?.setValue(true)
  expect(isApproveOff(mounted)).toBe(false)
  mounted.terminal.end('exited', 'other')
  await flushPromises()
  expect(isApproveOff(mounted)).toBe(true)
  expect(mounted.wrapper.findAll(tabs)).toHaveLength(1)
})

test('an offer that is gone can only be denied', async () => {
  const mounted = await mountRequest([])
  expect(isApproveOff(mounted)).toBe(true)
  expect(mounted.wrapper.get('.approval').text()).toContain('You can only deny it.')
  await mounted.click('[name=deny-request]')
  expect(mounted.approvals.answers).toHaveLength(1)
})

test('never takes the focus, and keys typed in the terminal answer nothing', async () => {
  const mounted = await mountSharing({
    sharing: new FakeShareService([], attachQuestion(['mine'])),
  })
  const input = useMyTerminal(mounted)
  await typeKeys('make')
  mounted.approvals.ask(attachRequest())
  await flushPromises()
  await wait(700)
  expect(document.activeElement).toBe(input)
  await typeKeys(' y\n')
  expect(mounted.approvals.answers).toEqual([])
  expect(mounted.terminal.typed.join('')).toBe('make y\r')
})
