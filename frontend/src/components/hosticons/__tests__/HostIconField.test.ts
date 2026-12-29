import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeHostIconService } from '../../../services/hosticons/__tests__/FakeHostIconService'
import { hostIconServiceKey } from '../../../services/hosticons/hostIconService'
import { automaticIcon, type HostIcon } from '../../../types/hosticons/hostIcon'
import { mountHosts } from '../../hosts/__tests__/mountHosts'
import HostIconMark from '../HostIconMark.vue'

function markOf(changes: Partial<HostIcon>, system = '') {
  const shown = { icon: { ...automaticIcon, ...changes }, system }
  return mount(HostIconMark, { props: { shown } })
}

test('the automatic icon is the system, and a server until it is known', () => {
  expect(markOf({}, 'ubuntu').find('[data-system=ubuntu]').exists()).toBe(true)
  expect(markOf({}).find('[data-symbol=server]').exists()).toBe(true)
  expect(markOf({}, 'plan9').find('[data-symbol=server]').exists()).toBe(true)
})

test('shows a chosen system, symbol or image', () => {
  expect(markOf({ kind: 'system', name: 'debian' }, 'ubuntu').html()).toContain('debian')
  const symbol = markOf({ kind: 'symbol', name: 'globe', tint: 'teal' }).get('[data-symbol=globe]')
  expect(symbol.attributes('style')).toContain('--tint')
  expect(markOf({ kind: 'image', image: 'data:x' }).get('img').attributes('src')).toBe('data:x')
})

test('an icon picked in the form shows in the list once it is saved', async () => {
  const { wrapper, click, submit } = await mountHosts()
  const inList = () => wrapper.get('[data-host=a] [name=connect]')
  expect(inList().find('[data-symbol=server]').exists()).toBe(true)
  await click('[data-host=a] [name=edit]')
  expect(wrapper.find('[role=dialog]').exists()).toBe(false)
  await click('[name=choose-host-icon]')
  expect(wrapper.text()).toContain('Read from the server when you connect')
  await click('[name=tint-pink]')
  await click('[name=icon-database]')
  expect(wrapper.get('[name=icon-database]').attributes('aria-pressed')).toBe('true')
  await wrapper.get('[name=icon-database]').trigger('keydown', { key: 'Escape' })
  expect(wrapper.find('[role=dialog]').exists()).toBe(false)
  await submit('form')
  expect(inList().find('[data-symbol=database]').exists()).toBe(true)
})

test('a refused image says why', async () => {
  const { wrapper, click } = await mountHosts()
  await click('[data-host=a] [name=edit]')
  await click('[name=choose-host-icon]')
  const service = wrapper.vm.$.appContext.provides[hostIconServiceKey as symbol]
  if (!(service instanceof FakeHostIconService)) throw new Error('expected the fake service')
  const cause = { code: 'hosticons.not_image', detail: '', params: {} }
  service.error = new Error('x', { cause })
  await click('[name=choose-icon-image]')
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toBe('This file is not a PNG or SVG image.')
})
