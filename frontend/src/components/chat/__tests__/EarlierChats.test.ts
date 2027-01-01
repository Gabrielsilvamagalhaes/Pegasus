import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { chatServices, mountChat } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

async function openList(services = chatServices()) {
  services.chat.summaries = [
    { id: 'c2', title: 'Disk full', updatedAt: 1_767_000_000_000, agents: 3 },
    { id: 'c1', title: 'Backups', updatedAt: 1_766_000_000_000, agents: 1 },
  ]
  const mounted = await mountChat(services)
  await mounted.wrapper.get('[name=earlier-chats]').trigger('click')
  await flushPromises()
  return mounted
}

it('goes on with an earlier chat', async () => {
  const { wrapper, chat } = await openList()
  const chats = wrapper.findAll('[name=open-chat]')
  expect(chats.map((open) => open.get('.title').text())).toEqual(['Disk full', 'Backups'])
  await chats[1]?.trigger('click')
  await flushPromises()
  expect(chat.calls).toContain('open c1')
  expect(wrapper.get('h2').text()).toBe('c1')
  expect(wrapper.find('[name=chat-message]').exists()).toBe(true)
})

it('asks before it deletes one, with the focus on the way back', async () => {
  const { wrapper, chat } = await openList()
  await wrapper.get('[name=ask-delete-chat]').trigger('click')
  await flushPromises()
  expect(document.activeElement?.textContent).toContain('Keep')
  expect(wrapper.text()).toContain('Claude Code keeps its own copy.')
  await wrapper.get('[name=keep-chat]').trigger('click')
  expect(chat.calls).not.toContain('remove c2')
  await wrapper.get('[name=ask-delete-chat]').trigger('click')
  await wrapper.get('[name=delete-chat]').trigger('click')
  await flushPromises()
  expect(chat.calls).toContain('remove c2')
  expect(wrapper.findAll('[name=open-chat]')).toHaveLength(1)
})

it('says when there are none, and why they cannot be read', async () => {
  const services = chatServices()
  const { wrapper } = await mountChat(services)
  await wrapper.get('[name=earlier-chats]').trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain('There are no earlier chats.')
  await wrapper.get('[name=earlier-chats]').trigger('click')
  services.chat.error = new Error('no', { cause: { code: 'chat.storage', detail: 'disk full' } })
  await wrapper.get('[name=earlier-chats]').trigger('click')
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toContain('disk full')
})
