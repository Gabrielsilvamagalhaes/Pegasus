import { expect, test } from 'vitest'
import { effectScope, nextTick, shallowRef } from 'vue'
import type { PickerOption } from '../../../types/picker/pickerOption'
import { usePickedOption } from '../usePickedOption'

const optionsOf = (...keys: string[]): PickerOption[] => keys.map((key) => ({ key, title: key }))

function choose(...keys: string[]) {
  const options = shallowRef(optionsOf(...keys))
  const picked: string[] = []
  const scope = effectScope()
  const state = scope.run(() =>
    usePickedOption(
      () => options.value,
      ({ key }) => picked.push(key),
      () => picked.push('(nothing)'),
    ),
  )
  if (!state) throw new Error('scope returned nothing; expected the picked option')
  const press = (key: string, init: KeyboardEventInit = {}) => {
    const event = new KeyboardEvent('keydown', { key, cancelable: true, ...init })
    state.onKeydown(event)
    return event.defaultPrevented
  }
  return { options, picked, press, state, currentKey: () => state.current.value?.key }
}

test('the arrows go through the options and around the ends', () => {
  const { press, currentKey } = choose('a', 'b', 'c')
  const seen = ['ArrowUp', 'ArrowDown', 'ArrowDown'].map((key) => {
    press(key)
    return currentKey()
  })
  expect(seen).toEqual(['c', 'a', 'b'])
})

test('Enter picks the current option once, however long it is held', () => {
  const { press, picked, state, options } = choose('a', 'b')
  const [, second] = options.value
  if (second) state.pointAt(second)
  press('Enter')
  press('Enter', { repeat: true })
  expect(picked).toEqual(['b'])
})

test('Enter without an option goes on with what was typed', () => {
  const { press, picked } = choose()
  press('Enter')
  expect(picked).toEqual(['(nothing)'])
})

test('another list starts at its first option', async () => {
  const { press, options, currentKey } = choose('a', 'b')
  press('ArrowDown')
  options.value = optionsOf('c', 'd')
  await nextTick()
  expect(currentKey()).toBe('c')
})

test('typing and composing stay with the field', () => {
  const { press, picked, currentKey } = choose('a', 'b')
  expect(press('x')).toBe(false)
  expect(press('Enter', { isComposing: true })).toBe(false)
  expect([picked, currentKey()]).toEqual([[], 'a'])
})
