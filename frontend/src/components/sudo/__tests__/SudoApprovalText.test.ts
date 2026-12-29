import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { approvalRequest } from '../../../services/approval/__tests__/FakeApprovalService'
import type { ApprovalReason } from '../../../types/approval/approval'
import ApprovalPrompt from '../../approval/ApprovalPrompt.vue'
import ApprovalText from '../../approval/ApprovalText.vue'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

const refusal = { code: 'approval.asked_every_time', detail: '', params: {} }

async function mountPrompt(reason: ApprovalReason = '') {
  const request = approvalRequest('sudo reboot', { kind: 'sudo', noAlways: refusal, reason })
  const props = {
    request,
    hostName: 'web-1',
    shown: true,
    answering: false,
    failure: null,
    blocked: '' as const,
  }
  const wrapper = mount(ApprovalPrompt, { props, global: { plugins: [createTranslations()] } })
  await flushPromises()
  return wrapper
}

test('says that the command runs as root, and never offers to always allow it', async () => {
  const wrapper = await mountPrompt()
  expect(wrapper.get('h2').text()).toBe('The agent wants to run this command as root')
  expect(wrapper.text()).toContain('sudo reboot')
  expect(wrapper.text()).toContain('Pegasus asks about this kind of request every time.')
  expect(wrapper.text()).toContain('The agent never gets it.')
  expect(wrapper.text()).toContain('sudo -K')
  expect(wrapper.text()).toContain('your other terminals')
  expect(wrapper.find('[name=always-allow]').exists()).toBe(false)
})

test('says beforehand that the user types the password of a line with more in it', async () => {
  const wrapper = await mountPrompt('sudo_not_alone')
  expect(wrapper.text()).toContain('This line has more in it than one plain sudo command')
  expect(wrapper.text()).toContain('you type it in the terminal, even if one is saved')
  expect(wrapper.text()).not.toContain('Pegasus types the one you saved')
})

test('says both when sudo may also be unlocked still', async () => {
  const wrapper = await mountPrompt('sudo_not_alone_ticket_left')
  expect(wrapper.text()).toContain('Sudo may still be unlocked in this session')
  expect(wrapper.text()).toContain('This line has more in it than one plain sudo command')
  expect(wrapper.text()).not.toContain('Pegasus types the one you saved')
})

test('can only be approved once the command was read', async () => {
  vi.useFakeTimers()
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  const wrapper = await mountPrompt()
  const approve = wrapper.get<HTMLButtonElement>('[name=approve-request]').element
  const read = async (isRead: boolean) => {
    wrapper.findComponent(ApprovalText).vm.$emit('read', isRead)
    await vi.advanceTimersByTimeAsync(1000)
  }
  await read(false)
  expect(approve.disabled).toBe(true)
  await read(true)
  expect(approve.disabled).toBe(false)
})
