import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { chatItem, chatSkill } from '../../../services/chat/__tests__/FakeChatService'
import { chatServices, mountChat } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

async function mountWithSkills() {
  const services = chatServices()
  services.chat.taught = [
    chatSkill('disk-check', { description: 'Find what fills a disk', argumentHint: '[path]' }),
    chatSkill('incident', { description: 'Work through an outage' }),
    chatSkill('superpowers:plan', { plugin: 'superpowers', description: 'Plan first' }),
  ]
  const mounted = await mountChat(services)
  const type = async (text: string) => {
    await mounted.field().setValue(text)
    await flushPromises()
  }
  const press = (key: string) => mounted.field().trigger('keydown', { key })
  const names = () => mounted.wrapper.findAll('.skills .name').map((name) => name.text())
  return { ...mounted, type, press, names }
}

it('shows the skills after a slash, those of a plugin apart, and narrows them', async () => {
  const { wrapper, type, names } = await mountWithSkills()
  await type('/')
  expect(names()).toEqual(['/disk-check', '/incident', '/superpowers:plan'])
  expect(wrapper.findAll('.heading').map((heading) => heading.text())).toEqual([
    'Your skills',
    'From the plugin superpowers',
  ])
  await type('/outage')
  expect(names()).toEqual(['/incident'])
  expect(wrapper.find('.heading').exists()).toBe(false)
  await type('/var')
  expect(wrapper.get('.skills').text()).toContain('No skill matches /var')
})

it('tells a screen reader which skill Enter takes', async () => {
  const { wrapper, field, type, press } = await mountWithSkills()
  await type('/')
  await press('ArrowDown')
  const id = field().attributes('aria-activedescendant')
  const current = wrapper.get('[role=option][aria-selected=true]')
  expect([current.attributes('id'), current.text()]).toEqual([
    id,
    expect.stringContaining('/incident'),
  ])
  expect(field().attributes('aria-controls')).toBe(wrapper.get('[role=listbox]').attributes('id'))
})

it('puts the skill in the field first and sends it with the next Enter', async () => {
  const { wrapper, field, type, press, chat } = await mountWithSkills()
  await type('/di')
  await press('Enter')
  expect(field().element.value).toBe('/disk-check ')
  expect(wrapper.find('.skills').exists()).toBe(false)
  expect(wrapper.get('.composer').text()).toContain('[path]')
  expect(chat.sent).toEqual([])
  await type('/disk-check /var')
  expect(wrapper.get('.composer').text()).not.toContain('[path]')
  await press('Enter')
  await flushPromises()
  expect(chat.sent.map(({ text }) => text)).toEqual(['/disk-check /var'])
})

it('takes a skill with a click, and sends a path as a message', async () => {
  const { wrapper, field, type, press, chat } = await mountWithSkills()
  await type('/')
  await wrapper.findAll('[role=option]')[1]?.trigger('click')
  expect(field().element.value).toBe('/incident ')
  await type('/var')
  await press('Enter')
  await flushPromises()
  expect(chat.sent.map(({ text }) => text)).toEqual(['/var'])
})

it('closes when the field loses the focus', async () => {
  const { wrapper, field, type } = await mountWithSkills()
  await type('/')
  await field().trigger('blur')
  expect(wrapper.find('.skills').exists()).toBe(false)
})

it('reads the skills again on request when that failed', async () => {
  const { wrapper, type, names, chat } = await mountWithSkills()
  chat.error = new Error('no answer')
  await type('/')
  expect(wrapper.get('.skills .failure').text()).toBe('Your skills could not be read.')
  chat.error = null
  await wrapper.get('[name=read-skills]').trigger('click')
  await flushPromises()
  expect(names()).toHaveLength(3)
})

it('marks the skill in what was sent, and a path not', async () => {
  const { wrapper, chat } = await mountWithSkills()
  chat.change({}, [
    chatItem({ position: 0, kind: 'user', text: '/disk-check /var', tool: 'disk-check' }),
    chatItem({ position: 1, kind: 'user', text: '/var is full' }),
  ])
  await flushPromises()
  const [used, path] = wrapper.findAll('.user')
  expect([used?.get('.skill').text(), used?.text()]).toEqual(['/disk-check', '/disk-check /var'])
  expect([path?.find('.skill').exists(), path?.text()]).toEqual([false, '/var is full'])
})
