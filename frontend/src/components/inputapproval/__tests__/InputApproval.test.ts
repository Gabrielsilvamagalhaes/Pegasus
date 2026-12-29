import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { approvalRequest } from '../../../services/approval/__tests__/FakeApprovalService'
import type { ApprovalPart, ApprovalRequest } from '../../../types/approval/approval'
import { inputKeys } from '../../../types/inputapproval/inputQuestion'
import ApprovalPrompt from '../../approval/ApprovalPrompt.vue'
import ApprovalText from '../../approval/ApprovalText.vue'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

const noAlways = { code: 'approval.asked_every_time', detail: '', params: {} }

async function ask(...lines: (string | ApprovalPart)[]) {
  const parts = lines.flatMap((line, index) => {
    const part = typeof line === 'string' ? { text: line, escaped: false } : line
    return index === 0
      ? [part]
      : [{ text: '\\n', escaped: true }, { text: '\n', escaped: false }, part]
  })
  return showRequest({ parts })
}

async function showRequest(fields: Partial<ApprovalRequest>) {
  const request = approvalRequest('x', { kind: 'input', noAlways, ...fields })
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

test('shows the input, the keys by name, the command and the screen', async () => {
  const wrapper = await ask(
    'first',
    'y',
    'enter',
    '1',
    'apt upgrade',
    '0',
    '12 upgraded',
    'Continue? ',
  )
  expect(wrapper.get('h2').text()).toBe('The agent wants to type into a running command')
  expect(wrapper.get('[data-input=typed] pre').element.textContent).toBe('y[Enter]')
  expect(wrapper.get('[data-input=typed] mark').text()).toBe('[Enter]')
  expect(wrapper.get('[data-input=command]').element.textContent).toBe('apt upgrade')
  expect(wrapper.get('[data-input=screen] pre').element.textContent).toBe('12 upgraded\nContinue? ')
  expect(wrapper.get('[data-field=submits]').text()).toBe(
    'It presses Enter once, which sends the line.',
  )
  expect(wrapper.find('[data-input=marked]').exists()).toBe(false)
  expect(wrapper.get('[data-field=secret]').text()).toContain('cannot recognize every one')
  expect(wrapper.find('[data-field=repeated]').exists()).toBe(false)
})

test('is never offered for good', async () => {
  const wrapper = await ask('first', 'y', 'enter', '1', 'a', '0', 'b')
  expect(wrapper.find('[name=always-allow]').exists()).toBe(false)
  expect(wrapper.text()).toContain('Pegasus asks about this kind of request every time.')
})

test('says which keys send a line', async () => {
  const submitsOf = async (keys: string) => {
    const wrapper = await ask('first', 'echo hi', keys, '1', 'a', '0', 'b')
    return wrapper.findAll('[data-field=submits]')
  }
  const [several, ...none] = await submitsOf('enter enter')
  expect(none).toHaveLength(0)
  expect(several?.text()).toContain('2 times, so it sends 2 lines')
  expect(several?.classes()).toContain('warning')
  expect((await submitsOf('tab'))[0]?.text()).toContain('neither Enter nor Ctrl+D')
  const [once] = await submitsOf('ctrl+d')
  expect(once?.text()).toContain('sends what is on the line')
  expect(once?.classes()).toContain('warning')
  const both = await submitsOf('enter ctrl+d ctrl+d')
  expect(both.map((line) => line.text())).toEqual([
    'It presses Enter once, which sends the line.',
    expect.stringContaining('It presses Ctrl+D 2 times. The first one sends what is on the line'),
  ])
})

test('warns that the shell runs what the program does not read', async () => {
  const wrapper = await ask('first', 'y', 'enter', '1', 'a', '0', 'b')
  const warning = wrapper.get('[data-field=unread]')
  expect(warning.get('strong').text()).toBe(
    'If the command ends before it reads this, the shell runs the text as a command.',
  )
  expect(warning.text()).toContain('Neither the policy of the host nor the question about sudo')
})

test('shows which entry of a menu is marked', async () => {
  const wrapper = await ask('first', '', 'enter', '1', 'a', '1', '[Yes]', '[No] [Yes]')
  expect(wrapper.get('[data-input=marked] pre').element.textContent).toBe('[Yes]')
  expect(wrapper.get('[data-input=screen] pre').element.textContent).toBe('[No] [Yes]')
})

test('marks what would hide in the input', async () => {
  const wrapper = await ask('first', { text: '\\u202e', escaped: true }, '', '1', 'a', '0', 'b')
  expect(wrapper.get('[data-input=typed] mark').text()).toBe('\\u202e')
})

test('says when the screen changed under an earlier request', async () => {
  const wrapper = await ask('repeated', 'y', 'enter', '1', 'a', '0', 'Delete everything? ')
  const notice = wrapper.get('[data-field=repeated]')
  expect(notice.attributes('role')).toBe('alert')
  expect(notice.text()).toContain('the earlier request is void and nothing was typed')
})

test('can only be approved once the input and the screen were read', async () => {
  vi.useFakeTimers()
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  const wrapper = await ask('first', 'y', 'enter', '1', 'a', '0', 'b')
  const approve = wrapper.get<HTMLButtonElement>('[name=approve-request]').element
  const [typed, screen] = wrapper.findAllComponents(ApprovalText)
  const read = async (box: typeof typed, isRead: boolean) => {
    box?.vm.$emit('read', isRead)
    await vi.advanceTimersByTimeAsync(1000)
  }
  await read(typed, true)
  expect(approve.disabled).toBe(true)
  await read(screen, true)
  expect(approve.disabled).toBe(false)
  await read(typed, false)
  expect(approve.disabled).toBe(true)
})

test.each([
  ['input_sudo_unlocked', 'Sudo asks for no password'],
  ['input_line_edited', 'Pegasus cannot tell what Enter sends'],
  ['input_hidden_command', 'this text can build a command that Pegasus does not see'],
] as const)('warns that it can run as root: %s', async (reason, why) => {
  const wrapper = await showRequest({ reason })
  const warning = wrapper.get('[data-field=as-root]')
  expect(warning.attributes('role')).toBe('alert')
  expect(warning.classes()).toContain('warning')
  expect(warning.text()).toBe('This input can run as root, and then change anything on the host.')
  expect(wrapper.text()).toContain(why)
  expect(wrapper.find('[name=always-allow]').exists()).toBe(false)
})

test('says nothing about root without a reason', async () => {
  const wrapper = await ask('first', 'y', 'enter', '1', 'a', '0', 'b')
  expect(wrapper.find('[data-field=as-root]').exists()).toBe(false)
})

test('shows a request it cannot read whole', async () => {
  const wrapper = await ask('something else')
  expect(wrapper.findAll('pre')).toHaveLength(1)
  expect(wrapper.get('pre').text()).toBe('something else')
})

test('every key has a name', () => {
  const { te } = createTranslations().global
  for (const key of inputKeys) expect(te(`inputapproval.keys.${key}`), key).toBe(true)
})
