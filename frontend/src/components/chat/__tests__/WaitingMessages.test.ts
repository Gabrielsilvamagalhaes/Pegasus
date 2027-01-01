import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { approvalRequest } from '../../../services/approval/__tests__/FakeApprovalService'
import {
  chatAttachment,
  chatItem,
  chatWaiting,
} from '../../../services/chat/__tests__/FakeChatService'
import { chatServices, mountChat } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

/** A chat whose agent works, with what waits for it. */
async function mountWorking(...waiting: Parameters<typeof chatWaiting>[0][]) {
  const services = chatServices()
  services.chat.chat = {
    ...services.chat.chat,
    turn: 'working',
    items: [
      chatItem({ kind: 'user', text: 'Free some space' }),
      chatItem({ position: 1, kind: 'command', state: 'running', text: 'du', sessionId: 's-web' }),
    ],
    waiting: waiting.map((over, index) => chatWaiting({ id: `w${index + 1}`, ...over })),
  }
  const mounted = await mountChat(services)
  const rows = () => mounted.wrapper.findAll('[aria-label="Messages that wait"] li')
  const click = async (label: string) => {
    await mounted.wrapper.get(`[aria-label="${label}"]`).trigger('click')
    await flushPromises()
  }
  return { ...mounted, rows, click }
}

it('shows a message that waits above the field and not in the chat', async () => {
  const { wrapper, write, rows, chat } = await mountWorking()
  expect(rows()).toHaveLength(0)
  await write('Leave /var/log alone')
  expect(rows()[0]?.text()).toContain('Leave /var/log alone')
  expect(rows()[0]?.text()).toContain('Read at its next step')
  expect(wrapper.get('[role=log]').text()).not.toContain('Leave')
  chat.change({ waiting: [] }, [
    chatItem({ position: 2, kind: 'user', text: 'Leave /var/log alone' }),
  ])
  await flushPromises()
  expect(rows()).toHaveLength(0)
  expect(wrapper.get('[role=log]').text()).toContain('Leave /var/log alone')
})

it('says when each message is read', async () => {
  const { rows, approvals } = await mountWorking(
    { text: 'one' },
    { text: '/disk', skill: 'disk' },
    { text: 'now', isUrgent: true },
  )
  const moments = () => rows().map((row) => row.get('[role=status]').text())
  expect(moments()).toEqual([
    'Read at its next step',
    'Starts after this answer',
    'The agent reads it now',
  ])
  expect(rows()[2]?.find('button').exists()).toBe(false)
  approvals.ask(approvalRequest('du', { sessionId: 's-web' }))
  await flushPromises()
  expect(moments()[0]).toBe('Read once you decide')
})

it('takes a message back to the field, before what is typed there', async () => {
  const { field, rows, click, chat } = await mountWorking({ text: 'one' }, { text: 'two' })
  await field().setValue('three')
  await click('Edit: one')
  expect(field().element.value).toBe('one\nthree')
  expect(document.activeElement).toBe(field().element)
  expect(rows()).toHaveLength(1)
  await click('Remove: two')
  expect(rows()).toHaveLength(0)
  expect(field().element.value).toBe('one\nthree')
  expect(chat.calls).toEqual(expect.arrayContaining(['takeBack w1', 'takeBack w2']))
})

it('says that a message was read meanwhile, and keeps the field as it is', async () => {
  const { wrapper, field, click, chat } = await mountWorking({ text: 'one' })
  chat.error = new Error('no', { cause: { code: 'chat.already_read', detail: '' } })
  await click('Edit: one')
  expect(wrapper.get('.failure').text()).toContain('already read')
  expect(field().element.value).toBe('')
})

it('has the agent read one message now', async () => {
  const { field, rows, click, chat } = await mountWorking({ text: 'one' }, { text: 'two' })
  await click('Send now: two')
  expect(document.activeElement).toBe(field().element)
  expect(chat.calls.at(-1)).toBe('sendNow w2')
  expect(rows()[1]?.text()).toContain('The agent reads it now')
})

it('puts what an answer left unread back in the field, with its files', async () => {
  const { wrapper, field, rows, chat } = await mountWorking({ text: 'one' }, { text: 'two' })
  await field().setValue('three')
  const files = [chatAttachment({ name: 'app.log' })]
  const waiting = [
    chatWaiting({ id: 'w1', text: 'one', attachments: files, isReturned: true }),
    chatWaiting({ id: 'w2', text: 'two', isReturned: true }),
  ]
  const [first, second] = waiting
  if (first && second) {
    chat.change({ turn: 'stopping', waiting: [first, { ...second, isReturned: false }] })
  }
  await flushPromises()
  expect(field().element.value).toBe('three')
  chat.change({ turn: 'idle', failure: { kind: 'stopped', detail: '' }, waiting })
  await flushPromises()
  expect(field().element.value).toBe('one\ntwo\nthree')
  expect(wrapper.get('[aria-label="Attached to this message"]').text()).toContain('app.log')
  expect(rows()).toHaveLength(0)
  expect(chat.calls.filter((call) => call.startsWith('takeBack'))).toHaveLength(2)
})

it('names the files of a message without a text', async () => {
  const { rows } = await mountWorking({ attachments: [chatAttachment({ name: 'disk.png' })] })
  expect(rows()[0]?.text()).toContain('Files: disk.png')
})
