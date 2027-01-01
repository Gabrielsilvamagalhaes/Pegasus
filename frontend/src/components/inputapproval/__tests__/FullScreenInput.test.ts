import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { htopScreen, vimScreen } from '../../../services/inputapproval/__tests__/screenSamples'
import type { ScreenToApprove } from '../../../types/inputapproval/screenToApprove'
import ApprovalPrompt from '../../approval/ApprovalPrompt.vue'
import ApprovalText from '../../approval/ApprovalText.vue'
import DrawnScreen from '../DrawnScreen.vue'

beforeEach(() => {
  setActivePinia(createPinia())
  vi.useFakeTimers()
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
})
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

const noAlways = { code: 'approval.asked_every_time', detail: '', params: {} }

async function ask(screen: ScreenToApprove | null, keys = 'f9') {
  const service = new FakeApprovalService()
  service.screen = screen
  const text = ['first', '', keys, '1', 'htop', '0', ''].join('\n')
  const request = approvalRequest(text, { kind: 'input', noAlways, hasScreen: true })
  const state = { shown: true, answering: false, failure: null, blocked: '' as const }
  const wrapper = mount(ApprovalPrompt, {
    props: { request, hostName: 'web-1', ...state },
    global: { plugins: [createTranslations()], provide: { [approvalServiceKey]: service } },
  })
  await flushPromises()
  return { service, wrapper }
}

test('shows the whole screen with its cursor, beside what is typed', async () => {
  const { wrapper } = await ask(vimScreen())
  expect(wrapper.get('[data-input=typed] pre').element.textContent).toBe('[F9]')
  expect(wrapper.get('[data-input=command] pre').element.textContent).toBe('htop')
  expect(wrapper.findAll('.row').map((row) => row.element.textContent)).toEqual([
    'server {',
    'listen 80;',
    '',
  ])
  expect(wrapper.get('[data-cursor]').text()).toBe('l')
  expect(wrapper.get('[data-field=cursor]').text()).toBe('Cursor at row 2, column 1: listen 80;')
  expect(wrapper.find('[data-field=live]').exists()).toBe(false)
  expect(wrapper.find('[data-field=counts]').exists()).toBe(false)
  expect(wrapper.get('[data-field=unread]').text()).toContain('the shell runs the text')
  expect(wrapper.get('[data-field=secret]').text()).toContain('Does it ask for a password')
})

test('says what an approval counts for while the program draws by itself', async () => {
  const { wrapper } = await ask(htopScreen())
  expect(wrapper.get('[data-field=live]').text()).toBe('Live: this program redraws itself')
  expect(wrapper.get('[data-field=marked]').text()).toBe('Marked line: 2210 node server.js')
  expect(wrapper.get('[data-field=counts]').text()).toContain('counts for this marked line')
})

test.each([
  ['cursor', vimScreen({ isLive: true }), 'counts for this place of the cursor'],
  ['nothing', htopScreen({ marked: [] }), 'counts for whatever it draws next'],
])('says it also for a program that marks no line, by %s', async (_, screen, text) => {
  const { wrapper } = await ask(screen)
  expect(wrapper.get('[data-field=counts]').text()).toContain(text)
})

test('is approved for the screen that was read, not in the moment after it moved', async () => {
  const { service, wrapper } = await ask(htopScreen())
  const approve = wrapper.get<HTMLButtonElement>('[name=approve-request]')
  wrapper.getComponent(ApprovalText).vm.$emit('read', true)
  await vi.advanceTimersByTimeAsync(1000)
  expect(approve.element.disabled).toBe(true)
  wrapper.getComponent(DrawnScreen).vm.$emit('read', true)
  await vi.advanceTimersByTimeAsync(0)
  expect(approve.element.disabled).toBe(false)
  service.screen = htopScreen({ version: 2, marked: ['1187 mysqld'] })
  await vi.advanceTimersByTimeAsync(400)
  expect(approve.element.disabled).toBe(true)
  expect(wrapper.get('[role=alert][data-field=counts]').text()).toBe(
    'The marked line changed just now. Read it again.',
  )
  await vi.advanceTimersByTimeAsync(700)
  await approve.trigger('click')
  expect(wrapper.emitted('approve')).toEqual([[2]])
})

test('cannot be approved without its screen', async () => {
  const { wrapper } = await ask(null)
  wrapper.getComponent(ApprovalText).vm.$emit('read', true)
  await vi.advanceTimersByTimeAsync(1000)
  expect(wrapper.get<HTMLButtonElement>('[name=approve-request]').element.disabled).toBe(true)
  expect(wrapper.findComponent(DrawnScreen).exists()).toBe(false)
  expect(wrapper.find('p.warning[role=alert]').exists()).toBe(true)
})
