import { flushPromises } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import { chatSkill, FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { useSkillMenu } from '../useSkillMenu'

function openMenu(text = '/') {
  const service = new FakeChatService()
  service.taught = [chatSkill('disk-check', { argumentHint: '[path]' }), chatSkill('incident')]
  const draft = ref(text)
  const menu = effectScope().run(() => useSkillMenu(draft, () => service.skills()))
  if (!menu) throw new Error('no menu')
  const press = (key: string, more: KeyboardEventInit = {}) =>
    menu.takeKey(new KeyboardEvent('keydown', { key, cancelable: true, ...more }))
  return { service, draft, menu, press }
}

it.each([
  ['/', true],
  ['/dis', true],
  ['/ops:check', true],
  ['', false],
  ['hello /', false],
  ['/var/log', false],
  ['/disk-check ', false],
  ['/\n', false],
])('with "%s" typed it is open: %s', (text, isOpen) => {
  expect(openMenu(text).menu.isOpen.value).toBe(isOpen)
})

it('goes round with the arrows and takes one with Enter or Tab', async () => {
  const { draft, menu, press } = openMenu()
  await flushPromises()
  expect(menu.current.value?.name).toBe('disk-check')
  press('ArrowUp')
  expect(menu.current.value?.name).toBe('incident')
  press('ArrowDown')
  expect(press('Enter')).toBe(true)
  expect(draft.value).toBe('/disk-check ')
  expect([menu.isOpen.value, menu.hint.value]).toEqual([false, '[path]'])
  draft.value = '/disk-check /var'
  expect(menu.hint.value).toBe('')
  draft.value = '/inc'
  await nextTick()
  press('Tab')
  expect(draft.value).toBe('/incident ')
})

it('leaves the keys alone that are not for it', async () => {
  const { draft, press } = openMenu()
  await flushPromises()
  expect(press('Enter', { shiftKey: true })).toBe(false)
  expect(press('Enter', { isComposing: true })).toBe(false)
  expect(press('a')).toBe(false)
  draft.value = '/var'
  await nextTick()
  expect([press('Enter'), press('Tab'), press('ArrowDown')]).toEqual([false, false, false])
})

it('does not send a slash alone', async () => {
  const { service, press, draft } = openMenu('')
  service.taught = []
  draft.value = '/'
  await flushPromises()
  expect(press('Enter')).toBe(true)
  expect(draft.value).toBe('/')
})

it('stays closed after Escape until something is typed', async () => {
  const { draft, menu, press } = openMenu()
  expect(press('Escape')).toBe(true)
  expect(menu.isOpen.value).toBe(false)
  expect(press('Escape')).toBe(false)
  draft.value = '/d'
  await nextTick()
  expect(menu.isOpen.value).toBe(true)
})

it('says why there is nothing to choose', async () => {
  const { service, draft, menu } = openMenu('')
  service.error = new Error('no answer')
  draft.value = '/'
  expect(menu.state.value).toBe('reading')
  await flushPromises()
  expect(menu.state.value).toBe('unread')
  service.error = null
  service.taught = []
  await menu.read()
  expect(menu.state.value).toBe('empty')
  service.taught = [chatSkill('incident')]
  await menu.read()
  expect(menu.state.value).toBe('choosing')
  draft.value = '/var'
  expect(menu.state.value).toBe('unmatched')
})

it('reads the skills again each time it opens, and shows the last ones meanwhile', async () => {
  const { service, draft, menu } = openMenu()
  await flushPromises()
  draft.value = '/d'
  await flushPromises()
  expect(service.calls).toEqual(['skills'])
  draft.value = ''
  await flushPromises()
  service.error = new Error('no answer')
  draft.value = '/'
  await flushPromises()
  expect(service.calls).toEqual(['skills', 'skills'])
  expect(menu.found.value).toHaveLength(2)
})
