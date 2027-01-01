import { expect, test } from 'vitest'
import { effectScope, nextTick, shallowRef } from 'vue'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import type { Host } from '../../../types/hosts/host'
import { usePickedCard } from '../usePickedCard'

function hostsNamed(...names: string[]): Host[] {
  const [host] = savedHosts()
  if (!host) throw new Error('fixture needs a host')
  return names.map((name) => ({ ...host, id: name, name }))
}

/** Cards in rows of `columns`, and a field with `typed` in it. */
function choose(columns: number, names: string[], typed = '') {
  const hosts = shallowRef(hostsNamed(...names))
  const picked: string[] = []
  const state = effectScope().run(() =>
    usePickedCard(
      () => hosts.value,
      () => columns,
      ({ id }) => picked.push(id),
      () => picked.push('(nothing)'),
    ),
  )
  if (!state) throw new Error('scope returned nothing; expected the picked card')
  const field = document.createElement('input')
  field.value = typed
  field.addEventListener('keydown', state.onKeydown)
  const press = (key: string, init: KeyboardEventInit = {}) =>
    !field.dispatchEvent(new KeyboardEvent('keydown', { key, cancelable: true, ...init }))
  const walk = (...keys: string[]) =>
    keys.map((key) => {
      press(key)
      return state.current.value?.id
    })
  return { hosts, picked, field, press, walk, state }
}

test('the arrows move over the cards as they stand', () => {
  const { walk } = choose(3, ['a', 'b', 'c', 'd', 'e'])
  expect(walk('ArrowDown', 'ArrowRight', 'ArrowUp', 'ArrowLeft')).toEqual(['d', 'e', 'b', 'a'])
})

test('a short last row takes the last card, and the edges stop', () => {
  const { walk } = choose(3, ['a', 'b', 'c', 'd'])
  expect(walk('ArrowUp', 'ArrowLeft', 'ArrowRight', 'ArrowRight')).toEqual(['a', 'a', 'b', 'c'])
  expect(walk('ArrowDown', 'ArrowDown', 'ArrowRight')).toEqual(['d', 'd', 'd'])
})

test('left and right stay with the text until its end', () => {
  const { field, press, state } = choose(3, ['a', 'b'], 'web')
  field.setSelectionRange(1, 1)
  expect(press('ArrowRight')).toBe(false)
  field.setSelectionRange(3, 3)
  expect(press('ArrowLeft')).toBe(false)
  expect(press('ArrowRight')).toBe(true)
  expect(state.current.value?.id).toBe('b')
  expect(press('ArrowLeft')).toBe(true)
  expect(state.current.value?.id).toBe('a')
})

test('Enter picks once, however long it is held, and goes on without a card', () => {
  const { hosts, press, picked } = choose(1, ['a'])
  press('Enter')
  press('Enter', { repeat: true })
  press('Enter', { isComposing: true })
  hosts.value = []
  press('Enter')
  expect(picked).toEqual(['a', '(nothing)'])
})

test('another list starts at its first card', async () => {
  const { hosts, walk, state } = choose(1, ['a', 'b'])
  walk('ArrowDown')
  hosts.value = hostsNamed('c', 'd')
  await nextTick()
  expect(state.current.value?.id).toBe('c')
})
