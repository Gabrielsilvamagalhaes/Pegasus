import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { typeKeys, useControlledTime, wait } from '../../secretentry/__tests__/windowKeyboard'
import { type MountedSharing, mountSharing, useMyTerminal } from './mountSharing'

const approve = '[name=approve-request]'
const tabs = '[name=attach-tab]'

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
async function mountRequest(offered: string[], chosen = '') {
  const mounted = await mountSharing({
    sharing: new FakeShareService([], { tabs: offered, chosen }),
    approvals: new FakeApprovalService([attachRequest()]),
  })
  await wait(700)
  return mounted
}

const isApproveOff = ({ wrapper }: MountedSharing) =>
  wrapper.get<HTMLButtonElement>(approve).element.disabled

test('names the only tab and its host, and is never for good', async () => {
  const mounted = await mountRequest(['mine'], 'mine')
  const prompt = mounted.wrapper.get('.approval')
  expect(prompt.get('h2').text()).toBe('The agent asks you to share one of your tabs')
  expect(prompt.text()).toContain('It would get this tab, on web-1:')
  expect(prompt.text()).toContain('web-1, tab 3 in the tab bar (this one)')
  expect(prompt.text()).toContain('The agent does not get what the terminal shows now.')
  expect(prompt.find('[name=always-allow]').exists()).toBe(false)
  await mounted.click(approve)
  expect(mounted.approvals.answers).toEqual([{ id: 'request-web-1', choice: 'once' }])
})

test('with more tabs nothing can be approved before the backend knows the choice', async () => {
  const mounted = await mountRequest(['other', 'mine'])
  expect(isApproveOff(mounted)).toBe(true)
  expect(mounted.wrapper.findAll(tabs)).toHaveLength(2)
  let arrive = () => {}
  mounted.sharing.choosing = new Promise((resolve) => {
    arrive = resolve
  })
  await mounted.wrapper.findAll(tabs)[0]?.setValue(true)
  expect(isApproveOff(mounted)).toBe(true)
  arrive()
  await flushPromises()
  expect(mounted.sharing.calls).toEqual(['choose other'])
  expect(isApproveOff(mounted)).toBe(false)
})

test('a choice that failed approves nothing', async () => {
  const mounted = await mountRequest(['other', 'mine'])
  mounted.sharing.error = new Error('gone')
  await mounted.wrapper.findAll(tabs)[0]?.setValue(true)
  await flushPromises()
  expect(isApproveOff(mounted)).toBe(true)
})

test('a tab that ended meanwhile cannot be approved anymore', async () => {
  const mounted = await mountRequest(['other', 'mine'], 'other')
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
    sharing: new FakeShareService([], { tabs: ['mine'], chosen: 'mine' }),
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
