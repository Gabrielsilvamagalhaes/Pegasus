import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { hostKeysOf, mountStartScreen } from '../../hostcards/__tests__/mountStartScreen'

test('a word finds saved hosts, and Enter connects to the first', async () => {
  const { credentials, type, press, wrapper } = await mountStartScreen()
  expect(hostKeysOf(wrapper)).toEqual(['a', 'b'])
  await type('web')
  expect(hostKeysOf(wrapper)).toEqual(['b'])
  await press('Enter')
  expect(credentials.opened).toEqual(['b'])
})

test('the arrows choose another card, which is marked and named', async () => {
  const { credentials, press, wrapper } = await mountStartScreen()
  await press('ArrowDown')
  expect(wrapper.get('[data-card=b]').classes()).toContain('current')
  expect(wrapper.get('.keys').text()).toContain('web-1')
  await press('Enter')
  expect(credentials.opened).toEqual(['b'])
})

test('the target of a saved host means that host, whose policy then applies', async () => {
  const { wrapper, type } = await mountStartScreen()
  await type('deploy@10.0.0.2:2222')
  expect(hostKeysOf(wrapper)).toEqual(['b'])
  expect(wrapper.find('form.login').exists()).toBe(false)
})

test('another target asks for its password, and Enter goes to that field', async () => {
  const { wrapper, type, press } = await mountStartScreen()
  await type('deploy@10.0.0.2')
  expect(hostKeysOf(wrapper)).toEqual([])
  expect(wrapper.get('form.login').text()).toContain('deploy@10.0.0.2, port 22')
  await press('Enter')
  expect(document.activeElement).toBe(wrapper.get('form.login [name=password]').element)
})

test('what is neither says how to write a server', async () => {
  const { wrapper, type } = await mountStartScreen()
  await type('unknown')
  expect(wrapper.text()).toContain('type user@address')
  expect(wrapper.find('form.login').exists()).toBe(false)
})

test('without hosts it offers to add and to import them, also in place of the cards', async () => {
  const { wrapper, click, type } = await mountStartScreen({ hosts: [] })
  expect(wrapper.find('.no-hosts').text()).toContain('No saved hosts yet')
  await click('.no-hosts [name=import-first-hosts]')
  await flushPromises()
  expect(document.body.textContent).toContain('names no host')
  await type('deploy@10.0.0.2')
  expect(wrapper.find('.no-hosts').exists()).toBe(false)
})

test('a list that could not be read is not taken for an empty one', async () => {
  const { wrapper } = await mountStartScreen({ hosts: [], failure: new Error('disk full') })
  expect(wrapper.find('.no-hosts').exists()).toBe(false)
})
