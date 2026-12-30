import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { chatServices, mountChat } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

async function mountMeasured(services = chatServices()) {
  const mounted = await mountChat(services)
  mounted.chat.change({ context: { used: 48_000, window: 200_000 } })
  await flushPromises()
  const ring = mounted.wrapper.get<HTMLButtonElement>('[name=chat-context]')
  const popover = () => mounted.wrapper.find('[data-field=context]')
  return { ...mounted, ring, popover }
}

it('has no ring until the context is known', async () => {
  const { wrapper } = await mountChat()
  expect(wrapper.find('[name=chat-context]').exists()).toBe(false)
})

it('says how much is used, and follows the answers', async () => {
  const { chat, ring } = await mountMeasured()
  expect(ring.attributes('aria-label')).toBe('Context: 24% used, 48K of 200K tokens')
  expect(ring.classes()).toContain('calm')
  chat.change({ context: { used: 186_000, window: 200_000 } })
  await flushPromises()
  expect(ring.attributes('aria-label')).toContain('93%')
  expect(ring.classes()).toContain('full')
})

it('shows the numbers while it is pointed at', async () => {
  const { ring, popover } = await mountMeasured()
  expect(popover().exists()).toBe(false)
  await ring.trigger('mouseenter')
  expect(popover().text()).toMatch(/^24%\s*48K\/200K$/)
  await ring.trigger('mouseleave')
  expect(popover().exists()).toBe(false)
})

it('shows them with the keyboard too, until Escape', async () => {
  const { ring, popover } = await mountMeasured()
  await ring.trigger('focus')
  expect(popover().exists()).toBe(true)
  await ring.trigger('keydown', { key: 'Escape' })
  expect(popover().exists()).toBe(false)
  await ring.trigger('click')
  expect(popover().exists()).toBe(true)
  await ring.trigger('blur')
  expect(popover().exists()).toBe(false)
})

it('floats as glass in a theme of glass', async () => {
  const services = chatServices()
  services.isGlass.value = true
  const { ring, popover } = await mountMeasured(services)
  await ring.trigger('mouseenter')
  expect(popover().attributes('data-glass')).toBe('over')
  expect(popover().find('.glass-plate').exists()).toBe(true)
})
